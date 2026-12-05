# 640 项未使用声明分类核查

> 当前第三十六批扫描结果：511 项，详见 [最新核查](UNUSED_DECLARATIONS_WIRING_20261205.md)。以下为各批历史证据，不是当前数量。

日期：2026-12-05（Asia/Shanghai）。工作树：`main`，HEAD：`ba9fdc015e9b8ccdbe918c5144e1c6c778223ab8`，包含已有未提交修改。

> 后续清理：用户确认可删除无用遗留后，已删除 U001、U094、U095、U340、U348、U575 共 6 项。下文及 TSV/JSON 保留清理前的 640 项证据快照，不代表当前仍有这些声明。逐项删除理由和本批验证见 [清理记录](RELEASE_BLOCKERS_REMEDIATION_20261205.md#第三批确证清理与共享功能保护2026-12-05)。其余 634 项没有在本批删除或接入。

> 第五批继续复核 42 项，确认删除其中 11 项；该批扫描为 623 项 unused。第六批进一步确认并删除 17 项，扫描为 606 项。第七批再删除 11 项，最新 Linux/amd64 扫描为 595 项，无新增其他告警。详情见 [第五批复核](UNUSED_DECLARATIONS_FOLLOWUP_20261205.md)、[第六批清理](UNUSED_DECLARATIONS_CLEANUP_20261205.md) 和 [第七批清理及当前清单](UNUSED_DECLARATIONS_REMAINING_20261205.md)。下文仍是原 640 项历史分类，保留项不代表已验收。

## 结论

后续第四批另行清理了三个退役模块中遗漏的 provider_profit_* 生产调用链，包括 3 条路由、14 个 Go 文件、2 个旧 SQL 测试脚本及专属数据库对象的前向清理迁移。共享供应商认证入口也移除了仅服务旧账单扫描的分支。该批不改变原 634 项 unused 清单；清理详情和回归证据见清理记录。不能以 unused 数量不变推断此次没有清理代码。

本轮完成 **640/640 条的静态分类和精确符号引用扫描，涉及 152 个文件**。不是 640 个功能，也不是 640 条可删除代码。
本轮只新增核查材料，没有删除/接入业务实现、修改计费、修改数据库、提交、推送或部署。

| 分类 | 声明数 | 含义与处理 |
| --- | ---: | --- |
| 确认冗余 | 5 | 无消费者的空壳包装或常量，已核对具体内容。可进入独立删除与回归批次；本轮未删。 |
| 未接入链路 | 609 | 有可辨识业务职责的实现或链内依赖，默认 Linux 主构建分析仍判定不可达。保留并按功能核对入口，不代表实现正确或需求仍有效。 |
| 特殊用途 | 6 | 有明确 integration-only 桥接消费者，但当前测试没有实际调用桥接。保留，不能标记为已测试覆盖。 |
| 待确认意图 | 20 | 代码职责可读，但应保留/接入还是被新实现替代，缺少充分证据；禁止自动删除或接入。 |
| 合计 | 640 | 640 条均有记录，没有为凑三类而把不确定项硬归为冗余。 |

**“未接入”是这批声明的静态状态，不等于对应整个模块失效；“有业务职责”也不等于“已经验收的有效代码”。**
20 条待确认项仍未得出最终去留结论，因而不能宣称所有声明的生命周期核查已结束。

逐项明细：[TSV 清单](UNUSED_DECLARATIONS_AUDIT_20261205.tsv)；完整引用位置和文件 SHA-256：[JSON 证据](UNUSED_DECLARATIONS_AUDIT_20261205.json)。
TSV 每条均含 ID、类别、功能、文件/行、声明名、精确引用、理由和处理建议。

## 确认冗余

| ID | 声明 | 核查依据 |
| --- | --- | --- |
| U094 | [`(*OpenAIGatewayService).astraRouteFailover`](../backend/internal/service/astra_route_failover.go#L7) | 函数无条件返回传入 err，无副作用、无引用；仅删除空壳声明不会删除任何实际路由行为。 |
| U095 | [`(*OpenAIGatewayService).checkAstraSchedulingRoute`](../backend/internal/service/astra_route_failover.go#L11) | 函数无条件返回 nil，无副作用、无引用；不包含 readiness 校验。 |
| U340 | [`excelBPSModelPermissionFilterReason`](../backend/internal/service/openai_excel_bps_model_cooldown.go#L11) | 无人引用的纯字符串常量；只清理该声明，不清理 BPS 模型权限 cooldown。 |
| U348 | [`excelBPSRateLimitedFilterReason`](../backend/internal/service/openai_excel_bps_ratelimit.go#L21) | 无人引用的纯字符串常量；真实限流错误另用 ExcelBPSRateLimitedReason，cooldown 实现保留。 |
| U575 | [`quality5xxPendingKey`](../backend/internal/service/quality_5xx_trigger.go#L15) | 无人引用的 qualityqueue.PendingKey 别名；Redis 队列实现直接使用 qualityqueue 包内 PendingKey。 |

这里仅确认以上五个声明，**不是批准删除其所在文件或整个 Astra/BPS/质量检测模块**。
其中 qualityqueue 的 Redis 实现仍直接使用自身 PendingKey；BPS 真实错误常量和 cooldown 逻辑保留。

## 特殊用途

| ID | 声明 | 核查依据 |
| --- | --- | --- |
| U057 | [`(*AccountOpsService).observeThreshold`](../backend/internal/service/account_ops_once.go#L96) | 仅 account_ops_integration_helper.go:14 在 integration 构建中调用。桥接 ObserveThresholdForTesting 在当前测试文件中无消费者，属于测试入口设计，不是测试通过或生产生效证据。 |
| U578 | [`(*ScheduledTestRunnerService).startQualityTriggers`](../backend/internal/service/quality_5xx_trigger.go#L66) | 仅 quality_quota_integration_helper.go:32 在 integration 构建中调用。桥接 StartQuotaTriggerWorkerForTesting 在当前测试文件中无消费者；同时保留生产 worker 尚未接入的风险标记。 |
| U579 | [`(*ScheduledTestRunnerService).runQualityTriggeredAccount`](../backend/internal/service/quality_5xx_trigger.go#L123) | integration 桥接启动的 startQualityTriggers 调用此 worker；单独 integration 扫描不再报告本项。当前测试未调用该桥接，仍不代表生产启动或真实测试覆盖。 |
| U581 | [`qualitySignalCovered`](../backend/internal/service/quality_5xx_trigger.go#L252) | integration 桥接启动的 worker 使用覆盖判定；单独 integration 扫描不再报告本项。属于条件构建可达依赖，当前测试未调用桥接。 |
| U588 | [`triggerCancel`](../backend/internal/service/scheduled_test_runner_service.go#L25) | startQualityTriggers 在 integration 桥接中设置的取消字段；单独 integration 扫描不再报告本项。默认生产启动链仍缺失。 |
| U589 | [`triggerWG`](../backend/internal/service/scheduled_test_runner_service.go#L26) | startQualityTriggers 在 integration 桥接中使用的 worker 等待字段；单独 integration 扫描不再报告本项。默认生产启动链仍缺失。 |

需要更正此前核查说明中的容易误解之处：存在 integration helper 不意味着现有集成测试调用了它。
本轮精确类型引用及全仓符号检索仅发现两处 helper 到实现的调用，没有找到当前测试文件对对应 helper 的调用。单独 integration 扫描进一步确认其四条依赖也因桥接而可达，因此特殊用途共 6 条，而非仅两条直接入口。
特别是 startQualityTriggers 仍同时存在生产启动链缺口；不能用“特殊用途”掩盖 worker 未启动的问题。

## 待确认项

| 范围 | 声明数 | 为什么暂不下删除或启用结论 |
| --- | ---: | --- |
| 独立 model_billing 附加倍率及缓存/费用字段 | 9 | 其 applyModelBillingMultiplier 直接再次乘 ActualCost，默认规则含 gpt-6-luna* 的 10 倍配置。与当前渠道基础价乘分组倍率不是同一套规则，盲接可能重复收费。 |
| 观察员初始化、资源授予及选项判断 | 6 | 涉及角色、专属分组、余额/并发，不能根据未引用推定授权策略应启用或退役。 |
| Prism 管理调用包装和错误描述 | 3 | 真实推理走 callPrismBrowserForCaller，旧管理包装是否仍需要尚不确定；不能为了 lint 恢复绕过 caller 隔离的调用。 |
| startBackgroundService | 1 | 虽是短包装，但包含 RunsBackgroundJobs 角色守卫，未证明所有直接 Start 调用都有等价限制。 |
| resetCodexHarvestFlow | 1 | 清空进程内观测状态，没有当前消费者；可能是遗留测试辅助，也可能是未开放的清理能力，缺少明确用途证据。 |

上述 20 条的 ID 和定位均在 TSV/JSON 中；它们的“未引用”已确认，但最终“冗余/仍需接入”的判断没有确认。

## 功能分布及接入边界

以下计数覆盖全部类别，不只统计未接入类；每条声明只归属一个主功能分组。

| 功能 | 声明数 | 分类 | 边界与证据说明 |
| --- | ---: | --- | --- |
| 账号列表与历史平台筛选 | 3 | 未接入链路 | 专用并发排序入口、platform 参数解析与 SQL 条件辅助未进入当前入口；不等于账号列表或现有并发显示不可用。 |
| AI 运维代理初始化 | 1 | 未接入链路 | newAIOpsProxyFromEnv 无调用；NewOpsHandler 只注入 opsService，环境配置代理没有构造进入 handler。 |
| 支付实例报价与手续费 | 8 | 未接入链路 | 实例报价上下文读取、分支付方式费率聚合及校验存在未引用实现；只说明这些扩展未接入，不推翻现有 GM/支付流程。禁止为消除告警改变扣款规则。 |
| Astra 节点轮换拒绝记录 | 1 | 未接入链路 | reject 用于缓存节点/主机拒绝窗口，但未被调用；缓存存在不等于失败观察已写入。 |
| 自动授信扣款与历史 | 2 | 未接入链路 | advanceAutoCreditAfterDebit 与授信历史读取入口未调用，涉及额度、扣款及审计，不能作为普通工具函数删除。 |
| 批量图片资金归属 | 1 | 未接入链路 | 独立 owned-money 事务实现未调用，需对照当前批量图片资金闭环与迁移核对，不能替换现行 capture/release。 |
| 渠道近期采样展示 | 12 | 未接入链路 | attachRecentSampleBuckets 无调用，查询、分桶、直方图和 ignored 样本为此链依赖；不是 12 个独立功能。 |
| BPS HTTP 协议回退 | 7 | 未接入链路 | HTTP/2 故障记录、短期 HTTP/1 试用与响应体反馈没有主构建消费者；不能把自动重放直接接入生产。 |
| 上游路由运行时字段 | 3 | 未接入链路 | upstreamRoutes/upstreamRoutesErr 供区域路由辅助使用；bpsHTTP2Fallbacks 供 BPS 协议回退辅助使用。各辅助主入口未接入。 |
| 发送前 TLS 重试 | 2 | 未接入链路 | doWithOpenAIPreRequestRetry 无调用，其 TLS 分类器只在候选链中使用；需证明请求尚未提交，不能直接扩大重试。 |
| 区域出口路由 | 4 | 未接入链路 | useRegionalEgress/doRegionalEgress 未调用，transport 未实例化进入主链；与已存在的 beginRegionalMeter 计量入口分开看。 |
| 运维错误统计口径 | 5 | 未接入链路 | 请求拒绝错误重分类、OAuth 账号范围及指标 SQL 辅助无主链调用；需要对照现行统计口径，不能据此删除整个运维监控。 |
| 账号测试连接计时 | 10 | 未接入链路 | timedAccountTestUpstream、begin/finishAccountConnectionTiming 等未被账号测试主入口使用；HTTP/TLS/首字节计时器为候选链。 |
| BPS 工具回退判断 | 1 | 未接入链路 | excelBPSNativeFallbackReason 无调用；包含 omit/search 开关判断，需对照真实 BPS 请求处理而非删除工具支持。 |
| 分组模型过滤 | 2 | 未接入链路 | 具体模型枚举和批量账户过滤包装未调用；核心 IsModelAllowedInGroup 的使用需单独看，不能说分组授权整体失效。 |
| 账号阈值观察 | 3 | 未接入链路、特殊用途 | RateLimitService.observeAccountOps 未调用；observeThreshold 有 integration 桥接，生产批量观察是另一条路径。 |
| 账号平台切换校验 | 3 | 未接入链路 | 平台迁移凭据白名单、Vertex auth_mode 与分组兼容检查入口未调用；保留为授权/凭据变更接入核查项。 |
| BPS 工具往返探测 | 10 | 未接入链路 | testExcelBPSToolRoundtrip 未调用；探测并发字段、工具载荷和测试证据包装为其依赖。业务中的账号测试不是 Go 自动化测试。 |
| 观察员初始化与资源授予 | 6 | 待确认意图 | 初始化包含角色/专属分组、余额及并发授予；缺少调用不能证明应启用或退役。必须先核对产品与权限边界。 |
| 上游多分组账单解析 | 2 | 未接入链路 | maxAPIKeyGroups 被 parseMultiGroupUpstreamBillingResponse 使用，解析器未调用；这是上游账单校验，不等同用户 API Key CRUD 多分组。 |
| API Key 长上下文准入 | 5 | 未接入链路 | 长上下文模型映射、发送前额度判断和错误输出链入口未接；不能据此认定旧长度限制失效，也不能直接放宽限制。 |
| API Key 策略缓存失效 | 1 | 未接入链路 | invalidateAdminAPIKeySettingsCaches 无调用，负责认证与限速缓存失效；需要核对保存端是否已有等价失效流程。 |
| API Key 请求租约生命周期 | 3 | 未接入链路 | detachAPIKeyUpstreamContext 及上下文值转发包装无调用，设计上绑定准入 owner 的生命周期。 |
| Astra 调度同步及观测 | 12 | 未接入链路 | 定时同步、调度范围判断和 candy 观察入口未调用，关联辅助/历史容器也未达主链；现有票据路径需独立验证。 |
| Astra 空壳兼容包装 | 2 | 确认冗余 | 两个函数分别原样返回 err 和无条件返回 nil，没有调用或实际路由处理。 |
| 自动配置初始历史 | 2 | 未接入链路 | recordAutoConfigInitial 未调用，revision 检查及记录接口仅是未接入的初始配置审计链。 |
| 后台任务启动包装 | 1 | 待确认意图 | startBackgroundService 无调用；内部 RunsBackgroundJobs 守卫有意义，尚不能证明所有直接 Start 调用均已有等价守卫。 |
| 独立模型附加倍率 | 8 | 待确认意图 | ModelBillingConfig 的应用、缓存与上下文链未接。与当前渠道自定义基础价乘分组倍率不是同一机制，默认规则还含额外倍率，禁止自动接上导致重复收费。 |
| 计费明细缓存字段 | 2 | 未接入链路、待确认意图 | customerCacheCosts 属客户缓存明细链；modelBillingMultiplier 属独立模型附加倍率链。两者不能混作现行渠道定价。 |
| 渠道监控主动探测 | 5 | 未接入链路 | 构造器、探测标准化、分组验证及历史附加未进入调用链；保留为主动监控接入候选。 |
| 票据采集观测与唤醒 | 9 | 待确认意图、未接入链路 | 选择/拒绝事件、出口观察与设置修改后唤醒存在未接入口；mergeCookiePairs 被未接票据反馈引用，不是孤立垃圾。 |
| 内容审核上游范围 | 2 | 未接入链路 | updateUpstreamScope 与 unavailable 错误包装未调用，涉及审核目标与失效状态，不删除现有审核功能。 |
| 受控实验路由检查 | 1 | 未接入链路 | checkControlledRoute 未调用；实验目标检查不能自动推广到所有正常请求。 |
| 凭据刷新失败归因 | 1 | 未接入链路 | refreshOperationFailure 无调用，需核对当前刷新错误记录/调度策略是否等价。 |
| 客户缓存与免费 Fast 成本证据 | 2 | 未接入链路 | 客户细分费用解析和 free-fast 明细构造未调用，包含成本一致性校验，不等同真实计费已经采用这些证据。 |
| Claude 身份兼容与清理 | 31 | 未接入链路 | 新的 mimic/strip 请求体、头部、注入 token 扣减及状态字段未进入主链；已有其他 Claude 兼容流程不代表这些实现已生效。 |
| 缓存 TTL 计量重分类 | 4 | 未接入链路 | 请求 TTL 读取与 cache creation 重分类未调用，需要对齐真实 usage；不能启用猜测用量。 |
| Grok 请求级拒绝 | 4 | 未接入链路 | 请求级策略错误封装/分类未调用，需避免将内容拒绝错误升级为账号级停用。 |
| 抽奖邀请与充值退款联动 | 5 | 未接入链路 | 邀请充值/退款事务、配置标准化和跳过充值标记没有主链调用；不代表现有抽奖或签到模块不能运行。 |
| Mistral 余额与预算采集 | 38 | 未接入链路 | queryMistralUsage/queryMistralBalance 未调用，HTTP 客户端、预算/套餐解析和 extra 更新为其依赖。 |
| ModelTrace 账号诊断载荷 | 2 | 未接入链路 | modelTraceRequested/applyModelTracePayload 未调用；存在诊断页面或服务不证明协议载荷已接入。 |
| New API 上游账单探测 | 3 | 未接入链路 | probeNewAPIAccount 与失败持久化/快照映射未进入调用链，需核对已有手动绑定和凭据边界。 |
| OAuth 初始模型选择 | 1 | 未接入链路 | oauthInitialSelectionAllows 未调用，属于模型准入过滤的候选守卫。 |
| OAuth 刷新凭据持久化 | 1 | 未接入链路 | persistOAuthRefreshedCredentials 无调用，需与真实刷新写入及旧凭据覆盖保护比较。 |
| 请求历史恢复及可重放边界 | 36 | 未接入链路 | 遗漏历史的路由守卫、恢复等待、加密项定位、未提交历史重放有未接节点；已有恢复流程不代表这些边界生效。禁止无条件重发已提交请求。 |
| OAuth 降级 API Key SLA | 1 | 未接入链路 | SLA reader setter 未调用，需明确现有回退策略及指标来源。 |
| 多授权连接归属与能力 | 8 | 未接入链路 | 连接能力过滤、实际连接用量归属及账号候选合并链存在未接入口。 |
| Codex 用量快照写入顺序 | 14 | 未接入链路 | 有序缓存包装、pending writer 和合并写入未被主链构造/调用，涉及 CAS 与防旧快照覆盖，不能删成普通缓存优化。 |
| Codex 票据绑定及反馈 | 48 | 未接入链路 | 票据就绪判断、身份/出口绑定、WS anchor、响应反馈各有未接节点。报告仅针对列出的声明，不判断全部采集票据流程失效。 |
| 上下文超限响应 | 1 | 未接入链路 | writeOpenAIContextLimitError 未调用，属于超限错误处理包装，不把缺少此调用等同所有上下文限制缺失。 |
| Copilot 请求取消上下文 | 1 | 未接入链路 | openAIPassthroughContext 无调用，区分 Copilot 保留取消与普通 detached context 的候选分支。 |
| 新凭据强制探测标记 | 1 | 未接入链路 | isFreshOpenAICredentialProbe 读取入口无调用，写入标记不等同消费链生效。 |
| DeepSeek Compact 协议 | 3 | 未接入链路 | Compact 请求构造、摘要提取、响应转换均无调用，不能认定该转换路径已上线。 |
| OpenAI 429 配额证据 | 4 | 未接入链路 | 周配额证据读取、响应观察绑定和 lease 关联存在未接节点；现行 429 主处理另行保留。 |
| BPS 图片生成与编辑 | 11 | 未接入链路 | forwardExcelBPSImages 无调用；请求创建、编辑转换与错误回退为其依赖。BPS 文本转发仍是另一条链。 |
| BPS 未使用诊断标签 | 2 | 确认冗余 | 两条纯字符串常量没有消费者；仅声明可清理，不删除所在文件的 cooldown/rate-limit 实现。 |
| BPS 模型清单过滤 | 2 | 未接入链路 | restrictExcelBPSCodexModelsManifest 无调用，关联分组模型能力判断未进入清单输出。 |
| 代理配置校验 | 7 | 未接入链路 | BPS/普通 OpenAI 代理设置变更验证和保留字段辅助未接；需核对管理保存端，不关闭安全校验。 |
| Mistral 原生协议适配 | 20 | 未接入链路 | 请求/响应/SSE content、历史恢复及 reasoning effort 映射存在未接链；不等同普通兼容 API 不可用。 |
| 网关未接链状态字段 | 11 | 未接入链路 | pending writer、smart protocol history、WS node owner 和 Astra candy 状态字段对应下述未接链，不是独立功能。 |
| HTTP 阶段超时与等待保活 | 19 | 未接入链路 | 上传/响应头预算、进度观察、body 生命周期和等待保活入口未接；不能自动增加重试或屏蔽超时。 |
| 出口 IP 连续 401 观察 | 6 | 未接入链路 | 响应识别、计数观察与复位未接，需区分 IP/连接/账号级失败，不误伤共享 Key。 |
| OAuth 自动重登 worker 配置 | 1 | 未接入链路 | configureWorker 无调用，需要核对 runtime 初始化，不代表其他 OAuth 刷新流程均断开。 |
| SSE 可见输出及插件预检 | 15 | 未接入链路 | 插件早期事件、SSE 已输出边界和出口标记未接；这些状态影响可否安全回退。 |
| Prism 管理包装与错误信息 | 3 | 待确认意图 | 真实转发使用 callPrismBrowserForCaller；剩余管理包装和错误提取没有调用，待核对是否仍需管理探测接口。不能称整个 Prism 未接入。 |
| 运行时代理故障回退 | 16 | 未接入链路 | 回退链、出口错误归因及响应体所有权包装没有主入口消费者，涉及重复请求与释放时机。 |
| 配额恢复与调度快照 | 6 | 未接入链路 | 配额观察恢复与调度更新辅助未调用；需对齐真实 usage/重置周期，不把过期快照当实时恢复信号。 |
| 请求时区出口适配 | 2 | 未接入链路 | 时区出口与头部构造存在未接入口；时区统计功能是另一条链。 |
| 推理摘要可见性 | 2 | 未接入链路 | 响应摘要和流事件清理链未接，需要核对当前用户可见性策略。 |
| SIWC 转发与资格拒绝 | 13 | 未接入链路 | SIWC 请求构造、资格错误、身份头与 token 拒绝链存在未接入口，不自动扩大凭据可用范围。 |
| 严格会话绑定 | 4 | 未接入链路 | strictOpenAISessionAffinity/selectStrictSessionAccount 未调用，配置字段存在不等同请求遵循严格绑定。 |
| 逐轮准入与二次验证 | 9 | 未接入链路 | 逐轮账号重读、失败状态清理、WS handshake 绑定与 2FA 准入应用存在未接节点；不等同现有普通鉴权无效。 |
| WS 模型失败和重放资格 | 8 | 未接入链路 | 模型拒绝分类、密文检查与可重放错误构造入口未接，需区分未发送与已处理请求。 |
| WS 节点归属校验 | 5 | 未接入链路 | checkWSNodeOwner/bindWSNodeOwner 未调用，token 生成辅助为其依赖。 |
| WS 抓包 | 8 | 未接入链路 | 帧连接包装、读写 lease 和握手捕获没有主入口消费者，不代表 HTTP 抓包也未接。 |
| WS 智能协议选择 | 14 | 未接入链路 | 智能协议决策、历史样本/P90 与时序 hooks 未接；状态类型和常量是链内依赖。 |
| WS 转 SSE 加速与不完整响应 | 17 | 未接入链路 | 加速决策、载荷限额、回退资格、不完整响应写出和上游关闭标记存在未接入口。 |
| 主机网络监控 | 11 | 未接入链路 | collectNetwork 未调用，网卡/TCP/qdisc 采集与状态字段随之未接。readHostQdisc 虽有 Linux/非 Linux 构建分支，但本次正是 Linux 扫描，不能以平台差异豁免。 |
| 质量探测载荷与用量 | 18 | 未接入链路 | 质量探测专用载荷、分组模型过滤、SSE 用量观察未接；文件名 test_service 指业务探测，不是 Go 测试文件。 |
| 质量异常触发与批次收尾 | 12 | 确认冗余、未接入链路、特殊用途 | 5xx 触发 worker、401 code 分类、共享批次收尾及同步模型拒绝复位有未接节点；startQualityTriggers 只经 integration 桥接被引用，现有测试没有调用该桥接。 |
| Qwen 缓存凭据校验 | 1 | 未接入链路 | validateQwenCacheCredentials 无调用，布尔配置验证需在保存边界核对，不视为无意义死码。 |
| 限速服务观察字段 | 2 | 未接入链路 | accountOps 和 openAIIPUnauthorized 分别属于未接账号阈值观察与 IP 401 连续错误链。 |
| 调度快照 outbox 重试 | 17 | 未接入链路 | 持久化延期、重试 worker、严格发布以及内存退避状态未接，涉及顺序/CAS/防旧快照覆盖。 |
| 安全处罚归属 | 1 | 未接入链路 | securityPenaltyOwnsEnforcement 无调用，设计用于区分请求级处罚与其他封禁；不能靠删除来掩盖边界问题。 |
| 临时不可调度内存计数 | 6 | 未接入链路 | 内存 fallback 构造器和 key 构造未调用，注释称支持 Redis 不可用和测试时钟，但当前没有测试消费者，不能归为已覆盖测试工具。 |
| 上游余额/账单快照 | 18 | 未接入链路 | key-scoped /v1/usage 余额探测、HTTP 结果与失败快照辅助存在未接链；与已移除利润运维区分，账号余额探测不应直接退役。 |
| 请求排队时延 | 5 | 未接入链路 | HTTP 入口开始时间、队列合并与 WS 到达时刻读取未接；不删除其他已有请求用量计时。 |

### 已有主链不要误删

- BPS 文本：`backend/internal/service/openai_gateway_forward.go:105` 调用 forwardExcelBPS；未接的是所列图片/探测/协议回退等辅助链，不能说 BPS 全部缺失。
- Prism 推理：`backend/internal/service/openai_gateway_forward.go:102` 调用 forwardPrismBrowser，`openai_prism_browser.go:311` 调用带 caller 归属的实现。
- 区域计量：`backend/internal/service/openai_gateway_forward.go:29` 已调用 beginRegionalMeter；repository/http_upstream_regional.go 是另一条未接出口链。
- 账号阈值：`backend/internal/service/account_ops_balance.go:600` 有 observeThresholdGroup 主链；未引用的单条包装不是删除整个监控的理由。
- 支付/GM：用户已确认本轮跳过真实支付复验。手续费扩展的未引用情况不能被写成“支付全部坏了”或“本轮已实测闭环”。

## 方法及验证

1. 重跑默认 Linux/amd64 golangci-lint，输出 `work/local-main-20261204/unused-classification-linux-20261205.log`：640 unused。与前一份稳定扫描按文件和声明名比较，新增/消失均为 0，退出码 1 是门禁未通过，不是通过。
2. 用 Go AST 抽取声明，再用 go/packages 的 TypesInfo.Defs/Uses 精确解析四个相关包及其测试变体；640/640 声明成功匹配。没有用同名字符串匹配当作调用证明，注释、字符串和其他类型的同名方法不算引用。
3. 精确引用检查包含 unit/integration 标签下的相关包，因此能识别两个 integration helper。它不等同完整仓库测试执行，未证明动态接口调用的运行时覆盖。
4. 完整仓库同时开启 unit,integration 时，TLS fingerprint 测试有同名定义；这是标签组合冲突，不能把这一份失败结果当功能退化或 unused 减少的证据。单独 integration 扫描使本清单中 6 条条件构建声明不再报告，同时增加两条 integration 测试辅助 unused，总 unused 为 636。另有 errcheck 61、gosec 1、ineffassign 1、staticcheck 3，退出码 1，不能称该标签门禁通过。证据：work/local-main-20261204/unused-classification-integration-20261205.log。
5. 单独 unit 扫描共 1069 条告警：unused 649、depguard 7、errcheck 345、gosec 1、govet 3、ineffassign 1、staticcheck 63。原 640 条全部仍在，另有 9 条测试辅助声明 unused，不纳入本批分类。退出码 1，单元测试标签静态门禁未通过；此扫描不等同执行单元测试。证据：work/local-main-20261204/unused-classification-unit-20261205.log。
6. 每条结果保留来源文件 SHA-256、引用位置及主构建分析边界。生成器校验记录数、文件覆盖、640 条基线一致性、位置与冗余项零引用；没有使用 nolint 或降低检查规则。
7. 本轮没有执行真实上游付费请求、真实支付或 QQ 群发送，也没有声称未接入代码已通过功能闭环测试。

## 后续处理边界

优先单独核对资金/计费、授权、已提交请求重放这三类高风险接线。确认冗余的 5 条可单独清理并回归；其余不能批量删除。
未接入代码应先确认当前需求与替代实现，再按模块接入和测试，不应为了清零 unused 一次性启用所有分支。
本次静态清单不构成上线许可，默认静态门禁仍有 640 项。
