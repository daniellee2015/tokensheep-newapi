# CPA 插件封装与运行逻辑核查

核查日期：2026-10-26，约 20:34–20:45，北京时间。此次为审计，没有修改生产配置、启停账号、重启服务或部署修复。

## 结论

插件封装已经部署，但不能认为旧 daemon 的行为和保护机制已完整迁移。已确认线上持续发生账号恢复 409、Gemini/第三方额度串组、失败健康状态被清空，以及部分控制参数未接入策略。其他自定义插件存在部署持久化和旧服务入口遗留，账号分组还存在无请求头身份时绕过拒绝策略的边界。

不能将这些问题统称为 Google 上游错误或 new-api 错误。已捕获的 409 是 CPA 内置 daemon 调用本机 Management API 产生的内部控制错误，不是用户模型请求的 HTTP 409。

## 版本和源码依据

线上容器为 `cli-proxy-api-green`，镜像 `cpa-login-hub:8fbcea060-arm64-overlay`。

| 重点插件 | 线上实际加载版本 | 核查方式 |
|---|---|---|
| daemon-controller | 0.2.6 | 实时状态、409 抓取、部署源码归档校验、原有测试和新增最小复现 |
| account-groups | 0.4.2 | 实时状态、部署存储位置、源码与原有测试、身份缺失最小复现 |
| proxy-manager | 0.3.0 | 实时解析/代理池状态、部署存储位置、源码与原有测试 |
| backend-ops | 0.2.0 | 实时服务列表、宿主机服务配置、源码与原有测试 |

CPA 共加载 9 个启用插件；另外 `context-guard` 配置为禁用且未注册。其他供应商和第三方插件仅核对加载清单，本次未完成它们的全功能代码审计。

源码基线使用 `/Users/danlio/Repositories/CLIProxyAPI-integration-012325`，HEAD `4fb46ac23`。不能用另一工作目录 `/Users/danlio/Repositories/CLIProxyAPI` 的旧 HEAD `d683d351d` 来断言 0.2.6 是否包含后续修复。

服务器部署归档 `/tmp/daemon-026-arm64.tgz` 中 daemon 的 `engine.go`、`config.go`、`policy.go`、`probe.go`、`main.go` 与上述 integration 工作目录逐文件 SHA-256 相同。线上 daemon 二进制 SHA-256：`d697e1ff5517097651b07a04982f170ce21b31a1c696adf2f981f4f515f04a39`。这里校验了留存部署源码与检查源码一致，没有声称重新构建得到完全相同的二进制。

## 之前实际修了什么

2026-10-22 03:46 的提交 `0828ed62e` 将 daemon 升为 0.2.6，修复：

1. 管理接口请求改为直接走 loopback，避免 `host.http.do` 把访问 127.0.0.1 的请求送进出站代理。
2. `apply` 返回失败时，不再将动作记为成功。

该提交没有修复额度组归类、启用请求与诊断元数据的接口契约、周期末清空错误、控制参数传递、配置存储和重启所有权。线上已经加载 0.2.6，因此本轮问题不能简单归因于“没有更新版本”。

## P1：账号自动恢复请求违反接口契约，409 持续发生

截至 20:35:07，当前保留的 `logs/green/main.log` 中匹配到 7,320 条 HTTP 409，全部为当天、全部来自：

```text
127.0.0.1 PATCH /v8/management/credentials/status
```

当前日志窗口第一条在 10:21:06，最后一条在 20:35:03。这是保留日志窗口的计数，不代表今天全量日志的最终计数。

对 CPA 网络命名空间的 loopback 做 45 秒被动观察，在 20:37:31 捕获一组真实失败交换，仅输出目标接口的非密钥字段，不保存原始流量或认证头：

```json
{
  "name": "antigravity-vidhyag868@gmail.com.json",
  "disabled": false,
  "expected_disabled": true,
  "daemon_problem": ""
}
```

返回：

```text
409 diagnostic publication cannot change credential status
```

原因：`daemon-controller/go/engine.go:503` 的 `ActionEnable` 同时修改开关并携带 `daemon_problem`。CPA `internal/api/handlers/management/auth_files_fields.go:92` 规定，携带诊断字段的请求只能更新诊断元数据，不能改变开关，空字符串也属于携带字段。因此这个恢复请求在账号确实为 disabled 时必然被拒绝。

