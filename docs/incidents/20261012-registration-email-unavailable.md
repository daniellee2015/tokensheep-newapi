# TokenSheep 注册验证码不可用排查（2026-10-12）

## 当前配置纠正（2026-10-15）

用户明确纠正：TokenSheep 原本使用 Resend 发信，Google 是独立的 OAuth 登录。10 月 12 日把 Gmail 当成原发信服务、改用 100b 账户和域名，均偏离了用户要求；下面那次恢复记录仅作为错误操作的历史保留，不应据其恢复旧设置。

已用用户提供的原 Resend 账户密钥核对：`tokensheep.fun` 域名为 `verified`，`sending=enabled`。此账户与之前仅含 `100b.best` 的账户不同；此次没有新建密钥。

- 线上 SMTP 已改为原 Resend 账户，发件地址使用此前创建过收件转发的 `hello@tokensheep.fun`。历史邮件列表未提供原发件地址记录，因此不声称已还原原有发件地址的每个字符。
- 使用 `smtp.resend.com:2587`，开启 STARTTLS，保持证书验证。正确账户密钥的 SMTP 认证、MAIL FROM、RCPT TO 均通过，随后 RSET，没有投递邮件。
- 数据库事务保存和读取比对通过，蓝绿实例均已读取正确的 TokenSheep 域名发信设置。
- 服务器 `.env` 副本及两处权限受限备份同步更新：`/data/new-api/backups/smtp-correct-account-20261015/`、`/data/newapi-backups/tokensheep-smtp/smtp-options-20261015.json`。现有镜像仍以数据库为启动配置来源，`.env` 副本不等于自动加载兜底。
- green、blue 已分别重启；重启后通过管理接口逐项读取比对，两个实例均保留正确的 `hello@tokensheep.fun` 发信配置。
- 上次误建的 `tokensheep-smtp-recovery-20261012` 密钥已从 100b Resend 账户撤销，并通过密钥列表确认不存在。只撤销本次任务误建的那一把，100b 应用原有密钥未改动；旧备份目录已写入过期标记。

Google OAuth 管理入口为 `https://console.cloud.google.com/auth/clients`（或 `https://console.cloud.google.com/apis/credentials`），回调地址为 `https://free.tokensheep.fun/oauth/oidc`。Resend 纠正阶段未改 Google 凭据，随后按用户新提供值更新 Secret，详见下一节。

### 同日 Google OAuth 凭据核对与更新

随后用户提供 Google 控制台截图和 Client ID/Secret，明确指出这些配置以前已提供。截图包含 `https://free.tokensheep.fun` 来源及 `https://free.tokensheep.fun/oauth/oidc` 回调；这些值与应用使用的值相符，不能继续要求用户重复配置回调。

- 线上数据库 Client ID 与用户此次提供值一致，Client Secret **不一致**。管理接口不返回 Secret，故没有把前端字段为空误判为数据库为空。
- 在生产服务器分别用旧值和用户提供值向 Google 令牌端点提交故意无效的授权码，两次均返回 `invalid_grant / Malformed auth code.`。这证明端点可达，但不能证明旧 Secret 已失效，也不能替代真实 OAuth 登录验收。
- 已按用户本次提供值更新 `oidc.client_secret`，数据库读取比对通过，并通过管理接口更新运行态及广播。正确的回调域名和端点无需改动。
- 旧值、当前完整 OIDC 设置分别保存于 `/data/new-api/backups/oidc-correct-secret-20261015/`，另有独立恢复副本 `/data/newapi-backups/tokensheep-oidc/oidc-options-20261015.json`，目录 0700、文件 0600。报告不记录 Secret。
- green、blue 已分别重启，两个实例的 OIDC 启用状态、Client ID、站点地址核对通过；重启后数据库完整设置与用户确认的备份一致。没有获取用户真实授权码，没有声称已完成端到端 Google 登录。

## 历史误恢复记录（2026-10-12，已于 10 月 15 日纠正）

已恢复线上 SMTP 配置，采用用户现有 Resend 账户的已验证域名 `100b.best`，发件地址 `tokensheep@100b.best`，服务器 `smtp.resend.com:2587`，启用 STARTTLS 和证书验证。原 Gmail 发信凭据尚未恢复，且该主机连接 Gmail 465/587 超时，因此此次是通过现有可用邮件服务恢复发信配置，并非找回原 Gmail 密码。

