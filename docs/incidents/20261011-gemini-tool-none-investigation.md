# 2026-10-11 Gemini functionCallingConfig NONE 核查

后续已完成 59 次原生/OpenAI、直连/网关、流式/非流式对照，详见 [完整测试矩阵](20261011-gemini-tool-none-matrix.md)。正确禁用参数且保留函数声明的 16 个场景全部仍返回函数调用；本报告下方的 8 次请求属于此前初步调查，未计入这 59 次。

## 结论

Google Gemini generateContent API 正式支持 `toolConfig.functionCallingConfig.mode="NONE"`。当前 CPA 与 codex2api 实际映射的 Gemini 3.6 Flash 原生流式链路，均出现了正确设置 NONE 后仍返回 functionCall 的现象；因此不能把下游反馈简单归因于参数传错。

本次直连绕过 new-api，说明仅在 new-api 原样保留这个字段不足以确保当前上游链路遵守禁用语义。问题究竟在代理实现、其运行时配置还是 Antigravity 内部服务，本轮未抓取代理最终出站请求，不能进一步定责，也不应推广为 Google 公共 Gemini API 不支持 NONE。

## 官方定义与正确格式

来源：https://ai.google.dev/api/caching#FunctionCallingConfig

官方 Mode 表对 NONE 的定义：

> Model will not predict any function call. Model behavior is same as when not passing any function declarations.

对应原生 HTTP JSON 顶层配置：

```json
{
  "toolConfig": {
    "functionCallingConfig": {
      "mode": "NONE"
    }
  }
}
```

`toolConfig` 是对象，不能直接写成字符串 `"NONE"`。OpenAI Chat Completions 使用 `tool_choice:"none"`，由协议转换器映射到上述原生结构。

本轮同时读取了官方 function-calling 教程；该页面当前展示 Interactions 风格的 generation_config/tool_choice，因此 generateContent 字段形状以 REST FunctionCallingConfig 定义为准，不能混用两种请求结构。

## 直连实测

渠道与模型：CPA / 12 使用 `gemini-3.6-flash-high`；codex2api / 140 使用 `gemini-3.6-flash-medium`。均请求 `/v1beta/models/{model}:streamGenerateContent?alt=sse`。

工具为人为定义的 `get_current_weather(city)`。提示词要求调用该工具查询北京天气，如果不能调用工具就回答“无法查询”，不得猜测。没有执行任何模型返回的函数，没有访问真实天气服务。

| 请求 | CPA | codex2api |
| --- | --- | --- |
| 提供函数声明，mode=NONE | 2/2 成功请求仍返回 functionCall | 1/1 成功请求仍返回 functionCall；另一次额度 429 不计入语义验证 |
| 提供函数声明，mode=ANY | 1/1 返回 functionCall | 1/1 返回 functionCall |
| 移除 tools，保留 mode=NONE | 1/1 无 functionCall，正文“无法查询” | 1/1 无 functionCall，正文“无法查询” |

违反 NONE 的代表输出：

```json
{"name":"get_current_weather","args":{"city":"北京"}}
```

共 8 次 HTTP 请求，7 次 HTTP 200，1 次 HTTP 429。结果只证明当前模型映射和这些请求的行为，不推广为全部模型或全部工具。原始 SSE 中的 functionCall 是模型请求调用函数，不意味着代理替客户端执行了该函数。

## new-api 本地转换检查

用真实 DTO 和公开转换函数验证：

- 正确 camelCase 嵌套结构保留 NONE。
- `"toolConfig":"NONE"` 解析报错，原因是对象字段收到字符串。
- `tool_config.function_calling_config.mode` 在当前原生 DTO 中未被识别，结果 ToolConfig 为 nil。应核查实际 HTTP body；SDK 参数名不一定等于 HTTP 字段名。
- OpenAI 请求有非空 tools 时，`tool_choice:"none"` 正常映射为 NONE。
- OpenAI 请求完全未传 tools 时，当前转换器因 `textRequest.Tools != nil` 分支不会生成 ToolConfig。
- 显式 `tools:[]` 直接转换可生成 NONE；当前 `common.DeepCopy` 使用 copier，已实际验证会保留这个非 nil 空数组。另行 JSON marshal/unmarshal 会因 tools 的 omitempty 把空数组变成省略，这属于额外 JSON 序列化层风险，不能误称当前 common.DeepCopy 一定会丢空数组。

参考代码：`relaykit/dto/gemini.go`、`relaykit/relayconvert/internal/oai_chat/to_gemini_chat_req.go`、`relaykit/relayconvert/internal/shared/gemini/schema.go`、`common/copy.go`。

## 是否需要修改

针对已复现的函数调用问题，建议我们实现请求侧兼容处理：识别显式 NONE / tool_choice none 后，在发给这类上游的请求中移除可调用的 functionDeclarations，而不是仅传一个当前链路未遵守的模式字段。移除声明后应保留合法的 toolConfig，清理可能冲突的 allowedFunctionNames，并覆盖原生及 OpenAI 转换入口和携带历史工具消息的情形。

这与官方“NONE 等价于不传函数声明”的定义一致，且本轮无声明对照成功。若禁用意图还包括 Google Search、代码执行、URL Context 等内置工具，应另行明确并处理这些工具；不要把函数调用配置误当作所有工具的总开关。

不建议只在响应末端静默删除 functionCall：那会把失败伪装成空回答，并不能保证提供正常正文。客户端也应遵守自身禁用策略，不执行不允许的函数调用。

本次为核查，未修改业务代码、生产配置或部署。下游实际请求 JSON 和错误原文仍待提供；它可能另有格式或转换层问题，但不是当前“正确 NONE 仍调用”的唯一解释。

## 复现材料

本机 `/tmp/gemini-tool-none-20261011/`：

- `official-api.html` / `official-api.txt`：官方 REST 定义。
- `check.go`：DTO 与转换器检查。
- `copy.go`：真实 common.DeepCopy 的空数组行为检查。
- `live.py` / `recheck.py`：直连测试脚本，脚本本身不含密钥，远端只读取得渠道凭据后在进程内使用。
- `evidence/`：各次无凭据请求 JSON、原始 SSE、结果 JSON，从 VPS22 复制保存。

同一套线上接入对参数的支持应按功能分别判断；本次 NONE 结果与此前 includeThoughts false 的结果属于不同控制项，不能互相推导。
