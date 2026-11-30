# 2026-10-10 gemini-3.6-flash「思考摘要混入 content」排查

排查窗口：北京时间 2026-10-10 00:45–01:15。客户反馈的复现时刻为 2026-10-09 18:02:52 / 18:03:00（北京时间）。

代码基线：`tokensheep-newapi` HEAD `6d866a7b5`（2026-09-29 13:23:49 +0800）。
生产镜像：`ghcr.io/daniellee2015/tokensheep-newapi@sha256:912776237974...`，构建于 2026-09-29T05:29:51Z（= 北京 13:29:51），与 HEAD 相差约 6 分钟。
`relaykit/dto/gemini.go`、`relay/channel/gemini/*` 相对 HEAD 均无本地改动，文中行号可直接对应。

## 结论

1. **未能在 tokensheep 侧复现「英文思考摘要混入 `choices[].delta.content`」。** 18 次端到端实测中，OpenAI 兼容路径与 Gemini 原生路径的正文一律是中文，思考内容分别落在 `delta.reasoning_content` 和独立的 `parts[]`（`"thought": true`）中，从未进入正文。
2. **复现并定位到一个真实缺陷：`include_thoughts=false` 不生效。** 该参数在序列化阶段被 `omitempty` 丢弃，上游从未收到关闭指令。两条上游、两条协议路径、非流式与流式都受影响。
3. 两个上游渠道（CPA / codex2api）行为一致，且都按 Gemini 规范给思考 part 打上 `thought: true` 标记，**不构成渠道侧缺陷**。

## 链路拓扑

```
客户端 --OpenAI 或 Gemini 原生--> new-api (VPS22, tokensheep-newapi)
        --> 渠道 12  CPA        cpa.muxpay.xyz   (VPS196, Antigravity)  upstream: gemini-3.6-flash-high
        --> 渠道 140 codex2api  c2a.muxpay.xyz   (VPS196, Antigravity)  upstream: gemini-3.6-flash-medium
        --> Google Antigravity
```

渠道配置：id 12 与 140 均为 `type=24`（Gemini），`priority=10`、`weight=50`（等权），`setting.thinking_to_content=false`、`force_format=false`、`pass_through_body_enabled=false`。两渠道的 `setting` 均未开启任何思考折叠开关，可排除 `ThinkingToContent` 路径。

## 客户反馈要点

- 走 `/v1/chat/completions` 流式调用 `gemini-3.6-flash`，英文思考摘要（`**加粗英文标题**` + 第一人称叙述）出现在 `choices[].delta.content`。
- 响应中既无 `reasoning_content` / `reasoning` 字段，也无 `<thought>` 之类文本分隔标记。
- 与参数无关：`include_thoughts` 传 `true` / `false` / 不传都会出现。
- 客户自报统计：渠道 A `true 2/4`、`=false 3/3`、不传 `3/4`；渠道 B 三档均 `2/4`。

## 定位：客户时间戳对应的两条请求

客户所写「北京时间」减 6 小时即 new-api 容器日志时间（CEST）。对应记录如下（`new-api-blue`，客户端 IP 均为 `37.120.186.208`）：

| 客户时刻（北京） | 容器日志（CEST） | 请求 ID | 渠道 | 上游模型 | 实际协议 |
| --- | --- | --- | --- | --- | --- |
| 18:02:52 | 12:02:56 | `202610091002535354679908268d9d6OnP7hEW4` | **140 codex2api** | gemini-3.6-flash-medium | `/v1beta/models/gemini-3.6-flash:streamGenerateContent` |
| 18:03:00 | 12:03:00 | `202610091002578688425108268d9d6F9rJC2Ws` | **12 CPA** | gemini-3.6-flash-high | `/v1beta/models/gemini-3.6-flash:streamGenerateContent` |

两条都是 **Gemini 原生流式**，而非客户文档中写的 `/v1/chat/completions`。同一窗口内两条渠道各命中一次，因此「渠道 A / 渠道 B」很可能就是这两条。两条请求的消费日志均 `stream_status.status=ok`、`end_reason=eof`。

## 复现实验

