# GPT-Lowprice 四上游配置（已更正目标分组）

> 本记录描述分组澄清到达前的中间态，已不代表当前生产配置。用户确认目标为现有 `GPT-Sale` 后，四家上游已迁到 GPT-Sale；历史 gpt-lowprice 的启用和权限变更已撤回。最终渠道为 58、105、150、101，误建的重复渠道 151 已删除。请使用 [GPT-Sale 最终配置记录](20261019-gpt-sale-routing.md)。下文仅保留为操作过程记录。

日期：2026-10-19（北京时间）。环境：VPS22 TokenSheep new-api，blue:3001 / green:3002。

本次使用已有分组 key `gpt-lowprice`。该分组原有 6 个令牌，但原渠道全部停用，且分组已从可用分组配置中隐藏。本次恢复四个上游及原持有令牌的账号档位访问权限。

## 最终渠道

| ID | 名称 | 上游 | 成本备注 | 优先级 | 权重 |
| --- | --- | --- | --- | ---: | ---: |
| 58 | `rs-loveapi-gpt-lowprice-codex-55c9` | `https://enterprise.loveapi.org` | 0.05x | 100 | 50 |
| 105 | `rs-mdkj-gpt-lowprice-codex-3b83` | `https://mdkj.lol` | 0.05x | 100 | 50 |
| 150 | `rs-codekey-gpt-lowprice-codex-628d` | `https://api.codekey.ai` | 0.06x | 100 | 50 |
| 151 | `own-s2a-big-gpt-lowprice-codex-4bce` | `https://s2a-big.muxpay.xyz` | 自建号池，成本待定 | 0 | 50 |

四条均为 OpenAI 兼容渠道（type=1），启用状态为 1，auto_ban=0。名称沿用 `rs/own-供应商-分组-codex-标识` 形式。第三方备注为 `【GPT 平价】0.05x/0.06x · 同级等权 · 失败切换`；自建渠道备注为 `【自建号池备用】成本待定 · 有号即用 · 最低优先级`。

58、105 复用原来停用的同供应商渠道，更新密钥和分组；150、151 新建。26、37 两条历史 gpt-lowprice 渠道保留停用状态。GPT-Pro、GPT-Pro-Stable、GPT-Sale 的既有启用渠道未修改。101 与 137 使用同一个 s2a-big 密钥，但属于 GPT-Sale，未把它们作为独立容量加进本分组。

## 模型与选择

四家共同提供 `gpt-5.6-sol`、`gpt-6-astra`、`gpt-6-sol`、`gpt-6.1-sol`。loveapi、codekey、s2a-big 另提供 `gpt-5.6-terra`、`codex-auto-review`，因此对应请求只有三条候选。没有为 mdkj 配置其模型目录未列出的能力，也没有新增模型映射。

最高可用优先级的三个第三方渠道等权选择。遇到可重试错误，优先选择本次请求尚未尝试过的同级候选，最后才选择 s2a-big；成功即结束。适用于当前请求模型的渠道才参与选择，每个渠道在该请求中最多尝试一次。

`RetryTimes` 从 1 改为 3，允许初次调用加最多三次重试。该配置为**全局设置**，其他采用普通重试逻辑的分组也会读取此上限。现有 Gemini `IndependentChannelFallback` 配置未修改，其三渠道策略在运行时使用自己的上限。

继续遵守生产版本原有的重试边界：请求错误、客户端取消、已经开始写出的流式响应、明确禁止重试的错误、504/524 等不因本次配置强制重放。普通重试路径对明确额度耗尽的 429，以及带过长 Retry-After 的 429/503，仍可能直接结束；本次未新增分组专用独立额度池策略、跨请求冷却或健康度降权。因此“最多四次”是符合条件时的上限，不表示每个错误都遍历四家。

## 分组权限和计费

仅在权威设置 `group_ratio_setting.group_special_usable_group` 的 `monitor`、`wholesale`、`wholesale-plus` 中添加 `+:gpt-lowprice`，恢复这三个已有令牌所属档位的访问。retail 的 `-:gpt-lowprice` 保持原值。

GroupRatio、GroupGroupRatio、模型价格、计费表达式和用户余额未修改。0.05x / 0.06x 为用户提供的采购成本信息，写在渠道备注中；自建号池未填写无法核算的固定成本。

## 核验

- 四家 `/v1/models` 均返回 HTTP 200。
- 变更前直接对上游执行最小 Responses 生成请求：codekey 和 mdkj 返回 HTTP 200、输出 OK 并出现 response.completed；loveapi 的 gpt-6-sol 请求返回 502，s2a-big 返回 503。loveapi 随后的 gpt-5.6-sol 请求返回 400 / short_input_rejected，说明短输入探测受上游限制，不能据此认定正常业务请求均不可用。
- 管理 API 读回四条渠道，blue / green 和数据库一致；22 条启用模型能力与实际配置逐项一致。
- 两个实例 `/api/channel/ops` 均返回 retry_times=3。
- 使用现有有效 wholesale、wholesale-plus 令牌，只读访问两个实例的 `/v1/models`，四次均返回 HTTP 200 和六个配置模型。monitor 现有 lowprice 令牌不可用，未变更其令牌状态；该档位依据已保存的权限配置验证。
- 全量配置差异检查确认，其他渠道配置未修改，设置仅修改 RetryTimes 和上述分组访问配置。双实例均 healthy。
- 未通过人为破坏生产上游或调整其他渠道来演示四路失败切换，也未把模型目录查询视为持续容量保证。

## 备份与回滚

含密钥的前后配置和执行证据保存在权限受限目录，不写入本文：

- 服务器：`/data/new-api/backups/gpt-lowprice-20261019/`
- 项目内：`.private/production-config/2026-10-19-gpt-lowprice/`
- 项目外：`/Users/danlio/.config/tokensheep/production-backups/2026-10-19-gpt-lowprice/`

备份包含 channels-before/after、options-before/after、abilities-before/after、plan、verified、upstream-models、upstream-probes，以及 group-access-before/after。目录权限 700，文件权限 600。

回滚应通过管理 API：先停用 150、151，再从 channels-before 恢复 58、105 的原配置及停用状态；按需恢复 RetryTimes=1，以及本次新增的三个 `+:gpt-lowprice` 权限条目。两个实例均需刷新渠道缓存并读回核验。不要覆盖完整生产数据库或恢复 used_quota 等会持续变化的计数。
