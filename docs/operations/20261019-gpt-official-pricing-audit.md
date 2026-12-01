# VPS22 GPT / OpenAI 官方价格核对与修正

完成时间：2026-10-19T02:41:36.228277+08:00（北京时间）。

## 结论

原配置并非全部正确。GPT-6.1 Sol、GPT-6 Sol、GPT-6 Astra 的 Standard 阶梯表达式原本正确，并且已经包含缓存读取和写入价格。GPT-5.6 Sol 价格过期，部分旧表达式使用 p 而不是 len 判断上下文档位；若命中缓存，会错误降低用于判断的长度。

本次核对 37 个已有配置的官方标准文本模型；修改 23 个模型/别名的 38 个字段，涉及 6 个设置映射。已通过管理 API 同步 blue:3001 / green:3002，读回验证两实例与数据库一致。

7 个启用模型名：`codex-auto-review`, `gpt-5.6-sol`, `gpt-5.6-terra`, `gpt-6-astra`, `gpt-6-sol`, `gpt-6.1-sol`, `gpt-oss-120b`。其中 5 个官方标准模型已核对；codex-auto-review 是上游提供的标识，其公开模型身份和独立定价尚未确认；gpt-oss-120b 为第三方托管模型。

## 关键修正

- GPT-5.6 Sol：短上下文输入/缓存读/缓存写/输出由 5/0.5/6.25/30 改为 4/0.4/5/20；长上下文由 10/1/12.5/45 改为 8/0.8/10/30。官方当前促销至少持续到 2026-11-21。
- GPT-5.6 系列及现有相关别名：阶梯条件改为完整输入上下文 len <= 272000，缓存不再导致档位误判。
- GPT-5.4、GPT-5.4 Pro、GPT-5.5、GPT-5.5 Pro：补齐官方长上下文阶梯。它们目前没有启用渠道。
- GPT-5.1、GPT-5.2、o3、o4-mini：补齐缓存读取倍率。
- GPT-5.2 Pro：输入 18.9、输出 151.2 改为官方 21、168。
- GPT-6 系列：保留原正确的计费表达式；普通倍率表补齐输入/输出/缓存条目，避免配置页面空缺。普通倍率表此前空白不表示表达式没有计费。
- gpt-5.6 为官方明确指向 Sol 的别名，同步 Sol 定价。
- 部分 CompletionRatio 是显式补齐；例如 o3-pro 存储值为 2，但运行时锁定为 4，不能据存储值认定原实际输出价错误。

## 官方 Standard 基础价格

单位：美元 / 百万 tokens，未乘销售分组倍率。下表“短 / 长”分别表示输入 <=272K / >272K；长上下文价格适用于整次请求。