方式：以监控 token（id 93，`monitor-gemini-official`，group `gemini-lowprice`）直连 `https://api.tokensheep.fun`，每组 3 次，共 18 次。判定脚本把 SSE 的 text part 与 thought part 分别拼接，再用正则匹配英文思考特征（`I'm` / `I've` / `focusing on` / `defining the` / `analyzing the` / `calculating the`）。

| 路径 | 参数 | content 被污染 | 思考内容去向 |
| --- | --- | --- | --- |
| `/v1/chat/completions` | `include_thoughts=true` | NO 3/3 | `reasoning_content` 3/3 |
| `/v1/chat/completions` | `include_thoughts=false` | NO 3/3 | **`reasoning_content` 2/3 仍返回** |
| `/v1/chat/completions` | 不传 | NO 3/3 | `reasoning_content` 2/3 |
| 原生 `:streamGenerateContent` | `includeThoughts=true` | NO 3/3 | 独立 part，`thought:true` 3/3 |
| 原生 `:streamGenerateContent` | `includeThoughts=false` | NO 3/3 | **thought part 2/3 仍返回** |
| 原生 `:streamGenerateContent` | 不传 | NO 3/3 | thought part 3/3 |

补充的直连上游对照（绕过 new-api）：

| 上游 | 协议 | 结果 |
| --- | --- | --- |
| CPA（ch12） | OpenAI 格式 + `include_thoughts=true` | 正文中文；思考在 `delta.reasoning_content`，带完整英文摘要 |
| CPA（ch12） | OpenAI 格式 + `include_thoughts=false` | 正文中文；5/5 无思考内容 |
| codex2api（ch140） | OpenAI 格式 + `include_thoughts=false` | 正文中文；5/5 无思考内容 |
| 两条上游 | Gemini 原生 + `includeThoughts=true` | 正文 part 与 thought part 分离，thought 带 `"thought": true` |

结论：客户表格中「=false 3/3 出现」与本实验的 2/3–3/3 完全吻合，**这是参数失效，不是随机现象**。

## 根因

### R1（真缺陷）`include_thoughts=false` 被 `omitempty` 丢弃

`relaykit/dto/gemini.go:163-168`：

```go
type GeminiThinkingConfig struct {
	IncludeThoughts bool `json:"includeThoughts,omitempty"`
	ThinkingBudget  *int `json:"thinkingBudget,omitempty"`
	ThinkingLevel string `json:"thinkingLevel,omitempty"`
}
```

请求侧解析逻辑本身正确（`relaykit/relayconvert/internal/oai_chat/to_gemini_chat_req.go:86-93` 会把 `include_thoughts=false` 记为 `hasThinkingConfig=true` 并赋 `IncludeThoughts=false`），但 `bool` + `omitempty` 使 `false` 在序列化时被整字段省略，上游收到的是「未指定」而非「关闭」，于是按默认继续返回思考摘要。

影响面：任何显式传 `false` / 未传但期望关闭思考的请求；两条渠道、两条协议路径、流式与非流式同受影响。

### R2（非缺陷，协议语义）原生路径是原样透传

`relay/channel/gemini/relay-gemini-native.go:103-115`：

```go
func GeminiTextGenerationStreamHandler(...) {
	helper.SetEventStreamHeaders(c)
	return geminiStreamHandler(c, info, resp, func(data string, geminiResponse *dto.GeminiChatResponse) bool {
		err := helper.StringData(c, data)   // 逐帧原样透传，不做 thought 过滤
		...
	})
}
```

Gemini 原生协议用 `parts[].thought`（布尔字段）区分思考与正文，规范中不存在 `reasoning_content`，也没有文本标记。调用方若把 `parts[].text` 无条件拼接，思考摘要就会与正文连成一段——这与客户描述的「没有 reasoning_content、没有分隔标记」精确对应。**这是调用方解析侧的问题，不是 new-api 的转义缺陷。**

### R3（潜在反向风险，待复查）同帧混合时正文可能被吞进 reasoning_content

`relaykit/relayconvert/internal/gemini_chat/to_oai_chat_resp.go:214-271`（流式）用一个 `content` 缓冲同时承接 thought 与 text，最后：

```go
if isThought {
	choice.Delta.SetReasoningContent(content.String())
} else {
	choice.Delta.SetContentString(content.String())
}
```