- 创建 TokenSheep 专用、仅允许该已验证域发信的 sending-access key，未复制 100b 应用的原发信密钥到 TokenSheep。
- 新密钥的 SMTP TLS 握手、认证、MAIL FROM 和 RCPT TO 均通过；随后 RSET，没有发送 DATA 或投递测试邮件。
- 9 项 SMTP 设置在 PostgreSQL 事务中保存并读取比对，通过现有管理接口同步运行时配置，蓝绿两个实例的非秘密配置读取比对均通过。
- 服务器 `/data/new-api/.env` 已保存同一配置副本，权限 0600。现有镜像尚不支持完整 SMTP 环境变量加载，故当前启动配置来源仍是数据库，不能把这个副本称为已经生效的自动环境变量兜底。
- 修改前配置和专用发信配置保存在 `/data/new-api/backups/smtp-recovery-20261012/`，目录权限 0700、秘密文件 0600。
- 已依次重启 green、blue，每次重启后通过管理接口读取 SMTP 配置并与保存值比对，两实例均通过。最终两个实例 `/api/status` 均成功，邮箱验证仍开启。
- 独立恢复副本已保存到 `/data/newapi-backups/tokensheep-smtp/smtp-options-20261012.json`（文件 0600、目录 0700），与应用部署目录分开。
- 服务器访问公开站点 `/api/status` 成功，注册、邮箱验证和 OIDC 均启用。本机直连公开域名有一次网络超时；服务器侧公开入口可达。未进行真实邮件送达或完整用户注册验收。

下文为恢复前排查过程；其中“未修改线上”“尚未恢复”等描述保留其当时语境，以本节最新状态为准。

## 已确认事实

- 生产 `new-api-blue`、`new-api-green` 的 `/api/status` 均返回 `register_enabled=true`、`password_register_enabled=true`、`email_verification=true`、`turnstile_check=true`。版本均为 `20261010-249ea99`。
- 应用连接 `station_internal` 网络内的 `postgres`（容器 `newapi-postgres`），数据库为 `newapi`。已核对网络别名，排除误查其他部署的同名数据库。
- 该数据库 `options` 表没有任何 `SMTP*` 配置行；两台应用容器也没有 `SMTP*` 环境变量。部署目录顶层的环境文件、Compose 文件未发现 SMTP 配置引用。
- 应用数据库账号拥有 `options` 的 SELECT、INSERT、UPDATE 权限。本次没有发现配置缺失由数据库权限导致的证据。
- 2026-10-12 11:13:34、11:13:37（北京时间）的验证码请求返回 HTTP 200，11:13:39、11:13:45 返回 HTTP 429。200 响应体没有保存在请求日志中，不能据此认定发信成功，也不能确定这两次请求具体失败于 SMTP 还是 Turnstile。
- 429 的文案与截图一致，来自验证码接口的同一 IP 30 秒内最多 2 次限制。请求日志记录了真实客户端 IP，未见所有用户共用代理 IP 的证据。

## 复现与网络检查

临时 Go 程序调用真实 `common.SendEmail`，先断言 SMTP server/account/from/token 均为空，再尝试构造验证邮件。结果：

```text
REPRODUCED: verification email cannot be sent with production-equivalent empty SMTP settings: invalid SMTP account
exit status 1
```

该路径在建立网络连接前返回，没有实际发送邮件。临时程序已删除。这验证了缺失配置会阻断发信；没有重放用户的 Turnstile 凭据或生产注册请求。

从生产宿主机只进行 TCP/TLS 握手，不认证、不发送邮件：

| 目标 | IPv4 | IPv6 |
| --- | --- | --- |
| smtp.gmail.com:587 | 连接超时 | 连接超时 |
| smtp.gmail.com:465 | 连接超时 | 连接超时 |
| www.google.com:443 | TLS 1.3 握手成功 | 未测 |

初次 SMTP 探测超时为 8 秒，按地址族复核的 TCP 超时为 5 秒。可以确认当前 Gmail SMTP 端口不可达，但尚未定位是主机防火墙、机房出站策略还是目标网络策略。

## 已完成验证

```sh
go test ./common ./middleware -run 'Test(SendEmail|NewSMTPClient|RedisEmailVerification)' -count=1
go test ./common ./model -run 'Test(InitSMTPSettings|UpdateOption.*Database|UpdateOptionRollsBack|InitOptionMapUsesSMTP)' -count=1
```

均通过。后一个命令覆盖工作区本来就存在的 SMTP 环境变量兜底和配置持久化修改；这些修改不是本次新增，也未部署到生产。

## 恢复所需条件

