# Gemini Ultra：own 失败后未切外部池的修复

日期：2026-10-19（北京时间）。发布版本 `20261019-gemini-ultra-retry`，源码提交 `011dd5423e31e7009745c3df7ad9fc397770597c`，基线为当时生产版本 `de9fda198aeb586c2bbbe4046b0ec6e27e71bd66`。发布结果以服务器备份目录的 verified.json 为准。

**上线核验完成：2026-10-19 23:08:21（北京时间）。** blue / green 均 healthy，二进制 SHA 与发布清单一致，两个实例规则逐项一致。全局 RetryTimes 保留现值 5，自动禁用仍关闭，wholesale-plus 按量倍率 0.3、按次 0.07 均未改；.env 字节一致，Caddy 恢复原双实例入口。真实用户请求已到达 162，并有成功消费日志（例如 3437626）；这些是当前直接选中 hool 的证据，完整 own → hool 切池由上述隔离 HTTP canary 验证，未强制重启生产 own 来制造错误。

## 证据与原因

失败日志 3436916（渠道 149，按次）、3437053（渠道 148，按量）都只尝试了 own。管理员原始错误为：

```text
HTTP 400
code=model_not_found
message=unknown provider for model gemini-4-argon-high
```

直接调用 CPA 同样复现上述 JSON 错误。这表示 CPA 当前模型路由不可用；单凭这条错误不能证明是具体哪个账号额度耗尽。公开日志显示 `400, Service temporarily unavailable`，隐藏了原始路由文字，但没有把状态纠正为上游故障。

旧代码把 HTTP 400 当作客户端请求错误直接结束，不执行后续重试；所以全局 RetryTimes 已被调到 5 也不起作用。另外，原 IndependentChannelFallback 仅覆盖 12 / 140 / 146 的六个 Gemini 型号，Ultra 两个分组不在范围。新增渠道和优先级本身不足以解决这两层限制。

## 修复行为

1. IndependentChannelFallback 兼容旧的单条 JSON 对象，并支持规则数组。每条仍限定最多两个主渠道、一个备用；启用规则的 group/model 范围不允许重叠。
2. 保留原 12 / 140 / 146 规则，新增 Ultra 按量与按次独立规则。
3. 对配置范围内请求，HTTP 400 必须同时有 `model_not_found` 结构化代码及 `unknown provider for model <非空模型>` 消息，才按上游模型不可用处理并允许切池。普通 400、上下文超限、无效参数不因此获得重试。
4. 原始错误保持 400，管理员仍可看到原始 code 和 message；若最终失败，对下游将该特定故障返回为 503。不会把所有 400 批量改为 503。
5. 额度 429 / 长 Retry-After 在独立池之间允许切换；不等待原池几个小时的额度重置。
6. 每个请求最多三次渠道调用，渠道不重复；备用是终点。已输出响应、取消、强制指定渠道、显式 skip-retry 等既有边界保持。

| 分组 | 对外模型 | 主渠道 | 最后备用 |
| --- | --- | --- | --- |
| gemini-ultra | gemini-4-argon | 148 / 161 | 159 |
| gemini-ultra-per-call | gemini-4-argon | 149 / 162 | 160 |

同级首选沿用优先级与权重，因此两主渠道都启用时，起点可能是其中任一个。禁用渠道、无模型或接口资格的渠道会被跳过；备用不可用时不会强制调用。两种计费分组之间不互相跳转，不更改用户售价和权限。

## 本次线上状态边界

排查开始时 own 148 / 149、zzz 159 / 160 均为手动停用状态；hool 161 / 162 均已启用。12 / 140 也已手动停用，146 启用。这与此前接入记录不同，是当时读取到的当前配置。本次发布不改这些启停、优先级、权重或价格，不重新开启耗尽的 own 或故障 zzz。

当前只有 hool 可选时，请求直接选 hool；之后若重新开启 own，同一请求遇到上述模型不可用错误时可以继续到 hool。zzz 只有被启用且符合请求资格时才参与。自动禁用总开关继续关闭。本功能仍不包括按模型跨请求冷却或自动恢复。

上线末尾核对的新渠道失败：日志 3437622 / 3437631 / 3437643 均为 hool 162 原始 HTTP 502，对外 503；3437646 为输入超过 1048576 token 的明确 400。这些请求已经打到新渠道，分别属于上游网关错误及请求长度限制，不能再归因于 own 未切池。当前其他候选均停用时，hool 失败后没有下一条启用的可用渠道；不能强行启用用户停用的渠道，也不能把上下文超限当容量故障重试。

## 验证

- 先添加回归用例，用生产原始错误 JSON 进入真实 RelayErrorHandler 和 shouldRetry，旧代码复现“不重试、对外 400”；多规则配置也在旧代码下无法解析。
- 修复后 `go test ./controller ./service ./setting/operation_setting ./model` 全部通过。
- 独立 Docker canary 使用新二进制、SQLite 和模拟上游，执行完整 HTTP 网关调用：

| 情形 | 按量尝试链 | 按次尝试链 | 结果 |
| --- | --- | --- | --- |
| CPA 模型不可用 400 | 148 → 161 | 149 → 162 | 200 |
| 两主渠道额度 429 | 148 → 161 → 159 | 149 → 162 → 160 | 200 |
| 429，Retry-After=14400 | 148 → 161 → 159 | 149 → 162 → 160 | 200 |
| 所有候选均模型不可用 | 三次后结束 | 三次后结束 | 503 |
| 普通无效请求 400 | 仅 148 | 仅 149 | 400 |

旧 Gemini 路由同样执行五组 HTTP 案例。按次三条成功请求的消费记录均扣费 35000 quota（0.07），验证切池不改变固定按次计费。这是隔离环境验证，没有为测试重新启用生产 own。

生产前端构建逐字核对与 live index 一致后保留，仅更新后端二进制。双实例依次蓝绿更新；配置数组在两个实例均升级后写入，避免旧实例解析新数组失败。

## 发布与回退

- 工作区：`/Users/danlio/.codex/worktrees/gemini-ultra-retry/tokensheep-newapi`
- 发布文件：`vps22:/data/new-api/releases/gemini-ultra-retry-20261019/`
- 备份：`vps22:/data/new-api/backups/gemini-ultra-retry-20261019/`
- 新镜像：`tokensheep-newapi:20261019-gemini-ultra-retry`
- 旧镜像：`tokensheep-newapi:20261019-de9fda198-gpt-group-descriptions`

回退需先将 IndependentChannelFallback 恢复为 routing-before.json 中的旧对象配置，再按蓝绿流程回滚应用镜像。旧版本不支持规则数组。保留当前渠道启停、价格、数据库和 .env；不要整库回滚。主工作区存在其他未提交改动，后续发版需包含本提交，避免覆盖修复。
