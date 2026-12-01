# 2026-10-10 Gemini 思考摘要问题独立核查

核查对象：`20261010-gemini-thinking-content-leak-investigation.md`。

本地基线：`6d866a7b5e76985fd130a74d11110260f9d96c6f`。本次核查涉及的 Gemini DTO、请求转换器、响应转换器和渠道处理器与 HEAD 一致。工作区另有既存修改，本次未修改业务代码。

本次证据来自本地真实转换函数的确定性测试及调用链审阅。未重新访问生产实例、读取 VPS 上的探测脚本或抓取线上原始请求/SSE；原记录中的 18 次实验、渠道配置、消费日志和镜像身份属于待交叉验证的历史材料。

## 核查结论

原记录的 R1 成立；R3 的两个分支均已本地复现，应升级为已确认的转换缺陷。客户最初反馈的“思考摘要进入 OpenAI `delta.content`”仍未定案。这三个已确认问题不能直接证明客户侧解析错误，也不能排除上游偶发缺少 `thought` 标记。

| 项目 | 本次验证 | 判定 |
| --- | --- | --- |
| 显式 `includeThoughts:false` 序列化 | camelCase、snake_case 都变成 `{}`；true 保留，未指定保持省略 | R1 确认 |
| OpenAI 转 Gemini 请求 | `extra_body.google.thinking_config.include_thoughts:false` 转为 `{}` | R1 确认 |
| 原生 Gemini 请求往返序列化 | `generationConfig.thinkingConfig.includeThoughts:false` 丢失 | R1 确认 |
| 流式同一 candidate 混合思考与正文 | 两种 part 顺序均让正文进入 `reasoning_content`，正文为空 | R3 流式确认 |
| 流式纯思考、纯正文 | 分别进入正确字段 | 对照通过 |
| 非流式多段思考 | 两段输入仅剩最后一段；正文保留 | R3 非流式确认 |
| OpenAI 参数位置 | 顶层 `include_thoughts`、顶层 `google` 均不生成显式 thinking 配置；`extra_body.google` 可识别 | 原报告遗漏的请求形状前提 |

## R1 的边界与修复注意事项

`relaykit/dto/gemini.go:164` 的 `bool` 与 `omitempty` 无法区分“未传”和“显式 false”。`UnmarshalJSON` 接受 snake_case 不会解决随后的序列化丢失。原生路径还会进行请求深拷贝和重新序列化，问题不局限于 OpenAI 转换器。

建议用 `*bool` 加 `omitempty` 保留三态，而不是直接移除 `omitempty`。后者会让原先未指定的配置也发送 false，改变默认行为。

原记录列出的配套修改点不完整：还必须处理 `relaykit/relayconvert/internal/shared/gemini/request.go:102、121、125、143` 四个 `IncludeThoughts: true` 初始化位置。

还需单独确定 `thinking_budget` 的兼容策略。目前 `to_gemini_chat_req.go:79` 用 `budgetInt > 0` 自动推导 IncludeThoughts。如果机械地改成布尔指针，单独传预算 0 或 -1 的请求会从“省略 includeThoughts”变为“显式 false”。预算控制与是否返回思考摘要是不同选项，应明确测试这类行为，避免在修复显式 false 时顺带改变预算请求的输出默认值。

准确影响范围是：显式 false 进入此 DTO 后，经解析/转换和重新序列化发送上游的请求。以下情况不能笼统包含在相同结论里：

- 未传 includeThoughts 本来就表示未指定，不能因调用方“期望关闭”而认定是字段丢失。
- 原生请求启用全局或渠道原始 body 透传时，实际发送的原始 JSON 绕过这次序列化；`relay/gemini_handler.go` 有明确分支。
- 参数覆盖可能在序列化之后重新写入 false，需看实际出站 JSON。
- OpenAI 请求若把参数放在顶层，则根本没有进入文档所说的处理分支。应记录 HTTP JSON 的完整字段路径，不能只记录 SDK 调用参数名。

请求构造发生在流式/非流式响应分支之前，因此从代码可确认两种模式共享风险；本次并未进行生产非流式端到端实测。`includeThoughts:false` 表达不返回思考摘要，不能等同于关闭模型内部思考或保证不产生 reasoning token 费用。

## R3 的确定性复现

对 `StreamResponseGeminiChat2OpenAI` 输入：

```json
{"candidates":[{"content":{"role":"model","parts":[{"text":"THOUGHT_A","thought":true},{"text":"ANSWER"}]}}]}
```

实际结果：

```text
content=""
reasoning_content="THOUGHT_A\nANSWER"
```

反转 part 顺序后实际为 `reasoning_content="ANSWER\nTHOUGHT_A"`，正文仍为空。原因是 `to_oai_chat_resp.go:245` 设置 isThought 并将 thought 文本追加到公共缓冲，`:267` 再依据整个 candidate 的 isThought 把全部文本归入 reasoning。这里的精确条件是“同一 SSE 帧、同一 candidate 内混合”，不同 candidate 各自处理。