1. 确认实际发信服务及凭据保存位置，补齐持久化 SMTP 配置。不要把凭据写进本报告或聊天记录。
2. 如果继续使用 Gmail，先恢复服务器到 465 或 587 的网络连通性。465 使用隐式 TLS；587 使用 STARTTLS。账号使用适用的 Google 应用专用密码。
3. 配置后核对两个实例均加载新设置，再经授权向指定测试邮箱发信，完成验证码接收和注册验证。

本次未修改线上配置、未关闭邮箱验证、未放宽限流，未发送测试邮件。注册恢复尚未完成，不能将限流窗口到期或本地测试通过视为线上恢复。

## 追查反复失效与历史修复（同日补充）

用户明确反馈以前已上传并调通过配置，要求追查 SSH 备份和失效原因。本次没有把当前缺失推断为用户从未配置。

### 确认的部署断点

已读取历史聊天「排查 SMTP 重复故障」（`01a0c75a-d32a-79f3-addc-5da2fd86418b`），并用当前文件与线上镜像源码交叉核对：

| 时间（北京时间） | 可验证状态 |
| --- | --- |
| 2026-09-22 | 上次排查已记录 VPS22 的 SMTP 数据库项为 0 行。 |
| 2026-09-24 | 用户要求修复；本地新增数据库保存错误处理、事务和 SMTP 环境变量加载/Compose 透传。对应文件目前仍是未提交修改，新增测试仍是未跟踪文件。 |
| 2026-09-26 | 上次答复先声称部署后不会再丢，随后注明“补丁还没部署”。这是条件性承诺，并不是线上修复验收。 |
| 2026-10-10 | 线上部署 `249ea99`；检查该提交源码，仍不读取 SMTP server/account/from/token 环境变量，`UpdateOption` 仍忽略数据库错误。 |
| 2026-10-12 | 两个线上实例仍运行上述版本；本地 SMTP 修复尚未进入镜像。 |

**已经确认：上次修复没有完成提交、构建、部署与线上验收，生产持续运行带有原缺陷的代码。** 这解释了为什么本地已经“修过”的保护措施在线上没有生效。不能声称现有证据已经证明某次部署删除了用户上传的 `.env`。

### SSH 备份核查范围

- 当前 `/data/new-api/.env` 只含 `SESSION_SECRET`、`PG_PASSWORD` 两个键，文件修改时间保留在 7 月。
- 检查 `/data/new-api/` 顶层当前与历史 Compose 文件，没有 SMTP 项。
- 检查 `/data/new-api/backups/` 的 7 月 SQL、8 月 5 日完整 PostgreSQL dump 的 `options` 数据和 8 月 options CSV，未发现 SMTP 项。dump 使用 `pg_restore --data-only --table=options --file=-` 只读解析，没有导入数据库。
- 检查 `/data/newapi-backups`、`/root/backups`、部署源码归档中的实际 `.env` 成员，并查找 `/root`、`/etc`、`/home` 的环境配置文件，没有找到可恢复的 TokenSheep SMTP 配置。没有把其他项目凭据复制进 TokenSheep。
- 本地当前仓库与旧路径 `/Users/danlio/Repositories/daniel/tokensheep-newapi` 都只有 `.env.example`，未找到实际 `.env`。

这些结果仅覆盖现存文件与备份，不能证明历史上从未上传过配置，也不能还原已经删除且未备份的文件。

### 原缺陷的独立复现

在临时目录解包生产提交 `249ea99`，复制现有回归测试，执行：

```sh
go test ./model -run '^TestUpdateOptionReturnsDatabaseErrorWithoutUpdatingRuntimeState$' -count=1
```

数据库触发器明确拒绝写入后，测试失败：

```text
constraint failed: forced option write failure
An error is expected but got nil.
FAIL TestUpdateOptionReturnsDatabaseErrorWithoutUpdatingRuntimeState
```

相同测试在当前本地修复版本通过。生产代码确实存在“写库失败仍返回成功并继续更新内存/广播”的缺陷；容器重建后这类仅存在于内存中的设置不能恢复。临时源码目录已清理。

**这验证的是故障机制，不是历史事件归因。** 当前生产权限正常。生产现存 1,555 条管理日志中没有匹配 SMTP 的配置保存记录；PostgreSQL 保留的 8 月 30 日至本次排查日志中，也没有找到过去 SMTP 写入失败记录（本次查询不存在 `options` 表的 `postgres` 数据库所产生的错误已排除）。PostgreSQL `log_statement=none`，没有完整成功写入/删除审计。因此，“某次保存写库失败”与“后来被外部删除/回滚”等历史原因尚不能最终区分。上次聊天中将写库失败机制直接断言为历史根因、承诺“不会再掉”，超出了证据范围。

