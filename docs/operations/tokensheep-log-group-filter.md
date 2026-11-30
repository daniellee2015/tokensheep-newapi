# 使用日志分组名称筛选修复（2026-10-16）

问题：日志表格使用 formatGroupName 展示本地化名称，筛选框却直接提交输入文字；后端对 logs.group 原始字符串 key 精确匹配。因此输入 `GPT-Pro 稳定` 查不到 `GPT-Pro-Stable` 的日志。

最终行为：保留现有文本输入框。原始 key、当前语言或其他已支持语言的完整显示名，都可直接点击搜索或按 Enter 查询。提交前从当前可访问分组目录中解析唯一对应的原始 key；日志与统计使用相同 URL 参数。原始 key 优先，历史 key 继续透传，显示名有歧义时不随意选中某个分组。分组目录尚未返回时，带分组条件的搜索等待目录加载，避免错误提交译名。

管理员使用 /api/group/，个人视图使用 /api/user/self/groups；使用独立查询缓存，避免与用户等级列表混用。

## 发布

- 基础提交：842378d774295817c9cc0b2bc0e0ebde697685ba（包含刚上线的 Gemini 分组翻译）。
- 修复提交：ee1967ae88cc3cb323a55639b91da09bc71bf032。
- 分支：codex/log-group-filter。
- 镜像：tokensheep-newapi:20261016-ee1967a-log-group-filter。
- 版本：20261016-log-group-filter。
- blue/green 已逐台更新，/api/status 均返回本版本，Docker health 均为 healthy。
- 发布过程中将 TokenSheep 请求暂时导向未更新实例，再切到已验证实例；结束后 Caddyfile 已按字节恢复到发布前版本。
- 公网 free.tokensheep.fun 返回新版本；修复对应的公开 JS 文件 SHA-256 与本地构建一致，证据见 evidence/log-group-filter-public-asset-20261016.json。

## 验证范围

10 个新增回归用例覆盖原始 key、中文名、英文名、整体翻译名、语言切换后 Enter 提交、历史 key 和目录失败、管理员权限、手机抽屉、目录加载中提交，以及原始 key 与翻译名冲突时的优先级。

受影响测试和分组 i18n 测试共 38 项通过；typecheck、涉及文件 lint/format、生产前端构建和 Linux amd64 编译通过。

桌面、390×844 手机浏览器使用本地 API fixture 验证了直接输入翻译名并提交后的 URL key。截图位于 evidence/log-group-filter-desktop-20261016.png、evidence/log-group-filter-mobile-20261016.png。线上浏览器没有现存登录会话，未操作真实用户日志；线上核对覆盖双实例健康、公开版本和发布 JS 的哈希。

## 备份

- 项目内：.private/production-config/2026-10-16-log-group-filter/
- 项目外：/Users/danlio/.config/tokensheep/production-backups/2026-10-16-log-group-filter/
- 服务器：/data/new-api/backups/log-group-filter-20261016/
- 发布文件和脚本：/data/new-api/releases/log-group-filter-ee1967a/

本地快照包含生产配置前后文件、修复补丁、两个源码文件和构建摘要。当前生产基础提交尚有独立于 main 的发布修改；后续发布应包含上述修复提交，避免旧 main 构建覆盖本次修复。
