# TokenSheep 域名访问策略

已于 2026-10-16 部署并验证。

| 域名 | Cloudflare 代理 | 中国大陆出口 | 用途 |
| --- | --- | --- | --- |
| free.tokensheep.fun | 开启 | 403 拒绝 | 网页、账号及管理入口，需中国大陆以外出口 |
| api.tokensheep.fun | 开启 | 允许 | Cloudflare API 线路 |
| direct.tokensheep.fun | 关闭，仅 DNS | 允许 | 直连 API 线路 |

OpenAI 兼容 Base URL 分别为 `https://api.tokensheep.fun/v1`、`https://direct.tokensheep.fun/v1`，仍使用原有 API 密钥。

## 实现

地区条件：

```text
(http.host eq "free.tokensheep.fun" and ip.src.country eq "CN")
```

2026-10-16 为提供友好的地区说明页，地区限制改由源站 Caddy 执行。Cloudflare 免费套餐不支持自定义 WAF Block 响应，因此原先新增的 CN Block 规则保留但禁用，避免它先返回默认的 “Sorry, you have been blocked”。原有另外四条规则保持原样，包括 api 域名的 WAF skip。

源站 Caddy 的网页处理链先校验连接来自 Cloudflare 官方 IPv4/IPv6 网段，再对 `CF-IPCountry: CN` 返回自包含的 HTML 页面与 403、`Cache-Control: no-store`。Cloudflare 的 IP Geolocation 必须保持开启。所有网页路径均在静态资源及应用代理之前校验，限制不依赖蓝绿应用容器。

页面源文件：[region-unavailable.html](assets/region-unavailable.html)。线上路径：`/etc/caddy/tokensheep/region-unavailable.html`，对应配置在 `/etc/caddy/Caddyfile` 的 `newapi_common` 中。非 Cloudflare 连接继续拒绝，不能凭客户端伪造的国家头放行。

API 域名独立处理，仅开放既有 API 路由；direct 不提供登录页及管理接口，转发客户端 IP 时不信任外部提供的 Cloudflare 头。

## API 信息和延迟检测

2026-10-16 按最新展示要求，生产数据库的 `console_setting.api_info` 已移除 `https://direct.tokensheep.fun` 条目。控制台「API 信息」仅展示主线路 `api.tokensheep.fun` 和控制台入口 `free.tokensheep.fun`；direct 的地址、说明与延迟检测入口均不向用户展示。配置通过 Redis 广播到蓝绿两个实例，无需重新发布前端。

direct 保留 DNS-only 解析及既有 API 路由，仍可使用原有 API Key。隐藏展示不影响接口服务。恢复历史网络或地区页备份时，API 信息应采用下方最新隐藏配置，避免旧快照重新公开 direct。

## 地区说明文案

> 当前地区暂不提供服务
>
> TokenSheep 网站暂不在您当前所在的地区提供服务。请在可使用的地区访问。
>
> 如果您已位于可使用地区，请检查当前网络的出口地区后重试。

支持七种界面语言及“重新检查访问”链接；未启用 JavaScript 时保留中英文说明。文案参考官方地区可用性说明，并非复制其当前拦截界面：

