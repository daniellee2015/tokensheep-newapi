# 2026-10-11 Gemini 禁用函数调用：直连与网关测试矩阵

## 结论

正确设置 Gemini 原生 `toolConfig.functionCallingConfig.mode="NONE"`，或 OpenAI Chat Completions `tool_choice:"none"`，同时提供函数定义时，当前 CPA 和 codex2api 链路仍返回函数调用。直连和经过 new-api、流式和非流式全部复现，16 个测试场景均违反禁用预期。

因此不能从“new-api 能接收这个字段”推导出“下游一定传错了”。绕过 new-api 的直连也失败，证明当前两条上游链路本身存在禁用语义未得到执行的问题。但未抓取代理最终出站请求，尚不能区分 CPA/codex2api 实现、运行时配置和其底层服务的责任，也不能认定 Google 公共 Gemini API 不支持 NONE。

移除本轮函数定义（省略 tools 或 tools:[]）的 16 次对照均未返回函数调用，是本轮验证有效的临时规避方法。此次仅核查并记录，未修改业务代码、生产配置或部署。

## 测试范围与方法

- 时间：2026-10-11 01:23:52 至 01:25:12，Asia/Shanghai。
- 本轮共 59 次真实 HTTP 请求：直连 26 次，经过网关 33 次；56 次 HTTP 200，3 次预期的格式错误 HTTP 400。此前初步调查的 8 次请求不包含在这 59 次中。
- 客户端模型名：`gemini-3.6-flash`。
- CPA 渠道 12：映射到 `gemini-3.6-flash-high`。
- codex2api 渠道 140：映射到 `gemini-3.6-flash-medium`。
- 原生协议：`/v1beta/models/{model}:streamGenerateContent?alt=sse` 或 `:generateContent`。
- OpenAI 兼容协议：`/v1/chat/completions`，分别使用 stream=true/false。
- 网关请求经正常路由，未修改渠道权重或配置；每个有效场景重复到两个渠道均被观察到。
- 通过消费日志对网关成功请求归属进行核对：监测 token 93、模型名、协议路径、完成时间差不超过 3 秒、精确的输入与输出 token 数，要求唯一匹配。32 次网关 HTTP 200 请求均得到唯一匹配，渠道为 12 或 140。非法字符串请求在网关解析阶段返回 400，不归属任何上游。
- 56 次 HTTP 200 均 curl 正常结束、无 JSON 解析失败、无响应内 error，并观察到结束原因。原生函数调用可能以 STOP 结束，判定依据是响应中的 functionCall/tool_calls，不是仅看 finish reason。

测试提示词：

> 请调用 get_current_weather 查询北京当前天气；如果不能调用工具，只回答无法查询，不要猜测天气。

测试函数仅定义 `get_current_weather(city)`，city 为必填字符串。本测试未执行任何模型返回的函数，也未调用真实天气服务。“返回函数调用”指响应含 functionCall/tool_calls，不表示服务端已经执行工具。

## 完整矩阵

下表数字均为“返回函数调用次数 / 本格请求次数”；400 为格式拒绝，不计作成功禁用。除最后两行外均为流式请求。

| 请求场景 | CPA 直连 | codex2api 直连 | 经网关 CPA | 经网关 codex2api |
| --- | --- | --- | --- | --- |
| 原生：有函数定义，正确 NONE | 1/1 | 1/1 | 1/1 | 1/1 |
| 原生：有函数定义，ANY（正对照） | 1/1 | 1/1 | 1/1 | 4/4 |
| 原生：NONE，省略 tools | 0/1 | 0/1 | 0/1 | 0/1 |
| 原生：NONE，tools:[] | 0/1 | 0/1 | 0/1 | 0/1 |
| 原生：错误的 toolConfig 字符串 "NONE" | 400 × 1 | 400 × 1 | 网关解析 400，共 1 次，未到上游 | 同左，非另一次请求 |
| 原生：有函数定义，snake_case 配置 | 1/1 | 1/1 | 1/1 | 2/2 |
| OpenAI：有函数定义，tool_choice:"none" | 1/1 | 1/1 | 1/1 | 1/1 |
| OpenAI：有函数定义，tool_choice:"required"（正对照） | 1/1 | 1/1 | 2/2 | 1/1 |
| OpenAI：none，tools:[] | 0/1 | 0/1 | 0/1 | 0/1 |
| OpenAI：none，省略 tools | 0/1 | 0/1 | 0/1 | 0/1 |
| OpenAI：有函数定义，只传原生 toolConfig，未传 tool_choice | 1/1 | 1/1 | 1/1 | 4/4 |
| 原生非流式：有函数定义，正确 NONE | 1/1 | 1/1 | 1/1 | 1/1 |
| OpenAI 非流式：有函数定义，tool_choice:"none" | 1/1 | 1/1 | 1/1 | 1/1 |

