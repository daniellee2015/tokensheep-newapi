# Gemini 自动禁用、备用与恢复检查

检查日期：2026-10-17（北京时间）。通过 SSH 读取 VPS22 配置，核对生产版本 `20261017-gemini-reserve-fallback` 对应提交 `02370aa636828ac06b1f41ae27626e45aecb92d6` 的调用路径，并运行针对性回归测试。本次未修改生产配置或发布代码。

## 结论

当前具备请求内独立池备用，但没有按模型累计失败熔断。旧式自动禁用是单次错误触发；定时恢复探测已在代码中停用。不能通过打开自动禁用和调整现有检测周期得到完整的“阈值触发 → 冷却 → 自动恢复”闭环。

## 实际参数

| 参数 | 当前值或代码默认 | 实际含义 |
| --- | --- | --- |
| AutomaticDisableChannelEnabled | false | 全局自动禁用关闭 |
| 渠道 12 / 140 / 146 的 auto_ban | 均为 0 | 三条渠道不参与错误自动禁用 |
| AutomaticDisableStatusCodes | 401,500,502,503,504 | 开关开启且渠道允许时，单次命中可禁用；没有失败次数阈值 |
| AutomaticDisableKeywords | DB 无覆盖，使用代码默认 | 包含额度耗尽、权限不足等关键字；状态码不是唯一判定来源 |
| ChannelDisableThreshold | DB 无覆盖，代码默认 5 秒 | 健康测试耗时门槛，不是连续失败次数 |
| AutomaticEnableChannelEnabled | true | 允许健康测试成功后恢复自动禁用渠道，但不会自行启动检测 |
| monitor_setting.auto_test_channel_enabled | false | 数据库中的自动测试开关关闭 |
| monitor_setting.auto_test_channel_minutes | 2 | 保留的间隔配置，目前不能使定时探测生效 |
| monitor_setting.channel_test_mode | passive_recovery | 保留的恢复模式配置，目前无定时执行入口 |
| monitor_setting.channel_test_concurrency | 1 | 测试并发参数 |
| RetryTimes | 1 | 普通流量重试次数 |
| IndependentChannelFallback | enabled=true | 指定三分组、六模型使用 12 / 140 → 146 的有界备用 |

生产两个实例均配置 Redis，因此启用进程内渠道缓存；均没有覆盖 SYNC_FREQUENCY，代码默认每 60 秒同步。两个实例均没有设置 CHANNEL_TEST_FREQUENCY / CHANNEL_TEST_ENABLED 环境变量。

## 调用链

1. 上游失败后，controller/relay.go 先独立判断 shouldRetry，再调用 processChannelError。禁用异步执行，不是 fallback 的前置条件。
2. service/channel.go 的 ShouldDisableChannel 检查总开关、渠道错误类型、状态码和关键词；processChannelError 另检查渠道 auto_ban。没有累计失败次数、滑动窗口或最少样本数。
3. 普通渠道禁用后，model.UpdateChannelStatus 更新渠道状态、能力 enabled 和本实例缓存；不是仅禁用报错模型。new-api 多密钥模式另有密钥级分支，不能把后端 CPA / codex2api 的账号池等同于 new-api 多密钥。
4. 匹配独立池备用规则时，当前请求继续尝试未用过且符合权限、模型和接口的候选。不会等待异步禁用完成。两个主渠道均不可选时，可由原有优先级选择 146；146 为终点。
5. 客户端最终是否报错取决于后续候选是否成功。已经提交响应、客户端取消、不可重试错误、候选耗尽等情况下仍会结束。关闭渠道不会消除已在途的请求，另一实例缓存也不是即时同步。
6. controller/system_task_handlers.go 的 channelTestHandler.Enabled() 固定返回 false；Run 还拒绝非显式 scheduled_all 任务载荷。因此修改旧的自动测试周期或 passive_recovery 模式无法恢复定时探测。
7. 现有兼容入口是管理员手动发起“测试全部渠道”。会跳过手动禁用渠道；对自动禁用渠道，测试成功且 AutomaticEnableChannelEnabled=true 时可恢复。它不是定时自动恢复。
8. 12、140、146 的 test_model 均为 gemini-3-flash。测试只测选定模型；一次成功可能恢复整条渠道，不能代表所有模型都有额度，也没有逐步放量。恢复后的缓存路由重建还可能等待同步。

## 主要风险

- 禁用列表虽然没有 429，但包含 503；上游把额度错误包装为 503 时，仍可能触发整条渠道禁用。关键词也可能匹配额度错误。
- 若同时开启总开关和渠道 auto_ban，一次错误就可能关闭多模型池，而定时恢复入口已停用，渠道可能一直保持自动禁用状态。
- 手动测试一个模型成功就恢复全渠道，容易把“该模型单次成功”误当成“整个池恢复持续容量”。
- blue / green 采用进程内缓存定时同步，不能承诺关闭后立即全局停止请求，也不能承诺恢复后立即全局接流量。

## 应实现的闭环

应以“渠道＋实际容量/模型范围”为单位统计可恢复容量错误，配置统计窗口、最少样本、失败比例或连续失败门槛、冷却时长、试探并发、恢复成功数与最大退避；用共享状态协调两个实例。只临时避开故障模型，不修改整条渠道 enabled。冷却到期仅允许少量真实流量试探，成功后逐步恢复，失败延长冷却；已知 Retry-After 及真正日额度耗尽应采用对应退避。普通 503 原因未知时不能自动认定为额度错误。

这些参数和行为目前尚未实现。原有整渠道禁用可保留给明确的渠道级凭据失效等故障，但需要独立、可验证的恢复入口。当前继续保持三个池 auto_ban=0 和自动禁用总开关关闭，已有请求内备用正常工作。

## 验证

执行：

```sh
go test ./controller ./service -run 'Test(IndependentFallback|SelectChannelsForAutomaticTest|LegacyAutomaticChannelProbeHandler)' -count=1
```

结果：两个包通过。覆盖独立池 429 / 长 Retry-After / 503 重试边界、已输出及取消停止、备用终止、内存与数据库候选资格、禁用备用排除、手动禁用排除与定时探测入口停用。本次未通过关闭生产渠道制造故障；禁用与恢复的其余结论来自源码路径及线上配置审计。