若**同一帧内**同时出现 thought part 与普通 text part，`isThought=true` 会把正文一并写入 `reasoning_content`，正文丢失。实测 18 次未触发（上游通常分帧下发），但逻辑上不成立。非流式路径 `to_oai_chat_resp.go:137-138` 用 `choice.Message.ReasoningContent = &part.Text` 覆盖赋值，多段思考只保留最后一段，同样值得复查。

## 未能复现的部分

客户声称「走 `/v1/chat/completions` 拿到混入正文的思考」。该现象在 tokensheep 侧 18/18 次未出现，且两条上游直连也不产生该现象。客户命中的那两条请求实际走的是**原生协议**。因此该症状最可能来自调用方自身的解析/中间层：

- 调用方按 OpenAI 兼容方式解析 Gemini 原生 SSE（忽略 `thought` 字段）；
- 或调用方中间层把 `reasoning_content` 合并进了 `content`。

需要客户提供**未经加工的原始 SSE 帧**才能定案。

## 待复查清单（给 codex / claude）

1. **实验判定是否可靠**：污染判据为「英文思考特征正则命中」+「无中文字符且英文 >60」。是否有更严格、可反驳的判据（例如逐帧检查 thought 与 text 是否出现在同一 `choices[].delta`）？
2. **协议判定**：客户那两条请求走原生路径的推断，仅依据 new-api 消费日志的 `request_path`；是否需要同时在 CPA / codex2api 侧取同一时刻的请求记录交叉验证（容器日志仅有访问行，无请求体 dump，正常请求不落 body）？
3. **R1 修复方案取舍**：`IncludeThoughts` 改 `*bool` 与「直接去掉 `omitempty`」哪种更安全？后者会把「未指定」变成「显式 false」，可能改变依赖默认返回思考摘要的调用方行为。同时需覆盖 `gemini.go:186-187`（`UnmarshalJSON`）与 `to_gemini_chat_req.go:79/88/105-113` 全部赋值点，以及 `thinking_budget` 分支对 `IncludeThoughts` 的写入。
4. **R3 是否应一并修**：同帧混合时正文被吞进 reasoning 的路径是否需要拆分缓冲？非流式覆盖赋值是否需要改为累加？
5. **原生路径是否应主动过滤**：在 `includeThoughts` 未显式开启时丢弃 thought part。此改动会偏离 Gemini 原生兼容语义，需评估对既有原生调用方（含 Google SDK 客户端）的影响，不建议在未确认前实施。
6. **版本一致性**：生产镜像与 HEAD 相差 6 分钟，未做 digest↔commit 的硬核对；实验结论基于**运行中实例的实际行为**，与本地源码行号一致，但若需要严格对应，应确认 9-29 镜像内 `relaykit` 的 `IncludeThoughts` 定义与本地一致。
7. **非流式路径未做端到端实测**，仅做代码审阅。

## 建议修复（未实施）

```diff
 type GeminiThinkingConfig struct {
-	IncludeThoughts bool `json:"includeThoughts,omitempty"`
+	IncludeThoughts *bool `json:"includeThoughts,omitempty"`
```

配套改动点：

- `relaykit/dto/gemini.go:186-187` — `UnmarshalJSON` 中改为指针直传。
- `relaykit/relayconvert/internal/oai_chat/to_gemini_chat_req.go:79` — `tempThinkingConfig.IncludeThoughts = kitutil.GetPointer(budgetInt > 0)`。
- 同文件 `:88` — `tempThinkingConfig.IncludeThoughts = kitutil.GetPointer(v)`。
- 同文件 `:110` — 指针赋值，保留「未指定」语义。

验证要求：`relaykit/` 为独立 module，改后必须执行 `cd relaykit && GOWORK=off go build ./...`（仓库 AGENTS.md 硬性要求），根 module 构建通过不算数。

## 复现材料位置

- `VPS22:/tmp/probe_oai.py` — OpenAI 路径 SSE 解析与污染判定。
- `VPS22:/tmp/probe_native.py` — Gemini 原生路径 parts 解析与污染判定。
- 监控 token 为 `tokens.id=93`（`monitor-gemini-official`），实验共消耗约 18 次 `gemini-3.6-flash` 调用。