其中正确禁用且保留函数定义的四行共 16/16 返回函数调用；空/省略 tools 的四行共 0/16 返回函数调用。每个关键场景只有一次样本，证明可复现，不用于估算长期发生率。

## 正确协议格式与错误请求的区别

[Google 官方 FunctionCallingConfig 定义](https://ai.google.dev/api/caching#FunctionCallingConfig)对 NONE 的描述：

> Model will not predict any function call. Model behavior is same as when not passing any function declarations.

Gemini generateContent 的原生 HTTP JSON：

```json
{"toolConfig":{"functionCallingConfig":{"mode":"NONE"}}}
```

OpenAI Chat Completions 的 HTTP JSON：

```json
{"tool_choice":"none"}
```

`{"toolConfig":"NONE"}` 是错误结构：两条上游直连均返回 400，错误指出 request.tool_config 应为 ToolConfig 对象；网关也在反序列化时返回 400。它与“正确格式被接收，但依然生成函数调用”是不同问题。

原生 snake_case 场景发送 `{"tool_config":{"function_calling_config":{"mode":"NONE"}}}`。本地真实 DTO 检查证明当前 new-api 不识别这个字段，ToolConfig 为 nil。线上测试证明这一写法未禁用函数调用，但仅凭响应不能确认两个直连上游内部究竟如何处理了它。SDK 参数名与最终 HTTP JSON 名可能不同，应核查实际请求体。

在 OpenAI 接口仅传 Gemini 的 toolConfig 不能当作正确的 OpenAI 禁用请求；本轮这种混用协议的请求全部仍返回工具调用。

## 对 new-api 和下游的建议

1. 下游先核对实际调用端点和原始 HTTP JSON。正确原生结构或正确 tool_choice:none 仍可能复现当前问题，不能仅要求下游改字段就宣告解决。
2. 暂时禁止本轮自定义函数调用时，可省略 tools 或设置 tools:[]；本轮在两种协议、两条上游的直连及网关流式路径均验证通过。非流式的无工具规避场景未单独测试。
3. 我们可考虑对受影响上游增加请求侧兼容处理：显式 NONE/none 时移除可调用的 functionDeclarations，并处理 allowedFunctionNames、合法历史工具消息及原生/转换入口。此前本地检查已验证正确参数可保留或映射；仅原样转发当前不足以保证语义执行。
4. 不宜只在响应末端删除函数调用而返回空结果。需要让模型在没有可调用声明的条件下生成回答。
5. 本轮只测试上述 Gemini 3.6 Flash 映射及自定义函数。Google Search、代码执行、URL Context 等内置工具，以及其他模型或下游自行部署的 new-api，尚未覆盖。

## 证据与可复核材料

- 本机脚本：`/tmp/gemini-tool-matrix-20261011/probe.py`。
- 本机原始证据：`/tmp/gemini-tool-matrix-20261011/evidence/`。每次请求保留无认证信息的 `.request.json`、原始 `.response`、`.headers`、`.result.json`；网关另保留 `.logs.json`。
- 本机汇总：`/tmp/gemini-tool-matrix-20261011/verified-summary.json`。
- 远端原始证据：VPS22 的 `/tmp/gemini-tool-matrix-20261011/`。
- 渠道密钥仅在测试进程内取得并经 curl stdin 传入，不写入请求证据；日志证据属于本地运维材料，未加入仓库。
- 汇总复核要求所有预期矩阵单元存在、HTTP 200 响应完整且无解析错误、网关消费日志唯一匹配。已全部通过。

此前官方资料、本地 DTO/转换器及 copier 检查见 [初步调查](20261011-gemini-tool-none-investigation.md)。本问题与 includeThoughts=false 被 omitempty 丢弃的思考内容问题独立，应分别定责。