这是具体捕获到的持续失败路径。没有捕获全部 7,320 条响应体，不能把每一条都断言为同一错误正文；代码、实时样本和确定性接口契约复现均支持这条主要根因。

修复方向：恢复应遵循现有接口契约，分开清理诊断和启用，检查每步响应及状态；冲突时刷新状态并退避。不能取消核心接口的并发/诊断保护来掩盖问题。

## P1：Gemini 与 Claude/GPT 额度被合并，导致误关号

详见同日 `20261026-cpa-bakt-daemon-quota-misclassification.md`。`probe.go:71` 将非 Gemini ID 的 weekly/5h 桶按时间窗口回退成 Gemini 桶，`parseQuota` 又取同名桶最小值。

实测 bakt 的 Gemini 周额度为 89.334446%、5h 为 98.178166%，Claude/GPT 周额度为 0。插件最终记录 Gemini 周额度为 0，并触发 `quota_low`。同一解析逻辑仍存在于本轮核对的 0.2.6 部署源码中。

## P1：面板显示健康掩盖操作失败

`engine.go:391` 在执行失败后调用 `recordError`，但同一轮末尾 `engine.go:401` 无条件将 `lastErr` 清空。

线上在持续出现上述 409 时，`/daemon-controller/status` 仍返回 `health=ok`。离线复现一个恢复操作返回 409 的完整 Cycle，最终确实得到 `health="ok", error=""`。所以“面板绿色”不能证明账号恢复正常。

## P1/P2：部分管理参数只显示和保存，没有传进策略

`config.go:69` 的 `Settings.policyConfig()` 遗漏了以下映射：

| 参数 | 设置后期望 | 最小复现的实际行为 |
|---|---|---|
| `disable_on_low_quota=false` | 不因低额度关闭 | 仍生成 `disable / quota_low` |
| `close_on_problem=false` | 不自动关闭问题账号 | 仍生成 `disable / account_disabled` |
| `dead_confirmations=7` | 第 7 次才关闭 | 仍在第 3 次关闭，映射写死为 3 |
| `cool_default_sec=25` | 默认冷却 25 秒 | 策略仍使用 10 秒 |
| `cool_max_sec=50` | 冷却不超过 50 秒 | 100 秒的重试提示仍得到 100 秒冷却 |

这些是更改参数后的离线验证，未在生产修改这些开关。线上当前多数值恰好等于默认值，不能因此证明参数接线正确。

另外：

- `concurrency=4` 实际只限制每轮最多选择 `4×4=16` 个账号。`engine.go:376` 仍顺序调用 `probe`，未实现宣称的并行探测；`probes_in_flight` 记录的是本轮选中数，不是真实时刻并发数。
- 原生管理器 `ConfigFields` 声明 `providers` 是逗号分隔字符串，解析器却要求 `[]string`；`providers: antigravity` 的最小输入直接触发 YAML 类型错误。插件自己的 checkbox 面板发送数组，不受同一输入形式影响。

## P1/P2：配置和运行状态没有完整持久化

daemon 有两个配置写入入口：宿主插件管理器写 `config.yaml`，插件面板写 `daemon-controller.json`。启动/重配置时宿主配置再覆盖 JSON 读入值，因此面板保存不等于宿主重载后仍采用该值。

离线复现：面板保存 `poll_sec=77`，重建 Engine 后加载宿主 `poll_sec=30`，实际恢复为 30。JSON 合并逻辑 `config.go:204` 使用布尔 OR，还会把显式保存的 false 改回 true。

线上 Docker 检查确认：

```text
A /CLIProxyAPI/daemon-controller.json
A /CLIProxyAPI/account-groups.json
```

两者都位于容器可写层，不在挂载目录中。重启同一个容器保留可写层；重新创建/替换容器会丢失这些文件，不能混淆这两种操作。

Proxy Manager 当前存储路径也为未挂载的 `/CLIProxyAPI/proxy-manager.json`，但文件尚不存在：当前代理池为空、应用账本为空，153 个凭证全部继承 CPA 原生代理。未来在该默认路径创建代理池/绑定后，同样面临重建丢失风险；此次不是它在自动给 Ultra 账号切代理。

