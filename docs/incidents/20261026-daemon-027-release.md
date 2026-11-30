# Daemon Controller 0.2.7 单独上线记录

日期：2026-10-26，北京时间。对象：vps196，`cli-proxy-api-green`。

## 发布结果

- 已从 0.2.6 更新为 **0.2.7**，启用自动执行（enabled=true、apply=true）。
- 通过插件管理接口停用旧实例、切换库文件、重新加载；**没有重启 CPA 容器**。
- CPA 主程序仍为原镜像 `cpa-login-hub:8fbcea060-arm64-overlay`；其他插件路径、版本、启用状态逐项对比未变。没有发布 account-groups / proxy-manager / backend-ops 的候选改动。
- 旧 `cpa-daemon-v4.service` 为 **inactive / disabled**，取消了开机启动。
- 发布后观察窗口中，账号状态管理 PATCH **11 次均为 200，409 为 0**。此计数限于部署开始后的保留日志增量，不是全天错误计数。

## 账号恢复与额度

停止旧循环前保存运行状态，并与宿主凭证名、auth_index、disabled 状态匹配，只迁移旧 daemon 明确拥有的 **26 个自动停用账号**。

新版本先以 dry-run 执行真实探测：bakt 的 Gemini 周额度为 **88.581246%**，5 小时额度 **94.77954%**，第三方零额度没有进入 Gemini 额度桶。旧版本同一账号被记录成 Gemini 周额度 0。

随后启用 apply。新 daemon 已按真实探测结果自动恢复 **5 个账号**，包括 `bakt.uctu2560@gmail.com`。观察期末，bakt 为 `disabled=false / active`，自动停用归属由 true 转为 false。其额度会随实际调用变化，报告数字是探测时刻的快照。

没有批量开启历史人工停用账号；尚不满足恢复条件的自动停用账号保留归属和后续重试。

## 健康状态说明

新面板保留 `degraded`，因为池中仍有已有的账号问题：128 个 `account_disabled`、9 个 `auth_refresh_failed`、2 个 `restricted_age`、1 个 `validation_required`，另有 1 个缺少有效 Gemini 额度桶。

这些是本次真实探测的账号错误分类，不等于发布失败。管理状态更新、配置持久化和额度接口调用基础链路没有观测到新的操作错误；原来会把这些失败清空显示绿色的问题已修复。旧服务退役检查显式允许上述已知账号级错误，但仍拒绝未识别错误、状态 PATCH 失败、配置/所有权读写失败和不新鲜的运行状态。

## 构建与验证

- 在 vps196 使用原生 Linux arm64 `golang:1.26-bookworm` 构建。
- `go test -race -timeout 90s ./...`、`go vet ./...`、c-shared 构建通过。
- 用与生产相同镜像创建隔离容器：无生产凭证、无网络、只加载候选 daemon。注册版本、管理接口、dry-run 周期和状态持久化正常；验证容器已删除。
- 生产先暂停旧循环，确认周期计数稳定，导出归属；再停用旧插件、安装新库、dry-run 核对真实额度、开启 apply。
- 本地补充 `plugin.quiesce` 生命周期处理，验证后续热更新可以等待本实例退出，避免留下后台循环；本地竞态测试与服务端编译通过。

发布文件：`/data/cli-proxy-api/plugins/linux/arm64/daemon-controller-v0.2.7.so`

SHA-256：`83d80ec8ef4212b5960e2278b248eb3d638332f7420c0271defc82001a249ca3`

本地副本与远端哈希一致。`plugins-manifest.yaml` 只更新 daemon 的 arm64 发布记录；amd64 仍保留旧 0.2.6 的实际文件名与哈希，没有声称同时升级 vps219。

## 持久化与回退材料

生产归属文件：`/data/cli-proxy-api/plugins/data/daemon-controller/state.json`，容器内位于持久挂载目录，权限 0600。

发布目录：`/data/cli-proxy-api/plugin-releases/daemon-controller-0.2.7-20261026/`。

该目录权限 0700，保留：源码归档、构建产物、旧库、原始配置备份、旧状态快照、迁移后的归属、dry-run 及发布验证结果。备份配置可能含敏感值，仅保留在服务器私有目录。

回退时应先暂停当前 daemon，按备份配置和旧库恢复插件，再验证运行状态。已恢复账号的当前状态与旧状态不同，不能盲目把旧账号文件或旧归属快照覆盖回去。不要同时启动旧 Python daemon。

此次只取消旧服务自动启动，未发布 Backend Ops 的新面板。因此旧面板入口仍需要随关联插件重设计一起替换；不能从旧面板手工启动第二套控制器。
