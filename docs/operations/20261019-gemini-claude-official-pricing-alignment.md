# Gemini / Claude 官方基础价对齐结果 — 2026-10-19

完成时间：2026-10-19T02:27:20.982556+08:00。服务器：VPS22；实例端口：3001、3002。

检查 248 个已配置模型名及别名，确认官方对应价格 188 个，修改 148 个模型条目的 379 个字段。全部 24 个启用模型名均在已对齐清单中。

## 口径与范围

- 对齐最新官方 Standard 基础输入、输出和缓存读写价格；官方金额单位 USD / 1M tokens。用户分组与分组销售倍率沿用原设置。
- Gemini 4 的分组按次价格与 wholesale-plus 销售约定保持原值；不把按次价伪称为官方 token 单价。
- Claude 的 5m 写入为输入价 ×1.25；1h 由后端自动衍生为 ×2。读取按模型使用 0.1、0.05、0.025。
- Gemini Pro 阶梯用完整输入长度 len 判档，包括缓存输入，200000 属低档、200001 起高档。
- Gemini 图片型号已有的全局按次价格覆盖被移除，改用文本输出与图片输出分开计价的表达式；未启用渠道，未发送图片生成请求。
- 本次以配置对齐与表达式计算验证为主，不代表音频缓存分项、显式缓存存储、搜索工具免费额度、Batch/Flex/Priority 等独立产品功能都已实现官方完整账单逻辑。这些不能用一个缓存写入倍率代替。
- 历史预览、已下线型号和无法确认映射的自定义名共 60 个保留原值，逐项列在文末；这些均不在当前启用渠道模型列表。未给无官方依据的型号编造价格。

## 备份与验证

服务器备份目录：`/var/backups/new-api/pricing-align-20261018T182719Z`。包含完整 before/after、逐字段变更、执行进度和验证结果；未保存管理凭据。

- 写入前确认两个实例、数据库与读取快照一致，防止覆盖同期人工改动。
- 通过管理 API 保存七组设置，同时更新两实例的内存状态。
- 保存后数据库及两实例所有目标配置逐项一致；GroupRatio、GroupGroupRatio、分组按次价格均与之前完全一致。
- 真实计费表达式引擎通过 34 个断言案例，覆盖 200K 边界、重缓存长上下文和图片输出 token 单价。
- 保存后的真实消费日志已出现 6 条 gemini-3-flash 使用 cache_ratio=0.1，日志 ID 3385912 至 3385925；Gemini 4 按次/按量也仍分别使用原计费模式。

## 主要修正

| 项目 | 修正后 |
|---|---|
| Gemini 3 Flash 缓存读 | 0.1 倍输入价，$0.05/M |
| Gemini 3.1 Flash-Lite 缓存读 | 0.1 倍输入价，$0.025/M |
| gemini-3.5-flash | 按其渠道映射 Gemini 3.5 Flash-Lite：输入 $0.30、输出 $2.50、缓存读 $0.03 |
| Claude Opus 5 缓存写 | 5m 1.25 倍 / 1h 2 倍输入价 |
| Claude Fable 5 与 5.1 | Fable 5 读取 $1/M；Fable 5.1 读取 $0.25/M，分别保留正确差异 |
| Gemini 2.5 Pro | ≤200K：1.25/10/0.125；>200K：2.5/15/0.25（输入/输出/读取） |
| Gemini 3.1 Pro | ≤200K：2/12/0.2；>200K：4/18/0.4（输入/输出/读取） |

## 已对齐条目