daemon 的账号所有权、探测历史和最近动作仅在内存中，未沿用 Python daemon 的持久化状态。插件 README 已披露这个限制，但它会影响重启后区分人工停用和自动停用、以及后续自动恢复，因此不能说行为已经等价迁移。

## P1/P2：Backend Ops 仍控制旧 daemon，旧服务仍设为开机启用

线上 `backend-ops/services` 将 `cpa-daemon-v4.service` 显示为“额度 daemon / down / inactive”，并提供 start、stop、restart。实际负责额度控制的是 CPA 内置 daemon-controller，独立 Python daemon 已停用。

宿主 `/usr/local/bin/ops-agent.sh` 仍注册旧服务。`systemctl show` 实测 `LoadState=loaded, ActiveState=inactive, UnitFileState=enabled`：旧服务并未取消开机启用，机器重启存在重新启动旧控制器的风险。面板入口也容易误导操作员手动启动第二套控制器。应显示插件实际状态，并将旧服务明确标为已迁移/不可从正常控制入口启动，完成旧服务启动项的迁移清理。本轮没有点击或调用这些动作。

## P1 风险：账号分组无法约束缺少请求头身份的路径

`account-groups/go/pick.go:271` 只从请求头提取 Key，提取不到就直接返回 `Handled=false`，甚至不检查 `unbound=deny`。

CPA 核心认证接受 `?key=` 和 `?auth_token=`；插件源码也明确承认查询参数身份不在其使用的请求头里。对插件调度入口做离线复现，`unbound=deny`、无 Header 身份时仍返回无错误且 `Handled=false`，交还全池调度，拒绝策略没有执行。

线上目前只有空分组 `333`，0 个 Key 绑定，不能称为已经发生用户跨组调用。这个缺陷是启用分组隔离前需要补齐的边界；应使用宿主已认证的身份，而不是让插件重新猜测请求头。

## 其他代码风险，尚未按生产故障认定

- daemon 热重载替换 `e.stop`，旧 goroutine 却读取可变的 `e.stop` 字段，且不等待旧 Cycle 结束；手动 refresh 也可同时进入 Cycle。策略 map 的读写未统一加锁，存在多个循环和数据竞争风险。本轮未在生产触发或执行重载压力测试。
- Proxy Manager 直接读取完整 auth JSON、修改 `proxy_url` 后原子替换文件；它的预期值检查只比较 proxy 字段，没有与宿主 token 刷新/状态写入共享事务锁。原子 rename 防半文件，不等于防止并发完整文件覆盖。本轮代理池为空，未观察到该路径造成实际覆盖。

## 验证结果及复现材料

在 integration 源码上分别运行 `GOWORK=off go test ./...`：daemon-controller、account-groups、proxy-manager、backend-ops 原有测试均通过。这说明现有测试没有覆盖上述行为，不代表行为正确。

另在临时副本补充 7 个有明确期望的审计用例：daemon 6 个、account-groups 1 个，全部在当前实现上失败，分别证明额度分组、控制参数、字段类型、恢复契约、错误健康状态、配置重载、无身份拒绝策略的问题。

- daemon 副本：`/tmp/cpa-plugin-audit-20261026/daemon`，执行 `GOWORK=off go test -run TestAudit -v .`。
- account-groups 副本：`/tmp/cpa-plugin-audit-20261026/account-groups`，同一命令。
- 复现测试副本作为文本留存于本目录的 `evidence/20261026-cpa-plugin-audit/`，未作为生产 Go 包加入项目。

这些用例预期当前版本失败，是审计证据，不是已修复后的回归测试通过记录。没有发布修复、修改代理或启停账号。

## 修复顺序

1. 修正 daemon 额度分组、恢复请求契约、失败可观测性与重试；保留人工停用保护，重新核对自动停用账号的真实额度。
2. 接通所有策略参数；统一配置写入口与挂载路径；持久化自动停用所有权；串行化调度循环和热重载退出。
3. 更新 Backend Ops 的服务清单，移除旧控制器误启动入口。
4. 在真正使用账号分组/代理池前，修正已认证身份传递、持久化路径和凭证字段更新接口。
5. 用真实接口契约和重启/重载场景验收；不能只以面板可打开、插件已加载、既有单元测试通过作为交付标准。
