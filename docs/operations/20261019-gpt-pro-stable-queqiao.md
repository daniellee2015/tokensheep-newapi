# GPT-Pro-Stable 新增 QueqiaoAI 最高优先级渠道

日期：2026-10-19（北京时间）。生产环境 VPS22，blue:3001 / green:3002。

用户要求将 `https://api.queqiaoai.link` 加入现有 GPT-Pro-Stable 分组，并设为最高优先级。本次新增渠道 157，未发现已有同 URL 或同密钥渠道需要复用。

## 配置结果

| 字段 | 值 |
| --- | --- |
| 渠道 ID | 157 |
| 名称 | `rs-queqiaoai-GPT-Pro-Stable-codex-0b6a` |
| Base URL | `https://api.queqiaoai.link` |
| 类型、状态 | OpenAI 兼容 type=1，启用 status=1 |
| 分组 | `GPT-Pro-Stable` |
| 优先级、权重 | 200 / 50 |
| 自动禁用 | 关闭，与当前同组供应商保持一致 |
| Tag | `queqiaoai` |
| 备注 | `【GPT-Pro 稳定】采购倍率待确认 · 最高优先级 · 可重试错误切换` |

采购倍率未提供，明确记录为待确认，没有推测采购成本或调整客户售价。GPT-Pro-Stable 售价仍为 wholesale-plus 0.165x、wholesale 0.20x、retail 0.38x。

上游模型目录仅公布以下四个模型，本渠道按这四项配置，不增加模型映射：

- `gpt-5.6-sol`
- `gpt-6-astra`
- `gpt-6.1-sol`
- `gpt-6-sol`

新选路时，这四个模型优先使用渠道 157（200），然后是现有四条第三方渠道（100，同级等权），最后为自建 s2a-big 138（0）。`gpt-5.6-terra`、`codex-auto-review` 继续由原有渠道承接。GPT-Pro-Stable 合计六条启用渠道、34 条启用模型能力。

加入后四个共同模型各有六条候选。为保留依次尝试后最终到达自建池的机会，将全局 RetryTimes 从 4 调为 5，即首次调用加最多五次重试。该配置为全局值，其他采用普通重试的分组也会读取此上限；实际是否继续仍受错误类型、响应状态、已尝试渠道和客户端连接状态限制。

原有 Codex 亲和规则保持原值。已有亲和会话可能继续选择原绑定渠道；匹配规则且带 `prompt_cache_key` 的请求仍有 `skip_retry_on_failure=true` 的限制。本次只新增最高优先级渠道和补足尝试上限，没有实现固定首响应超时切换，也没有改变已经开始输出的流的处理方式。

## 核验

- 上游 `/v1/models` 返回 HTTP 200，目录包含上述四个模型。
- 上线前直连供应商 `/v1/responses`，`gpt-6-astra` 真实生成得到 `response.completed`，约 7.36 秒开始正文、15.35 秒完整结束。
- 渠道先以停用状态创建，再通过正常管理 API 刷新缓存并启用；两个生产实例均刷新并读回优先级 200、启用状态和 RetryTimes=5。
- 使用既有 GPT-Pro-Stable 监控令牌，经公网 `https://free.tokensheep.fun/v1/responses` 调用 `gpt-6-astra`，HTTP 200，约 2.28 秒开始正文、9.09 秒完整结束，有 `response.completed`。
- 公网请求 ID 为 `202610191146012941174258268d9d6tKS2cQoB`，核对数据库日志的最终渠道为 157、尝试链仅 `["157"]`、流状态为正常结束。这个请求通过实际分组选路命中新渠道，没有使用管理员指定渠道参数。
- 所有既有 GPT-Sale、GPT-Pro、GPT-Pro-Stable 渠道配置与能力保持前值；历史 gpt-lowprice 保持停用；客户售价和亲和规则保持原值。全局 options 仅 RetryTimes 发生本次变化。
- 核验过程中发现另一项并行操作新增 AWS-Q 渠道 158，并停用 104、更新其备注。两者所属分组为 `aws-q,probe-aws-q`，不属于本次 GPT 操作；这些并行变化已单独记入私有验证结果并保留，没有回写或覆盖。

## 备份与回滚

完整渠道、能力、options 前后快照，供应商密钥、目录、生成 SSE、执行脚本和验证结果均存于权限受限目录，目录 700、文件 600：

- 服务器：`/data/new-api/backups/gpt-pro-stable-queqiao-20261019/`
- 项目内：`.private/production-config/2026-10-19-gpt-pro-stable-queqiao/`
- 项目外：`/Users/danlio/.config/tokensheep/production-backups/2026-10-19-gpt-pro-stable-queqiao/`

回滚本次渠道时通过管理 API 停用 157，并刷新两个实例的渠道缓存。若确认之后没有依赖六次尝试上限的其他变更，可将 RetryTimes 从 5 恢复为 4。不要整体回写数据库、channels 或 options 快照，也不要回滚并行 AWS-Q 操作或持续累积的业务用量。