| 模型名 | 官方对应 | 输入 | 输出 | 缓存读 | 写5m | 写1h | 模式 |
|---|---|---:|---:|---:|---:|---:|---|
| claude-3-5-haiku | Claude haiku 3.5 | 0.8 | 4 | 0.08 | 1 | 1.6 | 倍率 |
| claude-3-5-haiku-20241022 | Claude haiku 3.5 | 0.8 | 4 | 0.08 | 1 | 1.6 | 倍率 |
| claude-3-5-haiku-latest | Claude haiku 3.5 | 0.8 | 4 | 0.08 | 1 | 1.6 | 倍率 |
| claude-3-5-haiku@20241022 | Claude haiku 3.5 | 0.8 | 4 | 0.08 | 1 | 1.6 | 倍率 |
| claude-3.5-haiku | Claude haiku 3.5 | 0.8 | 4 | 0.08 | 1 | 1.6 | 倍率 |
| claude-4-5-sonnet | Claude sonnet 4.5 | 3 | 15 | 0.3 | 3.75 | 6 | 倍率 |
| claude-4-6-sonnet | Claude sonnet 4.6 | 3 | 15 | 0.3 | 3.75 | 6 | 倍率 |
| claude-4-sonnet | Claude sonnet 4 | 3 | 15 | 0.3 | 3.75 | 6 | 倍率 |
| claude-4-sonnet-thinking | Claude sonnet 4 | 3 | 15 | 0.3 | 3.75 | 6 | 倍率 |
| claude-4.5-haiku | Claude haiku 4.5 | 1 | 5 | 0.1 | 1.25 | 2 | 倍率 |
| claude-4.5-haiku-thinking | Claude haiku 4.5 | 1 | 5 | 0.1 | 1.25 | 2 | 倍率 |
| claude-4.5-opus | Claude opus 4.5 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-4.5-opus-high | Claude opus 4.5 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-4.5-opus-high-thinking | Claude opus 4.5 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-4.5-sonnet | Claude sonnet 4.5 | 3 | 15 | 0.3 | 3.75 | 6 | 倍率 |
| claude-4.5-sonnet-thinking | Claude sonnet 4.5 | 3 | 15 | 0.3 | 3.75 | 6 | 倍率 |
| claude-4.6-opus-high | Claude opus 4.6 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-4.6-opus-high-thinking | Claude opus 4.6 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-4.6-opus-low | Claude opus 4.6 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-4.6-opus-low-thinking | Claude opus 4.6 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-4.6-opus-max | Claude opus 4.6 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-4.6-opus-max-thinking | Claude opus 4.6 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-4.6-opus-medium | Claude opus 4.6 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-4.6-opus-medium-thinking | Claude opus 4.6 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-4.6-sonnet-high | Claude sonnet 4.6 | 3 | 15 | 0.3 | 3.75 | 6 | 倍率 |
| claude-4.6-sonnet-high-thinking | Claude sonnet 4.6 | 3 | 15 | 0.3 | 3.75 | 6 | 倍率 |
| claude-4.6-sonnet-low | Claude sonnet 4.6 | 3 | 15 | 0.3 | 3.75 | 6 | 倍率 |
| claude-4.6-sonnet-low-thinking | Claude sonnet 4.6 | 3 | 15 | 0.3 | 3.75 | 6 | 倍率 |
| claude-4.6-sonnet-max | Claude sonnet 4.6 | 3 | 15 | 0.3 | 3.75 | 6 | 倍率 |
| claude-4.6-sonnet-max-thinking | Claude sonnet 4.6 | 3 | 15 | 0.3 | 3.75 | 6 | 倍率 |
| claude-4.6-sonnet-medium | Claude sonnet 4.6 | 3 | 15 | 0.3 | 3.75 | 6 | 倍率 |
| claude-4.6-sonnet-medium-thinking | Claude sonnet 4.6 | 3 | 15 | 0.3 | 3.75 | 6 | 倍率 |
| claude-fable-5 | Claude fable 5 | 10 | 50 | 1 | 12.5 | 20 | 倍率 |
| claude-fable-5-1 | Claude fable 5.1 | 10 | 50 | 0.25 | 12.5 | 20 | 倍率 |
| claude-fable-5-high | Claude fable 5 | 10 | 50 | 1 | 12.5 | 20 | 倍率 |
| claude-fable-5-low | Claude fable 5 | 10 | 50 | 1 | 12.5 | 20 | 倍率 |
| claude-fable-5-max | Claude fable 5 | 10 | 50 | 1 | 12.5 | 20 | 倍率 |
| claude-fable-5-medium | Claude fable 5 | 10 | 50 | 1 | 12.5 | 20 | 倍率 |
| claude-fable-5-thinking | Claude fable 5 | 10 | 50 | 1 | 12.5 | 20 | 倍率 |
| claude-fable-5-thinking-high | Claude fable 5 | 10 | 50 | 1 | 12.5 | 20 | 倍率 |
| claude-fable-5-thinking-low | Claude fable 5 | 10 | 50 | 1 | 12.5 | 20 | 倍率 |
| claude-fable-5-thinking-max | Claude fable 5 | 10 | 50 | 1 | 12.5 | 20 | 倍率 |
| claude-fable-5-thinking-medium | Claude fable 5 | 10 | 50 | 1 | 12.5 | 20 | 倍率 |
| claude-fable-5-thinking-xhigh | Claude fable 5 | 10 | 50 | 1 | 12.5 | 20 | 倍率 |
| claude-fable-5-xhigh | Claude fable 5 | 10 | 50 | 1 | 12.5 | 20 | 倍率 |
| claude-haiku-4-5 | Claude haiku 4.5 | 1 | 5 | 0.1 | 1.25 | 2 | 倍率 |
| claude-haiku-4-5-20251001 | Claude haiku 4.5 | 1 | 5 | 0.1 | 1.25 | 2 | 倍率 |
| claude-haiku-4-5-20251001-thinking | Claude haiku 4.5 | 1 | 5 | 0.1 | 1.25 | 2 | 倍率 |
| claude-haiku-4-5@20251001 | Claude haiku 4.5 | 1 | 5 | 0.1 | 1.25 | 2 | 倍率 |
| claude-haiku-4.5 | Claude haiku 4.5 | 1 | 5 | 0.1 | 1.25 | 2 | 倍率 |
| claude-opus-4 | Claude opus 4 | 15 | 75 | 1.5 | 18.75 | 30 | 倍率 |
| claude-opus-4-0 | Claude opus 4 | 15 | 75 | 1.5 | 18.75 | 30 | 倍率 |
| claude-opus-4-1 | Claude opus 4.1 | 15 | 75 | 1.5 | 18.75 | 30 | 倍率 |
| claude-opus-4-1-20250805 | Claude opus 4.1 | 15 | 75 | 1.5 | 18.75 | 30 | 倍率 |
| claude-opus-4-1-20250805-thinking | Claude opus 4.1 | 15 | 75 | 1.5 | 18.75 | 30 | 倍率 |
| claude-opus-4-1-thinking | Claude opus 4.1 | 15 | 75 | 1.5 | 18.75 | 30 | 倍率 |
| claude-opus-4-1-thinking:1024 | Claude opus 4.1 | 15 | 75 | 1.5 | 18.75 | 30 | 倍率 |
| claude-opus-4-1-thinking:32000 | Claude opus 4.1 | 15 | 75 | 1.5 | 18.75 | 30 | 倍率 |
| claude-opus-4-1-thinking:32768 | Claude opus 4.1 | 15 | 75 | 1.5 | 18.75 | 30 | 倍率 |
| claude-opus-4-1-thinking:8192 | Claude opus 4.1 | 15 | 75 | 1.5 | 18.75 | 30 | 倍率 |
| claude-opus-4-1@20250805 | Claude opus 4.1 | 15 | 75 | 1.5 | 18.75 | 30 | 倍率 |
| claude-opus-4-20250514 | Claude opus 4 | 15 | 75 | 1.5 | 18.75 | 30 | 倍率 |
| claude-opus-4-20250514-thinking | Claude opus 4 | 15 | 75 | 1.5 | 18.75 | 30 | 倍率 |
| claude-opus-4-5 | Claude opus 4.5 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-4-5-20251101 | Claude opus 4.5 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-4-5-20251101-thinking | Claude opus 4.5 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-4-5-20251101:thinking | Claude opus 4.5 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-4-5@20251101 | Claude opus 4.5 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-4-6 | Claude opus 4.6 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-4-6-high | Claude opus 4.6 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-4-6-low | Claude opus 4.6 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-4-6-max | Claude opus 4.6 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-4-6-medium | Claude opus 4.6 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-4-6-think | Claude opus 4.6 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-4-6-thinking | Claude opus 4.6 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-4-6@default | Claude opus 4.6 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-4-7 | Claude opus 4.7 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-4-7-high | Claude opus 4.7 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-4-7-low | Claude opus 4.7 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-4-7-max | Claude opus 4.7 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-4-7-medium | Claude opus 4.7 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-4-7-think | Claude opus 4.7 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-4-7-thinking | Claude opus 4.7 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-4-7-thinking-high | Claude opus 4.7 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-4-7-thinking-low | Claude opus 4.7 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-4-7-thinking-max | Claude opus 4.7 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-4-7-thinking-medium | Claude opus 4.7 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-4-7-thinking-xhigh | Claude opus 4.7 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-4-7-xhigh | Claude opus 4.7 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-4-7@default | Claude opus 4.7 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-4-8 | Claude opus 4.8 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-4-8-fast | Claude opus 4.8 | 10 | 50 | 1 | 12.5 | 20 | 倍率 |
| claude-opus-4-8-high | Claude opus 4.8 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-4-8-low | Claude opus 4.8 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-4-8-max | Claude opus 4.8 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-4-8-medium | Claude opus 4.8 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-4-8-thinking | Claude opus 4.8 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-4-8-thinking-high | Claude opus 4.8 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-4-8-thinking-low | Claude opus 4.8 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-4-8-thinking-max | Claude opus 4.8 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-4-8-thinking-medium | Claude opus 4.8 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-4-8-xhigh | Claude opus 4.8 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-4-8@default | Claude opus 4.8 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-4-thinking | Claude opus 4 | 15 | 75 | 1.5 | 18.75 | 30 | 倍率 |
| claude-opus-4-thinking:1024 | Claude opus 4 | 15 | 75 | 1.5 | 18.75 | 30 | 倍率 |
| claude-opus-4-thinking:32000 | Claude opus 4 | 15 | 75 | 1.5 | 18.75 | 30 | 倍率 |
| claude-opus-4-thinking:32768 | Claude opus 4 | 15 | 75 | 1.5 | 18.75 | 30 | 倍率 |
| claude-opus-4-thinking:8192 | Claude opus 4 | 15 | 75 | 1.5 | 18.75 | 30 | 倍率 |
| claude-opus-4.1 | Claude opus 4.1 | 15 | 75 | 1.5 | 18.75 | 30 | 倍率 |
| claude-opus-4.5 | Claude opus 4.5 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-4.6 | Claude opus 4.6 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-4.7 | Claude opus 4.7 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-4.8 | Claude opus 4.8 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-4@20250514 | Claude opus 4 | 15 | 75 | 1.5 | 18.75 | 30 | 倍率 |
| claude-opus-5 | Claude opus 5 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-5-5 | Claude opus 5.5 | 4 | 20 | 0.2 | 5 | 8 | 倍率 |
| claude-opus-5-thinking | Claude opus 5 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus-5-thinking-high | Claude opus 5 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus4-5 | Claude opus 4.5 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus4-6 | Claude opus 4.6 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus4-7 | Claude opus 4.7 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-opus4-8 | Claude opus 4.8 | 5 | 25 | 0.5 | 6.25 | 10 | 倍率 |
| claude-sonnet-4 | Claude sonnet 4 | 3 | 15 | 0.3 | 3.75 | 6 | 倍率 |
| claude-sonnet-4-0 | Claude sonnet 4 | 3 | 15 | 0.3 | 3.75 | 6 | 倍率 |
| claude-sonnet-4-20250514 | Claude sonnet 4 | 3 | 15 | 0.3 | 3.75 | 6 | 倍率 |
| claude-sonnet-4-20250514-thinking | Claude sonnet 4 | 3 | 15 | 0.3 | 3.75 | 6 | 倍率 |
| claude-sonnet-4-5 | Claude sonnet 4.5 | 3 | 15 | 0.3 | 3.75 | 6 | 倍率 |
| claude-sonnet-4-5-20250929 | Claude sonnet 4.5 | 3 | 15 | 0.3 | 3.75 | 6 | 倍率 |
| claude-sonnet-4-5-20250929-thinking | Claude sonnet 4.5 | 3 | 15 | 0.3 | 3.75 | 6 | 倍率 |
| claude-sonnet-4-5@20250929 | Claude sonnet 4.5 | 3 | 15 | 0.3 | 3.75 | 6 | 倍率 |
| claude-sonnet-4-6 | Claude sonnet 4.6 | 3 | 15 | 0.3 | 3.75 | 6 | 倍率 |
| claude-sonnet-4-6-think | Claude sonnet 4.6 | 3 | 15 | 0.3 | 3.75 | 6 | 倍率 |
| claude-sonnet-4-6-thinking | Claude sonnet 4.6 | 3 | 15 | 0.3 | 3.75 | 6 | 倍率 |
| claude-sonnet-4-6@default | Claude sonnet 4.6 | 3 | 15 | 0.3 | 3.75 | 6 | 倍率 |
| claude-sonnet-4-thinking | Claude sonnet 4 | 3 | 15 | 0.3 | 3.75 | 6 | 倍率 |
| claude-sonnet-4-thinking:1024 | Claude sonnet 4 | 3 | 15 | 0.3 | 3.75 | 6 | 倍率 |
| claude-sonnet-4-thinking:32768 | Claude sonnet 4 | 3 | 15 | 0.3 | 3.75 | 6 | 倍率 |
| claude-sonnet-4-thinking:64000 | Claude sonnet 4 | 3 | 15 | 0.3 | 3.75 | 6 | 倍率 |
| claude-sonnet-4-thinking:8192 | Claude sonnet 4 | 3 | 15 | 0.3 | 3.75 | 6 | 倍率 |
| claude-sonnet-4.5 | Claude sonnet 4.5 | 3 | 15 | 0.3 | 3.75 | 6 | 倍率 |
| claude-sonnet-4.6 | Claude sonnet 4.6 | 3 | 15 | 0.3 | 3.75 | 6 | 倍率 |
| claude-sonnet-4@20250514 | Claude sonnet 4 | 3 | 15 | 0.3 | 3.75 | 6 | 倍率 |
| claude-sonnet-5 | Claude sonnet 5 | 2 | 10 | 0.2 | 2.5 | 4 | 倍率 |
| claude-sonnet-5-5 | Claude sonnet 5.5 | 2 | 10 | 0.1 | 2.5 | 4 | 倍率 |
| claude-sonnet-5-thinking | Claude sonnet 5 | 2 | 10 | 0.2 | 2.5 | 4 | 倍率 |
| claude-sonnet-5-thinking-high | Claude sonnet 5 | 2 | 10 | 0.2 | 2.5 | 4 | 倍率 |
| claude-sonnet-5@default | Claude sonnet 5 | 2 | 10 | 0.2 | 2.5 | 4 | 倍率 |
| gemini-2-5-flash | Gemini 2.5 Flash | 0.3 | 2.5 | 0.03 | — | — | 倍率 |
| gemini-2-5-pro | Gemini 2.5 Pro | 1.25 | 10 | 0.125 | — | — | 表达式，表内为基础档 |
| gemini-2.5-flash | Gemini 2.5 Flash | 0.3 | 2.5 | 0.03 | — | — | 倍率 |
| gemini-2.5-flash-lite | Gemini 2.5 Flash-Lite | 0.1 | 0.4 | 0.01 | — | — | 倍率 |
| gemini-2.5-flash-nothink | Gemini 2.5 Flash | 0.3 | 2.5 | 0.03 | — | — | 倍率 |
| gemini-2.5-flash-nothinking | Gemini 2.5 Flash | 0.3 | 2.5 | 0.03 | — | — | 倍率 |
| gemini-2.5-flash-preview-tts | Gemini 2.5 Flash Preview TTS | 0.5 | 10 | — | — | — | 倍率 |
| gemini-2.5-flash-thinking-* | Gemini 2.5 Flash | 0.3 | 2.5 | 0.03 | — | — | 倍率 |
| gemini-2.5-flash-tts | Gemini 2.5 Flash Preview TTS | 0.5 | 10 | — | — | — | 倍率 |
| gemini-2.5-pro | Gemini 2.5 Pro | 1.25 | 10 | 0.125 | — | — | 表达式，表内为基础档 |
| gemini-2.5-pro-preview-tts | Gemini 2.5 Pro Preview TTS | 1 | 20 | — | — | — | 倍率 |
| gemini-2.5-pro-tts | Gemini 2.5 Pro Preview TTS | 1 | 20 | — | — | — | 倍率 |
| gemini-3-1-flash-lite | Gemini 3.1 Flash-Lite | 0.25 | 1.5 | 0.025 | — | — | 倍率 |
| gemini-3-1-pro | Gemini 3.1 Pro Preview | 2 | 12 | 0.2 | — | — | 表达式，表内为基础档 |
| gemini-3-1-pro-preview | Gemini 3.1 Pro Preview | 2 | 12 | 0.2 | — | — | 表达式，表内为基础档 |
| gemini-3-flash | Gemini 3 Flash Preview | 0.5 | 3 | 0.05 | — | — | 倍率 |
| gemini-3-flash-agent | Gemini 3 Flash Preview | 0.5 | 3 | 0.05 | — | — | 倍率 |
| gemini-3-flash-preview | Gemini 3 Flash Preview | 0.5 | 3 | 0.05 | — | — | 倍率 |
| gemini-3-pro-image | Gemini 3 Pro Image | 2 | 12 | — | — | — | 表达式，表内为基础档 |
| gemini-3-pro-image-preview | Gemini 3 Pro Image | 2 | 12 | — | — | — | 表达式，表内为基础档 |
| gemini-3.1-flash-image | Gemini 3.1 Flash Image | 0.5 | 3 | — | — | — | 表达式，表内为基础档 |
| gemini-3.1-flash-image-1k | Gemini 3.1 Flash Image | 0.5 | 3 | — | — | — | 表达式，表内为基础档 |
| gemini-3.1-flash-image-2k | Gemini 3.1 Flash Image | 0.5 | 3 | — | — | — | 表达式，表内为基础档 |
| gemini-3.1-flash-image-4k | Gemini 3.1 Flash Image | 0.5 | 3 | — | — | — | 表达式，表内为基础档 |
| gemini-3.1-flash-image-preview | Gemini 3.1 Flash Image | 0.5 | 3 | — | — | — | 表达式，表内为基础档 |
| gemini-3.1-flash-lite | Gemini 3.1 Flash-Lite | 0.25 | 1.5 | 0.025 | — | — | 倍率 |
| gemini-3.1-flash-lite-preview | Gemini 3.1 Flash-Lite | 0.25 | 1.5 | 0.025 | — | — | 倍率 |
| gemini-3.1-pro | Gemini 3.1 Pro Preview | 2 | 12 | 0.2 | — | — | 表达式，表内为基础档 |
| gemini-3.1-pro-high | Gemini 3.1 Pro Preview | 2 | 12 | 0.2 | — | — | 表达式，表内为基础档 |
| gemini-3.1-pro-low | Gemini 3.1 Pro Preview | 2 | 12 | 0.2 | — | — | 表达式，表内为基础档 |
| gemini-3.1-pro-preview | Gemini 3.1 Pro Preview | 2 | 12 | 0.2 | — | — | 表达式，表内为基础档 |
| gemini-3.1-pro-preview-customtools | Gemini 3.1 Pro Preview | 2 | 12 | 0.2 | — | — | 表达式，表内为基础档 |
| gemini-3.5-flash | Gemini 3.5 Flash-Lite (3.5-flash 渠道12已映射至此) | 0.3 | 2.5 | 0.03 | — | — | 倍率 |
| gemini-3.5-flash-lite | Gemini 3.5 Flash-Lite (3.5-flash 渠道12已映射至此) | 0.3 | 2.5 | 0.03 | — | — | 倍率 |
| gemini-3.6-flash | Gemini 3.6 Flash | 0.75 | 3.75 | 0.075 | — | — | 倍率 |
| gemini-3.6-flash-high | Gemini 3.6 Flash | 0.75 | 3.75 | 0.075 | — | — | 倍率 |
| gemini-3.6-flash-medium | Gemini 3.6 Flash | 0.75 | 3.75 | 0.075 | — | — | 倍率 |
| gemini-3.7-flash | Gemini 3.8 Flash | 0.75 | 3.75 | 0.075 | — | — | 倍率 |
| gemini-3.8-flash | Gemini 3.8 Flash | 0.75 | 3.75 | 0.075 | — | — | 倍率 |
| gemini-3.8-flash-high | Gemini 3.8 Flash | 0.75 | 3.75 | 0.075 | — | — | 倍率 |
| gemini-4-argon | Gemini 4 Argon | 2 | 10 | 0.1 | — | — | 倍率 |

