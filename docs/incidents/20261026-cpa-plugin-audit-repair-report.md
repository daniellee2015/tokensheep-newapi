# CPA 四个自定义插件：完整逻辑审计与修复报告

> 后续进展：daemon 0.2.7 已于同日单独上线，见[发布记录](20261026-daemon-027-release.md)；其他插件未上线。随后[联合设计复审](20261026-routing-groups-proxy-design-review.md)又确认了尚待调整的关联设计问题。本文保留原实现审计阶段的记录，不代表整套产品设计已验收完成。

核查日期：2026-10-26，北京时间。代码修复基线：`4fb46ac23`。
修复分支：`codex/plugin-audit-fixes`。
修复工作树：`/Users/danlio/Repositories/CLIProxyAPI-plugin-audit-fixes`。

## 结论与交付状态

这次问题确实涉及插件实现和 CPA 宿主边界，不能归因于 Google 上游或者 new-api。
DS 的插件封装完成了面板和基本调用链，但额度归类、账号恢复、参数接线、持久化、分组隔离、并发写入和运维命令执行存在实际缺陷。

本轮已经按审计结果修改实现，并通过回归测试、竞态测试和编译检查。没有替换生产二进制、调整线上账号开关、重启容器或禁用线上 systemd 服务。因此“代码修复完成”不等于“线上已经生效”。

范围是 `daemon-controller`、`account-groups`、`proxy-manager`、`backend-ops`，以及它们依赖的宿主身份传递、调度、凭证持久化和部署脚本。Lamplighter、Login Hub 等第三方插件不包含在此次四插件全逻辑审计范围内。

## 审计依据

- 起点提交：`c3c8072880932e3bb60b31b8f0ece97b83c501f4`；审计当前实现：`4fb46ac23`。
- 使用各插件 README、Account Groups 的 `PANEL_SPEC_CN.md`、原 Python daemon 约定和 CPA Management API 的真实接口契约核对实现。
- 线上证据来自此前只读调查，详见 new-api 项目内 `20261026-cpa-plugin-decoupling-audit.md` 和 `20261026-cpa-bakt-daemon-quota-misclassification.md`。本轮没有重新宣称它们是当前实时状态。
- 保留日志窗口曾有 **7,320 条本机 credentials/status PATCH 409**；被动捕获的具体响应为 `diagnostic publication cannot change credential status`。没有采集全部 7,320 条响应体，因此不把每条正文都认定为相同。
- bakt 的真实 Gemini 周额度约 **89.33%**、5 小时额度约 **98.18%**，第三方周额度为 0；旧解析器把第三方桶并入 Gemini 后取最小值，解释了误关号。
- 原版四插件既有测试均通过；补充的原始审计用例中，daemon 6 项、分组 1 项失败，说明原测试缺少行为覆盖。修复阶段又增加了权限、并发、迁移和命令重放等回归。

## Daemon Controller：发现、修复与证据

| 编号 | 严重度 | 原问题 | 修复与验证 |
| --- | --- | --- | --- |
| D-01 | P1 | 按 weekly/5h 窗口回退，将第三方 3p 额度并入 Gemini | 只识别明确的 `gemini-weekly` / `gemini-5h`；使用 bakt 同形数据断言 Gemini 周额度保持 0.89334446；拒绝 null、NaN、Inf 等非法额度 |
| D-02 | P1 | 恢复请求同时改变 disabled 和携带 daemon_problem，确定性触发 409 | 在 disabled=true 时单独清理诊断，再纯状态 CAS 启用；校验 HTTP 状态和返回的 disabled；不放松宿主诊断保护 |
| D-03 | P1 | Cycle 末尾清空失败，面板仍健康 | 失败保留在周期和账号动作状态中，退避等待期间也保持 degraded；成功或明确状态协调后才清除 |
| D-04 | P1 | 关闭规则、确认次数、冷却参数未接策略 | 完整接入 `close_on_problem`、`disable_on_low_quota`、`dead_confirmations`、冷却默认/上限；关闭问题自动停用后，refresh 分支也不再绕过开关 |
| D-05 | P2 | concurrency 只限制选中批次，实际串行且统计不真实 | 有界 worker 并行探测；统计正在执行数量；按到期顺序处理全部到期账号，不再按名字截断固定批次 |
| D-06 | P1 | 面板 JSON 与宿主 YAML 双重配置，false 被 OR 恢复成 true | 托管面板写回宿主同一配置接口，先持久化再应用；独立模式 JSON 保留 false，原子写入；原生 providers 支持声明的字符串形式 |
| D-07 | P1 | 重启丢失自动停用归属，无法安全自动恢复 | 私有、原子持久化自动停用归属；以 auth_index 匹配；重启后必须重新取得额度证据；未知停用仍按人工停用处理 |
| D-08 | P1 | 热重载读可变 stop 通道、手动 refresh 并发写 map | 捕获独立 context/done；等待旧循环退出；Cycle 单飞；探测使用独立账号副本，面板读稳定深拷贝；竞态测试通过 |
| D-09 | P1 | 直接使用旧 token 和全局出站代理，忽略账号代理/刷新 | 通过管理 `api-call`、`auth_index`、`Bearer $TOKEN$` 请求额度和访问检查；复用宿主刷新及账号代理；管理接口 403 不再当成 Google 账号限制 |
| D-10 | P2 | 首次失败未按退避执行，旧额度可能再次关闭人工恢复账号 | 第一次失败也尊重 NextProbe；外部开关变化清空旧证据；过期/失败/不完整额度不用于停用；不完整额度短期重试 |
| D-11 | P2 | 冷却重复发布、失败后被同步丢失、诊断失败缺少重试 | 比较已发布状态，保留待发布冷却，支持 Retry-After；发布失败退避；确认停用后失败的诊断单独重试；近期低额度不覆盖冷却，但明确账号限制仍优先 |
| D-12 | P1/P2 | 部署覆盖 settings、错误密钥路径、旧版本并存 | 保留宿主设置、备份旧 JSON、归档旧库到扫描目录外、校验目标平台和唯一容器；明确 key 文件必须是明文管理密钥而非 bcrypt 哈希 |

