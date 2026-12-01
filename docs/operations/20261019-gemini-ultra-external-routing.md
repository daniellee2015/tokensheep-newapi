# Gemini Ultra 两个外部上游接入与成本核对

> 后续更新：用户反馈 own 失败未重试，经查为 CPA 的 `400 model_not_found / unknown provider for model` 提前结束请求，并且 Ultra 未纳入独立池规则。修复、当前启停快照与验证见 [Ultra fallback 修复记录](20261019-gemini-ultra-fallback-fix.md)。下文渠道状态为接入当时快照，不能替代最新状态。

日期：2026-10-19（北京时间）。用户提供两个上游 key，指定 Gemini Ultra，并确认 hoolooai 按量采购倍率 0.28、本站按量销售倍率 0.3。本文件不含密钥。

## 配置与状态

| 渠道 | 上游 | 分组 | 状态 |
| --- | --- | --- | --- |
| 159 | api.zzzrouter.com | gemini-ultra | 用户明确要求后已启用；priority=0，weight=50，auto_ban=0，低优先级备用 |
| 160 | api.zzzrouter.com | gemini-ultra-per-call | 用户明确要求后已启用；priority=0，weight=50，auto_ban=0，低优先级备用 |
| 161 | pool.hoolooai.com | gemini-ultra | 启用；type=24，priority=10，weight=50，auto_ban=0 |
| 162 | pool.hoolooai.com | gemini-ultra-per-call | 已录入，停用；未把按量采购流量接入固定按次销售 |

对外模型统一为 gemini-4-argon。zzzrouter 暂存映射至 gemini-4-argon-high；hoolooai 使用其模型目录公布的 gemini-4-argon，不虚构 high 别名。161 与原按量渠道 148 同优先级、同权重，参与正常分流。原按次渠道 149、现有价格和现有 Gemini 146 专用备用规则未修改；新 Ultra 渠道不因此自动加入那条六模型备用链。

两把 key 按计费分组拆成四条渠道，允许独立控制按量和按次接流量。后续用户明确要求 zzz 同时接入按次和按量、hool 仅按量，因此启用 159 / 160，162 保持停用。zzz 复测仍超过 65 秒超时，故保留低优先级；它是已启用的备用候选，不代表上游已恢复。现有重试规则允许时才会尝试，不能承诺所有额度 429 或长 Retry-After 均会走到它。

## 验证

- 两个上游的 /v1/models 均可读取到 Gemini 4 Argon。
- hoolooai 原生 Gemini 最小请求 HTTP 200，有 candidates；通过 VPS22 new-api 的渠道测试也成功，约 5.13 秒。
- zzzrouter High 原生请求、生产网关测试和普通型号 OpenAI 请求分别发生超时。随后通过其 /api/log/token 读取到对应型号的失败日志：`status_code=503, auth_exhausted: no available account ... antigravity: both free quota and credit in cooldown`。日志中的这些失败 quota=0。
- 生产通过管理 API 添加渠道、启用 161、调整 161 权重层级；数据库渠道及 abilities 回读核对。未直接修改数据库渠道记录。
- 22:38 北京时间再次经管理 API 启用 159 / 160，abilities 均 enabled=true；161 仍启用，162 仍停用。zzz 再次网关测试 65 秒超时。没有因启用而上调到正常首选层级。

## 按量利润

本站 wholesale-plus → gemini-ultra 的有效倍率为 0.3，基础配置为输入 $2/M、输出 $10/M、缓存读取 $0.1/M。该倍率不代表所有用户组的销售价。

zzzrouter 公共 /api/pricing 显示 Ultra 组倍率 0.25，Argon 的实际 tiered_expr 为 `p * 2 + cr * 0.1 + ai * 2 + c * 10`；不应使用同一条记录里的旧 model_ratio=37.5 替代表达式。0.25 是公开报价，尚无成功调用账单证实所给 token 的实际结算倍率。hoolooai 的 0.28 由用户确认，本次未取得其完整价目表。

在相同基础价格、token 统计、缓存和思考 token 计费口径、充值价值与币种一致的前提下：

| 上游 | 采购倍率 | 销售倍率 | 销售毛利率 | 每 100 销售额对应采购成本 |
| --- | ---: | ---: | ---: | ---: |
| zzzrouter | 0.25（公开报价） | 0.3 | 16.67% | 83.33 |
| hoolooai | 0.28（用户确认） | 0.3 | 6.67% | 93.33 |

销售毛利率=(销售倍率−采购倍率)/销售倍率。充值手续费、汇兑、失败或重试产生的额外收费，以及两侧 usage / 缓存统计差异，均未包含。hoolooai 的毛利空间较薄，不能把 6.67% 当成净利润保证。

## 固定 0.07 按次的风险

本站 wholesale-plus → gemini-ultra-per-call：分组模型单价 1 × 分组倍率 0.07 = 每次 0.07 计费单位。原有按次合同未修改。

对当时最近 24 小时原 CPA 按次成功日志抽样，共 5664 次，使用已记录输入、输出、缓存 token 按基础价重算：平均约 0.264545/次。若同一用量在另一上游以相同缓存命中和统计口径收费，则估算：

- 采购倍率 0.25：平均成本 0.066136/次，卖 0.07 仅有约 5.52% 的销售毛利；约 31.04% 单次请求成本超过 0.07，P95 成本约 0.217933。
- 采购倍率 0.28：平均成本约 0.074073/次，高于 0.07，未计其他费用已约亏 5.82% 销售额。

这是历史流量的假设重算，不是两个新上游的实付账单。缓存命中可能因换供应商、模型档位或请求结构而改变。按次并非必然不能卖，但必须配套上下文、输出和思考预算上限，或按长度分档；当前不限长度的 0.07 不适合直接承接这批按量采购请求。

## 备份

VPS22：`/data/new-api/backups/gemini-ultra-external-20261019T142135Z/`。包含新增前非敏感渠道快照、创建结果、网关测试和最终路由状态。上游密钥仅存生产渠道配置，不复制进本说明或普通备份。

后续启用快照：`/data/new-api/backups/gemini-ultra-enable-zzz-20261019T143859Z/`，记录 159 / 160 启用前后非敏感配置及 abilities。

回退本次全部外部接流量：通过渠道状态接口停用 159 / 160 / 161。保留既有 148 / 149 与全部价格配置；不要覆盖其他渠道或恢复整个数据库。