## 逐模型变更

- `claude-3-5-haiku`：`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-3-5-haiku-latest`：`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-3-5-haiku@20241022`：`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-3.5-haiku`：`ModelRatio` 0.39999999999999997 → 0.4；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-4-5-sonnet`：`ModelRatio` 1.6295 → 1.5；`CompletionRatio` 5.000306842589751 → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-4-6-sonnet`：`ModelRatio` 1.795 → 1.5；`CompletionRatio` 4.991643454038998 → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-4-sonnet`：`CompletionRatio` None → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-4-sonnet-thinking`：`CompletionRatio` None → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-4.5-haiku`：`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-4.5-haiku-thinking`：`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-4.5-opus`：`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-4.5-opus-high`：`CompletionRatio` None → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-4.5-opus-high-thinking`：`CompletionRatio` None → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-4.5-sonnet`：`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-4.5-sonnet-thinking`：`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-4.6-opus-high`：`CompletionRatio` None → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-4.6-opus-high-thinking`：`CompletionRatio` None → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-4.6-opus-low`：`CompletionRatio` None → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-4.6-opus-low-thinking`：`CompletionRatio` None → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-4.6-opus-max`：`CompletionRatio` None → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-4.6-opus-max-thinking`：`CreateCacheRatio` None → 1.25
- `claude-4.6-opus-medium`：`CompletionRatio` None → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-4.6-opus-medium-thinking`：`CompletionRatio` None → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-4.6-sonnet-high`：`CompletionRatio` None → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-4.6-sonnet-high-thinking`：`CompletionRatio` None → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-4.6-sonnet-low`：`CompletionRatio` None → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-4.6-sonnet-low-thinking`：`CompletionRatio` None → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-4.6-sonnet-max`：`CompletionRatio` None → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-4.6-sonnet-max-thinking`：`CompletionRatio` None → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-4.6-sonnet-medium`：`CompletionRatio` None → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-4.6-sonnet-medium-thinking`：`CacheRatio` 0.09999999999999999 → 0.1；`CreateCacheRatio` None → 1.25
- `claude-fable-5`：`CacheRatio` 0.025 → 0.1
- `claude-fable-5-high`：`CompletionRatio` None → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-fable-5-low`：`CompletionRatio` None → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-fable-5-max`：`CompletionRatio` None → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-fable-5-medium`：`CompletionRatio` None → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-fable-5-thinking`：`CreateCacheRatio` None → 1.25
- `claude-fable-5-thinking-high`：`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-fable-5-thinking-low`：`CompletionRatio` None → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-fable-5-thinking-max`：`CompletionRatio` None → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-fable-5-thinking-medium`：`CompletionRatio` None → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-fable-5-thinking-xhigh`：`CompletionRatio` None → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-fable-5-xhigh`：`CompletionRatio` None → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-haiku-4-5@20251001`：`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-opus-4`：`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-opus-4-0`：`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-opus-4-1`：`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-opus-4-1-20250805`：`ModelRatio` 7.497 → 7.5；`CompletionRatio` 5.0022675736961455 → 5.0
- `claude-opus-4-1-thinking`：`ModelRatio` 7.497 → 7.5；`CompletionRatio` 5.0022675736961455 → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-opus-4-1-thinking:1024`：`ModelRatio` 7.497 → 7.5；`CompletionRatio` 5.0022675736961455 → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-opus-4-1-thinking:32000`：`ModelRatio` 7.497 → 7.5；`CompletionRatio` 5.0022675736961455 → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-opus-4-1-thinking:32768`：`ModelRatio` 7.497 → 7.5；`CompletionRatio` 5.0022675736961455 → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-opus-4-1-thinking:8192`：`ModelRatio` 7.497 → 7.5；`CompletionRatio` 5.0022675736961455 → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-opus-4-1@20250805`：`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-opus-4-20250514`：`ModelRatio` 7.497 → 7.5；`CompletionRatio` 5.0022675736961455 → 5.0
- `claude-opus-4-20250514-thinking`：`ModelRatio` None → 7.5；`CompletionRatio` None → 5.0
- `claude-opus-4-5-20251101:thinking`：`ModelRatio` 2.499 → 2.5；`CompletionRatio` 5.003401360544218 → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-opus-4-5@20251101`：`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-opus-4-6-high`：`CompletionRatio` None → 5.0
- `claude-opus-4-6-low`：`CompletionRatio` None → 5.0
- `claude-opus-4-6-max`：`CompletionRatio` None → 5.0
- `claude-opus-4-6-medium`：`CompletionRatio` None → 5.0
- `claude-opus-4-6-think`：`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-opus-4-6@default`：`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-opus-4-7-high`：`CompletionRatio` None → 5.0
- `claude-opus-4-7-low`：`CompletionRatio` None → 5.0
- `claude-opus-4-7-max`：`CompletionRatio` None → 5.0
- `claude-opus-4-7-medium`：`CompletionRatio` None → 5.0
- `claude-opus-4-7-think`：`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-opus-4-7-thinking-high`：`CreateCacheRatio` None → 1.25
- `claude-opus-4-7-thinking-low`：`CompletionRatio` None → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-opus-4-7-thinking-max`：`CompletionRatio` None → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-opus-4-7-thinking-medium`：`CompletionRatio` None → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-opus-4-7-thinking-xhigh`：`CompletionRatio` None → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-opus-4-7-xhigh`：`CompletionRatio` None → 5.0
- `claude-opus-4-7@default`：`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-opus-4-8-fast`：`ModelRatio` 6 → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-opus-4-8-high`：`CompletionRatio` None → 5.0
- `claude-opus-4-8-low`：`CompletionRatio` None → 5.0
- `claude-opus-4-8-max`：`CompletionRatio` None → 5.0
- `claude-opus-4-8-medium`：`CompletionRatio` None → 5.0
- `claude-opus-4-8-thinking-high`：`CreateCacheRatio` None → 1.25
- `claude-opus-4-8-thinking-low`：`CompletionRatio` None → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-opus-4-8-thinking-max`：`CompletionRatio` None → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-opus-4-8-thinking-medium`：`CompletionRatio` None → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-opus-4-8-xhigh`：`CompletionRatio` None → 5.0
- `claude-opus-4-8@default`：`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-opus-4-thinking`：`ModelRatio` 7.497 → 7.5；`CompletionRatio` 5.0022675736961455 → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-opus-4-thinking:1024`：`ModelRatio` 7.497 → 7.5；`CompletionRatio` 5.0022675736961455 → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-opus-4-thinking:32000`：`ModelRatio` 7.497 → 7.5；`CompletionRatio` 5.0022675736961455 → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-opus-4-thinking:32768`：`ModelRatio` 7.497 → 7.5；`CompletionRatio` 5.0022675736961455 → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-opus-4-thinking:8192`：`ModelRatio` 7.497 → 7.5；`CompletionRatio` 5.0022675736961455 → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-opus-4.1`：`ModelRatio` 7.497 → 7.5；`CompletionRatio` 5.0022675736961455 → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-opus-4@20250514`：`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-opus-5`：`CreateCacheRatio` 1.3 → 1.25
- `claude-opus-5-thinking`：`CreateCacheRatio` None → 1.25
- `claude-opus-5-thinking-high`：`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-opus4-5`：`ModelRatio` 2.99 → 2.5；`CompletionRatio` 4.998327759197324 → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-opus4-6`：`ModelRatio` 2.99 → 2.5；`CompletionRatio` 4.998327759197324 → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-opus4-7`：`ModelRatio` 2.8 → 2.5；`CompletionRatio` 4.998214285714286 → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-opus4-8`：`ModelRatio` 2.82 → 2.5；`CompletionRatio` 4.999645390070922 → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-sonnet-4-0`：`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-sonnet-4-20250514`：`ModelRatio` 1.496 → 1.5；`CompletionRatio` 5.011363636363637 → 5.0
- `claude-sonnet-4-5-20250929-thinking`：`ModelRatio` 1.496 → 1.5；`CompletionRatio` 5.011363636363637 → 5.0
- `claude-sonnet-4-5@20250929`：`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-sonnet-4-6`：`CacheRatio` 0.09999999999999999 → 0.1
- `claude-sonnet-4-6-think`：`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-sonnet-4-6@default`：`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-sonnet-4-thinking`：`ModelRatio` 1.496 → 1.5；`CompletionRatio` 5.011363636363637 → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-sonnet-4-thinking:1024`：`ModelRatio` 1.496 → 1.5；`CompletionRatio` 5.011363636363637 → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-sonnet-4-thinking:32768`：`ModelRatio` 1.496 → 1.5；`CompletionRatio` 5.011363636363637 → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-sonnet-4-thinking:64000`：`ModelRatio` 1.496 → 1.5；`CompletionRatio` 5.011363636363637 → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-sonnet-4-thinking:8192`：`ModelRatio` 1.496 → 1.5；`CompletionRatio` 5.011363636363637 → 5.0；`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-sonnet-4@20250514`：`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `claude-sonnet-5-thinking`：`CreateCacheRatio` None → 1.25
- `claude-sonnet-5-thinking-high`：`ModelRatio` 1.5 → 1.0；`CreateCacheRatio` None → 1.25
- `claude-sonnet-5@default`：`CacheRatio` None → 0.1；`CreateCacheRatio` None → 1.25
- `gemini-2-5-flash`：`ModelRatio` 0.5 → 0.15；`CompletionRatio` 2.5 → 8.333333333333334；`CacheRatio` None → 0.1
- `gemini-2-5-pro`：`CacheRatio` None → 0.1；`billing_setting.billing_mode` None → tiered_expr；`billing_setting.billing_expr` None → len <= 200000 ? tier("standard", p * 1.25 + c * 10 + cr * 0.125) : tier("long_context", p * 2.5 + c * 15 + cr * 0.25)
- `gemini-2.5-flash`：`CacheRatio` 0.25 → 0.1
- `gemini-2.5-flash-lite`：`CacheRatio` 0.25 → 0.1
- `gemini-2.5-flash-nothink`：`CacheRatio` None → 0.1
- `gemini-2.5-flash-nothinking`：`CacheRatio` None → 0.1
- `gemini-2.5-flash-thinking-*`：`ModelRatio` 0.075 → 0.15；`CompletionRatio` None → 8.333333333333334；`CacheRatio` None → 0.1
- `gemini-2.5-pro`：`billing_setting.billing_mode` None → tiered_expr；`billing_setting.billing_expr` None → len <= 200000 ? tier("standard", p * 1.25 + c * 10 + cr * 0.125) : tier("long_context", p * 2.5 + c * 15 + cr * 0.25)
- `gemini-3-1-flash-lite`：`ModelRatio` 0.25 → 0.125；`CompletionRatio` 3 → 6.0；`CacheRatio` None → 0.1
- `gemini-3-1-pro`：`CacheRatio` None → 0.1；`billing_setting.billing_mode` None → tiered_expr；`billing_setting.billing_expr` None → len <= 200000 ? tier("standard", p * 2 + c * 12 + cr * 0.2) : tier("long_context", p * 4 + c * 18 + cr * 0.4)
- `gemini-3-1-pro-preview`：`CacheRatio` None → 0.1；`billing_setting.billing_mode` None → tiered_expr；`billing_setting.billing_expr` None → len <= 200000 ? tier("standard", p * 2 + c * 12 + cr * 0.2) : tier("long_context", p * 4 + c * 18 + cr * 0.4)
- `gemini-3-flash`：`CacheRatio` 0.05 → 0.1
- `gemini-3-flash-agent`：`CacheRatio` 0.05 → 0.1
- `gemini-3-flash-preview`：`ModelRatio` 0.5 → 0.25；`CompletionRatio` 3 → 6.0
- `gemini-3-pro-image`：`ModelRatio` 0.15 → 1.0；`CompletionRatio` 100 → 6.0；`billing_setting.billing_mode` None → tiered_expr；`billing_setting.billing_expr` None → tier("standard", p * 2 + c * 12 + img_o * 120)
- `gemini-3-pro-image-preview`：`ModelRatio` 0.15 → 1.0；`CompletionRatio` 100 → 6.0；`CacheRatio` 0.25 → 删除覆盖；`ModelPrice` 0.4 → 删除覆盖；`billing_setting.billing_mode` None → tiered_expr；`billing_setting.billing_expr` None → tier("standard", p * 2 + c * 12 + img_o * 120)
- `gemini-3.1-flash-image`：`ModelRatio` 0.125 → 0.25；`CompletionRatio` 100 → 6.0；`ModelPrice` 0.2 → 删除覆盖；`billing_setting.billing_mode` None → tiered_expr；`billing_setting.billing_expr` None → tier("standard", p * 0.5 + c * 3 + img_o * 60)
- `gemini-3.1-flash-image-1k`：`ModelRatio` None → 0.25；`CompletionRatio` None → 6.0；`ModelPrice` 0.32 → 删除覆盖；`billing_setting.billing_mode` None → tiered_expr；`billing_setting.billing_expr` None → tier("standard", p * 0.5 + c * 3 + img_o * 60)
- `gemini-3.1-flash-image-2k`：`ModelRatio` None → 0.25；`CompletionRatio` None → 6.0；`ModelPrice` 0.64 → 删除覆盖；`billing_setting.billing_mode` None → tiered_expr；`billing_setting.billing_expr` None → tier("standard", p * 0.5 + c * 3 + img_o * 60)
- `gemini-3.1-flash-image-4k`：`ModelRatio` None → 0.25；`CompletionRatio` None → 6.0；`ModelPrice` 0.96 → 删除覆盖；`billing_setting.billing_mode` None → tiered_expr；`billing_setting.billing_expr` None → tier("standard", p * 0.5 + c * 3 + img_o * 60)
- `gemini-3.1-flash-image-preview`：`ModelRatio` 0.15 → 0.25；`CompletionRatio` 100 → 6.0；`CacheRatio` 0.25 → 删除覆盖；`ModelPrice` 0.2 → 删除覆盖；`billing_setting.billing_mode` None → tiered_expr；`billing_setting.billing_expr` None → tier("standard", p * 0.5 + c * 3 + img_o * 60)
- `gemini-3.1-flash-lite`：`CacheRatio` 0.05 → 0.1
- `gemini-3.1-flash-lite-preview`：`ModelRatio` 0.25 → 0.125；`CompletionRatio` 3 → 6.0；`CacheRatio` None → 0.1
- `gemini-3.1-pro`：`billing_setting.billing_mode` None → tiered_expr；`billing_setting.billing_expr` None → len <= 200000 ? tier("standard", p * 2 + c * 12 + cr * 0.2) : tier("long_context", p * 4 + c * 18 + cr * 0.4)
- `gemini-3.1-pro-high`：`billing_setting.billing_mode` None → tiered_expr；`billing_setting.billing_expr` None → len <= 200000 ? tier("standard", p * 2 + c * 12 + cr * 0.2) : tier("long_context", p * 4 + c * 18 + cr * 0.4)
- `gemini-3.1-pro-low`：`ModelRatio` 0.9 → 1.0；`billing_setting.billing_mode` None → tiered_expr；`billing_setting.billing_expr` None → len <= 200000 ? tier("standard", p * 2 + c * 12 + cr * 0.2) : tier("long_context", p * 4 + c * 18 + cr * 0.4)
- `gemini-3.1-pro-preview`：`billing_setting.billing_mode` None → tiered_expr；`billing_setting.billing_expr` None → len <= 200000 ? tier("standard", p * 2 + c * 12 + cr * 0.2) : tier("long_context", p * 4 + c * 18 + cr * 0.4)
- `gemini-3.1-pro-preview-customtools`：`CacheRatio` None → 0.1；`billing_setting.billing_mode` None → tiered_expr；`billing_setting.billing_expr` None → len <= 200000 ? tier("standard", p * 2 + c * 12 + cr * 0.2) : tier("long_context", p * 4 + c * 18 + cr * 0.4)
- `gemini-3.5-flash`：`ModelRatio` 0.75 → 0.15；`CompletionRatio` 6 → 8.333333333333334；`CacheRatio` 0.09999999999999999 → 0.1
- `gemini-3.5-flash-lite`：`CompletionRatio` 8.333333 → 8.333333333333334
- `gemini-3.6-flash-medium`：`ModelRatio` 0.75 → 0.375；`CacheRatio` None → 0.1

## 无当前官方对应价的保留条目

| 模型名 | 原因 |
|---|---|
| claude-3-5-sonnet-20240620 | 官方当前价目表无此型号或该旧型号已不再列价 |
| claude-3-5-sonnet-20241022 | 官方当前价目表无此型号或该旧型号已不再列价 |
| claude-3-7-sonnet | 官方当前价目表无此型号或该旧型号已不再列价 |
| claude-3-7-sonnet-20250219 | 官方当前价目表无此型号或该旧型号已不再列价 |
| claude-3-7-sonnet-20250219-thinking | 官方当前价目表无此型号或该旧型号已不再列价 |
| claude-3-haiku-20240307 | 官方当前价目表无此型号或该旧型号已不再列价 |
| claude-3-opus | 官方当前价目表无此型号或该旧型号已不再列价 |
| claude-3-opus-20240229 | 官方当前价目表无此型号或该旧型号已不再列价 |
| claude-3-sonnet-20240229 | 官方当前价目表无此型号或该旧型号已不再列价 |
| claude-3.5-sonnet-v2 | 官方当前价目表无此型号或该旧型号已不再列价 |
| claude-3.7-sonnet | 官方当前价目表无此型号或该旧型号已不再列价 |
| claude-opus-4-6-fast | 当前官方 fast 模式价目表不支持此旧型号 |
| claude-opus-4-7-fast | 当前官方 fast 模式价目表不支持此旧型号 |
| claude-sonnet-4-8 | 官方当前价目表无此型号或该旧型号已不再列价 |
| claude-sonnet-4-8-thinking | 官方当前价目表无此型号或该旧型号已不再列价 |
| gemini-1.5-flash-latest | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |
| gemini-1.5-pro-latest | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |
| gemini-2.0-flash | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |
| gemini-2.0-flash-001 | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |
| gemini-2.0-flash-exp-image-generation | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |
| gemini-2.0-flash-lite | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |
| gemini-2.0-flash-thinking-exp-01-21 | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |
| gemini-2.0-flash-thinking-exp-1219 | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |
| gemini-2.0-pro-exp-02-05 | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |
| gemini-2.0-pro-reasoner | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |
| gemini-2.5-flash-image | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |
| gemini-2.5-flash-image-preview | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |
| gemini-2.5-flash-lite-preview-06-17 | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |
| gemini-2.5-flash-lite-preview-09-2025 | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |
| gemini-2.5-flash-lite-preview-09-2025-thinking | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |
| gemini-2.5-flash-lite-preview-thinking-* | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |
| gemini-2.5-flash-preview-04-17 | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |
| gemini-2.5-flash-preview-04-17-nothinking | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |
| gemini-2.5-flash-preview-04-17-thinking | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |
| gemini-2.5-flash-preview-04-17:thinking | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |
| gemini-2.5-flash-preview-05-20 | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |
| gemini-2.5-flash-preview-05-20-nothinking | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |
| gemini-2.5-flash-preview-05-20-thinking | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |
| gemini-2.5-flash-preview-05-20:thinking | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |
| gemini-2.5-flash-preview-09-2025 | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |
| gemini-2.5-flash-preview-09-2025-thinking | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |
| gemini-2.5-pro-exp-03-25 | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |
| gemini-2.5-pro-preview-03-25 | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |
| gemini-2.5-pro-preview-05-06 | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |
| gemini-2.5-pro-preview-06-05 | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |
| gemini-2.5-pro-thinking-* | 通配符计费模式不会匹配动态OriginModelName，需具体请求模型名后才能配置阶梯 |
| gemini-3-5-flash | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |
| gemini-3-pro | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |
| gemini-3-pro-preview | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |
| gemini-3.5-flash-extra-low | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |
| gemini-3.5-flash-low | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |
| gemini-3.7-flash-high | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |
| gemini-3.7-flash-medium | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |
| gemini-embedding-001 | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |
| gemini-exp-1206 | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |
| gemini-flash-latest | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |
| gemini-flash-lite-latest | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |
| gemini-pro-agent | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |
| gemini-pro-latest | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |
| gemini-robotics-er-1.5-preview | 已下线/历史预览、自定义别名或当前官方价目表无法确定对应价格 |

## 来源

- https://ai.google.dev/gemini-api/docs/pricing
- https://platform.claude.com/docs/en/about-claude/pricing

按 2026-10-19 实时官方价目表执行；本次未创建未来调价自动任务。Argon 优惠价有效至 2026-11-30，Gemini 3.6/3.8 Flash 优惠价有效至 2026-12-31。
