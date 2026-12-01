# VPS22 Gemini / Claude 价格核查（2026-10-19）

数据库快照：2026-10-19T01:55:51.106999+08:00。只读核查，未修改生产价格。

范围：启用渠道声明的 8 个 Gemini、16 个 Claude 模型名称；检查 DB options、渠道模型映射、近 24h 消费日志、公开价格接口及本地结算实现。比较以官方 Standard 基础价为准，不含用户/渠道分组销售倍率。历史配置中未启用模型单独列出；不宣称所有过期预览/图片/音频/搜索服务费用均已核验。

## 当前发现

| 项目 | 当前配置 | 官方基准 / 解释 |
|---|---|---|
| gemini-3-flash 缓存读取 | ratio 0.05，$0.025/M | 对应 Gemini 3 Flash 标准 $0.05/M，应为 ratio 0.1；需确认是否有意折价 |
| gemini-3.1-flash-lite 缓存读取 | ratio 0.05，$0.0125/M | 标准 $0.025/M，应为 ratio 0.1；需确认是否有意折价 |
| gemini-3.5-flash 别名 | 输入/输出/读取 $1.50/$9/$0.15 每 M | 渠道 12 映射 gemini-3.5-flash-lite，官方 $0.30/$2.50/$0.03；当前不是对应上游模型的官方基础价 |
| claude-opus-5 缓存写入 | 5m ratio 1.3；1h 按实现衍生为 2.08 | 官方 1.25 / 2；对应 $6.50/$10.40 当前 vs $6.25/$10 官方，每 M 写入 token |
| 未启用 Gemini Pro 配置 | gemini-2.5-pro、gemini-3.1-pro/preview 未配阶梯表达式 | 官方超过 200K 输入 token 后切换高档；当前无启用渠道、近 24h 无消费记录 |
| 未启用 Gemini 2.5 Flash / Flash-Lite | CacheRatio 0.25 | 标准应为 0.1；当前无启用渠道、近 24h 无消费记录 |

## 正常项目

- Gemini 4 Argon：输入 $2/M、输出 $10/M、缓存读取 $0.10/M，CacheRatio 0.05，与当前官方 Standard 相符。按次组 group_model_price=1 是用户自定义按次销售机制。
- Gemini 3.8 Flash / high：$0.75/$3.75/$0.075 每 M，与当前官方价格相符。gemini-3.6-flash、gemini-3.7-flash 当前映射到 3.8-flash-high，且同价。
- 16 个启用 Claude 模型名称均显式配置 CreateCacheRatio；除 Opus 5 为 1.3 外，其余为 1.25。1h 按 5m 倍率乘 1.6 得到 2；无需独立 1h 配置项。
- Sonnet 5.5、Opus 5.5 的缓存读取倍率 0.05；Fable 5.1 为 0.025，与官方一致。
- 所检查 Gemini / Claude 模型无已启用 billing_expr，因此缓存倍率未被阶梯表达式覆盖。

## 缓存写入实际结算证据

近 24h 聚合快照中，Sonnet 5.5 有 239 条带 5m 写入记录，合计 3,255,085 token；Opus 5.5 有 55 条带 1h 写入记录，合计 1,198,137 token，倍率为 2。样本包括业务和探测日志，不作为用户营收统计。

| 消费日志 ID | 模型 / 缓存类型 | 按日志倍率复算 quota | 实际 quota |
|---|---|---:|---:|
| 3372919 | Opus 5 / 5m，倍率 1.3 | 212373 | 212373 |
| 3385198 | Opus 5.5 / 5m，倍率 1.25 | 66884 | 66884 |
| 3376911 | Opus 5.5 / 1h，倍率 2 | 42511 | 42511 |
| 3380222 | Sonnet 5.5 / 5m，倍率 1.25 | 2407 | 2407 |

用日志中的输入、输出、缓存读写 token、模型倍率、实际分组倍率复算，按生产样本的四舍五入得到以上结果。证明样本的缓存写入已计入费用，不只是显示字段。

## Gemini 缓存语义

Gemini 不应套用 Claude 的 5m=1.25x / 1h=2x 写入机制。Argon 仅支持隐式缓存，缓存未命中的正常输入按输入价计费，命中部分按读取价计费。支持显式缓存的其他 Gemini 模型另有存储费用（按 token × 保存时间）；没有 CreateCacheRatio 不等于漏配 Claude 式写入费。未对显式缓存存储端点收费能力进行端到端验证。

## 启用模型的原始基础倍率

| 模型 | ModelRatio | CompletionRatio | CacheRatio | CreateCacheRatio |
|---|---:|---:|---:|---:|
| claude-fable-5-1 | 5 | 5 | 0.025 | 1.25 |
| claude-haiku-4-5 | 0.5 | 5 | 0.1 | 1.25 |
| claude-haiku-4.5 | 0.5 | 5 | 0.1 | 1.25 |
| claude-opus-4-5 | 2.5 | 5 | 0.1 | 1.25 |
| claude-opus-4-6 | 2.5 | 5 | 0.1 | 1.25 |
| claude-opus-4-6-thinking | 2.5 | 5 | 0.1 | 1.25 |
| claude-opus-4-7 | 2.5 | 5 | 0.1 | 1.25 |
| claude-opus-4-8 | 2.5 | 5 | 0.1 | 1.25 |
| claude-opus-4.5 | 2.5 | 5 | 0.1 | 1.25 |
| claude-opus-5 | 2.5 | 5 | 0.1 | 1.3 |
| claude-opus-5-5 | 2 | 5 | 0.05 | 1.25 |
| claude-sonnet-4-5 | 1.5 | 5 | 0.1 | 1.25 |
| claude-sonnet-4-6 | 1.5 | 5 | 0.1 | 1.25 |
| claude-sonnet-4.5 | 1.5 | 5 | 0.1 | 1.25 |
| claude-sonnet-5 | 1 | 5 | 0.1 | 1.25 |
| claude-sonnet-5-5 | 1 | 5 | 0.05 | 1.25 |
| gemini-3-flash | 0.25 | 6 | 0.05 | — |
| gemini-3.1-flash-lite | 0.125 | 6 | 0.05 | — |
| gemini-3.5-flash | 0.75 | 6 | 0.1 | — |
| gemini-3.6-flash | 0.375 | 5 | 0.1 | — |
| gemini-3.7-flash | 0.375 | 5 | 0.1 | — |
| gemini-3.8-flash | 0.375 | 5 | 0.1 | — |
| gemini-3.8-flash-high | 0.375 | 5 | 0.1 | — |
| gemini-4-argon | 1 | 5 | 0.05 | — |

ModelRatio × 2 = 输入美元/M；输出、缓存读写单价分别为输入价乘对应倍率。

## 官方来源

- https://ai.google.dev/gemini-api/docs/pricing
- https://platform.claude.com/docs/en/about-claude/pricing

价格按此次实时抓取内容。Argon 当前优惠价至 2026-11-30，官方标注自 2026-12-01 调整；Gemini 3.8 Flash 当前优惠价至 2026-12-31。
