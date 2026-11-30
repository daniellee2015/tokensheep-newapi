# GPT-Sale 四上游配置

日期：2026-10-19（北京时间）。环境：VPS22 TokenSheep new-api，blue:3001 / green:3002。

用户所说的 GPT-Lowprice 指现有 `GPT-Sale` 分组，本次将原 sub2api 集中路由改为 new-api 直接选择四家上游。分组 key、已有令牌和客户销售倍率沿用 `GPT-Sale` 原配置。

## 最终渠道

| ID | 名称 | 上游 | 成本备注 | 优先级 | 权重 |
| --- | --- | --- | --- | ---: | ---: |
| 58 | `rs-loveapi-GPT-Sale-codex-55c9` | `https://enterprise.loveapi.org` | 0.05x | 100 | 50 |
| 105 | `rs-mdkj-GPT-Sale-codex-3b83` | `https://mdkj.lol` | 0.05x | 100 | 50 |
| 150 | `rs-codekey-GPT-Sale-codex-628d` | `https://api.codekey.ai` | 0.06x | 100 | 50 |
| 101 | `own-s2a-big-GPT-Sale-codex-4bce` | `https://s2a-big.muxpay.xyz` | 自建号池，成本待定 | 0 | 50 |

四条均为 OpenAI 兼容渠道（type=1），status=1，auto_ban=0。名称沿用 `rs/own-供应商-分组-codex-标识` 形式。第三方备注为 `【GPT 平价】0.05x/0.06x · 同级等权 · 失败切换`；自建渠道备注为 `【自建号池备用】成本待定 · 有号即用 · 最低优先级`。

58、105 复用原来停用的同供应商渠道，150 为新增 codekey，101 复用原 GPT-Sale 的 s2a-big 渠道。旧 CF 备用 137 使用同一个自建池密钥，改为手动停用（status=2），备注为 `【旧路由停用】已由渠道 101 直连自建号池替代 · 不参与重试`。旧 tokengo 渠道 62 保持停用。

## 模型与选择

四家共同提供 `gpt-5.6-sol`、`gpt-6-astra`、`gpt-6-sol`、`gpt-6.1-sol`。loveapi、codekey、s2a-big 另提供 `gpt-5.6-terra`、`codex-auto-review`，因此对应请求只有三条候选。没有为 mdkj 配置其模型目录未列出的能力，没有新增模型映射。

三个第三方渠道同优先级、等权选择。遇到可重试错误，优先选择本次请求尚未尝试过的同级候选，最后才选择 s2a-big；成功即结束。仅具有当前模型能力的渠道参与选择，每个渠道在单次请求中最多尝试一次。

`RetryTimes` 从原值 1 改为 3，允许初次调用加最多三次重试。该配置为**全局设置**，其他采用普通重试逻辑的分组也会读取此上限。现有 Gemini `IndependentChannelFallback` 配置未修改，其三渠道策略使用自己的上限。

继续遵守生产版本原有重试边界：请求错误、客户端取消、已经开始写出的流式响应、明确禁止重试的错误、504/524 等不强制重放。普通重试路径对明确额度耗尽的 429，以及带过长 Retry-After 的 429/503，仍可能直接结束。本次未新增分组专用独立额度池策略、跨请求冷却或健康度降权。“最多四次”是符合条件时的上限，不表示所有错误都遍历四家。

### 实际重试限制补充核验

用户追问失败及慢请求是否自动切换后，进一步核对发现：线上 `channel_affinity_setting.enabled=true`，`codex cli trace` 规则对 `/v1/responses`、`^gpt-.*$` 且具有 `prompt_cache_key` 的请求设置 `skip_retry_on_failure=true`。该标记会让 shouldRetry 提前返回 false；不需要先命中已有渠道缓存。因此常见 Codex 会话请求可能完全不进入上述备用链，仅设置 RetryTimes=3 并不足以保证它们自动切换。规则 ttl_seconds=0 表示沿用默认 3600 秒，并非停用规则。此轮补充核验未修改该规则。

当前也没有本分组专用的“首响应超过固定秒数即取消当前上游并切换”策略。线上虽存在 RELAY_RESPONSE_HEADER_TIMEOUT=180 环境变量，但核对对应源码和运行二进制字符串均未找到该变量的读取，不能把它视为已生效的首响应超时。STREAMING_TIMEOUT=300 属于流式读取超时；响应一旦已经写给客户端，仍不会在原响应中拼接另一家的流。慢请求切换和亲和失败重试需要另外实现或调整，不能以本次四渠道配置宣称已经完成。

## 计费和分组权限

GroupRatio、GroupGroupRatio、模型价格、计费表达式、用户余额和 GPT-Sale 访问权限沿用变更前配置。0.05x / 0.06x 是用户提供的采购成本信息，写入渠道备注；自建号池未填写无法核算的固定成本。

最初在用户分组澄清到达前，曾将四个上游接到历史 `gpt-lowprice`，并给 monitor、wholesale、wholesale-plus 增加该分组权限。收到澄清后已撤回：历史分组无启用渠道，三项新增权限已移除，完整分组权限配置与最初备份语义一致。误建的 s2a-big 渠道 151 经确认 used_quota=0 且消费日志数为 0 后删除，使用原渠道 101 避免重复池。

## 核验

- 四家 `/v1/models` 均曾返回 HTTP 200。
- 先前最小 Responses 生成请求：codekey、mdkj 返回 HTTP 200、输出 OK 并出现 response.completed；loveapi 的 gpt-6-sol 返回 502，s2a-big 返回 503。loveapi 随后的 gpt-5.6-sol 返回 400 / short_input_rejected，短输入探测受上游限制，不能据此认定正常业务请求均不可用。修正分组时未追加生成探测。
- 管理 API 读回确认，四条渠道名称、分组、优先级、权重、启用状态与数据库一致，两个实例均通过。
- GPT-Sale 具有 22 条启用模型能力；历史 gpt-lowprice 的启用渠道和启用能力均为 0。
- 两实例 `/api/channel/ops` 均返回 retry_times=3。
- 使用现有有效 GPT-Sale 令牌，只读访问两个实例 `/v1/models`，均返回 HTTP 200 和六个配置模型。
- 相对本轮修正前的其他渠道配置逐项核验未变化；相对整个操作最初的设置，只有 RetryTimes 保留变化。销售倍率和分组权限已核对。
- 未人为破坏生产上游或调整其他分组来演示四路失败切换；模型目录查询不证明持续可用容量。

## 备份与回滚

含密钥的快照和执行证据保存在权限受限目录，不写入本文：

- 服务器最终记录：`/data/new-api/backups/gpt-sale-20261019/`
- 项目内最终记录：`.private/production-config/2026-10-19-gpt-sale/`
- 项目外最终记录：`/Users/danlio/.config/tokensheep/production-backups/2026-10-19-gpt-sale/`
- 最初状态及更正前记录保留于上述三处对应的 `gpt-lowprice-20261019` / `2026-10-19-gpt-lowprice` 目录。

目录权限 700，文件权限 600。最终备份含 channels-before/after、options-before/after、abilities-before/after、group-access-restored、plan、verified 和修正脚本。

如需回到整个操作前的路由，应通过管理 API 停用并清理新增 150；按最初 lowprice 备份恢复 58、105、101、137 的配置和状态，按需恢复 RetryTimes=1。151 已删除且未使用，无需重建。不要把本次修正前的中间态作为最终回滚目标，不要覆盖完整生产数据库或持续变化的 used_quota 等业务计数。操作后刷新并读回两个实例。
