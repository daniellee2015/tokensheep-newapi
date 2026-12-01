# GPT-Pro 三上游与售价调整

日期：2026-10-19。环境：VPS22 TokenSheep new-api，blue:3001 / green:3002。

GPT-Pro 改为直接接入 codekey、mdkj 和自建 s2a-big，保留现有分组 key 和客户令牌。wholesale-plus 售价按用户要求从 0.15x 调为 0.13x；wholesale 从 0.20x 调为 0.18x，维持比 plus 高 0.05x 的原有价差。retail 最初保持 0.40x，用户随后要求改为 0.28x，再明确调整为最终的 0.26x。

## 渠道

| ID | 名称 | 上游 | 采购成本备注 | 优先级 | 权重 |
| --- | --- | --- | --- | ---: | ---: |
| 152 | `rs-codekey-GPT-Pro-codex-5688` | `https://api.codekey.ai` | 0.12x | 100 | 50 |
| 153 | `rs-mdkj-GPT-Pro-codex-63a3` | `https://mdkj.lol` | 0.1x | 100 | 50 |
| 98 | `own-s2a-big-GPT-Pro-codex-3bfd` | `https://s2a-big.muxpay.xyz` | 自建号池，成本待定 | 0 | 50 |

三条均为 OpenAI 兼容 type=1、status=1、auto_ban=0。codekey 与 mdkj 新建专用 GPT-Pro 渠道，未复用 GPT-Sale 的密钥或渠道。自建池复用原 98，保留历史累计用量，放到最低优先级。两个第三方同级等权选择，自建池仅在普通重试允许且更高优先级候选已用尽时参与。

命名沿用 `rs/own-供应商-分组-codex-标识`。第三方备注记录采购倍率、同级等权及可重试错误切换；自建备注为 `【自建号池备用】成本待定 · 有号即用 · 最低优先级`。采购倍率属于渠道备注，不是单独的上游结算配置。

旧渠道 42、94、95、96、136、144 保持手动停用。其中 136 与 98 使用同一自建池密钥，不作为独立容量参与选择；保留原记录和历史用量。

## 模型范围

本次按各供应商 `/v1/models` 实际返回配置现有 GPT 产品使用的模型，不添加目录中不存在的模型，不新增映射。

- 三家共同配置：`gpt-5.6-sol`、`gpt-6-astra`、`gpt-6-sol`、`gpt-6.1-sol`。
- mdkj 与自建池另配置：`gpt-5.6-terra`、`codex-auto-review`；codekey 当前目录未列出这两项。
- GPT-Pro 最终共有 16 条启用模型能力，客户可见模型并集为六项。

## 售价

| 用户等级 | 原 GPT-Pro 倍率 | 新 GPT-Pro 倍率 |
| --- | ---: | ---: |
| wholesale-plus | 0.15x | 0.13x |
| wholesale | 0.20x | 0.18x |
| retail | 0.40x | 0.26x |

最初通过管理 API 更新 `GroupGroupRatio` 的两个批发 GPT-Pro 值；随后按用户要求更新 retail 的 GPT-Pro 值。GroupRatio、模型单价、计费表达式和客户权限未修改。最终 0.26x 的写入和核验与 [GPT-Pro-Stable 配置](20261019-gpt-pro-stable-routing.md) 一同完成。

## 重试边界

本分组最初沿用 RetryTimes=3；随后因 GPT-Pro-Stable 增加第五条备用渠道，全局上限调为 4。普通重试会排除单次请求已尝试的渠道，优先同级候选，再选择更低优先级。仅有当前请求模型能力的渠道参与；GPT-Pro 最多三条候选，terra 和 auto-review 最多两条。

这不保证所有请求故障均切换。生产的 `channel_affinity_setting` 仍启用，`codex cli trace` 对匹配 `/v1/responses`、`^gpt-.*$` 且具有 `prompt_cache_key` 的请求设置 `skip_retry_on_failure=true`，可直接阻止重试。普通重试还有额度 429、长 Retry-After、部分错误码、客户端取消和已开始输出流等限制。

当前没有 GPT-Pro 专用的首响应超时切换策略，不能承诺慢请求自动转其他供应商；已经写出的流不能拼接另一供应商的流。本次没有改动亲和规则、独立 Gemini 备用策略或部署代码。完整调查背景见 [GPT-Sale 操作记录](20261019-gpt-sale-routing.md)。

## 核验与备份

- 三个本次密钥的供应商模型目录均返回 HTTP 200。目录鉴权成功不能证明当前有可用号池或生成容量；本次未追加计费生成探测。
- 管理 API 在两个实例逐项读回渠道名称、启用状态、模型、优先级、权重及备注，与数据库一致。
- 最初两个实例运行时 `GroupGroupRatio` 均为目标配置、RetryTimes 均为 3；后续最终价格 0.13x / 0.18x / 0.26x 和全局 RetryTimes=4 的验证见 GPT-Pro-Stable 记录。
- 使用现有有效 GPT-Pro 令牌访问两个实例 `/v1/models`，均返回 HTTP 200 和六个目标模型。
- 其他渠道配置和模型能力逐项对比未变化；GPT-Sale 四上游保留，历史 gpt-lowprice 无启用渠道及启用能力。
- 最初渠道配置阶段，全局 options 仅 GroupGroupRatio 变化，其内部仅两个批发 GPT-Pro 售价变化。retail 的后续更改另有快照，渠道 98 累计用量未重置。

含密钥的完整记录存于以下受限目录，目录权限 700、文件权限 600：

- 服务器：`/data/new-api/backups/gpt-pro-20261019/`
- 项目内：`.private/production-config/2026-10-19-gpt-pro/`
- 项目外：`/Users/danlio/.config/tokensheep/production-backups/2026-10-19-gpt-pro/`

记录包括 channels/options/abilities 的前后快照、供应商模型目录、渠道配置计划、售价计划、执行进度、核验结果及执行脚本。不在公开文档中写入完整密钥。

retail 调为 0.28x 的独立快照保存在服务器 `gpt-pro-retail-20261019` 及本地两处对应的 `2026-10-19-gpt-pro-retail` 目录；调为最终 0.26x 的快照保存在 GPT-Pro-Stable 的记录中。原始 GPT-Pro 备份保留最初完成时的状态。

如需回滚，通过管理 API 停用 152、153，按 channels-before 恢复 98 的配置；仅将 GroupGroupRatio 的 wholesale / GPT-Pro 与 wholesale-plus / GPT-Pro 恢复为 0.20 与 0.15，并保留操作后其他设置的变化。不要回写 used_quota 或覆盖整个生产数据库。刷新并核对两个实例的渠道缓存和运行时售价。是否删除新增渠道需先检查其使用记录。
