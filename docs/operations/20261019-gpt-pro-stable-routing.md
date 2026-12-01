# GPT-Pro-Stable 五渠道与售价调整

日期：2026-10-19（北京时间）。环境：VPS22 TokenSheep new-api，blue:3001 / green:3002。

后续追加：同日新增 QueqiaoAI 渠道 157，设为优先级 200，RetryTimes 调为 5；当前共六条启用渠道。详见 [QueqiaoAI 最高优先级渠道记录](20261019-gpt-pro-stable-queqiao.md)。本文保留最初五渠道调整的操作记录。

GPT-Pro-Stable 改为 new-api 直接选择四条第三方渠道，加一条自建 s2a-big 备用。客户继续使用现有 GPT-Pro-Stable 分组和令牌。售价按用户最终要求设为 wholesale-plus 0.165x、wholesale 0.20x、retail 0.38x；同时将 GPT-Pro retail 调为最终 0.26x。

## 最终渠道

| ID | 名称 | 上游 | 采购成本备注 | 优先级 | 权重 |
| --- | --- | --- | --- | ---: | ---: |
| 154 | `rs-mdkj-GPT-Pro-Stable-codex-0bd5` | `https://mdkj.lol` | 0.135x | 100 | 50 |
| 155 | `rs-mdkj-GPT-Pro-Stable-codex-26bb` | `https://mdkj.lol` | 0.14x | 100 | 50 |
| 82 | `rs-loveapi-GPT-Pro-Stable-codex-c0b1` | `https://enterprise.loveapi.org` | 0.16x | 100 | 50 |
| 156 | `rs-codekey-GPT-Pro-Stable-codex-b4cf` | `https://api.codekey.ai` | 0.15x | 100 | 50 |
| 138 | `own-s2a-big-GPT-Pro-Stable-codex-4892` | `https://s2a-big.muxpay.xyz` | 自建号池，成本待定 | 0 | 50 |

五条均为 OpenAI 兼容渠道 type=1、status=1、auto_ban=0。四条第三方渠道同级等权，各自记录本次密钥和采购倍率。两个 mdkj 密钥作为独立渠道，避免把两套额度合成一条候选。采购倍率写入渠道备注，与客户售价分开记录。

82 复用原来停用的同供应商渠道并替换密钥，保留历史用量。138 复用原自建池并放到最低优先级，备注为 `【自建号池备用】成本待定 · 有号即用 · 最低优先级`。同池的旧 CF 渠道 139 保持手动停用，旧 85、145 保持停用，不重复计算容量。其他分组的供应商渠道和密钥未改动。

五条均按供应商模型目录配置以下六项，未新增模型映射：`gpt-5.6-sol`、`gpt-5.6-terra`、`gpt-6-astra`、`codex-auto-review`、`gpt-6.1-sol`、`gpt-6-sol`。GPT-Pro-Stable 共 30 条启用模型能力。

## 客户售价

| 分组 | 用户等级 | 调整前 | 最终 |
| --- | --- | ---: | ---: |
| GPT-Pro-Stable | wholesale-plus | 0.20x | 0.165x |
| GPT-Pro-Stable | wholesale | 0.24x | 0.20x |
| GPT-Pro-Stable | retail | 0.50x | 0.38x |
| GPT-Pro | retail | 0.28x | 0.26x |

GPT-Pro retail 在更早的操作前为 0.40x，用户先要求改为 0.28x，本次明确改为 0.26x。GPT-Pro 的 wholesale-plus 0.13x 和 wholesale 0.18x 保留。通过管理 API 写入 GroupGroupRatio，并核对仅四项售价发生本轮变化。模型单价、计费表达式、GroupRatio 和客户权限未改动。

## 重试范围

为了在普通重试允许时遍历五条候选，将全局 RetryTimes 从 3 调为 4，表示初次调用加最多四次重试。候选选择排除单次请求已尝试的渠道，先尝试同级的第三方渠道，最后才选择自建池；每个渠道在单次请求最多尝试一次。RetryTimes 为全局配置，其他采用普通重试的分组也读取此上限，现有 Gemini 独立备用策略未调整。

生产仍有原来的重试限制，不能保证所有请求都遍历五家。`codex cli trace` 亲和规则对匹配 `/v1/responses`、`^gpt-.*$` 且具有 `prompt_cache_key` 的请求设置 `skip_retry_on_failure=true`，会阻止这些请求的普通失败重试。明确额度耗尽的部分 429、较长 Retry-After、特定错误码、客户端取消和已开始输出的流也有重试边界。

当前没有 GPT-Pro-Stable 专用的固定首响应时限切换机制，慢请求不会仅因等待超过某个本分组时限自动改走另一家；已写出的流不能拼接另一供应商响应。本次未修改上述规则或部署代码。详细调查见 [GPT-Sale 记录](20261019-gpt-sale-routing.md)。

## 核验

- 本次五个密钥的供应商 `/v1/models` 均返回 HTTP 200，五条均支持目标六个模型。未追加计费生成探测，目录鉴权不证明实时号池容量或持续生成可用性。
- 两个实例管理 API 读回的渠道配置、启用状态、优先级、权重及备注与数据库一致；139 仍停用。
- 使用现有有效 GPT-Pro-Stable 令牌访问两个实例 `/v1/models`，均返回 HTTP 200 和六项配置模型。
- 两个实例运行时售价均为 GPT-Pro-Stable 0.165x / 0.20x / 0.38x，以及 GPT-Pro 0.13x / 0.18x / 0.26x；RetryTimes 均为 4。
- 除目标渠道外，其他渠道配置和能力逐项比对未变化；历史累计用量没有回写或清零。
- 其他全局 options 未变；GroupGroupRatio 内仅四项本轮售价变化，另有 RetryTimes 从 3 到 4。
- GPT-Sale 保留现有四上游配置；历史 gpt-lowprice 无启用渠道和启用能力。

## 备份与回滚

含密钥的完整快照、执行脚本、供应商目录和核验结果存于以下权限受限目录，目录 700、文件 600：

- 服务器：`/data/new-api/backups/gpt-pro-stable-20261019/`
- 项目内：`.private/production-config/2026-10-19-gpt-pro-stable/`
- 项目外：`/Users/danlio/.config/tokensheep/production-backups/2026-10-19-gpt-pro-stable/`

`plan-final.json`、`sales-ratios-plan-final.json`、`verified.json` 和 channels/options/abilities-after 为最终状态；原始 plan、初次售价计划及追加自建池前的快照保留操作过程。公开文档不保存完整密钥。

回滚应使用管理 API，先停用新增 154、155、156，按 channels-before 恢复 82 和 138 的原配置与状态；从 options-before 提取四项售价原值及 RetryTimes=3，逐项恢复并保留操作后其他设置的变化。不要回写持续增长的 used_quota 等业务计数，不要覆盖整个数据库。确认新增渠道使用记录后再决定是否删除；最后刷新并读回两个实例。
