# GPT 三分组说明与 i18n 更新

日期：2026-10-19（北京时间）。生产环境：VPS22 TokenSheep new-api，blue:3001 / green:3002。

## 最终中文文案

| 分组 key | 说明 |
| --- | --- |
| GPT-Sale | GPT 特价，高级模型降智，速度和稳定性随机。 |
| GPT-Pro | 偶尔降智，仅 gpt-6-astra 不降智。 |
| GPT-Pro-Stable | Pro Max 稳定高速不降智。gpt-6-astra、gpt-6-sol、gpt-6.1-sol 不降智。 |

本次只更新面向客户的说明；以上性能描述采用用户指定的产品文案，没有新增模型性能测评。分组原始 key、渠道配置、客户售价和访问权限均保留。

## 国际化

线上 UserUsableGroups 的值作为分组说明，前端既有 formatGroupDesc 会将说明传入 i18next 的 t()。三个值改为对应英文源文本，并在 en、zh、zh-TW、fr、ja、ru、vi 七种语言中各增加三条翻译。模型标识原样保留，语言切换使用既有响应式翻译逻辑。

动态说明已登记到 web/src/i18n/static-keys.ts。所有 locale 写入均通过 i18n-translate 技能要求的 add-missing-keys.mjs 完成，并执行 bun run i18n:sync。临时脚本已从源码目录移除，执行副本保存在私有备份中。

工作目录原有未提交修改保持原状；逐项核对七个 locale 原有键和值均未改变，只新增本次三个键。生产发布从当前线上提交 5e10768cc21926bc32cdeab76f0e1fa3a57a21fd 建立隔离分支 codex/gpt-group-descriptions，仅发布八个 i18n 文件的改动。

## 验证与发布

- 源码提交：de9fda198aeb586c2bbbe4046b0ec6e27e71bd66。
- 版本：20261019-gpt-group-descriptions。
- 镜像：tokensheep-newapi:20261019-de9fda198-gpt-group-descriptions。
- 现有分组 i18n 与价格页展示测试共 25 项通过；隔离发布目录与主目录类型检查通过，目标 TypeScript 文件 lint、格式检查通过。
- 真实 i18next 加 formatGroupDesc 验证 21 条说明，覆盖全部七种语言；模型名称没有被翻译或遗漏。
- 前端生产构建与 Linux amd64 二进制编译通过。
- 按蓝绿顺序更新两个实例，另一实例承接请求；两个实例健康检查和版本均通过，Caddy 路由恢复，生产环境文件逐字节保持原值。
- 管理 API 同步更新两个实例的 UserUsableGroups 后，数据库及两个实例运行时读回均一致。客户分组接口返回三个新说明，价格页接口返回新 GPT-Sale 说明。
- 对比发布前配置，全局 options 仅 UserUsableGroups 变化，内部仅三个目标分组值变化；其他说明、所有渠道静态配置、售价和分组权限均未变。
- 两实例实际返回的翻译 JS 与本地构建 SHA-256 一致，均含全部 21 条说明。公网版本、全部 21 条译文和 GPT-Sale 说明已验证；公网资源经过既有边缘品牌文字替换，按该既有规则校验后与源站资源完整一致。本次未修改品牌配置或源码署名。

生产翻译资源为 /static/js/index.8405973df9.js，SHA-256 为 25898d79b40268ad027c1098a336e74a367319697334ada0273f02e3d696e128。已打开的旧页面需要刷新以加载新前端资源。

## 备份和回滚

私有备份包含配置前后快照、发布脚本、二进制、补丁、locale 写入脚本、原有本地翻译快照和验证结果：

- 项目内：.private/production-config/2026-10-19-gpt-group-descriptions/。
- 项目外：/Users/danlio/.config/tokensheep/production-backups/2026-10-19-gpt-group-descriptions/。
- 服务器：/data/new-api/backups/gpt-group-descriptions-20261019/。
- 服务器发行目录：/data/new-api/releases/gpt-group-descriptions-20261019/。

目录权限 700、文件权限 600。配置快照可能包含生产密钥，不提交到版本库。

回滚时应先从 options-before 提取三个原说明值，通过管理 API 逐项合并回当前 UserUsableGroups，保留之后其他配置变化；然后按蓝绿顺序恢复镜像 tokensheep-newapi:20261017-5e10768-log-group-multiselect。不要整体回写生产数据库、环境文件或所有 options。回滚后核对两实例、Caddy 路由和公网资源。