恢复验收必须覆盖：配置真实持久化、两个实例一致、重建一个实例后仍可加载、邮件实际送达。只修改本地代码或看到即时发送成功，都不能视为闭环。

## 更早的凭据提供记录核查

用户再次说明，所需信息在更早的聊天中已经提供。本次向前核查本地可访问的 Codex 会话、Claude 提示词历史/现存完整会话/粘贴缓存和相关备份，没有要求用户重新提供凭据。

- 找到 2026-07-06 的原始 Codex 会话 `019f363b-b823-7d31-94b6-208a6a29e1ad`。用户确实提供了 TokenSheep 邮件相关凭据；该会话实际配置的是 Cloudflare Email Routing 到 CFTM 的收件转发。
- 当时保存的 `Downloads/cftm-tokensheep-holaworld-forward.json` 仍存在。只核对字段，包含 `base_url`、`address`、`address_id`、`jwt` 等收件信息，没有 SMTP 发信配置。没有将其中凭据输出到本报告。
- 本地 `Downloads/vps196-backup/db-newapi-20260826-195118.sql.gz` 有 SMTP 配置，但数据库身份为 `100b` / `https://100b.best`，服务商为 Resend。这不是已经确认归属于 TokenSheep 的 Gmail 配置，未擅自复用。
- Claude 历史索引保留了 8 月多条 TokenSheep 长会话的提示词记录，但对应完整会话文件已不在当前本机的 projects 目录中。相关 TokenSheep 历史中的 15 个粘贴内容哈希也未在现存 paste-cache 找到对应文件。未确定这些文件为何缺失。

截至本次核查，尚未恢复可确认属于 TokenSheep 的 SMTP/Gmail 发信凭据。这个结论是历史数据检索的当前限制，不能据此否定用户以前已经提供或调通。用户再次明确：之前已在线上实际正常运行。调查应追踪已运行配置的持久化与部署历史，不能将让用户重新提供信息作为对失效原因的解释。

## 部署连续性与完整应用日志补查

- 检查 `/data/new-api/` 下留存的历次 Compose 配置，数据库连接目标始终为 `postgres:5432/newapi`，PostgreSQL 数据目录始终挂载 `/data/postgres`。未发现这些配置快照把 TokenSheep 切到另一个数据库或临时数据卷；这不排除快照之间发生但未被保留的操作。
- 当前 PostgreSQL 容器创建于 2026-08-30，仍使用上述持久化目录。当前两个应用容器创建于 2026-10-10，共享该数据库。`roll.sh` 仅逐个重启应用并检查健康状态，没有删除配置或还原数据库的步骤。
- Caddy 历史配置反映从 3000 单实例切换到 3001/3002 蓝绿实例，部分时段只路由一个实例。检查到的 TokenSheep 路由没有指向 100b 的 3003/3004 实例。当前 100b 的独立数据库确实保留 Resend SMTP 设置，但没有证据表明这是 TokenSheep 丢失配置的去向。
- 应用实际持久化日志位于 `/data/new-api/data/logs/`，并非空的 `/data/new-api/logs/blue`、`green`。补查 400 个文件、约 7.0 GB（十进制），覆盖 7 月至今。没有发现 `SMTPServer`、`SMTPAccount`、`SMTPToken`、`invalid SMTP account` 或 options 写入错误记录。SMTP 字样的命中不能直接视为设置记录，例如 7 月 5 日命中的是扫描器请求 `/aws/ses/smtp.env` 和 `/wp_mail_smtp.ini`。
- 历史验证码请求中存在 HTTP 200 和 429，但业务错误由 `common.ApiError` 返回 HTTP 200，且日志没有响应体，因此不能用这些 200 证明发信成功或据此确定最后正常时间。`common.ApiError` 本身也不写错误日志，故没有错误文本不等于没有错误。
- 对生产管理日志补查 `other` 结构化字段（而非仅 `content`），也没有发现 SMTP 保存记录。仍无法建立“某次 SMTP 保存 → 确认持久化 → 某次删除/回滚”的历史证据链。
- 宿主机 nftables 的 output 链默认允许，未发现匹配 25/465/587 的规则。Gmail SMTP 超时尚不能归因到具体机房或远端策略。

当前可以确定的交付问题是 **9 月 24 日的防丢补丁未进入后续线上镜像**；当前可以确定的运行问题是 **SMTP 持久化配置缺失且 Gmail SMTP 端口不可达**。第一次丢失的具体操作与时间仍未查明，不能把可复现的“写库失败却返回成功”机制升级为已经证实的历史根因。

## 追溯首次上线及 7 月 Google 登录故障

