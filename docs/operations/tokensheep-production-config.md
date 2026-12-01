# TokenSheep 生产配置备份索引

最后核对：2026-10-16。此文件不包含密钥，可以提交到 Git。

## 本地备份

- 项目内：`.private/production-config/2026-10-15/README.md`
- 项目外独立副本：`/Users/danlio/.config/tokensheep/production-backups/2026-10-15/README.md`

包含线上数据库当前 SMTP / Google OIDC 配置、生产环境文件、Docker Compose 和验证码修复部署记录。两个副本内容已逐文件核对，完整性可用各目录的 `SHA256SUMS` 检查。目录权限 700、文件权限 600；项目内敏感目录已加入 `.gitignore`。

## 线上备份

服务器：`ssh vps22`，TokenSheep 目录：`/data/new-api`。

- Resend：`/data/new-api/backups/smtp-correct-account-20261015/smtp-options.json`
- Google：`/data/new-api/backups/oidc-correct-secret-20261015/oidc-options.json`
- 本次部署：`/data/new-api/backups/shared-verification-20261015/`

SMTP 和 Google OIDC 的配置以持久化数据库为实际来源。只恢复 `.env` 不足以恢复全部配置；操作步骤在私有备份目录的 README.md 中。备份仅用于 TokenSheep，不要混入 100b 配置。

验证码共享修复：提交 `5b3b39145`，PR #22 已合并。线上版本 `20261015-5b3b391`，双实例通过 Redis 共享验证码。

这些是日期快照，不会自动更新。配置变更后应重新备份到新的日期目录，并更新此索引。


## 2026-10-16 网络访问策略

网页大陆出口限制、CF API 线路及 direct 直连线路已部署。说明见 [域名访问策略](tokensheep-network-access.md)。本次快照分别保存于 `.private/production-config/2026-10-16-network/`、`/Users/danlio/.config/tokensheep/production-backups/2026-10-16-network/` 和服务器 `/data/new-api/backups/network-access-20261016/`，包含 DNS、WAF、Caddy 前后配置及跨地域实测结果。

## 2026-10-16 友好地区说明页与 API 信息

地区页面及 Caddy 配置、Cloudflare 规则变更前后快照、API 信息增加 direct 的前后值，另存于 `.private/production-config/2026-10-16-region-page/`、`/Users/danlio/.config/tokensheep/production-backups/2026-10-16-region-page/` 及服务器 `/data/new-api/backups/region-page-20261016/`。

当前大陆限制由 Caddy 基于可信 CF 来源和 CF-IPCountry 执行；CF 免费套餐的默认 CN Block 规则保留但禁用，避免覆盖自定义页面。恢复流程见该快照 README.md；不要将此前网络快照误认为最新状态。页面独立于蓝绿容器，切换应用镜像不会覆盖它。

地区页最新视觉版本另存于 `.private/production-config/2026-10-16-region-brand/`，项目外同名日期目录及服务器 `/data/new-api/backups/region-brand-20261016/` 各有一份。正式羊图标与字标、白灰蓝主题已上线；恢复页面时使用本快照 `region-unavailable.after.html`，网络策略仍使用上一快照。

地区页最新完整版本为 `2026-10-16-region-i18n/`：七种语言、动态地区与出口IP。项目内和项目外备份同名，服务器路径 `/data/new-api/backups/region-i18n-20261016/`。本版增加了仅用于地区拒绝页的 Caddy templates；恢复 HTML 时必须匹配本版 Caddyfile.after。原地区策略仍只限制CN，未扩大范围。

最新布局HTML为 `2026-10-16-region-layout/region-unavailable.after.html`（减少多余滚动、语言选择底部居中），项目内、独立目录、服务器 `/data/new-api/backups/region-layout-20261016/` 均已备份。Caddy仍采用region-i18n快照。

## 2026-10-16 使用日志分组筛选

原始分组 key 和七语言完整显示名均支持直接输入提交；修复提交 ee1967ae8，生产版本 20261016-log-group-filter，双实例已更新。发布和验证说明见 [日志分组筛选修复](tokensheep-log-group-filter.md)。配置前后、修复源码与补丁另存于项目内、项目外和服务器的 log-group-filter 快照目录。


## 2026-10-16 使用日志日期与重置修复

已发布 `f5356ae2e` / `20261016-log-time-range-reset`。修复日期选择未提交、仅有日期时重置被禁用及默认截止时间过早问题；蓝绿实例均健康，配置已保存三处。详见 [发布记录](tokensheep-log-time-range-reset.md)。截图中的八小时时区偏移尚未确认来源。
