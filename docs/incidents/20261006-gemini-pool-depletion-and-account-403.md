# 2026-10-06 Gemini 双池故障检查

检查窗口：北京时间 22:51–22:59。本文为现场快照，生产配置与账号数量在检查期间有变化，不代表后续状态。

## 结论

CPA 的 Antigravity 可用账号在额度守护进程管理下逐渐降为零，产生模型 provider 缺失，并出现 Gemini 请求选中 Cursor 后被免费套餐拒绝。codex2api 同时存在多账号 Google 资源 429，以及一个未隔离账号反复产生年龄/资格验证 403。new-api 将部分原始 429 包装成下游 503，掩盖了真实原因。

目前证据不支持“两个容器同时宕机”或“全部是内容违禁”。低额度保护退出不等于全部账号额度归零；Google generic RESOURCE_EXHAUSTED 也不足以区分 RPM、TPM、project 或硬额度。

## CPA 时间线

额度守护进程 `/var/log/cpa-daemon-v4.log` 使用服务器时间（UTC+2），下表统一换算为北京时间。CPA main.log 与 codex2api 应用日志已经使用北京时间。

| 北京时间 | 守护进程记录的可用 Antigravity 账号 |
| --- | ---: |
| 22:30:14 | 7 |
| 22:34:23 | 5 |
| 22:35:57 | 2 |
| 22:37:01 | 1 |
| 22:37:31 | 0 |
| 22:38–22:46 | 0 |

22:38 后的守护进程快照包含 99 个 quota_low、6 个 manual_hold、3 个 account_disabled、1 个 quota_unknown。之后发生账号导入、开关及删除变化：检查中曾看到总计 151 个账号、42 个 auth_refresh_failed，稍后回到 109 个账号。不能把中途数量作为固定库存，也不能在未确认原因时批量重启用。

后续一份 quota_low 快照中，74 个账号的 5 小时桶仍至少 5%；62 个账号周桶在 0–5% 之间、13 个周桶为零。这两组是不同维度，不能相加成独立账号总数。可以确定部分账号尚有额度，但被低额度保护策略排除。策略使用 disable_floor / recovery_floor，评估是否过于保守需要结合当前实际参数与有界恢复测试。

new-api 12 号渠道在 **22:47:41** 被标为 `manual operation` 停用，`auto_ban=0`。此次检查没有重新启用它。

约 22:25–22:55 的 new-api 原始错误聚合主要包括：

- CPA：585 条 `unknown provider for model gemini-3.1-pro-low`。
- CPA：152 条 `cursor upstream: Named models unavailable: Free plans can only use Auto...`。
- CPA：另有少量真实 Google 资源/额度 429。
- codex2api：935 条原始 429 `Resource has been exhausted (e.g. check quota).`。

以上是日志条数，不是去重后的独立用户操作数，也不是 Google 实际生成调用总数。

## codex2api 原始错误与止血

约 22:39–22:54 的 15 分钟 usage_logs 查询：

| 状态 | 条数 | 涉及账号数 | 原因 |
| --- | ---: | ---: | --- |
| 200 | 552 | 27 | 成功记录 |
| 429 | 2380 | 44 | Google RESOURCE_EXHAUSTED |
| 403 | 804 | 1 | 账号 320 年龄/Code Assist 资格验证失败 |
| 499 | 8 | 6 | 客户端取消 |
| 598 | 5 | 4 | 流式响应 unexpected EOF |
| 400 | 3 | 3 | 未知 requests 字段 / model turn 结尾 |

这是号池尝试日志口径，包含内部重试，不能与 new-api 最终请求条数直接相加。

账号 320 当时 enabled=true，窗口内 804 次 403、0 次成功。错误原文：

> Your current account is not eligible for Gemini Code Assist for individuals. To use Gemini Code Assist for individuals you must be 18 years old or older ... ensure you have verified your age ...

**已执行：** 22:55:05 经 codex2api 管理 API 将账号 320 设置为 enabled=false，HTTP 200，数据库回读确认。未删除账号、未打印管理凭据。

**复查：** 22:55:15–22:59:27，账号 320 新增尝试为 0；Gemini 日志为 200=167、429=722、499=2、598=1，没有新增 403。止血消除了该账号的无效尝试，但没有消除 Google 429，不能宣称整体恢复。

## new-api 错误包装与流量

管理员日志可直接对应：

```text
admin_info.raw_upstream_error:
  status_code=429, 429 · Resource has been exhausted (e.g. check quota).
admin_info.upstream_error_code: upstream_429
public status_code: 503
public error_code: service_unavailable
```

因此这批 503 中确实有网关包装后的 Google 429，而非 Google 原始 503。历史设计文档中的分类修复不能当作已部署功能。

22:39 左右起的 15 分钟入口日志中，user 24 的 3.1-pro 是最大项：294 条成功、960 条错误；3.8 为 97/173。它是主要负载来源之一，但不能仅凭次数认定恶意重发。两池失败发生顺序、逻辑请求重试和内部尝试必须分开看。

## 基础设施与后续处理边界

- new-api 两实例 healthy；CPA/codex2api 容器无近期重启，OOMKilled=false，restart_count=0。
- VPS196 可用内存约 3.4 GB，磁盘使用率 73%；这不足以排除所有网络/性能问题，但没有容器崩溃证据。
- 后续应限制 CPA Gemini 路由的 provider 范围，防止同名模型落到不具备权限的 Cursor。
- 对 CPA 低额度账号区分“真归零”和“还有少量额度的备用账号”，先核实策略和实际恢复能力，不直接全量启用或关闭额度守护。
- 修复 codex2api 对 Antigravity 验证/资格 403 的自动隔离；本次只隔离 320，未部署代码修复。
- 修复 new-api 的 429 分类与下游退避，结合用户/模型公平准入和有限重试，防止压力集中到唯一可用池。
- 本次没有改动全局重试、模型映射、配额阈值或自动禁用设置，也没有发布二进制。

本次以实时生产错误日志、管理员原始错误及额度状态作为诊断证据；未向故障中的生产池追加批量复现请求。尚未完成跨层代码修复或整体恢复验收。

## 23:20–23:22 补查：大量停用账号不能被最近错误窗口遗漏

用户补充 codex2api 有 50 多个死号。全池查询确认：未删除的 Google 账号共 101 个，其中 48 个 disabled、53 个 enabled。先前“只有 320 一个账号”只适用于近期 403 的归属，不能据此描述全池健康。

- 48 个停用账号今天都没有成功记录：19 个今天出现认证 401，且在该次认证失败后没有成功；1 个是 320 的资格 403；28 个今天没有 Gemini 尝试日志，无法从生成日志判定具体失效原因。
- 47 个停用账号的 updated_at 集中在 22:48–22:49；320 为此次隔离的 22:55。updated_at 不是独立的禁用审计时间，不能据此断言是谁、通过什么操作停用。
- 53 个启用账号今天都曾成功，但不等于当前都还有足够额度。补查时最近 10 分钟只有 15 个账号贡献 385 条成功，34 个账号贡献 184 条 429。
- 最近 10 分钟没有 401/403；隔离的无效凭据不再参与当前失败，但剩余有效容量不足仍需处理。

应把“批量失去账号容量”纳入事故主因，不能仅用一个坏账号加限流概括。当前数据库证明 48 个停用，无法单凭现有日志证明这 48 个都永久封禁，亦不能否定用户对另外账号的外部检查结果。不得批量重新启用这批账号，也不能把 enabled 数量直接作为容量保证。