- [OpenAI 官方错误码](https://developers.openai.com/api/docs/guides/error-codes)：`403 - Country, region, or territory not supported`。
- [Claude 官方地区支持说明](https://support.claude.com/en/articles/8116515-where-is-the-claude-api-supported)：服务在指定地区提供。
- [Cloudflare 自定义响应限制](https://developers.cloudflare.com/waf/custom-rules/create-dashboard/#configure-a-custom-response-for-blocked-requests)：Pro 及以上、正文最多 2 KB。

## 实测结果

修改前，国内三点访问网页均返回 200。修改后：

- 北京、上海、深圳：网页 403；两条 API 的 `/v1/models` 均返回 401，表示可达并要求 API 密钥。
- Cloudflare API 响应带 CF-Ray；直连 API 不带 CF-Ray。
- 美国 Buffalo：网页 200。
- 强制解析网页域名到源站并伪造海外国家头：403。
- direct 的 `/sign-in` 和 `/api/status`：404；TLS 证书验证通过。

测试通过 Globalping 国内云服务节点完成，属于网络可达性与路由检查，没有进行付费模型调用，也不代表所有住宅运营商线路质量。

友好页面部署后的复测：北京、广州、上海网页均为 403，且包含完整的上述 HTML（Cloudflare 另在末尾附加检测及统计脚本）；美国 Buffalo 为 200。两条 API 线路各三个大陆节点均为 401（缺少密钥），api 带 CF-Ray、direct 不带。源站绕过仍为 403。证据位于 `evidence/region-page-*-20261016.json`；`region-page-preview-20261016.jpg` 是同一 HTML 的本地浏览器效果图。

TCPTest 重新点击快速测试后：大陆 148 个节点中 142 个 403、6 个超时、0 个 200。该站把 403 也显示为绿色，绿色不代表网站允许访问。结果和响应头截图见 `evidence/tcptest-free-20261016.*`。

## 备份

- 项目内私有目录：`.private/production-config/2026-10-16-network/`
- 项目外独立副本：`/Users/danlio/.config/tokensheep/production-backups/2026-10-16-network/`
- 服务器：`vps22:/data/new-api/backups/network-access-20261016/`

配置前后快照、原始测量数据、完整性校验与恢复步骤均保存在私有目录。含凭据的文件禁止提交 Git。修改这些策略时同步更新备份；网页限制仅根据出口 IP 国家判断。

最新 API 信息快照：项目 `.private/production-config/2026-10-16-dashboard-hide-direct/`、独立 `/Users/danlio/.config/tokensheep/production-backups/2026-10-16-dashboard-hide-direct/`、服务器 `/data/new-api/backups/dashboard-hide-direct-20261016-102635/`。其中 `api-info.after.json` 为当前展示配置，仅包含 api/free；它取代下列历史快照中的 `console_setting.api_info`，不取代 Caddy、DNS 或地区页面配置。

友好页面另存独立快照：项目内 `.private/production-config/2026-10-16-region-page/`，项目外 `/Users/danlio/.config/tokensheep/production-backups/2026-10-16-region-page/`，服务器 `vps22:/data/new-api/backups/region-page-20261016/`。其中包含 API 信息变更前后数据和恢复步骤。重建服务器时必须同时恢复 Caddyfile、HTML 文件及 Cloudflare 地理位置设置；只恢复应用容器不足以恢复访问策略。


## 同日视觉更新：与 New API 统一

当前地区页面改用正式的 `web/public/tokensheep-logo.svg`（与线上 logo 一致），采用 `web/src/styles/theme.css` 默认白底、灰色辅助文字、蓝色主按钮及1rem圆角。Logo内嵌进HTML，不请求受地区限制的图片路径。布局参照线上登录页。

新版效果图：`evidence/region-page-brand-20261016.jpg`。复测深圳、北京403且返回新样式与logo，美国Buffalo200；证据见 `evidence/region-brand-*-20261016.json`。Globalping正文限长，完整线上HTML另经SHA256与本地核对。

最新视觉快照：项目 `.private/production-config/2026-10-16-region-brand/`、独立 `/Users/danlio/.config/tokensheep/production-backups/2026-10-16-region-brand/`、服务器 `/data/new-api/backups/region-brand-20261016/`。恢复该目录的 `region-unavailable.after.html` 到线上页面路径；Caddy/WAF策略仍沿用之前地区页快照。


## 最新版本：多语言与请求地区/IP

地区页面现在采用 i18next，使用项目七种语言的翻译：简体中文、繁体中文、英文、法文、日文、俄文、越南文。先读取站点已有的 `i18nextLng` 偏好，再识别浏览器语言；用户可手动切换，选择会保存。语言与访问地区独立。文案不固定指向中国大陆，实际地域策略仍只限制 CN，未扩大范围。

当前地区和公网出口 IP 分别来自可信 Cloudflare 连接的 `CF-IPCountry`、`CF-Connecting-IP`。Caddy 仅在地区拒绝处理链对受控 HTML 执行 templates，分隔符为 `[[TS` / `TS]]`，输出经 HTML 转义；页面继续403和no-store。地区名按所选语言显示，无法判断时显示“无法识别”。不调用外部IP查询服务，内嵌logo、语言包及运行库。

页面源模板：`docs/operations/assets/region-unavailable.template.html`；行为：`web/scripts/region-page/client.js`；翻译：`web/src/i18n/locales/*.json`。按项目 i18n-translate 工作流修改翻译后，从 `web/` 运行 `bun scripts/build-region-page.mjs` 生成页面。执行 `node --test scripts/region-page/__tests__/i18n.test.mjs` 验证语言切换、持久化、语言区域码、语言与地区独立、缺少地区信息、禁止存储及无JS回退。

实测：北京、深圳403且动态地区/IP正常，Buffalo200，两条API大陆401可达，伪造海外国家头直连源站仍403。证据 `evidence/region-i18n-*-20261016.json`；`region-i18n-preview-20261016.jpg` 为本地效果图，使用文档示例IP `203.0.113.42`，线上显示访问者的实际出口IP。

最新完整快照：项目 `.private/production-config/2026-10-16-region-i18n/`、独立 `/Users/danlio/.config/tokensheep/production-backups/2026-10-16-region-i18n/`、服务器 `/data/new-api/backups/region-i18n-20261016/`。恢复时必须同时使用本快照的 Caddyfile.after 和 region-unavailable.after.html，旧 Caddy 配置不会处理地区/IP模板。恢复与回滚顺序详见私有 README.md。


## 最新布局：减少多余滚动、语言选择居中

独立地区页维持无公共Header结构；语言选择在底部居中，地球图标配当前语言。正文最大宽度480px，收紧纵向间距，保留完整内容及必要时的自然滚动。真实浏览器对七语言在1000×600、1000×520、360×640、390×844四尺寸的28种组合检查通过，无横向或纵向溢出；语言控件位于主体下方且水平居中。旧版1000×600视口文档高700px，新版600px。证据：evidence/region-layout-checks-20261016.json；新版效果图region-layout-preview-20261016.jpg使用文档示例IP。

最新HTML和模板快照：`.private/production-config/2026-10-16-region-layout/`，独立备份同名日期目录，服务器`/data/new-api/backups/region-layout-20261016/`。Caddy配置仍使用region-i18n版本，页面可单独原子替换。
