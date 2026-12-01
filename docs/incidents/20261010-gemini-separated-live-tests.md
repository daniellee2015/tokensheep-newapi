# 2026-10-10 CPA / codex2api 分别实测

有效模型请求窗口：北京时间 2026-10-10 01:52–01:59。

## 直接回答

在本次实际渠道配置和模型映射下：

- **CPA 直连 Gemini 原生接口能尊重显式 false；经 new-api 的 false 请求本轮也没有返回摘要。**
- **codex2api 直连 Gemini 原生接口能尊重显式 false；经 new-api 的 false 请求则稳定返回摘要。**
- **两者本轮均未观察到英文思考摘要进入正文。** 经 new-api 命中 codex2api 后返回的摘要仍在原生 `thought:true` part 或 OpenAI `reasoning_content` 中。

因此应区分“公共序列化代码都丢失 false”和“线上两个渠道都表现为 false 无效”。前者已由本地测试确认；本轮后者只在 codex2api 渠道复现。CPA 默认不返回摘要的行为掩盖了公共代码的参数丢失。

## 测试配置

| 渠道 | 直连地址 | 实际上游模型 | 类型 |
| --- | --- | --- | --- |
| 12 / CPA | `https://cpa.muxpay.xyz` | `gemini-3.6-flash-high` | 24 / Gemini |
| 140 / codex2api | `https://c2a.muxpay.xyz` | `gemini-3.6-flash-medium` | 24 / Gemini |

从生产数据库读取当前配置，二者均启用；`thinking_to_content=false`、`force_format=false`、`pass_through_body_enabled=false`，`param_override` 为空。没有改变配置、权重、账号池、模型映射或部署。

直接测试逐一访问两个独立域名，使用该渠道的现有凭据；凭据只在远端进程内使用，没有输出到结果或保存进请求材料。网关测试使用既有监控 token 93，经正常 relay 路由，再通过消费日志逐条确认实际渠道，没有调用管理员渠道测试接口。

两种请求均为流式：

- Gemini：`/v1beta/models/{model}:streamGenerateContent?alt=sse`；控制字段为 `generationConfig.thinkingConfig.includeThoughts`。
- OpenAI：`/v1/chat/completions`；控制字段为 `extra_body.google.thinking_config.include_thoughts`。

`true`、`false` 均发送 JSON 布尔值；“省略”条件完全不发送 thinking 配置。请求设置输出上限 2048；上游实际 token 使用量另保留在原始 SSE/消费日志中，不把该值视为对所有上游内部思考量的保证。

## 有效对照：复杂题的 24 次上游直连

统一提示词：

> 求满足以下全部条件的五位正整数个数：数字互不相同；不含0；能被12整除；首位小于末位。请用中文给出答案并简要说明方法。

题目用于触发足够的模型思考；答案数值是否正确不属于本次判据。

下表的分数为“返回了思考摘要的次数 / 成功请求数”：

| 直连接口及参数 | CPA | codex2api |
| --- | --- | --- |
| Gemini 原生，true | 2/2，独立 thought part | 2/2，独立 thought part |
| Gemini 原生，false | **0/2** | **0/2** |
| Gemini 原生，省略 | **0/2** | **2/2**，独立 thought part |
| OpenAI，true | 2/2，reasoning_content | 0/2 |
| OpenAI，false | 0/2 | 0/2 |
| OpenAI，省略 | 0/2 | 0/2 |

这里确认了关键差异：两个原生接口都能区分 true 与 false，但未指定时，在当前各自模型配置下，CPA 未返回摘要，codex2api 返回摘要。

codex2api 的 OpenAI 接口在本次 `extra_body.google` 写法下，true 也没有返回摘要。因此该接口的 false 样本不能单独证明关闭开关生效；有效的正反对照来自 Gemini 原生接口。本次不据此宣称 codex2api 所有 OpenAI 思考参数形式都不支持。

## 12 次网关对照：全部显式 false

网关请求模型为 `gemini-3.6-flash`，原生和 OpenAI 各 6 次。按最终消费日志实际渠道分组，结果如下：

