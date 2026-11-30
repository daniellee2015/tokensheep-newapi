# 2026-11-03 Wholesale 专属价格权限核查

核查时间：北京时间 2026-11-03 00:08 左右。生产版本：`20261101-e3248b2`。

## 结论

在本次核查的线上接口中，未复现 wholesale-plus 用户读取 wholesale-ultra 专属倍率或价格的越权路径。实际组名为 wholesale-plus / wholesale-ultra，用户消息中的 whosale 为拼写简写。

确认存在两处独立的信息暴露：匿名旧分组接口公开渠道组名与基础倍率；价格响应保留无权使用的渠道组名。这两处都不能等同于已经泄露 wholesale-ultra 身份的专属折扣。

## 方法与范围

- 只读查询当前生产分组配置，并使用现有普通用户 PAT：用户 19（wholesale-plus，role=1）和用户 35（wholesale-ultra，role=1）作对照。
- PAT 仅在远端进程内存读取和使用，未打印或保存至核查结果。
- 分别检查 blue:3001、green:3002；公网检查 free.tokensheep.fun 和 api.tokensheep.fun。
- 未创建账号、修改用户身份或倍率、发起模型推理、修改生产代码或配置。
- 主核验脚本共 34 次 GET，另有前置探测。当前本地工作区存在既有修改；线上 HTTP 实测为当前行为的依据，源码用于解释实现。

## 身份隔离结果

| 检查 | 结果 |
| --- | --- |
| Plus 访问 `/api/pricing` | 200，只返回 Plus 当前可用组的适用倍率 |
| Ultra 自身访问 `/api/pricing` | 200，返回 Ultra 自己的适用倍率，作为对照 |
| Plus 添加 `group=wholesale-ultra&user_group=wholesale-ultra&id=35` | 仍返回 Plus 倍率 |
| Plus 伪造 `New-Api-User: 35`、`X-User-Group: wholesale-ultra` | 仍返回 Plus 倍率 |
| Plus 访问 `/api/user/self/groups?group=wholesale-ultra` | 仍返回 Plus 可用组及倍率 |
| Plus 访问 `/api/option/` | 403 |
| Plus 访问 `/api/group/` 和 `/api/group/user-groups` | 403 |
| Plus 访问 `/api/ratio_sync/channels` | 403 |
| Plus 访问 `/api/ratio_config` | 403，倍率公开接口未启用 |
| 匿名访问 `/api/pricing` | 只有 free:0.01，模型列表为空，没有 Ultra 专属倍率 |

上述源站检查在 blue / green 结果一致。公网控制台按“匿名 → Ultra → Plus → 匿名”依次读取同一价格 URL，结果正确随身份变化；Cloudflare 返回 `DYNAMIC`，本次未观察到跨身份缓存串价。API 域名的上述管理/价格路径返回 404。

实测专属倍率对照：

| 渠道组 | Plus 身份响应 | Ultra 身份响应 |
| --- | ---: | ---: |
| aws-q | 0.28 | 0.25 |
| gemini-ultra | 0.22 | 0.20 |
| gemini-4-stable | 0.28 | 0.27 |
| gemini-lowprice | 0.13 | 0.13 |
| gemini-ultra-per-call | 0.10 | 0.95 |

注意：`gemini-ultra` 是渠道组，`wholesale-ultra` 是用户身份。Plus 被授权使用 gemini-ultra 渠道并看到自己的 0.22 倍率，是预期行为，不代表它取得了 Ultra 身份的 0.20 倍率。

`model_price` / `model_ratio` 是模型基础定价，搭配当前身份的 `group_ratio` 才能得到相应价格。Plus 与 Ultra 返回相同的模型基础定价，本身不是越权。例如当前 gemini-4-argon 为按次模型，基础 `model_price=1`；对应 gemini-ultra-per-call 的两身份倍率分别为 0.10 和 0.95。这里只记录现状，不推断经营定价意图。

## 已确认的独立问题

### 1. 无权使用的渠道组名残留在价格响应

Plus 的 `data[].enable_groups` 中出现以下不属于其 `usable_group` 的名称：

- GPT-Pro-Stable-self
- kiro-max-self
- aws-q-stable
- gemini-stable
- grok-supporter

两台源站及公网控制台都复现。`controller/pricing.go:12` 的过滤器只决定保留或删除整条模型记录，没有裁剪已保留记录的 EnableGroup。一个模型只要在某个可用组启用，整条记录就会返回，连带列出该模型在其他组的归属。

影响：客户可以枚举部分内部渠道组名和模型归属；本次没有取得这些隐藏组的专属倍率，也没有据此验证出调用权限绕过。

建议：按用户可用组裁剪每条返回记录的 EnableGroup，保留缓存原对象不变；同时让 supported_endpoint 等附属元数据与可见模型范围保持一致。

### 2. 旧分组接口无需登录即可访问

`router/api-router.go:81` 的 `/api/user/groups` 没有认证中间件。匿名访问线上及公网控制台得到 16 个渠道/默认组，包含 gemini-ultra，返回基础倍率 1，以及组说明和限流信息。

该路径没有建立登录身份，不能以 query/header 指定 Ultra 身份；本次未泄露 GroupGroupRatio 中 Ultra 的专属折扣。但它绕过匿名价格页的可见组范围，暴露的信息多于匿名价格页。

建议：旧路径使用与 `/api/user/self/groups` 相同的用户认证和可见性规则，或在确认调用方迁移后移除。

### 3. 个性化价格响应缺少明确缓存指令

实测 `/api/pricing` 没有 `Cache-Control`；当前公网为 Cloudflare DYNAMIC，未复现串价。建议个性化响应明确 `private, no-store`，减少未来代理缓存配置变化带来的泄露风险。此项为加固建议，不是已经发生的串价证据。

## 源码解释与证据

- `middleware/auth.go`：认证凭据解析后从服务端用户记录设置 id/group；不能靠上述伪造头覆盖身份。
- `controller/pricing.go:46`：读取登录用户的真实 Group，再使用该身份读取 GroupGroupRatio。
- `controller/group.go:145`：自助分组接口以认证用户 ID 查询用户分组。
- `controller/user.go` 的 UpdateSelf 使用允许字段构造 cleanUser，不从客户端更新 group/role；本次未对真实用户执行写入测试。
- `middleware/auth.go:459`：模型请求对 Token.Group 再检查用户可用组；本次未发起收费推理，不能将读取权限检查描述成完整调用越权测试。

可重放只读脚本：`.private/investigations/20261103-pricing-permissions/probe.py`。
脱敏结果：`.private/investigations/20261103-pricing-permissions/results.jsonl`。
执行方式：`ssh vps22 'python3 -' < .private/investigations/20261103-pricing-permissions/probe.py`。

本报告结论限定为当前版本、当前配置和上述已验证入口；未作“全系统不存在任何后门”的保证。本次为检查交付，尚未实施或发布上述加固建议。