| 模型 | 输入 短/长 | 缓存读 短/长 | 缓存写 短/长 | 输出 短/长 |
|---|---:|---:|---:|---:|
| gpt-6-astra | 10 / 20 | 1 / 2 | 12.5 / 25 | 50 / 75 |
| gpt-6.1-sol | 2 / 4 | 0.1 / 0.2 | 2.5 / 5 | 10 / 15 |
| gpt-6-sol | 2 / 4 | 0.2 / 0.4 | 2.5 / 5 | 10 / 15 |
| gpt-5.6-sol | 4 / 8 | 0.4 / 0.8 | 5 / 10 | 20 / 30 |
| gpt-5.6-terra | 2 / 4 | 0.2 / 0.4 | 2.5 / 5 | 12 / 18 |
| gpt-5.6-luna | 0.2 / 0.4 | 0.02 / 0.04 | 0.25 / 0.5 | 1.2 / 1.8 |
| gpt-5.5 | 5 / 10 | 0.5 / 1 | — | 30 / 45 |
| gpt-5.5-pro | 30 / 60 | — | — | 180 / 270 |
| gpt-5.4 | 2.5 / 5 | 0.25 / 0.5 | — | 15 / 22.5 |
| gpt-5.4-mini | 0.75 | 0.075 | — | 4.5 |
| gpt-5.4-nano | 0.2 | 0.02 | — | 1.25 |
| gpt-5.4-pro | 30 / 60 | — | — | 180 / 270 |
| gpt-5.2 | 1.75 | 0.175 | — | 14 |
| gpt-5.2-pro | 21 | — | — | 168 |
| gpt-5.1 | 1.25 | 0.125 | — | 10 |
| gpt-5 | 1.25 | 0.125 | — | 10 |
| gpt-5-mini | 0.25 | 0.025 | — | 2 |
| gpt-5-nano | 0.05 | 0.005 | — | 0.4 |
| gpt-5-pro | 15 | — | — | 120 |
| gpt-4.1 | 2 | 0.5 | — | 8 |
| gpt-4.1-mini | 0.4 | 0.1 | — | 1.6 |
| gpt-4.1-nano | 0.1 | 0.025 | — | 0.4 |
| gpt-4o | 2.5 | 1.25 | — | 10 |
| gpt-4o-2024-05-13 | 5 | — | — | 15 |
| gpt-4o-mini | 0.15 | 0.075 | — | 0.6 |
| o1 | 15 | 7.5 | — | 60 |
| o1-pro | 150 | — | — | 600 |
| o3-pro | 20 | — | — | 80 |
| o3 | 2 | 0.5 | — | 8 |
| o4-mini | 1.1 | 0.275 | — | 4.4 |
| o3-mini | 1.1 | 0.55 | — | 4.4 |
| gpt-4-turbo-2024-04-09 | 10 | — | — | 30 |
| gpt-4-0613 | 30 | — | — | 60 |
| gpt-3.5-turbo | 0.5 | — | — | 1.5 |
| gpt-3.5-turbo-0125 | 0.5 | — | — | 1.5 |
| gpt-3.5-turbo-1106 | 1 | — | — | 2 |
| gpt-3.5-turbo-instruct | 1.5 | — | — | 2 |

## 验证与边界

- 20 个真实 billingexpr 引擎用例通过：精确 272000 / 272001 边界、缓存密集长上下文、缓存读取和写入计价。未发送付费模型探测请求。
- 最近 24 小时读取了 257 条客户消费日志：GPT-5.6 Sol 159 条、GPT-6 Astra 95 条、GPT-6.1 Sol 3 条。旧 Sol 请求日志的 expr_b64 确认使用旧价。Astra 有 2 条超过 272K 的请求，日志均匹配 long_context。
- 此日志样本没有非零缓存写入记录，因此本次验证了缓存写入配置和表达式计算，不能宣称已用真实写缓存请求验证全链路。
- GPT-6 Sol 在该 24 小时窗口没有消费样本，验证依据为运行时配置和表达式测试。
- 保留现有 GroupRatio / GroupGroupRatio / 分组按次价格；Gemini、Claude 条目均保持本轮开始时状态。
- 历史日志、用户余额和渠道启用状态未修改。
- codex-auto-review：保留原有 GPT-5.6 Luna 价，仅修正上下文判断；当前启用渠道未提供可证明其实际上游身份的映射，不能保证该别名价格与实际模型相符。
- gpt-oss-120b 映射到 gpt-oss-120b-medium，使用第三方托管价，不能以 OpenAI 标准 API 价格表验证。
- 其他自定义后缀、历史快照及多模态型号不在这 37 个标准文本型号结论内。例如 gpt-5.6-sol-high 保留原自定义单价，只修正原表达式的上下文判断；gpt-5.6-sol-openai-compact 没有套用猜测映射。
- Fast/Ultrafast、Flex/Batch、地区处理附加费、工具费用和多模态细分不包含在本次 Standard 文本基础价一致结论中。

## 备份

VPS22：`/var/backups/new-api/pricing-align-20261018T184135Z`。包含 plan-and-before.json、progress.json、verified.json。

## 官方来源