主要实现：`examples/plugin/daemon-controller/go/{engine,policy,probe,config,state}.go`。
关键回归：同目录 `audit_regression_test.go`、`patch_test.go`，以及保留的策略测试。

## Standards：存储、并发与运维实现审计

完整独立报告：[plugin-standards-audit.md](/Users/danlio/Repositories/CLIProxyAPI-plugin-audit-fixes/docs/audits/plugin-standards-audit.md)。保留此审计维度，不和功能符合性发现合并计数。

最严重的两类问题是：代理插件覆盖并发 token/状态更新，以及 Backend Ops 在 agent 重启后重复执行旧命令。

| 组件 | 修复后的可观察行为 |
| --- | --- |
| Proxy Manager 凭证写入 | 新增 `host.auth.patch_proxy`；在凭证修改锁和 FileTokenStore 文件锁内只修改 proxy_url，并比较原值及字段是否存在；不支持原子能力的宿主/存储明确拒绝 |
| Proxy Manager 回滚 | 先写持久化 journal 再改代理；不确定结果保留 pending；显式空值与字段不存在分别回滚，不因账本写失败丢失原值 |
| Proxy Manager 配置/探测 | 负参数被拒绝；无效 reload 保留现有状态；旧探测结果不能停用已改 URL 的代理；关闭插件停止定时探测；缺失分组数据时不悄悄移除代理约束 |
| Proxy Manager 持久化 | 默认 `plugins/data/`；旧数据迁移不覆盖现有目标；组文件默认路径与 account-groups 对齐 |
| Backend Ops 命令 | 进程锁和跨进程锁、未确认命令保护、过期时间、执行前落盘领取记录、agent 单实例；重启不能重放旧 stop/restart/update |
| Backend Ops 配置 | 唯一临时文件、fsync、原子替换、0600 配置及备份；部署保留明确的 allow_actions=false |
| Backend Ops 旧服务 | 旧 Python daemon 不再作为常规 start/stop/restart 入口；显示 daemon-controller 由 CPA 管理，不用容器存活来冒充插件健康 |
| 部署 | 显式平台、拒绝错误本机构建、旧库归档、明确/唯一容器选择、保留旧容器数据 |

## Spec：分组行为与身份/调度边界审计

完整独立报告：[plugin-spec-audit.md](/Users/danlio/Repositories/CLIProxyAPI-plugin-audit-fixes/docs/audits/plugin-spec-audit.md)。共记录 AG-1 至 AG-8 八项发现。

最严重的问题是分组限制能因请求模型检查缺失、身份混淆或者调度失败后的普通选号而被绕过。

