# 使用日志相对日期筛选修复（2026-10-16）

后续已复现实际浏览器的八小时时差并发布设备时间修复，详见 [设备时间偏差排查](tokensheep-device-local-time.md)。该显示问题与本页的相对日期状态问题分开记录。

## 原因与修复范围

上一版修复了日期选择后不提交、重置禁用和数据不刷新的问题，但仍把“今天”和“重置”保存为固定的 `startTime` / `endTime`。同一 URL 次日重新打开时，仍然查询前一天。

本次通过真实日志表、TanStack Router 和 QueryClient 集成测试稳定复现：16 日点击 Today 或 Reset，保存生成的 URL，17 日重新打开，日期框和 API 请求仍停在 16 日。新增用例在修复前失败，修复后通过。

本次只调整时间筛选的保存与解析方式：

- “今天”保存为 `timeRange=today`；7 天、本周、30 天、本月也保存相对范围。
- 加载页面和提交查询时，按设备本地日期重新解析相对范围。
- 重置清空其他筛选、回到第一页，并刷新列表和统计；连续重置仍有效。
- 手动确认的历史日期和旧的固定日期 URL 保持指定范围。
- 普通和任务日志 API 保持秒，绘图日志 API 保持毫秒。

日志时间显示函数 `web/src/lib/format.ts` 和 Day.js 全局配置未改；没有固定北京时间、强制 UTC 或加减八小时。用户最终选择的是设备本地时间，先前“统一北京时间”的短暂选择已被撤回。本次也撤回了排查阶段额外加入的时区提示。

## 已验证与未确认的边界

- 上海、洛杉矶、UTC 环境的日期与筛选回归通过，覆盖本地日界线、夏令时、跨日重开 Today / Reset URL、连续重置、手动历史日期及三类日志的时间戳单位。
- 最终源码的 UTC 日期/筛选测试 18 项通过；TypeScript、涉及文件 lint、差异检查、前端生产构建和 Linux amd64 Go 编译通过。
- 浏览器曾用本地模拟页面验证相对筛选与重载；该页面不是线上账户。含已撤回时区提示的临时截图已删除，不作为发布证据。
- 用户描述的“本地 14:55、页面 6 点”尚未稳定复现，不能把它直接归因于服务器时间，亦不宣称已单独确认修复。已停止要求用户执行 Console 诊断脚本。
- 线上没有可用的用户登录会话；发布后的验证针对实例健康、公开版本、实际前端资源哈希与 API 入口。

## 使用旧链接时

旧链接中的固定时间戳不会自动丢弃，以保留历史筛选的含义。新版点击一次“今天”或“重置”即可转为相对模式，也可直接使用：

[当天日志入口](https://free.tokensheep.fun/usage-logs/common?timeRange=today)

## 发布材料

- 修复提交：`3820739d456fced687bc2acfc0e8780eabbc90db`
- 分支：`codex/log-time-range-reset`（已推送）
- 版本：`20261016-log-relative-dates`
- 镜像：`tokensheep-newapi:20261016-3820739-log-relative-dates`
- 上一镜像：`tokensheep-newapi:20261016-f5356ae-log-time-range-reset`
- 二进制 SHA-256：`a2cd38784f1d29b89e995bd2b91c4a85288a957756285814d7b012c1c1992f44`
- 已上线：blue / green 都返回本版本且为 healthy；生产 `.env`、Caddyfile 发布前后按字节一致。
- 公网版本与本地构建一致；新的筛选 JS SHA-256 校验一致；api / direct 的 `/v1/models` 无密钥请求均返回预期的 401。
- 发布证据：`evidence/log-relative-dates-public-20261016.json` 及私有备份中的 `verified.json`。

## 备份与恢复

- 项目内：`.private/production-config/2026-10-16-log-relative-dates/`
- 项目外：`/Users/danlio/.config/tokensheep/production-backups/2026-10-16-log-relative-dates/`
- 服务器：`/data/new-api/backups/log-relative-dates-20261016/`
- 发布文件：`/data/new-api/releases/log-relative-dates-3820739/`

备份包含源码、补丁、部署脚本、镜像与二进制校验值，以及发布前后的配置。九个变更文件已逐一同步回本地 tokensheep-newapi，覆盖前均确认与上一版一致，并保存原文件；无关本地修改保留。

回滚只切换应用镜像：先让流量走健康实例，再用上一镜像重建另一实例，确认健康和版本后交换流量并重建第二实例，最后恢复原 Caddyfile。不要回滚生产 `.env` 或数据库选项，以免恢复旧邮件、OAuth 或 Dashboard 配置。发布脚本自带失败回滚，并断言 `.env` 发布前后内容一致。
