# TokenSheep Gemini 146 备用渠道上线记录

核验时间：2026-10-17 04:17:50（北京时间）。状态：已上线，VPS22 的 blue / green 均 healthy，版本与二进制校验通过。

## 当前路由

12（CPA）与 140（codex2api）均为 priority=10、weight=50；146 为 priority=0、weight=50，作为最后备用。三条渠道均启用，auto_ban=0，自动禁用总开关为 false。

匹配规则的请求按原有权重选择首个内部池；发生允许重试的错误后，尝试另一个符合条件且尚未尝试的内部池，最后尝试 146：

```text
12 → 140 → 146
140 → 12 → 146
```

缺少模型能力、已停用或不支持当前接口的候选会被跳过，所以不保证每次调用三个渠道。备用渠道失败即结束，每个渠道最多尝试一次。最多三次指 new-api 的渠道调用，不包括 CPA / codex2api 内部的账号重试。

配置键为 `IndependentChannelFallback`：

```json
{
  "enabled": true,
  "groups": ["gemini-lowprice", "gemini-sale", "gemini-stable"],
  "models": ["gemini-3-flash", "gemini-3.8-flash-high", "gemini-3.8-flash", "gemini-3.1-flash-lite", "gemini-3.7-flash", "gemini-3.6-flash"],
  "primary_channel_ids": [12, 140],
  "reserve_channel_id": 146
}
```

必须同时匹配已授权的具体分组、原始请求模型和初选渠道。重试固定在该分组内，不通过 auto 分组扩张权限。全局 `RetryTimes=1` 保持原值，不匹配的流量继续遵循原有规则。

## 错误与边界

- 独立池的额度 429、长 Retry-After 允许切换候选池，不等待原池数小时的额度重置；现有短退避逻辑保留。
- 其余错误继续遵循现有状态码重试名单；并非所有非 200 都重试。
- 400 请求错误、499、598、明确禁止重试、客户端取消、响应已经提交、强制指定渠道和实时 WebSocket 不获得这条额外重试链。原有 504 / 524 排除规则不变。
- 所有候选失败后结束，不循环打回内部池；没有下一候选时保留最后一个真实上游错误，最终对外仍经过现有错误处理规则。
- 不因 429 自动停用整个渠道。

本次实现的是请求内切池备用，没有跨请求冷却、自动降权或余量预测。若 12 / 140 已耗尽但仍启用，新请求仍可能先经历内部失败再到 146，增加延迟。三个渠道最终都失败时，客户端仍需有限退避，不能无限立即重发。

本次没有新增跨模型降级。146 现有模型映射中，3.7 / 3.6 / 3.8 指向 3.8-high，沿用原配置；这不等于按错误动态执行 3.7 → 3.6 降级。模型价格未改。146 没有 3.1 Pro、3.5 的能力记录，这两类不在本次备用范围，不能承诺覆盖。

## 验证证据

| 验证 | 结果 |
| --- | --- |
| controller / service / operation_setting / model 回归测试 | 通过 |
| 独立 canary，普通额度 429 | 12 → 140 → 146，HTTP 200 |
| 独立 canary，429 且 Retry-After=14400 | 140 → 12 → 146，HTTP 200 |
| 独立 canary，全部失败 | 140 → 12 → 146，HTTP 503，第三次后停止 |
| 独立 canary，请求格式错误 | 仅 12，HTTP 400，不重试 |
| 146 真实上游最小生成请求 | 使用 Go 客户端 User-Agent，HTTP 200，存在 candidates |
| 生产 blue / green | 均 healthy，版本和二进制 SHA 校验通过 |
| 入口与环境 | Caddy 恢复原双实例配置，.env 与备份逐字节一致 |

canary 使用隔离数据库和模拟上游验证完整 HTTP 调用链，不是人为制造生产渠道故障。真实 146 探测仅证明当时该请求可成功，不代表持续容量保证。

## 版本、备份与回滚

- 镜像：`tokensheep-newapi:20261017-gemini-reserve-fallback`
- 源码提交：`02370aa636828ac06b1f41ae27626e45aecb92d6`
- 分支：`codex/gemini-reserve-fallback`
- 独立源码工作区：`/Users/danlio/.codex/worktrees/gemini-reserve-fallback/tokensheep-newapi`
- 生产发布资料：`vps22:/data/new-api/releases/gemini-reserve-02370aa/`
- 生产备份和最终核验：`vps22:/data/new-api/backups/gemini-reserve-20261017/`，核验文件 `final-verification.json`。
- 前一镜像：`tokensheep-newapi:20261017-aea81fa-request-errors`

配置回滚：通过配置管理入口把 `IndependentChannelFallback` 改成 `{"enabled":false}`，确认两个实例同步；这会恢复原有重试行为。应用回滚按蓝绿流程恢复前一镜像。不要为回滚此功能覆盖完整数据库、.env 或渠道密钥。

主工作区存在其他未提交改动，本次发布源码在独立工作区提交，未覆盖主工作区业务代码。后续从主工作区发版前应集成本提交，避免覆盖线上已启用的备用功能。