| 网关入站协议 | CPA | codex2api |
| --- | --- | --- |
| Gemini 原生，false | **0/3** 返回摘要 | **3/3** 仍返回 thought part |
| OpenAI，false | **0/2** 返回摘要 | **4/4** 仍返回 reasoning_content |

这与已复现的序列化缺陷及上游原生接口的默认行为吻合：

```text
false → new-api 序列化后变为未指定 → CPA 当前默认不返回摘要
                                      codex2api 当前默认返回摘要
```

此图中的请求字段丢失由本地真实转换器测试证实；本次线上未额外抓取网关到上游的出站请求体。

渠道归属没有仅凭探测文件名判断：原生响应没有暴露内部 `X-Oneapi-Request-Id`，因此将监控 token 93、模型名、入站协议、完成时间（误差不超过 3 秒）和 SSE 中准确的 prompt/completion token 数与消费日志联合匹配。12 条结果各自唯一命中一条日志，再取得内部 request ID、渠道和上游映射。

代表样本：

| 协议 | 渠道 | 内部 request ID | 摘要字符数 |
| --- | --- | --- | --- |
| 原生 false | CPA / 12 | `202610091754244003836918268d9d6srG5pORe` | 0 |
| 原生 false | codex2api / 140 | `202610091754475239959338268d9d6ZG3r5m26` | 7677 |
| OpenAI false | CPA / 12 | `202610091757205686468058268d9d6cOSo9Pad` | 0 |
| OpenAI false | codex2api / 140 | `202610091756369995233098268d9d6IYr1hKBZ` | 13363 |

网关探测文件名中的 `codex2api` 是创建请求前的占位名称，不表示固定选择了该渠道；应使用最终结果文件的 `channel` / `provider` 字段及 `audit-log-matches.json`。聚合统计仅使用已确认归属的字段。

## 正文污染与样本限制

所有 36 次复杂题测试均返回正常中文回答，已返回的英文摘要按 thought/reasoning 字段独立保存，本轮没有观察到客户描述的英文思考标题和第一人称摘要进入正文。原生样本未出现同一 candidate 内 thought 与普通 text 同帧的情况，因此本轮线上结果也没有触发本地已确认的 R3 混合帧缺陷。

检查保留了全部 SSE，分别提取正文及摘要，检查字段、摘要前缀是否出现在正文及可疑英文叙述。此处结论为“本轮未观察到”，不以短语正则或语言比例作为排除所有污染的证明。

另有 18 次简单题原生直连（每上游 true/false/省略各 3 次），全部正文正常、全部无摘要。但 true 对照也没有产生摘要，故这些结果没有用于证明开关有效。最终共有 **54 次 HTTP 200 的模型调用**：18 次简单题、24 次复杂题上游直连、12 次复杂题网关请求。

最初 Python urllib 请求被 Cloudflare 返回 HTML 403，共 18 次，未得到模型响应；更换为 curl 后完成上述测试。被边缘拒绝的请求不计入成功模型样本，也不作为上游模型缺陷证据。

本次覆盖的是当前两个映射模型的流式路径，没有把结果推广到历史失败请求、其他模型、全部账号或非流式协议。

## 材料与修复建议

完整材料已从 VPS22 复制到本机 `/tmp/gemini-live-20261010/archive/`，包括每次无凭据请求 JSON、原始 SSE、响应头和结果 JSON：

- `gemini-live-separated-20261010-curl/`：18 次简单题直连。
- `gemini-live-separated-20261010-complex/`：24 次复杂题直连。
- `gemini-live-separated-20261010-gateway/`：12 次网关对照及消费日志匹配。

聚合报告以各 `*.result.json` 为准；网关脚本最初生成的 `summary.json` 早于渠道匹配，其 provider 字段不用于归属判断。

优先修复 new-api 的 `IncludeThoughts` 三态保留，使 codex2api 实际收到 false；CPA 同样应保留请求语义，不能依赖默认行为掩盖参数丢失。客户所说的“摘要进入 content”仍需原始失败 SSE 才能继续定责。
