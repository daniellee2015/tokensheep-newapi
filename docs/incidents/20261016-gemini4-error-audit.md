# 2026-10-16 Gemini-4 错误核查

## 结论

本轮核查生产日志中全部保留的模型名含 Gemini 和 4 的记录，固定快照上限为日志 ID 3274075，截止北京时间 2026-10-16 23:22:08。模型记录最早为当天 01:03:55。

共 2404 条记录：1595 条消费记录、809 条错误记录。主要模型 `gemini-4-argon` 为 1593 条消费和 809 条错误；另两个 `gemini-4-argon-high`、`gemini-4-argon-high-per-call` 各一条消费记录。809 条错误的 request_id 均不重复，但不代表 809 次独立人工操作，客户端重试可能产生新 request_id。

用户看到的 731 条 `status_code=400, Invalid request`，原文全部是 `unknown provider for model gemini-4-argon-high`。CPA 日志证明模型曾因无客户端而移出注册表，属于模型不可用，不是提示词违规。按用户要求排除这 731 条后，剩余 78 条：内容安全拒绝 30、上下文超限 7、限流/资源耗尽 24、超时 17，没有其他未分类错误。

本轮基于实际失败记录、管理员原始错误、CPA 模型注册日志及对应版本源码定位；未重新提交用户提示词、未增加生产生成测试、未修改业务代码、渠道或部署。历史请求缺少完整保留的响应/输入，不能对安全触发内容做确定归因。

## 渠道并非两个不同上游

| 渠道 | 名称 | 上游 | 模型映射 | 错误数 |
| --- | --- | --- | --- | --- |
| 148 | own-cpa-gemini4-usage | https://cpa.muxpay.xyz | gemini-4-argon → gemini-4-argon-high | 121 |
| 149 | own-cpa-gemini4-per-call | https://cpa.muxpay.xyz | gemini-4-argon → gemini-4-argon-high | 688 |

两条渠道当前都启用且为 Gemini 类型，均指向 CPA。本次 Gemini-4 错误不涉及此前讨论的 codex2api 渠道。

## 排除模型不可用后的全部错误

| 类型 | 数量 | 渠道 148 / 149 | 上游原文与含义 |
| --- | ---: | --- | --- |
| 内容安全拒绝 | 30 | 0 / 30 | `request blocked by Gemini API: PROHIBITED_CONTENT` |
| 输入超上下文 | 7 | 2 / 5 | 148 的 2 条限制为 1048576；149 的 5 条限制为 131072 |
| 限流/资源耗尽 | 24 | 3 / 21 | 12 条 `Resource has been exhausted (e.g. check quota).`；12 条 `Rate limit exceeded for model ... Retry in Ns.` |
| 超时 | 17 | 4 / 13 | 15 条上游 HTTP 504；2 条 HTTP 500 `Deadline expired before operation could complete.` |

### 内容安全拒绝：能确认原因码，不能判定具体违规内容

30 条全部发生在渠道 149、原生非流式 `/v1beta/models/gemini-4-argon:generateContent`，涉及 2 个用户、2 个 token。时间范围 11:59:37–21:56:56，其中 12 点小时段有 20 条，处理耗时为 0–3 秒。

管理员记录的 `upstream_error_code` 为 `prompt_blocked`。new-api 的 `GeminiTextGenerationHandler` 仅在上游响应没有 candidates 且存在 `promptFeedback.blockReason` 时生成 `request blocked by Gemini API: <原因>`；随后公共错误转换器将 `PROHIBITED_CONTENT` 映射为内容安全提示。因此这些不是把任意 400 猜成违规，而是处理到了明确的阻断原因码。HTTP 400 可由 new-api 对 Gemini 阻断响应转换产生，不应据此断言 Google 原始 HTTP 状态就是 400。

证据不足以判断究竟是当前用户消息、历史对话、系统消息、附件或上游转换导致，也不能确认是否误判或宣称提示词确实违规。原始用户请求未在本轮复制，CPA 当前保留的请求级错误文件主要是近期模型不可用记录，未取得这 30 条逐条对应的完整上游响应。

代表 request_id：`202610160359367384299658268d9d6bRcaoxEk`。

### 上下文超限：相同对外模型存在不同上游限制

7 条均在 11:20:10–11:59:46：

- 渠道 149：5 条 `The input token count exceeds the maximum number of tokens allowed 131072.`
- 渠道 148：2 条 `The input token count exceeds the maximum number of tokens allowed (1048576).`

这证明失败记录出现两种实际限制，不能把当前统一模型名视为每次都保证同一个上下文上限。两渠道当前映射相同；仅凭当前配置和错误日志，还不能断言差异必然由计费方式、某一具体账号或固定渠道能力造成。

处理应是压缩/截断历史或减少输入，并调查当时账号路由及底层模型能力。降低 max_output_tokens 不等同于解决已超限的输入 token 数。

代表 request_id：131072 限制为 `202610160320083810945108268d9d6ffYNrTp0`；1048576 限制为 `202610160344080003703878268d9d6Cr6KUXWu`。

### 限流和超时

24 条原始 429 发生于 11:24:26–11:44:21。12 条明确模型限流，重试提示为 1–10 秒；另外 12 条为泛化资源耗尽，原文没有足够信息区分长期配额与短期容量。不要一概认定账号余额耗尽。

