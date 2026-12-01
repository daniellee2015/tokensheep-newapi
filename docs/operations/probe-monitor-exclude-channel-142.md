# probe-monitor 排除渠道 142

生效时间：2026-10-17 15:05:42（北京时间）。

用户要求将渠道 #142 从探针中排除，同时保留正常业务流量。VPS237 的 `check-cx-tokensheep` 仍按 `CHECK_POLL_INTERVAL_SECONDS=600` 执行，监控页面的 `aws-q` 分组及六个模型配置保持原样。

## 配置

- VPS22 新增路由分组 `probe-aws-q`，复制现有 `aws-q` 中除 #142 外的渠道成员及 abilities；保留每个渠道原有启用状态、优先级、权重和模型列表。当前唯一启用的成员是 #104。
- 原渠道继续保留 `aws-q` 成员关系；#142 保持启用，仍属于 `aws-q`，没有加入 `probe-aws-q`。
- `probe-monitor`（用户 #23，用户组 `monitor`）的两个 aws-q 令牌 #92 `monitor-aws-q-v2` 和 #11 `monitor-aws-q` 改用 `probe-aws-q`，均保持禁止跨分组重试。
- `GroupRatio` 中新分组倍率复制 `aws-q` 的 1；通过 `group_ratio_setting.group_special_usable_group` 仅向 `monitor` 用户组增加访问权限，没有加入公共 `UserUsableGroups`。
- 清除这两个令牌在两个实例所用 Redis 中的缓存，并设置短期写入保护；渠道和选项等待现有 60 秒同步周期刷新，无需重启服务。

## 验证及限制

- blue / green 的 `/v1/models` 均使用实际探针令牌返回 HTTP 200，返回 12 个模型，与剩余启用渠道 #104 一致。
- 新分组中 #142 的 abilities 数量为 0；用户 #23 已没有使用原 `aws-q` 的未删除令牌。
- #104 没有配置 `claude-sonnet-4-6`。保留该探针配置，因此此模型后续会报告无可用渠道；其余五个探针模型仍可路由至 #104。本次没有擅自增加上游模型映射。
- 验证没有发送新的模型生成请求；下一个定时探测轮次尚未在交付时观测。
- 后续新建或重新分配 `aws-q` 渠道时，需要同步维护 `probe-aws-q` 成员关系，继续排除 #142。探针消费日志的实际路由分组将显示 `probe-aws-q`。

## 备份与恢复

VPS22：`/data/new-api/backups/probe-exclude-142-20261017T070438Z/`。

包含无密钥的 `before.json`、`prepare.sql`、`activation.json` 及 `rollback.sql`。回滚脚本仅撤销本次新增分组及两个令牌的分组变更；执行后还必须清除两个令牌的 Redis 缓存，并等待渠道和选项同步。不要整体覆盖后续修改过的 options。
