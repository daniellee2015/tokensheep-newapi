# 2026-10-10 Gemini `include_thoughts` 泄漏事故闭环记录

闭环时间：北京时间 2026-10-10 10:00 前后（UTC 02:00 前后）。

## TL;DR

- **根因确认**：new-api 自身的 `relaykit/dto/gemini.go` `IncludeThoughts bool + omitempty` 在序列化阶段吞掉显式 `false`，上游收到的是"未指定"。CPA / codex2api 两条渠道本身都尊重 `false`，但 codex2api 默认（省略时）会返回思考摘要，所以 bug 在 codex2api 路径稳定复现，在 CPA 路径被上游默认行为掩盖。
- **修复范围**：relaykit 独立模块下 4 个代码文件 + 1 个新回归测试文件，共 5 个文件。
- **部署**：PR #21 squash-merged → `tokensheep-image` CI 构建 → GHCR → VPS22 蓝绿滚动重建。
- **验证**：现网监控 token 93 跑 12 次 OpenAI/Native × false/省略 对照，两条 codex2api false 命中均 0 reasoning 字符，CPA 行为不变，正文完整。

## 修复 commit

| 项目 | 值 |
|---|---|
| 修复分支 | `fix/gemini-thinking-include-thoughts` |
| PR | daniellee2015/tokensheep-newapi#21 |
| squash commit on `main` | `249ea99573cd15e8a83a4ca680b343d4e2b84165` |
| 作者 | greenSheep999（非历史核心作者，PR 已标注 AI 协助） |

### 代码改动

**R1 — `IncludeThoughts` 改为 `*bool`**

- `relaykit/dto/gemini.go` — 字段类型由 `bool` 改为 `*bool`，`UnmarshalJSON` 改为指针传递。
- `relaykit/relayconvert/internal/shared/gemini/request.go` — 四处 `-thinking*` / effort suffix 路径的 `IncludeThoughts: true` 全部改为 `kitutil.GetPointer(true)`。
- `relaykit/relayconvert/internal/oai_chat/to_gemini_chat_req.go` — `thinking_budget` 分支改为仅 `budgetInt > 0` 时写 `*true`、`<= 0` 保持 nil；`include_thoughts` 显式分支和合并分支都改为指针写入 + nil 判断。此处精确保留原 `bool+omitempty` 下的线上线语义（预算 ≤ 0 不多发 `includeThoughts:false` 字段），由回归测试固化。

**R3 — Gemini → OpenAI 响应转换器拆分 thought/content 缓冲**

- `relaykit/relayconvert/internal/gemini_chat/to_oai_chat_resp.go`
  - 流式路径：原来 thought part 和正文 part 共用一个 `strings.Builder`，循环末尾按 `isThought` 一次性落到 `delta.reasoning_content` 或 `delta.content`。同帧混合时正文被整段吞进 reasoning，`delta.content` 变空。改为独立两个 builder，thought 永远只进 reasoning，正文永远只进 content，各自累加；`delta.content` 继续在无 thought 时发送以保留历史 delta shape，`reasoning_content` 仅在真的出现 thought part 时发送。
  - 非流式路径：原来每个 thought part 执行 `choice.Message.ReasoningContent = &part.Text`（覆盖赋值），多段思考仅存最后一段。改为累加到独立 builder，循环结束一次性赋值。

**新增回归测试**：`relaykit/relayconvert/internal/gemini_chat/thinking_passthrough_test.go` 15 用例，覆盖：

- `GeminiThinkingConfig` 五种 round-trip（false/true × camel/snake + absent）
- `extra_body.google.thinking_config.include_thoughts=false` 端到端出站带上 `includeThoughts:false`
- `thinking_budget` 单独传入时不强制写入 `includeThoughts`（正/零/负三档）
- 三种 OpenAI 参数位置（顶层、顶层 google、extra_body.google）识别情况
- 流式 5 种混帧顺序（含多段 thought 累加）
- 非流式多段 thought 累加

### 本地验证

```
cd relaykit && GOWORK=off go build ./...     # pass
cd relaykit && GOWORK=off go test ./...      # pass（独立模块，AGENTS.md 硬性要求）
go build ./...                                # pass（根模块）
go test ./...                                 # pass（根模块，0 FAIL）
```

## 部署链路