17 条超时发生于 11:38:17–23:22:02，包含原生流式、原生非流式及 `/v1/messages`。这些与内容安全、请求格式不相同。

## 被排除的 731 条 Invalid request 为什么出现

原始错误全部为：

```text
status_code=400, unknown provider for model gemini-4-argon-high
```

渠道 148 有 112 条、149 有 619 条，涉及 3 个用户、4 个 token。首次发生于 12:26:18，快照中最后一条是 23:22:08。

CPA 的模型注册日志给出直接证据：

```text
2026-10-16 12:26:10 Removed model gemini-4-argon-high as no clients remain
2026-10-16 12:34:33 Registered new model gemini-4-argon-high from provider antigravity
2026-10-16 12:34:35 Removed model gemini-4-argon-high as no clients remain
2026-10-16 12:40:01 Registered new model gemini-4-argon-high from provider antigravity
2026-10-16 12:40:07 Removed model gemini-4-argon-high as no clients remain
2026-10-16 14:43:41 Registered new model gemini-4-argon-high from provider antigravity
2026-10-16 14:55:18 Removed model gemini-4-argon-high as no clients remain
2026-10-16 19:03:23 Registered new model gemini-4-argon-high from provider antigravity
2026-10-16 19:13:39 Removed model gemini-4-argon-high as no clients remain
2026-10-16 19:26:12 Registered new model gemini-4-argon-high from provider antigravity
2026-10-16 23:19:33 Removed model gemini-4-argon-high as no clients remain
```

核对线上 CPA 启动报告版本 `v8.0.30-fork`、commit `5360fd21` 对应的 `sdk/api/handlers/handlers_routing.go`：查不到 provider 时返回 HTTP 400、`code=model_not_found`、`param=model`。当前保留的 CPA 错误响应文件也实际包含这一结构。new-api 的公共错误文案没有针对这个 400 原因单独处理，落入 `Invalid request` 默认分支。

因此链路是“CPA 模型无可路由 provider → 返回模型未找到的 400 → new-api 显示通用 Invalid request”，客户端看起来像参数错误。原文已经保存在管理员日志中。无客户端为何发生、是否涉及账号上下线或能力刷新，本轮未进一步归因；按用户要求不展开账号池不可用调查。

## 展示口径与原始口径

| 客户端可见错误 | 数量 |
| --- | ---: |
| 400 Invalid request | 731 |
| 400 内容安全拒绝 | 30 |
| 400 输入超上下文 | 7 |
| 429 Rate limit exceeded | 21 |
| 503 Service temporarily unavailable | 20 |

原始口径中有 24 条 429、15 条 504、2 条 500；公共日志将其中 3 条原始 429 及全部 17 条超时呈现为 503，因此不能只按用户可见 status_code 统计根因。

排除 731 条模型不可用后，仍属于 400 的只有内容安全 30 + 输入超限 7，共 37 条。没有观察到其他参数结构、工具调用顺序或工具禁用相关的独立错误类别；这仅限本轮保留的错误日志，不证明所有请求都不存在这些风险。

## 建议与核查边界

1. 对受影响的上游模型路由失败增加稳定的“模型暂不可用”分类及公开提示，保留管理员原文，避免继续误导用户修改提示词。状态码及重试策略需结合既有错误边界规范设计，不应把所有 400 都改成可重试。
2. 保持内容安全拒绝与模型不可用、参数超限分开。若要定位 30 条中的具体误判，应选取单个 request_id，对比脱敏输入及 CPA/底层响应，再做受控复现；当前不能据错误文案定位违规文本。
3. 对上下文限制核实实际账号/模型能力，给出一致限制或按实际路由能力校验。当前错误证据只证明 131072 和 1048576 两种上限都出现过。
4. 限流遵守 Retry-After 并退避；超时单独调查。不要把同一不可用上游的两个计费渠道当作独立容灾。

本轮查询没有发现消费日志 other 字段中含 reject、prohibit、finish_reason 或 safety 的 Gemini-4 记录。但该字段不保证记录所有流式 finishReason，故本报告不是对全部成功 HTTP 流内阻断事件的完整统计，也不是用户提示词内容审计。

## 证据

- 本机 `/tmp/gemini4-errors-20261016/errors.jsonl`：809 条错误日志的受限字段快照，含管理员原文，不含用户提示词或凭据。
- 本机 `/tmp/gemini4-errors-20261016/summary.json`：全部类别、原文计数、时间范围、渠道分布及代表 request_id；已断言 809 个唯一 request_id、没有未分类记录。
- VPS196 `/data/cli-proxy-api/logs/blue/main*.log`：模型注册和移除事件；近期 `error-*gemini-4*` 文件仅提取响应段，没有复制请求头和用户请求体。
- `relay/channel/gemini/relay-gemini-native.go:42`：原生非流式 promptFeedback 阻断转换。
- `service/public_request_error.go:28`：上下文/内容安全公开提示及默认 Invalid request。
- CPA commit `5360fd21` 的 `sdk/api/handlers/handlers_routing.go`：无 provider 返回 model_not_found 400。

日志记录持续新增；上述数量冻结在指定快照，不代表报告生成后的实时总数。