非流式输入两个 thought part `THOUGHT_A`、`THOUGHT_B` 和一个正文 `ANSWER`，实际 reasoning 只有 `THOUGHT_B`。`:138` 每次覆盖指针赋值导致前段丢失。

建议流式按语义分别累加正文和思考，必要时在同一个 delta 中输出两个字段；非流式累加所有思考片段并保持顺序。它们都是可独立修复的真实缺陷，但方向与客户所述“思考进入正文”不同。

## 原生路径与协议判断

`relay/channel/gemini/relay-gemini-native.go:103` 将上游 SSE 的 JSON data 交给 `helper.StringData`，没有主动把 thought 文本转换为 OpenAI content。这里的透传指 JSON data 内容，不能扩展为 HTTP/SSE 外层字节完全不变。

`service/log_info_generate.go:53` 优先将 `ctx.Request.URL.Path` 写入 `request_path`，它是入站路径，不是上游请求 URL。对应原生路由调用 `controller.Relay(...RelayFormatGemini)`。因此，若历史日志记录可靠，支持“这两条请求到达 new-api 时走原生协议”。

这仍不能证明客户最外层 SDK 用了什么协议，也不能只靠近似时间和 IP 确认两条记录就是客户报告的失败请求。应通过客户收到的 request ID 关联。上游访问日志通常只能证明出站协议；OpenAI 入站本来就会转换成 Gemini 上游请求，所以上游原生路径本身不能区分入站协议。

OpenAI 返回链在 `thinking_to_content=false` 时不合并 reasoning。`relay/channel/openai/relay-openai.go:23` 的默认分支直接写出已转换的 JSON。渠道当时的实际设置尚需历史配置证据支持。

原记录“这是调用方解析侧的问题”“不构成渠道侧缺陷”的措辞应降级为待验证假设。需要关联同一次请求的入站 body、出站 body、上游 SSE data、网关返回 SSE data，再与客户处理后的结果比较。

## 对原实验判据的评价

英文短语、中文字符比例、长度阈值只能作为发现可疑输出的启发式规则。英文正文可能误报，中文思考或与中文正文混合的思考可能漏报。18 次未命中只能说明那些样本未命中该判据，不能证明不存在污染，也不能从不同小样本命中比例推出“完全吻合”。

更严格的判据是保留原始帧，并对带 `thought:true` 的源文本追踪其下游字段归属；用固定标记输入做确定性转换测试，分别检查正文完整保留、思考完整保留和两者不串字段。

同一个 `choices[].delta` 同时存在 content 和 reasoning_content 可以是正确输出，不能单凭“两字段同帧”判污染。应按 candidate index 分别累计整个流，避免分帧差异影响判断。

原记录的上游 false 对照使用的是上游 OpenAI 接口，而 type=24 正常出站走 Gemini 原生接口。仍缺少同模型、同请求、Gemini 原生 `includeThoughts:false` 的直连对照，不能据此证明实际出站接口一定尊重该开关。

## 已执行验证与本地材料

临时测试调用真实 DTO 和生产转换函数，使用固定输入，不请求模型、不消耗线上额度。全部诊断用例连续执行两次，结果一致；另用 Go overlay 重跑确认可在不向源码目录保留失败测试的情况下复现。

诊断测试及完整输出位于本机 `/tmp/gemini-thinking-audit-20261010/`：

- `incident_thinking_audit_test.go`：测试源码。
- `repro.log`：两次执行的完整输出。
- `overlay.json`、`overlay-repro.log`：overlay 映射及重跑输出。

从仓库的 `relaykit/` 目录运行以下命令可重现，预期退出码为 1，失败断言对应本报告确认的缺陷。上述 `/tmp` 文件是本机临时材料，未纳入版本控制。

```sh
GOWORK=off go test -overlay=/tmp/gemini-thinking-audit-20261010/overlay.json ./relayconvert/internal/gemini_chat -run '^TestIncident' -count=1 -v
```

移出本次临时诊断测试后，执行时的现有测试和独立构建均通过：

```sh
GOWORK=off go test ./dto ./relayconvert/...
GOWORK=off go build ./...
```

这说明现有测试未覆盖这些缺陷，不表示缺陷已修复。随后最终工作区检查发现，同一路径 `relaykit/relayconvert/internal/gemini_chat/incident_thinking_audit_test.go` 被外部并发写入了另一份内容不同的诊断测试（`TestR1_*`、`TestR2_*`、`TestR3_*`）；本次未删除或改动这份并发文件。上述通过结果对应执行时快照，不代表包含这份新增文件的后续工作区测试结果。

生产镜像的构建时间接近提交时间也不足以确认二者一致；该项仍需不可变镜像 digest 与构建 revision/来源证明对应。