- [OpenAI API Pricing](https://developers.openai.com/api/docs/pricing)
- [GPT-6.1 Sol](https://developers.openai.com/api/docs/models/gpt-6.1-sol)
- [GPT-6 Sol](https://developers.openai.com/api/docs/models/gpt-6-sol)
- [GPT-5.6 Sol](https://developers.openai.com/api/docs/models/gpt-5.6-sol)

## 字段变更明细

| 模型 | 设置 | 修改前 | 修改后 |
|---|---|---|---|
| gpt-5.6 | ModelRatio | `2.5` | `2.0` |
| gpt-5.2-pro | ModelRatio | `9.45` | `10.5` |
| gpt-5.6-sol | ModelRatio | `2.5` | `2.0` |
| gpt-6-astra | ModelRatio | `None` | `5.0` |
| gpt-6.1-sol | ModelRatio | `None` | `1.0` |
| o3-pro | CompletionRatio | `2` | `4.0` |
| gpt-5.6 | CompletionRatio | `6` | `5.0` |
| gpt-5.6-sol | CompletionRatio | `6` | `5.0` |
| gpt-6-astra | CompletionRatio | `None` | `5.0` |
| gpt-6.1-sol | CompletionRatio | `None` | `5.0` |
| gpt-4-turbo-2024-04-09 | CompletionRatio | `None` | `3.0` |
| gpt-4-0613 | CompletionRatio | `None` | `2.0` |
| gpt-6-astra | CacheRatio | `None` | `0.1` |
| gpt-6.1-sol | CacheRatio | `None` | `0.05` |
| gpt-5.2 | CacheRatio | `None` | `0.1` |
| gpt-5.1 | CacheRatio | `None` | `0.1` |
| o3 | CacheRatio | `None` | `0.25` |
| o4-mini | CacheRatio | `None` | `0.25` |
| gpt-6-astra | CreateCacheRatio | `None` | `1.25` |
| gpt-6.1-sol | CreateCacheRatio | `None` | `1.25` |
| gpt-6-sol | CreateCacheRatio | `None` | `1.25` |
| gpt-5.6 | CreateCacheRatio | `None` | `1.25` |
| gpt-5.5 | billing_setting.billing_mode | `None` | `tiered_expr` |
| gpt-5.5-pro | billing_setting.billing_mode | `None` | `tiered_expr` |
| gpt-5.4 | billing_setting.billing_mode | `None` | `tiered_expr` |
| gpt-5.4-pro | billing_setting.billing_mode | `None` | `tiered_expr` |
| gpt-5.6 | billing_setting.billing_expr | `p <= 272000 ? tier("standard", p * 5 + c * 30 + cr * 0.5 + cc * 6.25) : tier("long_context", p * 10 + c * 45 + cr * 1 + cc * 12.5)` | `len <= 272000 ? tier("standard", p * 4 + c * 20 + cr * 0.4 + cc * 5) : tier("long_context", p * 8 + c * 30 + cr * 0.8 + cc * 10)` |
| gpt-5.6-sol | billing_setting.billing_expr | `p <= 272000 ? tier("standard", p * 5 + c * 30 + cr * 0.5 + cc * 6.25) : tier("long_context", p * 10 + c * 45 + cr * 1 + cc * 12.5)` | `len <= 272000 ? tier("standard", p * 4 + c * 20 + cr * 0.4 + cc * 5) : tier("long_context", p * 8 + c * 30 + cr * 0.8 + cc * 10)` |
| gpt-5.6-luna | billing_setting.billing_expr | `p <= 272000 ? tier("standard", p * 0.2 + c * 1.2 + cr * 0.02 + cc * 0.25) : tier("long_context", p * 0.4 + c * 1.8 + cr * 0.04 + cc * 0.5)` | `len <= 272000 ? tier("standard", p * 0.2 + c * 1.2 + cr * 0.02 + cc * 0.25) : tier("long_context", p * 0.4 + c * 1.8 + cr * 0.04 + cc * 0.5)` |
| gpt-5.6-terra | billing_setting.billing_expr | `p <= 272000 ? tier("standard", p * 2 + c * 12 + cr * 0.2 + cc * 2.5) : tier("long_context", p * 4 + c * 18 + cr * 0.4 + cc * 5)` | `len <= 272000 ? tier("standard", p * 2 + c * 12 + cr * 0.2 + cc * 2.5) : tier("long_context", p * 4 + c * 18 + cr * 0.4 + cc * 5)` |
| gpt-5.6-sol-high | billing_setting.billing_expr | `p <= 272000 ? tier("standard", p * 5 + c * 30 + cr * 0.5 + cc * 6.25) : tier("long_context", p * 10 + c * 45 + cr * 1 + cc * 12.5)` | `len <= 272000 ? tier("standard", p * 5 + c * 30 + cr * 0.5 + cc * 6.25) : tier("long_context", p * 10 + c * 45 + cr * 1 + cc * 12.5)` |
| codex-auto-review | billing_setting.billing_expr | `p <= 272000 ? tier("standard", p * 0.2 + c * 1.2 + cr * 0.02 + cc * 0.25) : tier("long_context", p * 0.4 + c * 1.8 + cr * 0.04 + cc * 0.5)` | `len <= 272000 ? tier("standard", p * 0.2 + c * 1.2 + cr * 0.02 + cc * 0.25) : tier("long_context", p * 0.4 + c * 1.8 + cr * 0.04 + cc * 0.5)` |
| gpt-5.6-luna-high | billing_setting.billing_expr | `p <= 272000 ? tier("standard", p * 0.2 + c * 1.2 + cr * 0.02 + cc * 0.25) : tier("long_context", p * 0.4 + c * 1.8 + cr * 0.04 + cc * 0.5)` | `len <= 272000 ? tier("standard", p * 0.2 + c * 1.2 + cr * 0.02 + cc * 0.25) : tier("long_context", p * 0.4 + c * 1.8 + cr * 0.04 + cc * 0.5)` |
| gpt-5.6-terra-high | billing_setting.billing_expr | `p <= 272000 ? tier("standard", p * 2 + c * 12 + cr * 0.2 + cc * 2.5) : tier("long_context", p * 4 + c * 18 + cr * 0.4 + cc * 5)` | `len <= 272000 ? tier("standard", p * 2 + c * 12 + cr * 0.2 + cc * 2.5) : tier("long_context", p * 4 + c * 18 + cr * 0.4 + cc * 5)` |
| gpt-5.5 | billing_setting.billing_expr | `None` | `len <= 272000 ? tier("standard", p * 5 + c * 30 + cr * 0.5) : tier("long_context", p * 10 + c * 45 + cr * 1)` |
| gpt-5.5-pro | billing_setting.billing_expr | `None` | `len <= 272000 ? tier("standard", p * 30 + c * 180) : tier("long_context", p * 60 + c * 270)` |
| gpt-5.4 | billing_setting.billing_expr | `None` | `len <= 272000 ? tier("standard", p * 2.5 + c * 15 + cr * 0.25) : tier("long_context", p * 5 + c * 22.5 + cr * 0.5)` |
| gpt-5.4-pro | billing_setting.billing_expr | `None` | `len <= 272000 ? tier("standard", p * 30 + c * 180) : tier("long_context", p * 60 + c * 270)` |

## codex-auto-review 公开资料复核（2026-10-19 13:51 北京时间）

此前直接称 codex-auto-review 为“自定义别名”缺少依据，已更正为“上游提供的标识，公开模型身份及独立定价未确认”。

- 已读取 [OpenAI Auto-review 官方文档](https://learn.chatgpt.com/docs/sandboxing/auto-review)：官方说明这是由独立 reviewer agent 审核沙箱边界审批的功能；该页面没有给出 codex-auto-review 的每百万 token 独立价格，也没有声明其等同于 GPT-5.6 Luna。
- 已读取 [OpenAI API 模型目录](https://developers.openai.com/api/docs/models)及[价格表](https://developers.openai.com/api/docs/pricing)：没有找到 codex-auto-review 精确名称的条目。
- 已直接请求 [OpenRouter 当前模型目录 API](https://openrouter.ai/api/v1/models)：对返回模型记录搜索 auto-review，没有匹配项；OpenRouter 站内精确名称搜索同样没有结果。这只说明当前公开目录中未查到，不证明该标识不存在或从未被支持。
- VPS22 两实例最新读回一致：短上下文输入/缓存读/缓存写/输出为 0.2/0.02/0.25/1.2 美元每百万 tokens；输入超过 272000 时为 0.4/0.04/0.5/1.8。这与原先采用的 GPT-5.6 Luna 费率相同，但费率相同不能证明模型相同。
- 本轮未修改生产价格。公开资料不足以把现有售价标注为“已验证的 codex-auto-review 官方价”，也不能根据功能名称将其改成免费。
