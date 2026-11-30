# bakt 账号被 daemon 反复关闭：跨模型组额度误归类

核查时间：2026-10-26 20:10–20:12，北京时间。

## 结论

CPA 内置 daemon-controller 将 Claude/GPT 组的 `3p-weekly=0` 错误归并到 `gemini-weekly`，再与实际 Gemini 周额度取最低值，得到 0，从而执行整个凭证的 `quota_low` 停用。账号的 Gemini 额度实际充足；这与此前旧代理引起的地区限制是两个独立问题。

## 线上证据

当前执行开关的是 daemon-controller 插件 0.2.6，`mode=apply`、`disable_on_low_quota=true`、停用及恢复阈值均为 0.05。独立的 `cpa-daemon-v4.service` 为 inactive；其 `/var/lib/cpa-daemon` 状态停留在旧日期，不用于本次实时归因。

账号 `bakt.uctu2560@gmail.com` 的插件实时状态：

- `disabled=true`、`owned=true`、`state=quota_low`，没有账号问题标记。
- `observed_at`：20:01:57。
- 记录的 `gemini-weekly.Fraction=0`、`gemini-5h.Fraction=0.98178166`。
- 最近动作中，该账号在当天 17:00:31、18:46:01、18:55:27 三次被以 `quota_low` 原因关闭。

20:10–20:11 通过 CPA 管理 `api-call` 定向查询同一账号的 Google 实时额度，返回 HTTP 200：

| 上游 bucketId | 实际剩余比例 | 所属组 |
|---|---:|---|
| gemini-weekly | 0.89334446（89.334446%） | Gemini Models |
| gemini-5h | 0.98178166（98.178166%） | Gemini Models |
| 3p-weekly | 0 | Claude and GPT models |
| 3p-5h | 1，但 disabled=true | Claude and GPT models |

先查询 production quota 接口，再按 daemon 源码的 daily 接口、项目参数和 User-Agent `antigravity/hub/2.9.1 darwin/arm64` 复查，得到相同额度。不能将第三方组被禁用的 5h 数值解释为可用额度。

## 代码与复现

本地 CPA 源码 `examples/plugin/daemon-controller/go/probe.go`：

1. `quotaBucketName` 对精确 Gemini ID 以外的 bucket，仍按 `window` 回退；`3p-weekly` 因 `window=weekly` 被命名成 `gemini-weekly`。
2. `parseQuota` 遍历所有模型组，将相同解析名的额度取最小值。因此 `min(0.89334446, 0)=0`。
3. `policy.go` 检查任一 Gemini 桶低于 5%，就计划关闭整个账号。

将原始 `probe.go`、`policy.go` 复制到独立临时目录，使用上述脱敏额度构造最小输入执行：

```text
parse_error="" parsed_gemini_weekly=0.00000000 parsed_gemini_5h=0.98178166 actions=[{Name:bakt Kind:disable Reason:quota_low CoolUntil:0}]
gemini_only_weekly=0.89334446 actions=[]
```

复现命令：在 `/tmp/cpa-bakt-daemon-diagnosis-20261026` 执行 `GOWORK=off go run .`。仅移除第三方组后，原策略不再产生关闭动作，与线上状态的错误数值吻合。

## 后续修复边界

需修正 CPA daemon 的额度分组解析：已知非 Gemini 的 bucketId 不得仅凭 weekly/5h 回退为 Gemini 桶；如需管理 Claude/GPT，应独立保存其额度，并按对应模型能力控制，而不是污染 Gemini 桶并关闭整个凭证。

修复后应重新读取真实 Gemini 额度，再恢复 daemon 管理的账号。单纯手动启用不能消除误判。此次只完成诊断与最小复现，未改生产配置、未启用账号、未部署代码修复。