| 编号 | 修复后的可观察行为 |
| --- | --- |
| AG-1 | 每次请求都检查成员 allowed_models，不能用“模型列表存在交集”代替请求模型权限；预览同样过滤 |
| AG-2 | 宿主传递实际认证通过的 Key 指纹；插件不重新信任 Bearer；query Key 和 header Key 一致；空身份执行 unbound/default 策略，旧宿主明确拒绝 |
| AG-3 | 默认组文件移入持久挂载；旧数据保留迁移；损坏数据初始化失败；已有目标不覆盖 |
| AG-4 | scheduler panic、熔断、非法决策返回错误，不退回无限制号池；显式正常 Handled=false 仍可按设计透传 |
| AG-5 | HOME 与活动/必需 scheduler 同时启用明确报配置冲突，防止 HOME 绕过隔离 |
| AG-6 | account-groups 未初始化不能返回 unhandled 放行 |
| AG-7 | 通用 required-scheduler 可将分组调度设为必需；缺库、禁用、加载失败时拒绝请求，其他 scheduler 不能替代 |
| AG-8 | 部署验证平台、容器、版本归档及旧数据迁移；5 项离线脚本集成测试通过 |

宿主没有硬编码 account-groups 业务逻辑；新增通用调度要求和可信身份/原子字段更新接口，插件通过明确契约调用。

## 验证记录

均在本地修复工作树运行；不消耗生产模型推理额度。

| 检查 | 结果 |
| --- | --- |
| 四插件各自完整 `GOWORK=off go test ./...` / `go test -race ./...` | 通过，包含新增的确定性行为回归 |
| 四插件各自 `go vet ./...` | 通过 |
| 宿主 `internal/config`、`internal/pluginhost`、`sdk/cliproxy/auth`、`sdk/auth`、`sdk/api/handlers`、`sdk/pluginapi` 相关测试 | 通过 |
| 宿主代理 CAS / host callback 集成的定向 race 测试 | 通过 |
| 宿主相关包 vet | 通过 |
| `go build -o <temporary-path> ./cmd/server` | 通过 |
| 四插件本机 `go build -buildmode=c-shared` | 通过，目标 darwin/amd64；不是 Linux 上线产物 |
| `python3 scripts/tests/deploy_account_groups_test.py` | 5 项通过 |
| `bash scripts/tests/ops-agent-test.sh` | 命令重放、过期和旧服务拒绝等回归通过 |
| shell 语法、部署 dry-run、`git diff --check` | 通过 |

原始失败证据仍保留在 new-api 的 `docs/incidents/evidence/20261026-cpa-plugin-audit/`；修复后测试在 CPA 对应包中，不把旧失败证据冒充新的通过结果。

## 上线与迁移要求

候选版本：daemon-controller **0.2.7**、account-groups **0.4.3**、proxy-manager **0.3.1**、backend-ops **0.2.1**。

1. 需要将修复后的 CPA 宿主与四插件作为配套版本发布。Account Groups 依赖新的可信身份，Proxy Manager 依赖原子代理更新；只换插件、不换宿主会明确拒绝相关操作。
2. 启用分组隔离时，应设置 `plugins.required-scheduler: account-groups`。没有配置这个新字段且没有 scheduler 加载的旧配置，仍保留原生调度行为。HOME 不能和这个调度要求同时启用。
3. 保留宿主 YAML 的现有参数。确认 `plugins/` 挂载持久化；容器重建前把旧组文件/代理文件迁移出来。自定义绝对路径需另行确认挂载。
4. 新状态文件不会自动接管旧 daemon 遗留的所有 disabled 账号。对疑似误停用账号应核对额度和人工操作后逐个恢复；不能批量把历史人工停用当自动停用。
5. 验证新 daemon 完成健康 apply 周期之后，执行单独的 `scripts/retire-legacy-daemon.sh <host> <container>`。它检查替代版本、启用状态和周期结果后，才停用并取消旧 `cpa-daemon-v4.service` 的开机启动。本轮未执行。
6. `plugins-manifest.yaml` 仍保留旧的已暂存二进制版本和真实哈希，并注明新候选版本。没有把旧哈希改名冒充新构建。Linux 目标构建、哈希更新、发布和生产验收尚未执行。

## 保留的明确边界

- Python daemon 的 capacity rotation、target/desired 等逻辑未移植进本插件；不要同时运行两套控制器来补功能。插件仅声明支持 Antigravity 的 Gemini 两个额度桶。
- 所有权落盘前发生进程崩溃，可能使刚刚自动关闭的账号在重启后保守地保留为人工停用。这会牺牲自动恢复，不会无依据自动开号。auth_index 和开关快照并不是外部操作的完整审计日志，无法识别所有发生在两次观测之间的同值重复操作。
- 代理健康停用阻止新的应用；已经应用到凭证的代理不会因此自动切换或断流，需要操作员改变绑定并应用。没有声称实现透明代理故障转移。
- Ops-agent 防止同一命令因重启重复执行，但崩溃后可能只能报告“结果不确定”；不承诺外部副作用恰好成功一次。
- 本轮没有执行生产回放或 Linux 上线。线上 409 是否消失、bakt 是否恢复、旧服务是否已取消开机启动，必须在实际发布后分别验收。
