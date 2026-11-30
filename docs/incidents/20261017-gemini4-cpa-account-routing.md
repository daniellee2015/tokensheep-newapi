# Gemini-4 的 CPA 账号路由与模型消失原因

## 结论

2026-10-17 复查 CPA 线上实例及 10 月 16 日日志：Gemini-4 的执行记录只选中了 3 个账号，均在当前持久化能力列表中声明支持 `gemini-4-argon-high`。没有发现请求被选到其余普通账号的证据。

`unknown provider` 发生在选择账号之前：支持该模型的最后一个注册账号被设为 disabled 后，模型从全局注册表消失，provider 查找为空。其他 Gemini 模型仍有几十个注册客户端，不能把它解释为整个 CPA 号池为空。

更正此前“无号”归因的精度：停用原因既有 `quota_low`，也有 `standby`。模型不可用不等于这些账号全部实际额度耗尽。`standby` 是守护进程的待命/轮换行为。

## 执行账号与能力证据

CPA 容器 `cli-proxy-api-blue`，镜像 `ghcr.io/daniellee2015/cli-proxy-api:v8-5360fd21`。

从 10 月 16 日保留的 main 日志提取 `Use OAuth provider=antigravity ... for model gemini-4-argon-high`，按 auth 文件名 SHA-256 前 10 位匿名化：

| 匿名账号 | 选号日志数 | 检查时 disabled |
| --- | ---: | --- |
| c99e66b24f | 1203 | false |
| ba11baa581 | 234 | true |
| 3691b7757b | 236 | true |

这些是 CPA 执行选号日志数，可能包含重试，不是 new-api 独立请求数。其余账号没有出现在该模型的执行选号记录中。能力列表检查共 120 个 Antigravity auth，只有这 3 个包含精确的 `gemini-4-argon-high`；部分其他账号只有 `gemini-4-argon-disabled`，不能当作可调用 Gemini-4 的能力。

“Ultra”是用户对这个特殊账号池的描述；本轮直接验证的是模型能力及执行路由，没有另外查询 Google 订阅账单来认证账号套餐名。

## 模型消失的直接因果记录

北京时间 10 月 16 日 12:26:10：

```text
auth file changed (WRITE)
disabled: false -> true
Decremented count for model gemini-4-argon-high, now 0 clients
Removed model gemini-4-argon-high as no clients remain
Decremented count for model gemini-3.8-flash-high, now 79 clients
```

对应守护进程账号 c99e66b24f 的动作：`disabled=True reason=quota_low`。23:19:33/34 再次发生同一账号 quota_low 停用；当时其他模型还有 23 个客户端。

另两次同一账号被停用的原因并非 quota_low：

| 北京时间 | 守护进程动作 | CPA 同时发生的变化 |
| --- | --- | --- |
| 10-16 14:55:18 | c99e66b24f disabled=True reason=standby | 移除 gemini-4-argon-high，no clients remain |
| 10-16 19:13:39 | c99e66b24f disabled=True reason=standby | 移除 gemini-4-argon-high，no clients remain |

守护进程日志时间为服务器 UTC+2，以上已加 6 小时换算为北京时间。不能把待命停用当成实际额度耗尽。

另外两个支持 Gemini-4 的账号在北京时间 22:47:41、22:48:25 分别因 quota_low 停用。c99e66b24f 在 10 月 17 日 00:37:33 出现 `disabled=False reason=recovered`，与检查时该账号启用的状态一致。

## 当前策略与限制

当前服务使用 `/opt/cpa-daemon/releases/v8-keep-active-20261016/cpa-daemon.py`。运行进程的 `CPA_KEEP_ACTIVE` 仅列出 c99e66b24f。对应 policy 将 keep_active 排除在 standby 候选之外，并提高恢复优先级，但不会豁免额度低或认证失效的停用。

额度判断读取 `gemini-weekly`、`gemini-5h` 两个 bucket，默认停用阈值为 5%。这不是逐模型的 Gemini-4 专用 quota 证据。仅凭 quota_low 动作还不能判定某时刻 Gemini-4 本身绝对不可调用，也不能据此安全地强制重新启用账号。

按线上 commit 5360fd21 核对：`antigravity_models.go` 按账号能力 ModelIDs 过滤模型；`GetProviderName` 查全局模型注册表；`handlers_routing.go` 在 provider 为空时直接返回 400 / model_not_found。这个错误不意味着 CPA 尝试向普通账号请求 Gemini-4 后才失败。

## 处理方向

应保持模型能力约束，避免普通账号承担 Gemini-4。需要修复/验证的是账号池维护对稀有模型覆盖的保护，以及无可用 provider 时的错误语义。当前已有单账号 keep_active，但不能推导为所有 3 个特殊账号都被保护，也不能把整体账号池数量当作 Gemini-4 可用数量。

本轮只读核查，没有变更账号状态、keep_active、额度阈值、路由或部署。