用户再次强调要调查更早的长期上线状态。扩大到当时在 `/Users/danlio` 根目录进行的 Claude 会话索引和项目记忆后，找到：

- `56231595-dc71-4de9-8032-4959d0bb90c4`：7 月 4 日开始配置新服务器；7 月 5 日部署 TokenSheep。7 月 6 日 00:31（北京时间）用户明确说 LinuxDO 和 Google 都已配置，要求核对保存状态。
- `0b4870aa-19eb-40d6-8e74-fbfb61221a9f`：7 月 20 日 17:03 用户报告 Google 登录突然出现 `Failed to get token from OIDC, please check settings`。
- `23f6832d-adb7-4718-8480-c6c477f925c1`：7 月 20 日 17:33 用户纠正登录域应为 `free.tokensheep.fun`，API 域仅用于推理请求；17:37 仍报连接错误；17:43 用户明确回复“可以了”。这证明 Google 登录的正常状态远早于 9 月排查，不能用 9 月未部署补丁解释其最早故障。

同期保留的 `~/.claude/projects/-Users-danlio/memory/tokensheep-oidc-serveraddress.md` 记录两个具体问题，且与现存服务器日志一致：

1. `ServerAddress` 曾为 `https://api.tokensheep.fun`。后端用它生成 OIDC 换令牌的 `redirect_uri`，前端用实际访问的 `https://free.tokensheep.fun` 生成授权回调，两阶段不一致。7 月 19–20 日应用日志出现 `ExchangeToken failed: empty access token`。7 月 8 日的支付配置记忆也保留了这个旧值；但没有完整写入审计，不能据此确定是哪条命令改写了它。
2. 用户信息接口曾保存为错误的键 `oidc.userinfo_endpoint`，后端实际读取 `oidc.user_info_endpoint`，结果请求空 URL。7 月 20 日服务器日志三次明确记录 `GetUserInfo error: Get "": unsupported protocol scheme ""`。

本次核对：上述两个设置当前均正确，Google client id/secret 仍在数据库，蓝绿实例均启用 OIDC。生产宿主机访问 discovery 为 200、令牌端点 GET 为 404、未认证 userinfo 为 401；后两项仅证明 HTTPS 可达，不代表完成 OAuth 登录。没有重新使用用户的 Google 登录会话进行完整授权验收。

旧的 `tokensheep-pancake-webhook.md` 仍把 API 域的 ServerAddress 当成有效配置，和 7 月 20 日修复记录冲突。本次已将该行标为失效历史值，并注明当前登录域和正确配置来源，避免后续维护按过时记忆恢复错误设置。未改线上 OIDC 配置。

**Google OIDC 与 Gmail SMTP 是两条独立链路。** 上述证据确认早期 Google 登录已配置、已修复并由用户验收，不等于已经找到 SMTP 最后正常发信或丢失的历史记录。补充只读检查当前 options 堆文件的键标记，也未找到 SMTP 键残留；这不能证明历史上没有这些记录，已回收或覆盖的页内容无法据此恢复。


## 2026-10-15：邮箱注册首次失败、第二次成功的独立问题

用户已收到邮件，首次注册提示验证码错误/过期，相同验证码第二次提交成功。确认部署版本 249ea99 的 common/verification.go 使用进程内存保存验证码，而线上运行 blue/green 两个实例。此问题发生在验证码验证环节。

修复提交：5b3b3914530534f6e19cc62fb3ad712d3bc9cce3，PR #22。启用 Redis 时验证码共享存储并保留十分钟 TTL，写入失败不发送无效验证码邮件；未配置 Redis 的单实例模式保留原行为。跨实例回归测试先在旧实现失败，再在修复后通过；go test ./common ./controller 通过。

线上两个实例均已部署 20261015-5b3b391，固定镜像摘要 sha256:6563524238567bd24d839317f6b7bc9d7bc086029382498550d6909730dfb388，健康检查通过。使用同一提交 common 包编译的独立测试进程，在 blue 写入、green 验证、green 删除、blue 确认失效，全部通过，错误验证码和错误用途均被拒绝。未发送测试邮件或创建测试账号；这项检查不等同于浏览器端到端注册。测试键已清理。

free.tokensheep.fun/api/status 返回修复版本且注册和邮箱验证开启。api.tokensheep.fun 根路径健康；该 API 专用域名按既有 Caddy 路由不提供 /api/status，返回 404 属预期。

服务器部署备份和验证记录：/data/new-api/backups/shared-verification-20261015/。滚动更新前生成、仅在旧实例内存中的验证码可能需要重新获取。