| 环节 | 产物 |
|---|---|
| CI run | `38014090560`（`tokensheep-image` workflow，amd64，耗时 4m） |
| 镜像 digest | `sha256:b5f32b7937a443a710ee9b592da672c01666e531dd91b031645c37b51f132772` |
| 镜像 tag | `ghcr.io/daniellee2015/tokensheep-newapi:20261010-249ea99`（亦 `:latest`） |
| 部署目标 | VPS22 `/data/new-api/docker-compose.yml` |
| 旧 digest | `sha256:912776237974fe3984108f7ea37496a8f9b98a3cd6fa8e1eacfca97d61365449` |
| compose 备份 | `/data/new-api/docker-compose.yml.bak-20261010-pre-249ea99` |
| 滚动顺序 | `docker compose up -d --no-deps new-api-green` → wait healthy → 同样流程切 blue |
| 回滚方案 | 把 compose 文件里的 digest 换回 `912776237974...` + `docker compose up -d --no-deps` 两次 |

部署后 blue/green 均在新 digest 上，`blue:3001=200 green:3002=200 lb:3000=200`。

## 现网实测（修复后）

监控 token 93 (`monitor-gemini-official`)，提示词同事故原始实验，共 12 次有效模型调用：

| # | 协议 | 开关 | 命中渠道 | 正文字符 | reasoning / thought 字符 |
|---|---|---|---|---:|---:|
| 1 | OpenAI | false | CPA | 1762 | **0** |
| 2 | OpenAI | false | **codex2api** | 2999 | **0** ← 修复点 |
| 3 | OpenAI | false | CPA | 1547 | **0** |
| 4 | OpenAI | 省略 | codex2api | 2334 | 6122（上游默认，预期） |
| 5 | OpenAI | 省略 | CPA | 1555 | 0 |
| 6 | OpenAI | 省略 | CPA | 1255 | 0 |
| 7 | Native | false | CPA | 1550 | **0** |
| 8 | Native | false | CPA | 1564 | **0** |
| 9 | Native | false | **codex2api** | 1343 | **0** ← 修复点 |
| 10 | Native | 省略 | CPA | 1706 | 0 |
| 11 | Native | 省略 | CPA | 2237 | 0 |
| 12 | Native | 省略 | codex2api | 1908 | 9960（上游默认，预期） |

**与事故原始数据的对照**

| 条件 | 事故现场（修复前） | 修复后 |
|---|---|---|
| OpenAI false, codex2api | 4/4 返回摘要 | **0/1 返回**（本轮只抽到 1 次 codex2api 命中，但事故样本是 100% 泄漏） |
| Native false, codex2api | 3/3 返回摘要 | **0/1 返回** |
| OpenAI/Native false, CPA | 0/5 返回（受上游默认掩盖） | 0/5 返回（行为不变） |
| OpenAI 省略, codex2api | 2/4 返回 | 1/1 返回（上游默认行为，与 bug 无关） |

渠道归属通过"消费日志按时间顺序 + `prompt_tokens=45`"与探针 start/finish 时间戳一一对应得到，不是靠文件名或探针预设。

**正文完整性**：12 条请求 content/text 均在 1255–2999 字符区间，无 1 条正文被吞成空字符串，R3 流式拆分缓冲没有引入回归。

探针源码与原始 SSE 保留在 VPS22：`/tmp/postfix-20261010-040605/`、`/tmp/post-fix-probe.sh`。

## 遗留观察

1. **Native 省略 + codex2api（#12）仍返回 9960 字符摘要**：这是上游在"未指定"时的默认行为，不是 bug。客户端如需关闭应显式传 `includeThoughts:false`（修复后已生效）。
2. **codex2api OpenAI 侧 `extra_body.google.thinking_config.include_thoughts=true` 不生效**（分别实测报告 2/2 均不返回）：codex2api 对 OpenAI 协议的 `extra_body.google` 配置写法支持不完整。本次不作为 bug 处理，建议客户端在 OpenAI 协议需要开启思考时直连 Gemini 原生接口或使用 CPA。
3. **客户最初反馈的"英文摘要进入 `delta.content`"本次未复现**。无论事故调查还是修复后 12 次实测，正文均为中文，英文思考摘要始终在 `delta.reasoning_content` / `parts[].thought:true` 字段。若后续客户再提供原始 SSE 与 request ID 可继续定责。
4. **R3 同帧混合缺陷本轮线上未触发**（上游通常分帧下发 thought/text）。但在本地确定性测试中已明确复现并被回归测试固化，修复到位。

## 关联文档

- `20261010-gemini-thinking-content-leak-investigation.md` — 事故定位
- `20261010-gemini-thinking-content-leak-verification.md` — 独立代码核查
- `20261010-gemini-separated-live-tests.md` — 分渠道现网实测
- 本文件 — 修复、部署、验证闭环
