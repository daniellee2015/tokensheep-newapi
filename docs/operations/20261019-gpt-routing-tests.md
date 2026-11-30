# GPT 三分组真实生成与自动路由验证

测试日期：2026-10-19（北京时间），首次请求为 UTC 2026-10-18 22:20:13。生产镜像 `tokensheep-newapi:20261019-de9fda198-gpt-group-descriptions`，源码提交 `de9fda198aeb586c2bbbe4046b0ec6e27e71bd66`。

## 方法

使用现有管理员和监控令牌，通过 new-api 发出真实流式生成请求，模型统一为 `gpt-6-astra`，接口为 `/v1/responses`。内容为正常的网关运维问题，不使用单字心跳。第一轮直接访问 blue:3001，不带缓存键；第二轮访问 green:3002，携带唯一 `prompt_cache_key`；第三轮通过公网 `https://free.tokensheep.fun` 调用。

前两轮输出上限为 512，第三轮提高到 2048。所有结果同时核对 SSE 结束事件、数据库日志的 `admin_info.use_channel` 和服务器日志；HTTP 200 本身不算完整成功。客户端初始读超时为 65 秒，另对 Pro 进行一次 180 秒读超时复测。

## 初始九次结果

| 分组 | 请求类型 | 实际尝试渠道 | 结果 | 总耗时 |
| --- | --- | --- | --- | ---: |
| GPT-Sale | 普通，源站 | codekey 150 | `response.completed` | 10.70 秒 |
| GPT-Sale | 带缓存键，源站 | loveapi 58 | HTTP 400，上游拒绝其认定的短输入探测；无切换 | 0.57 秒 |
| GPT-Sale | 普通，公网 | mdkj 105 → codekey 150 | mdkj 返回忙碌型 429 后，自动切换成功并完整结束 | 61.60 秒 |
| GPT-Pro | 普通，源站，512 上限 | mdkj 153 | `response.incomplete`，512 token 用于推理；不能算完整成功 | 6.61 秒 |
| GPT-Pro | 带缓存键，源站 | codekey 152 | 客户端 65 秒未收到响应头而超时；服务器随后记录上游 502，只有一次渠道尝试 | 65.05 秒（客户端） |
| GPT-Pro | 普通，公网，2048 上限 | mdkj 153 | HTTP 200，输出正文后报流内错误；服务器记录上游 500，没有 `response.completed` | 12.14 秒 |
| GPT-Pro-Stable | 普通，源站 | mdkj 155 | `response.completed` | 6.89 秒 |
| GPT-Pro-Stable | 带缓存键，源站 | loveapi 82 | `response.completed`，约 40.90 秒才开始正文 | 46.30 秒 |
| GPT-Pro-Stable | 普通，公网 | mdkj 155 | `response.completed` | 7.08 秒 |

这九次中，Sale 两次完整成功、一次上游拒绝；Stable 三次完整成功；Pro 尚无完整成功，包含一次测试输出上限不足。自建 s2a-big 本轮未被选中，不能据此确认当时号池有可用账号。测试仅覆盖本表抽样，不代表六个模型或所有供应商均已逐一通过。

## Pro 最后一次长等待复测

第十次请求为 Pro 普通公网请求，输出上限 2048，客户端读超时提高到 180 秒。公网实际在 125.22 秒返回 HTTP 524，没有收到生成内容，因此客户侧仍算失败。

对应源站请求为 `202610182225234730814568268d9d60IM6NmNj`。服务器日志显示 codekey 152 等待约 126 秒后返回 502，随后切换到 mdkj 153；最终用量类型日志 `3390686` 的尝试链为 `["152","153"]`，但 `stream_status.status=error`、`end_reason=client_gone`、`end_error=context canceled`，计费 quota 为 0。这证明 Pro 普通请求也实际发生了失败切换，但切换已晚于公网等待期限，源站也以客户端离线结束；不能把该条用量类型日志当成成功生成。

本轮合计十次请求，客户端完整结束五次：Sale 2/3、Stable 3/3、Pro 0/4。Pro 的四次包含一次测试 token 上限不足、一次 65 秒客户端超时、一次流中错误、一次公网 524；这些不是四次相同故障。

## 真实 fallback 证据

Sale 公网请求 ID：`202610182222201407209908268d9d6Rf7fJDFO`。同一请求的消费日志为 `3390627`，`use_channel=["105","150"]`，最终渠道 150；SSE 有 `response.completed`。

服务器对应日志记录：`channel error (channel #105, status code: 429): The service is busy. Please retry later.` 这是一条忙碌型 429 的实际失败切换，说明当前普通请求的同级渠道互相兜底已发生。该请求约 59.06 秒开始正文、61.60 秒结束；这不是固定等待阈值触发的切换。

Pro 第十次普通请求也出现 `152 → 153` 的实际切换；与 Sale 的区别是公网先返回了 524，用户未收到最终响应。

## 当前路由边界

- 同级第三方渠道按权重选择，失败重试时排除本请求已尝试的渠道；常规候选用完后才轮到优先级 0 的自建池。全局 `RetryTimes=4`，表示初次调用加最多四次重试，是否继续仍取决于错误类型与响应状态。
- `codex cli trace` 亲和规则的 `skip_retry_on_failure=true`。对匹配 GPT 模型、`/v1/responses` 且有 `prompt_cache_key` 的请求，即使首次亲和缓存未命中，也会设置禁止失败重试的标志。因此不能承诺常见 Codex 请求均能自动切换。
- Pro 带缓存键的请求对应服务器 ID `202610182220246539780468268d9d6PgPTFiDO`，数据库日志 `3390611`：规则为 `codex cli trace`，尝试链只有 152，上游原始错误为 502。客户端此前已超时，故此样本同时受客户端等待上限影响，不能仅凭这一条日志把全部原因归于亲和规则；规则禁止重试本身已由部署源码与线上设置核实。
- 普通 Pro 公网请求 `202610182222201158002128268d9d6OZwq7QEe`、日志 `3390612`，已输出正文后出现上游 500，最终返回流内 `service_unavailable`。响应字节已经发送，new-api 不会拼接另一家供应商的输出。
- HTTP 400、明确额度耗尽的部分 429、较长 `Retry-After`、部分超时状态和客户端取消等仍有停止重试的条件。不能把本次忙碌型 429 切换成功推广为所有 429 都会切换。
- 没有针对这三个 GPT 分组的固定首响应时限切换机制。Stable 等待约 41 秒才输出的样本实际仍由 loveapi 完成；“慢”本身不会触发指定秒数后的换路。

## 配置与证据

本次执行生成测试，没有调整渠道、密钥、倍率、分组说明或亲和/重试规则。前后快照已核对全部渠道静态配置以及所有 options 完全一致。请求消耗与正常调用一样写入用量日志。

含敏感生产配置的完整快照、SSE、执行脚本、请求与日志关联结果存于权限受限目录，目录 700、文件 600：

- 服务器：`/data/new-api/backups/gpt-routing-tests-20261019/`
- 项目内：`.private/production-config/2026-10-19-gpt-routing-tests/`
- 项目外：`/Users/danlio/.config/tokensheep/production-backups/2026-10-19-gpt-routing-tests/`

`summary.json` 为脱敏汇总，`results-enriched.json` 关联每个请求与数据库日志，`runtime-logs.json` 保存对应请求的服务器日志。公网文档不保存 API 密钥。
