# 上线阻塞修复核查（2026-12-05）

## 范围与发布状态

在现有 `main` 工作区修复，基准 HEAD 为 `ba9fdc015e9b8ccdbe918c5144e1c6c778223ab8`。
保留原有未提交修改和测试数据。以下是本地代码和验证结果，不是服务器发布结果。
68 仍是 `TEST68_ACCEPTANCE_20261205.md` 中的既有测试镜像；未提交、推送或部署本轮改动，未更改生产 23。

## 已修复

### 安全依赖

- 主前端升级 DOMPurify、vue-i18n、SheetJS 官方包及 Vite/Vitest；移除未使用的 `@lobehub/icons` 依赖树，保留现有 SVG 图标。
- 无限画布升级有告警的依赖，完成 Zod 4 的 record、递归 schema 和类型适配；未关闭 schema 校验。
- AI 绘图升级 Wrangler 和相关工具依赖；更新 DOMPurify 下限。
- Go 升级 OpenTelemetry 和 crypto 等依赖；源码和新构建二进制分别扫描。
- CI 的三套前端审计均包含开发/构建依赖；清空已修复的旧安全例外。保留扫描门禁，不将告警改成忽略。
- 审计报告校验在 registry 错误、缺失报告结构时直接失败，避免网络异常被误报为零漏洞；补齐 3 项脚本回归。

### 图片原件

- 两个站内桥接入口的 `/v1/images/` 成功 JSON 响应在发送前尝试内联原图字节，兼容直接结果和异步 `result.data`。不改变公开 API 响应行为。
- 仅下载上游结果所带地址，无任意 URL 代理接口；直连下载在 socket 层拒绝私网、回环及链路本地地址，重定向使用相同校验。下载总量 32 MiB、响应缓冲 64 MiB、下载上下文 60 秒限制。
- JSON 空白保活继续发送，最终 JSON 仍经过原图处理；SSE、非图片请求、错误响应保持透传。
- 失败时保留已付费结果，不重复生成；因此仍有返回临时链接的降级可能，不能承诺每次远程下载都成功。
- 画布加入图片资产前读取并保存原件；保存失败不提示成功。远程链接的历史结果显示过期风险。
- 已经 404 的历史链接无法凭空恢复。只有真实原图备份或仍有效的上游链接可以恢复，不用缩略图替代原图。

### 静态问题

- 修复类型断言缺少检查、资源关闭处理、WebSocket 测试清理错误接收及 unit 测试构建标签问题。
- 完整无截断 golangci-lint 由 700 项（15 errcheck、685 unused）变为 685 项 unused，其他已启用规则未再报告问题。**整体 lint 仍失败**。
- 未批量删除 unused：其中包括 BPS HTTP 回退、区域出口、请求恢复和上游余额等实现，必须逐项判定是已替代代码还是运行时漏接，不能为通过检查而盲删或盲接。

## 本地验证证据

日志统一位于 `work/local-main-20261204/`，不是提交的测试数据或线上证据。

| 项目 | 结果 | 日志 |
| --- | --- | --- |
| 主前端完整依赖审计 | 0 漏洞，含开发依赖 | `blockers-frontend-audit-final-all.json` |
| 画布完整依赖审计 | 0 漏洞，含开发依赖 | `blockers-canvas-audit-final-all.json` |
| AI 绘图完整依赖审计 | 0 漏洞，含开发依赖 | `blockers-image-studio-audit-final-all.json` |
| Go 源码漏洞扫描 | 通过 | `blockers-govuln-updated.log` |
| 新 Go 二进制漏洞扫描 | 通过 | `blockers-binary-vuln.log` |
| 主前端回归 | 542 文件、4309 项通过 | `blockers-frontend-test-complete.log` |
| AI 绘图回归 | 95 文件、1529 项通过 | `blockers-image-studio-test.log` |
| 画布回归 | 238 项通过，含原件持久化与 404 测试 | `blockers-canvas-test-persistence.log` |
| 三套前端构建 | 通过；保留大 chunk 提示 | `blockers-frontend-build-v6.log`、`blockers-image-studio-build.log`、`blockers-canvas-build-final.log` |
| 主前端 ESLint 和缓存写入 | 通过 | `blockers-frontend-lint-final.log`、`blockers-eslint-cache.log` |
| SheetJS 导出烟测 | 通过，生成 15942 字节 XLSX | 本轮命令输出 |
| 图片、QQ 回调、WS 定向回归 | 通过 | `blockers-regression.log` |
| 图片 race 与 JSON 保活转换回归 | 通过 | `blockers-image-race.log`、`blockers-image-heartbeat.log` |
| QQ、支付、repository 数据库集成 | 通过，`CI=1` | `blockers-payment-qq-db.log` |
| 后端全量 unit | 通过 | `blockers-backend-final.log` |
| 后端全量 integration | 通过，`CI=1`，超时上限 20 分钟 | `blockers-integration-all.log` |
| 画布类型检查 | 通过 | `blockers-canvas-typecheck-final.log` |
| 审计报告校验脚本 | 3 项通过；干净报告、接口失败、高危拦截 | `python3 -m unittest discover -s tools -p test_check_pnpm_audit_exceptions.py` |
| 分支开发契约 | 通过，1 项工作区警告 | `blockers-contract.log` |
| golangci-lint 完整扫描 | 未通过，685 项 unused | `blockers-golangci-final.log` |

主前端工具链升级期间曾出现 Blob mock 构造方式及固定首页 raw 资源权限测试失败，均修复后重跑通过。未屏蔽失败测试。
画布存储回归使用受控存储/解码适配器，不能等同真实浏览器 IndexedDB 和上游网络验收。

## 浏览器只读核对

68 当前 Chrome 会话中的 2026-12-05 10:23 历史图可以打开，DOM 验证原图为 1024×1024，来源为同源 blob。
这证明该条已有记录原件可读，不证明此前返回 404 的其他记录已恢复，也不证明本轮未部署代码已在线生效。
没有清空浏览器存储、覆盖历史数据或重新调用付费生图。

## 继续核查与修复

### 本轮实际缺陷

- **Codex 用量被普通编辑覆盖**：`UpdateCodexUsageSnapshot` 的观测 CAS 已接入，但账号普通 `Update` 未调用 `preserveCommittedCodexUsage`。新增 PostgreSQL 回归先复现旧值、缺失字段、伪造较新版本三种覆盖，再在现有 `FOR NO KEY UPDATE` 查询中读取当前 extra 并合并受管用量字段。仅身份未变化时生效；不改变身份更换逻辑，不新增表或迁移。后续正常观测仍能更新。
- **多图部分失败丢弃已恢复原件**：后续图片下载失败时，转换器和响应包装器原先都退回整份旧响应。现在保留此前已内联的原件，失败及未处理项保留原 URL，不重发生成；每次下载按整个响应的剩余字节预算限制。超过预算仍是降级，不伪装成全部保存成功。
- **RPM 重复预留草稿**：删除 handler 内无调用者的 `acquire`、`forwardContext`、`selectionError` 及状态字段；保留 handler 错误翻译。真实预留位于 service 的 `acquireOpenAIRPMForSend`，由实际发送路径调用。新增回归覆盖共享父账号额度、耗尽/缓存故障拒绝、后续发送重新计数、普通 API Key 不适用 OAuth RPM，以及 429/503 响应。

### 尚未直接启用的代码

| 项目 | 本轮核对 | 处理边界 |
| --- | --- | --- |
| 区域出口 `http_upstream_regional.go` | 构造器未创建 router；不同于已接入的 regional auth/scheduler/metering runtime | 未擅自增加配置或改变出口路径，仍需核对功能归属 |
| BPS HTTP/2 fallback | 辅助实现无调用者；BPS 请求已有专用 profile 标记，但通用 transport 未消费该回退 | 未凭 unused 自动启用新协议协商或重放 |
| `doWithOpenAIPreRequestRetry` | 无调用者；service 已有基于 trace 的代理回退和逐次发送计量 | 未叠加透明重试，避免改变提交次数及计量边界 |
| 支付 `InstanceQuote` | quote context 无生产者/消费者；现有创建订单仍使用 `effectiveOrderFeeRate` | 尚不能认定按实例手续费闭环；需要进一步核对配置入口和产品范围，未修改实际扣费 |

本节不是所有 unused 声明的完整审计。全量静态门禁及真实外部验收仍须独立通过。

### 本轮新增验证

| 项目 | 结果 | 日志 |
| --- | --- | --- |
| 账号 extra 定向 PostgreSQL 回归 | 通过；新增的 3 种覆盖场景在修复前均失败 | `blockers-account-extra-regression.log` |
| 部分图片保存和字节预算、既有图片回归 | 通过，含 race | `blockers-partial-image-race.log` |
| RPM 发送层及 handler 回归 | 通过 | `blockers-rpm-regression.log` |
| repository、payment、QQBot 集成回归 | 通过，`CI=1` | `blockers-continuation-integration.log` |
| 后端全量 unit 回归 | 通过，`go test -tags=unit ./... -count=1`，退出码 0 | `blockers-continuation-unit.log` |
| 完整 golangci-lint | 未通过；现为 679 项 unused，无其他规则问题 | `blockers-continuation-lint.log` |
| 开发契约 | 通过；1 项工作区警告 | `blockers-continuation-contract-dev.log` |
| 严格发布契约 | 未通过；唯一失败为工作区未提交，其他契约通过 | `blockers-continuation-contract.log` |

修复记录原本被 `docs/*` 忽略，本轮加入显式白名单，使它可随代码提交；并未为通过严格契约擅自提交整个混合工作区。

### 全量回归收尾（2026-12-05）

- **手动调度取消定时任务**：管理接口的单账号及批量调度变更传递操作人，仓库在同一事务内按账号 ID 顺序锁定账号并取消待执行任务，同时保留操作人审计。自动调度、仅修改名称和其他账号不受影响。数据库更新失败时取消及审计一并回滚；重复手动操作不重复生成取消审计，已取消的开启任务不会再次开启账号。
- **调度输入验证**：单账号调度接口要求显式布尔值，缺失、null 或字符串返回 400；显式 false 仍允许。避免空请求意外停用账号并取消定时任务。
- **已退役利润查询清理**：移除仅被已删除利润刷新模块调用的历史消费区间查询及内部包装；保留当前供应商连接、余额、当日消费、充值与消费总额查询和 NewAPI 单位换算。没有批量删除其他 unused 声明。
- 新增回归先复现接口操作人缺失及数据库任务未取消，再验证修复。首次集成回归发现新增测试的 outbox 清理遗漏，补齐仅针对测试账号的清理后完整重跑通过，没有放宽既有断言。

以下运行已收齐完成状态；unit、integration、admin 均确认退出码 0，lint 退出码 1。

| 项目 | 结果 | 日志 |
| --- | --- | --- |
| 后端全量 unit | 通过，`go test -tags=unit ./... -count=1 -timeout=20m`；包含 service 包 272.130 秒完整结果 | `blockers-audit-unit.log` |
| repository、accounttimer、payment、QQBot 集成 | 四包通过，`CI=1`，不允许因 Docker 不可用静默跳过 | `blockers-audit-integration-final.log` |
| admin 全量 unit | 通过 | `blockers-audit-admin-final.log` |
| 手动调度数据库 race | 通过；后续测试隔离清理变更由上述集成重跑验证 | `blockers-manual-race.log` |
| 手动调度接口、输入校验及供应商 race | 通过 | `blockers-manual-handler-race.log` |
| 完整 golangci-lint | 未通过，677 项 unused；未关闭规则或加统一豁免 | `blockers-audit-lint-final.log` |
| 开发契约 | 通过，0 失败、1 项工作区警告 | `blockers-audit-contract.log` |

本次收尾只涉及后端及核查文档，前端结果沿用上表已完成运行，不声称本次重新执行。没有新增部署或真实支付、上游扣费、QQ 收件验收。账号并发排序、用量平台解析、区域出口等候选仍需核对产品范围及调用链，不能只凭未使用便判定冗余。

### 批量绘图资金终态与确证冗余（2026-12-05）

- **先复现、再修复**：两个任务各冻结 20 后，对同一个任务执行 capture 和 release，旧代码允许两者都成功，错误动用另一个任务的冻结余额。热表、归档表、两种执行顺序及并发场景均复现；失败证据见 `acceptance-batch-terminal-before.log`。
- **真实扣款入口保护**：`ReserveBatchImageBalance`、`CaptureBatchImageBalance`、`ReleaseBatchImageBalance` 在事务内沿用幂等 claim，再锁定用户资金行，检查热表及归档表的相反终态。拒绝终态后的再次冻结、无冻结的收费结算、非标准 request ID 和非法金额。冲突回滚 claim，不动其他任务余额；免费结算及从未冻结的取消仍兼容。不增加迁移，不修改现有资金数据。
- **错误不吞没**：终态冲突使用独立错误，不复用会被服务层当作历史退款成功处理的 fingerprint conflict。新增服务回归证明终态冲突会向上传递，保留既有历史退款指纹兼容。
- **测试初始化竞态**：重复 race 测试捕获 `TestMain` 中 `timezone.Init` 修改 `time.Local` 与依赖计时器调用 `time.Now` 的竞争。集成测试改为在 `TZ=UTC` 的子进程启动，传递原参数及退出码；`timezone.Init` 在系统时区已一致时跳过全局指针赋值，仍设置应用内时区元数据。第一轮只移除初始化导致报表收到 `Local` 名称而失败，已恢复应用初始化并完整重跑；没有屏蔽失败。保留失败日志 `acceptance-batch-terminal-race-final.log`、`acceptance-integration-utc-final.log`。
- **确证冗余清理**：删除已不参与保存及计费的 CNY 强制填价校验、旧模型广场参考价解析器、未调用的自动配置无 CAS 包装及 handler 中重复 worker-token 常量。保留真实 CAS 存储、service token 校验和历史配置元数据；回归验证旧参考价不覆盖实际目录价及无关编辑保留历史字段。
- **未盲接、未盲删**：`applyOwnedBatchImageMoney` 所需的 `batch_image_money_holds` 表未在当前迁移中定义，不能直接启用。本轮终态保护不是独立任务资金台账的全面验收；其他依赖缺失表的旧自动配置、信用额度实现也不凭 unused 启用或删除。

本轮新增测试和检查结果见下表；此前前端及外部验证不重复计作本轮执行。

| 项目 | 结果 | 日志 |
| --- | --- | --- |
| 价格、旧元数据、币种及相关 service 定向回归 | 通过；admin 包此过滤条件无匹配测试 | `acceptance-cleanup-targeted.log` |
| 资金终态及充值赠送冻结数据库回归 | 通过，修复前失败场景已转为通过 | `acceptance-batch-terminal-after.log` |
| 批量绘图 service 回归 | 通过，含终态错误向上传递 | `acceptance-batch-service.log` |
| 资金终态 race、重复 10 轮 | 通过，含最终 SQL 及测试时区修复 | `acceptance-batch-terminal-race-utc.log` |
| 资金终态及用量报表联合 race | 通过，重复 3 轮，从 `TZ=Asia/Shanghai` 环境启动 | `acceptance-timezone-race.log` |
| 时区单测及并发重复初始化 | 通过，race 开启；保留原 UTC/上海切换测试 | `acceptance-timezone-unit-final.log` |
| 四包数据库集成 | 通过，最终时区修复版本，`CI=1 TZ=Asia/Shanghai` | `acceptance-integration-final2.log` |
| 后端全量 unit | 85 包通过，service 271.410 秒，退出码 0；之后的时区改动另由上述 race 单测及完整数据库回归验证 | `acceptance-unit-final.log` |
| Linux/amd64 全量静态检查 | 仍失败，671 项 unused，无其他规则告警 | `acceptance-linux-lint-final.log` |
| 开发契约 | 通过，0 失败、1 项工作区警告 | `acceptance-contract.log` |

上述运行均已收取退出状态，只有静态检查退出码 1，其余列出的最终运行退出码 0。`git diff --check` 通过。671 项来自最终业务代码的 Linux 静态检查；后续时区初始化改动由 race 与数据库回归覆盖，未把先前的失败运行计作通过。

没有提交、推送或部署；不把本地模拟及数据库回归等同真实支付、上游和 QQ 验收。

### 支付验收范围确认与 QQ 回执补齐（2026-12-05）

- 用户明确确认支付通道、GM 已闭环，本轮跳过真实支付复验；归类为用户确认，不标记为本轮重新测试通过。不复制生产支付密钥、不新增付款。
- 68 只读查询当时没有支付通道实例和支付订单；用量记录为 20 条。QQ 存在完成及失败任务，部分失败为 `40034105`。这些历史状态不能替代群端实际收件验证。
- 核查发现自动通知仅检查 HTTP 状态，主动公告虽检查消息回执但没有保存消息 ID。现统一验证非空且有长度限制的消息 ID、JSON 和业务错误码；复用现有消息引用表保存 AppID、群、任务与消息 ID，不保存正文、不加入对话历史、不新增迁移。公告在原授权事务内提交回执。
- 回执异常、写入失败及提交结果不明均保留待人工核对的失败说明，不自动重试历史消息。回执仅证明接口接受，不代表客户端已读或群端可见。记录沿用现有 24 小时清理周期，验收需及时导出脱敏证据。
- 新增隔离数据库测试覆盖公告和自动通知的有效回执、空响应、非法 JSON、业务错误码、空白/超长 ID、持久化失败及不重发。定向集成已通过：`acceptance-notification-receipts.log`。初次 unit 因旧模拟缺少新增写入预期失败，补齐精确写入断言后通过：`acceptance-qq-receipts-unit-final.log`。完整集成与 race 结果见后续补充，不把运行中任务记为通过。
- 最终结果已收齐：QQ 全量 unit 通过（7.559 秒）；公告与回执定向 race 重复三轮通过（16.507 秒，`acceptance-qq-receipts-race.log`）；QQ 全量 integration 通过（121.836 秒，`acceptance-qq-receipts-full-final2.log`），使用独立测试 schema/迁移测试数据库。集成首次发现旧夹具给不同通知返回相同消息 ID，已改为独立回执，并新增重复 ID 不覆盖原任务归属的回归。保留前两次失败日志，不放宽生产回执唯一性。
- 本轮没有删除未确认冗余代码，没有重新运行完整 Linux unused 扫描或全仓测试，也没有部署、付费调用或真实 QQ 群发送。671 项仍为上次完整扫描结果，不能宣称所有上线条件通过。

### 未使用声明功能归类与第一批确证清理（2026-12-05）

用户授权：系统内没有对应功能且确认冗余的代码可以清理，不因 `unused` 批量删除。
以下按 `acceptance-linux-lint-final.log` 的文件名作互斥粗分类，合计 671 项、169 个文件；
它是定位索引，不代表 671 项已经逐一完成调用链或功能验收。

| 功能范围 | 声明数 | 文件数 | 代表实现与处置 |
| --- | ---: | ---: | --- |
| 协议适配、媒体模型 | 153 | 26 | Mistral 用量、Excel/BPS、Prism、DeepSeek、Grok、SIWC；保留，不能据此宣称整个平台不可用 |
| 请求恢复、WS、上游传输 | 282 | 58 | 历史恢复、加密内容、连接归属、SSE 交付、HTTP 回退；保留，需逐条确认实际传输入口 |
| 账号、调度、性能 | 74 | 24 | 账号并发排序、Astra、调度快照重试、旧性能评分；仅清理已确认退役评分辅助代码 |
| 监控、质量检测、运维 | 75 | 20 | 渠道近期采样、鹈鹕检测、质量触发器、主机网络；仍有相关产品功能，保留 |
| 计费、支付、资金 | 41 | 14 | 模型计费规则、支付手续费、信用额度、批量绘图资金、上游余额；不得为了清零启用或移除资金逻辑 |
| API Key、用量、风控 | 18 | 11 | 分组验证、用量平台过滤、处罚归属；保留，核对现有授权与统计路径 |
| 抽奖、后台配置、其他 | 28 | 16 | 邀请奖励、自动配置、旧侧栏、模型元数据包装；仅删除明确废弃或已替代部分 |

本次实际删除 7 个报告中的函数声明，以及旧侧栏文件中不再需要的 1 个导出常量：

- `setting_smart_ops_sidebar.go`：删除整个旧侧栏配置文件。全仓只有文件自身引用 `smart_ops_hidden_menu_items` 及三个解析函数，注释指向的 `frontend/src/constants/smartOpsMenu.ts` 已不存在，当前导航和设置不消费该配置。不删除历史数据库设置，不影响现有导航。
- `account_performance.go`：只删除 `cloneAccountPerformance`、`validPerformanceMetric`、`performanceUpstreamErrorRate`。对照 HEAD，调用者是已删除的 `priority_scheduling.go`、`priority_latency_admission.go` 及已经去掉的旧优先调度分支；当前仓库无调用。保留 `Breaches`、配置校验、评估循环、暂停/解除、事件、快照过滤及区域调度限制。
- `plaza_model_metadata.go`：删除无调用的 `modelMetadata` 薄包装。当前 handler 与测试直接调用共享 `ModelMetadata`，保留模型目录、能力信息、未知模型处理和复制隔离。

本次明确不删的例子：

- `AutoConfigView.vue` 文件仍有 `model_billing` 编辑与保存代码，但当前前端路由和后端路由未找到对应注册，不能称其为现有可用入口。`applyModelBillingMultiplier` / `withModelBillingConfig` 等也在未使用报告中。归类为遗留界面与计费草稿，需继续对照需求及渠道计费替代路径；本次不改变收费，也不将无路由视作充分的删除依据。
- 账号性能监控的 API、仓库 `Evaluate -> Breaches`、调度器过滤仍在，不能因为旧评分函数未使用而移除整个监控功能。
- 账号实时并发仍显示在列表，但专用并发排序未在当前 `ACCOUNT_SORTABLE_KEYS` 中开放。暂保留其辅助实现，不把“无排序入口”混同“无并发监控功能”。
- 原图资金台账、区域出口和请求恢复的候选仍需核对现有替代路径；不新增缺失表，不改迁移校验和，不盲接运行时。

验证日志：`unused-audit-unit.log`（全量 unit）、`unused-audit-preserved-features-race.log`（保留功能定向 race）、
`unused-audit-db.log`（性能暂停/解除及退役迁移集成）、`unused-audit-linux-after.log`（Linux 静态检查）。
最终结果已收齐：

| 验证 | 结果 |
| --- | --- |
| 后端全量 unit | 85 包通过，退出码 0，service 271.076 秒；包含前两处删除 |
| 保留功能定向 race | 三轮通过，退出码 0，2.535 秒；包含最终元数据包装删除 |
| 性能暂停/解除及退役迁移数据库集成 | 通过，退出码 0，5.166 秒；独立容器，CI 模式禁止静默跳过 |
| 最终模型元数据回归 | `unused-audit-metadata-final.log`，通过，退出码 0，1.109 秒 |
| Linux/amd64 最终完整静态扫描 | `unused-audit-linux-final.log`，664 项 unused，退出码 1；与旧报告按文件/声明比较正好减少上述 7 项，无新增告警 |
| 开发契约 | `unused-audit-contract.log`，退出码 0；仅原有工作区未提交警告 |
| 格式与差异检查 | gofmt 无差异，`git diff --check` 通过 |

第一次静态复扫在删除元数据包装前加载源码，因此为 665 项；最终重新扫描为 664 项、166 个文件，不能混用中途数字。
其余候选只完成了文件级归类，未宣称全部冗余核对或上线验收完成。未提交、推送、部署，未修改数据库结构和历史数据。

### 第二批确证清理与保留边界（2026-12-05）

以 `unused-audit-linux-final.log` 的 664 项为基线，本批删除 24 个报告中的声明。
稳定源码后的 `unused-audit-batch2-linux-stable.log` 为 **640 项 unused**；按文件与声明名比较，
只减少下表中的声明，没有新增。没有关闭检查、添加 nolint、修改迁移或更改计费规则。
这不是其余 640 项全部完成核对的结论。

| 文件（均在 backend/internal 下） | 删除声明数 | 确证与保留内容 |
| --- | ---: | --- |
| service/scheduler_effort_feedback.go、scheduler_observation.go、scheduler_attempt_observation.go | 5 | 移除无调用的旧 effort 粘性逃逸入口及其独占辅助函数、无调用的断连包装；现行 `shouldEscapeStickyAccount` 与 attempt scope 的断连处理、观测记录保留 |
| service/default_scheduler_feedback.go | 3 | 旧反馈罚分、批量罚分和排序仅文件内部引用；优先调度模块已按需求退役。保留基础 priority、负并发拒绝和当前调度评分 |
| service/openai_rpm.go | 3 | 删除未被使用的两个权重常量及 EffectiveLoad 包装；调度器直接读取 RPM，实际发送的原子预留、错误处理和共享父账号额度保留 |
| handler/admin/account_upstream_channel.go | 1 | 无调用的账号列表绑定填充；同时移除其未接线 setter/私有依赖字段。当前独立上游绑定 GET/保存接口和前端组件仍在，DTO 字段未改 |
| repository/custom_usage_timezone.go | 5 | 删除无调用的日界限/日期解析包装；保留鹈鹕分组测试实际使用的 `groupUsageDate`、location 及默认时区。新增跨日期与并行独立时区回归 |
| repository/user_platform_quota_repo.go | 1 | `entQuotaToRecord` 无调用；当前查询走 `effectiveQuotaRecords` 聚合，保留平台配额 CRUD、累计和重置 |
| service/openai_gpt62_pricing.go | 1 | 无调用的旧默认价构造；当前 PricingService 先查目录再走现有模型 fallback，BillingService 路径未改，定价/请求时间回归保留 |
| service/deepseek_tool_pricing.go、openai_deepseek_media.go | 2 | 删除无调用的 Search/Fetch、Speech 名称判断包装；保留 `DeepSeekStandaloneKind`、`IsDeepSeekStandaloneModel` 和真实媒体/工具转发 |
| service/openai_deepseek_tools.go | 1 | 删除 service 包内没有调用者的 `derefString`；DTO/repository 同名函数各有真实调用，不删除 |
| service/setting_excel_bps_image.go | 1 | 无调用的 SystemSettings DTO 转换；保留实际 `GetExcelBPSImageRelaySettings` 的解析与校验 |
| repository/usage_queue_timing.go | 1 | 旧 SQL 聚合器历史调用者仅 channel_operations_stats、profit_operations、upstream_operations，均属已删除模块；不删除现有 WS 排队日志与 service 计时实现 |

以下记录的是保留理由或接入风险，不把“存在相关功能”当成“该辅助函数已经接入”。
没有足够替代/退役证据的代码继续保留，不能因测试能直接调用便认定生产链路有效。

| 已核对范围 | 当前证据及处理 |
| --- | --- |
| API Key 多分组与账单声明 | `maxAPIKeyGroups` 被未达运行时的 `parseMultiGroupUpstreamBillingResponse` 使用；解析器校验 v2、多分组白名单和观测时间。不是独立常量垃圾，保留整条候选链 |
| 账号并发排序、用量平台过滤 | 并发显示仍有功能；专用排序入口未开放，平台解析/SQL 过滤未接。保留，不删除对应能力也不擅自开放排序 |
| 账号上游绑定 | 当前 routes/admin.go 的 `/upstream-channel-bindings` 与 AccountUpstreamChannelBinding.vue 独立接口为真实路径；只清理没有接线的列表 enrich |
| 平台切换与 Vertex 凭据 | account_platform_change.go 包含凭据可迁移白名单、shadow 约束、分组兼容和 Vertex auth_mode 防丢失；删除可能掩盖编辑接线缺口，保留 |
| 观察员初始化 | admin_observer_setup.go 涉及角色提升、事务锁、资源赠送与专属组；不凭 unused 删除或启用资金/权限变更 |
| ModelTrace 与鹈鹕测试 | modeltrace_test_service.go 有公开测试服务/handler/前端，但 payload 修改辅助未接；pelican_test_service.go、pelican_test_usage.go 包含协议载荷和用量观察。保留，不能据此确认诊断采样环境闭环 |
| 质量测试恢复及触发器 | resetSyncedQualityModelRejections 负责同步后解除模型拒绝；quality_5xx_trigger、quality_oauth_401、quality_shared_batch 保留，不能误删或擅自开启暂停/解封 |
| 账号阈值通知 | `observeThreshold` 有 integration helper 使用；当前批量生产路径调用 `observeThresholdGroup`，共同使用 assessor 和持久化去重。保留测试边界，不把这一项当完全孤立代码 |
| 渠道近期采样 | channel_monitor_v2_samples.go 的 attach/load 链未接，但 DTO SampleBuckets、渠道监控功能存在；保留为接入风险，不宣称近期柱状采样已生效 |
| 主机网络监控 | ops_network/ops_qdisc 的采样器未接，相关存储/DTO 仍存在；保留，不能以删除采样器替代验证 |
| BPS 图像与探测 | `forwardExcelBPSImages` 的 generations/edits 链未被当前发送入口调用，BPS 文本入口仍在；保留图像能力及受控回退约束，不等同整个 BPS 不可用 |
| Prism | 当前 forwardPrismBrowser 调 callPrismBrowserForCaller；无调用的管理测试包装与错误描述暂保留为诊断接入候选，不更改 caller/session 隔离 |
| Mistral | 原生 content/reasoning 转换、官方 host 约束和余额/预算采集链保留；平台存在不代表每个辅助链都接入 |
| DeepSeek Compact | 压缩载荷、摘要和响应转换保留为协议候选；不与本批删除的简单名称判断混同 |
| Claude 身份与缓存 TTL | mimic/strip 身份、请求 TTL 重分类涉及协议与计量一致性，保留；不删除或自动启用它们来消除告警 |
| WS 恢复、票据与节点归属 | 加密项定位、未发送历史恢复、模型拒绝重放证明、ticket egress pin、node owner、SSE 交付边界保留；需要入口到出口验证，不能按同文件互调认定闭环 |
| HTTP 阶段预算和代理回退 | phase guard、header wait、proxy fallback 影响提交次数、取消、费用与重试；保留并记录未接链，不叠加透明重试 |
| 严格会话绑定和逐轮准入 | strict_session_affinity_group_ids 配置仍在，helper 及逐轮重读/失败清理有未接项；保留权限/归属保护，不宣称已生效 |
| Codex 用量和调度快照 | ordered cache、snapshot writer、outbox retry 为防旧快照覆盖/CAS/持久化重试设计；不同于已修普通账号编辑保护，继续保留 |
| 区域出口与计量 | forward 入口存在 beginRegionalMeter；repository 的另一套区域出口 router 尚有未接项，两者不能混为一项删除 |
| 资金及计费证据 | payment instance/method fees、auto credit、owned batch money、customer cost details、model billing config 保留；不新增缺失表、不变更扣费、不把旧模型附加倍率擅自启用 |
| 安全处罚 | securityPenaltyOwnsEnforcement 设计用于避免新请求级处罚与旧用户封禁重叠；保留并核对消费链，不能删除保护来掩盖风险 |
| 抽奖邀请与自动配置历史 | 邀请充值/退款、初始配置事件和 harvest wake 仍对应既有需求，保留；未核对完的候选不归类为已退役 |

本批验证日志：

- `unused-audit-batch2-race-final.log`：最终定向 race，service/repository/admin 三包通过，重复两轮。
- `unused-audit-batch2-db-final.log`：平台配额、性能和退役模块迁移的隔离 PostgreSQL 回归通过，`CI=1`，不允许无 Docker 静默跳过。
- `unused-audit-batch2-contract.log`：开发契约通过，0 失败、1 项既有工作区未提交警告。
- `unused-audit-batch2-linux-stable.log`：稳定源码后的完整扫描，640 项 unused，其他启用规则没有告警，退出码 1。
- `unused-audit-batch2-unit-final.log`：全量 unit 已收齐，85 包通过、退出码 0，service 273.495 秒；本日志启动后只删除 service 包无调用的 derefString，该最后删除另由上述最终 race 覆盖。

上述最终验证均已收取退出状态；完整 lint 退出码 1，其余退出码 0。`git diff --check` 与本批修改文件的 gofmt 检查通过。当前剩余 640 项分布于 152 个文件，不代表每个文件是一项独立功能。

中途 `unused-audit-batch2-linux-final.log` 扫描与删除文件重叠，导致源文件读取/生成代码过滤告警，
不能用其 4007 项作为当前基线；稳定后完整重跑已消除该扫描干扰。
本批未提交、推送、部署，也未进行真实上游收费或 QQ 群发送。

### 640 项分类扫描（2026-12-05）

已重跑默认 Linux/amd64 扫描并对全部 640 条声明进行精确类型引用解析，
结果与上次稳定扫描按文件和声明名一致，覆盖 152 个文件。分类结果：

- 确认冗余 5 条：两个无行为 Astra 包装、两个 BPS 字符串标签、一个质量队列 key 别名。
- 未接入链路 609 条：有业务职责的实现或链内依赖，不代表已经验证正确，也不是 609 个独立功能。
- 特殊用途 6 条：两个 integration-only 桥接入口及其四条依赖；当前测试文件未调用桥接，不能据此宣称测试覆盖或生产生效。
- 待确认意图 20 条：独立模型附加倍率、观察员初始化、Prism 管理包装、后台启动守卫及观测重置。

详细依据、逐条文件/行、引用位置与源码 SHA-256 见
[分类报告](UNUSED_DECLARATIONS_AUDIT_20261205.md)、
[逐项清单](../UNUSED_DECLARATIONS_AUDIT_20261205.tsv)、
[机器可读证据](../UNUSED_DECLARATIONS_AUDIT_20261205.json)。

更正前文可能造成的误解：`observeThreshold` 有 integration helper 引用，
不等于当前存在调用该 helper 的集成测试。`startQualityTriggers` 亦如此。
`readHostQdisc` 虽有平台实现，但本次是 Linux 扫描且其采集入口未接，不能作为平台豁免。
本轮只完成分类与证据整理，没有删除或接入业务代码，没有提交、部署或修改数据库。
20 条最终去留仍待确认；静态分类完成不等于全量生命周期/功能验收完成。

### 第三批确证清理与共享功能保护（2026-12-05）

用户要求：已退役的渠道运维、优先调度、利润运维可清理；逐项确认没有现有功能使用，不破坏共享功能闭环。
本批在现有 main 工作区处理，保留之前的混合修改；只删除以下 6 个声明，没有把 609 项未接入实现批量当作冗余。

| 原清单 ID | 删除内容 | 本次核对依据及保留边界 |
| --- | --- | --- |
| U001 | handler/admin/account_current_concurrency.go 中的 listAccountsByCurrentConcurrency | 全仓无调用或测试消费者，前端 ACCOUNT_SORTABLE_KEYS 未开放并发排序，后端 List 走 adminService.ListAccounts。删除未接入的排序实现，保留 List 中 GetAccountConcurrencyBatch、实时并发字段、列表过滤及已有排序。新增完整/精简列表真实并发值回归。 |
| U094、U095 | service/astra_route_failover.go 的两个空壳方法 | 全仓无调用，分别原样返回 err、无条件返回 nil；真实节点轮换仍在 repository/astra_routing_upstream.go。未改动适配器、节点失败观察或租约释放。 |
| U340 | excelBPSModelPermissionFilterReason | 无引用的字符串常量；保留实际模型权限错误识别、模型级冷却及过期清理。 |
| U348 | excelBPSRateLimitedFilterReason 及描述该常量的注释 | 无引用的诊断常量；保留 ExcelBPSRateLimitedReason、Retry-After 校验、账号切换及冷却实现。 |
| U575 | quality5xxPendingKey | 无引用的 qualityqueue.PendingKey 别名；Redis 队列仍直接使用包内 PendingKey，未改动队列格式、信号去重或恢复行为。 |

#### 三个退役模块与共享功能的区分

- 已有删除和迁移 428 专门清理三个退役模块；本批没有修改历史 SQL、迁移校验值或运行中数据库。
- 路由/依赖注入仍保留 channels 定价、providers/upstream-channels、account-performance、upstream-billing-probe、channel-monitor-v2 及 QQ 状态功能。这些不是退役模块的专属实现，不按名称批量删除。
- 当时按模块名称扫描未发现专属标识，但范围不足：后续第四批发现 provider_profit_* 仍有生产路由和后台任务，已补清，不能将本条旧结论作为完整退役依据。账号英文文案中 priority scheduling 描述的是共享账号调度，不据此删除。
- 并发汇总 GetConcurrencySummary 的方法虽保留，但本次未发现已注册路由或调用者；不把它当作已经接通的功能。实时并发显示使用的是 List 的独立批量读取路径。
- 其余声明保留 634 项（原未接入类 608、特殊用途 6、待确认 20）。本批不意味着这些保留项全部应接入或已经验收，仅说明尚无充分依据删除。

#### 本批验证

- 前端退役路由、渠道恢复及价格发布：3 文件、7 项测试通过，unused-cleanup-frontend-20261205.log。
- 后端定向运行时回归：service/repository/routes 通过；cmd/server 完成编译但该筛选下没有测试，unused-cleanup-runtime-20261205.log。
- 隔离 PostgreSQL/Redis 集成：退役结构新建/缺失/重复迁移、共享数据保留、账号性能暂停/解除、供应商钱包及价格核查通过，CI=1 禁止无 Docker 静默跳过，unused-cleanup-shared-db-20261205.log。测试容器已自动清理，未操作应用数据库。
- service 与 qualityqueue 定向 race 重复两轮通过，覆盖 BPS 冷却隔离与 429 响应、价格展示/计费边界、可选传输及区域计量、质量队列，unused-cleanup-preserved-race-20261205.log。
- 账号列表和导出排序定向 race、完整/精简列表实时并发新增回归均重复两轮通过，unused-cleanup-accounts-race-20261205.log、unused-cleanup-live-concurrency-20261205.log。
- 开发契约检查通过，0 失败、1 项既有工作区未提交警告，unused-cleanup-contract-20261205.log。
- 第一阶段删除 5 项后的 Linux 完整扫描为 635 项 unused。最终扫描为 634 项 unused，退出码 1；按文件与声明名对比原 640 项，恰好减少本批 6 项、无新增告警。最终日志为 unused-cleanup-linux-final-20261205.log。静态门禁仍未通过，不能据此批准发布。
- 本批文件 gofmt 无差异、git diff --check 通过。原 640 项源码哈希核对只发现本批删除的两个文件和改动的三个常量所在文件发生变化，其余清单来源文件与分类快照一致。

所有日志位于 work/local-main-20261204/。未提交、推送、部署；没有真实支付、收费上游请求或 QQ 群发。

### 第四批：退役利润运维完整调用链清理（2026-12-05）

用户再次确认三个模块已删除，不需要保留其专属实现。本次补查发现上一批遗漏了不同命名的 provider_profit_* 调用链，而非新的业务需求。

- 删除 3 条生产路由：PUT /providers/:id/profit-channel、POST /providers/:id/profit-charges/sync、GET /providers/:id/profit-charges/sync/:job；连同 ChannelHandler 任务容器和关停钩子移除。
- 删除 14 个专属 Go 文件：5 个 handler 文件、5 个 repository 文件、4 个 service 文件。覆盖利润绑定、账单同步、任务队列、未接入结算凭证读取、只用于报表的账号/URL 归属投影。另删除 2 个仅验证旧利润模块的 SQL 脚本。
- 共享 withMatureProviderSession 保留正常认证、令牌轮换和加密落库；移除已无消费者的 withProviderBatchSession 包装及跨批次密码登录缓存分支。
- 新增 430_retire_provider_profit_runtime.sql：撤销 6 张 provider_profit_* 表及其专属函数、触发器。不修改旧 SQL 或校验和，不使用 CASCADE 广泛删除依赖。
- 保留供应商会话与余额刷新、供应商价格核查、upstream_channels、upstream_channel_bindings、实际 usage_logs、渠道模型定价、基础优先级和账号性能控制。既有渠道可能已被用户绑定，不按旧自动生成名称批量删除数据。
- 保留 gateway/openai_profit_control：这是仍在请求执行路径中的分组利润准入策略，不是退役的利润运维报表。
- 扩展退役接口 404 回归；扩展迁移测试覆盖完整新库、缺对象重复执行、旧利润数据升级、共享数据保留；新增真实仓库的账号绑定/解绑、版本冲突及渠道删除生命周期回归。

本批已通过：后端定向测试及服务入口编译；前端 3 文件 7 项回归；隔离 PostgreSQL/Redis 集成测试（含旧不可变账单凭证表删除与共享绑定数据保留）；开发契约检查。初次测试发现的测试夹具遗漏 revision 和使用旧渠道 revision 已修正，最终数据库回归全通过。

service、handler、admin、routes 定向 race 重复两轮通过；供应商认证/令牌更新、错误脱敏与协议相关测试另行 race 重复两轮通过。宽名称检查未再发现 provider_profit/ProviderProfit/profitJobs 等生产调用残留。Linux/amd64 检查仍为 634 项 unused，按文件与声明名称对比第三批结果完全相同，无新增。原因是这次删除的是此前仍有生产入口或已豁免的退役代码，unused 数量不能代表退役完整程度，也不能代表上线门禁已通过。

日志：work/local-main-20261204/retired-profit-{runtime,frontend,db,contract}-20261205.log。本批只修改工作区并运行独立测试容器；没有提交、推送、部署，也未向应用现有数据库执行清理迁移。

### 第五批：孤立包装与资源赠送实现复核（2026-12-05）

复核 42 项，确认删除 11 项（观察员初始化 6 项、无人调用的后台启动包装 1 项、采集状态重置 1 项、Prism 旧包装及错误描述 3 项）。另 31 项涉及附加计费倍率、AI 运维、日志平台过滤、Astra 冷却、最近监控样本及临时限流计数，保留待进一步核对，不自动接入。

带 unit 标签的 service/admin/config 定向回归和入口编译通过；新增角色变更不隐式赠送资源、Prism 错误脱敏测试。契约检查通过。Linux/amd64 扫描为 623 项 unused，与第四批稳定声明键对比恰好减少 11 项、无新增告警。更细证据当时记于本机忽略文件 `UNUSED_DECLARATIONS_FOLLOWUP_20261205.md`，未纳入共享归档。没有部署、修改应用数据库或执行真实付费/群发调用。

### 第六批：渠道状态与旧辅助清理（2026-12-05）

进一步核对并删除 17 项：无消费者的渠道近期样本链 12 项、分组模型过滤辅助 2 项、重复 API Key 缓存失效包装 1 项、旧采集出口轮询 2 项。渠道趋势仍使用实际 GetMatrix 生成的 Buckets；分组授权、真实缓存失效及 ticket 出口绑定路径保留。

新增真实方法调用的矩阵聚合、模型目录授权、缓存失效时序、出口绑定回归；定向后端测试、两轮 race、前端 10 文件 45 项测试及契约检查通过。全量 `go test -tags=unit ./...` 退出码 0，85 个测试包通过（66 个复用缓存，service 本次执行通过）。Linux/amd64 为 606 项 unused，稳定声明键对比只减少本批 17 项，无新增。更细证据当时记于本机忽略文件 `UNUSED_DECLARATIONS_CLEANUP_20261205.md`，未纳入共享归档。未提交或部署，未修改数据库结构。

### 第七批：旧包装与单账号观察入口清理（2026-12-05）

删除 11 项确认冗余声明及无消费者的 integration 桥接，保留真实分组阈值扫描、显式分组准入、票据采集和恢复实现。新增分组阈值回归覆盖同组去重、过期/读取失败不误判恢复、禁用规则和关闭总开关。

该次 Linux/amd64 扫描为 595 项 unused，无新增其他告警。该次清单覆盖 140 个文件、79 个功能分类，其中 581 项属于有业务职责的未接入实现及依赖，9 项独立计费倍率相关意图仍待确认，5 项为条件构建可达的质量 worker 及依赖。保留不等于运行时验收通过。删除依据和逐项清单当时记于本机忽略文件 `UNUSED_DECLARATIONS_REMAINING_20261205.md`，未纳入共享归档。未提交、推送、部署或修改应用数据库。

## 2026-12-05 发布阻塞快照（历史）

1. 当时记录的 Linux/amd64 第三十六批检查为 511 项未使用声明。该批详细材料在本机忽略文件 `UNUSED_DECLARATIONS_WIRING_20261205.md`，未纳入共享归档；此数量不是当前扫描结果。其余当时尚未完成全部接入/替代/退役验证，静态门禁未通过。第四批另外删除了仍有入口的退役利润运维链，未改变 unused 数量。
2. 旧 404 原图尚未找到可恢复备份；新原图处理仍需部署后的真实生成、刷新、资产预览和下载验收。
3. 上游真实扣费对账、QQ 实际收件尚未补齐。支付通道及 GM 按用户明确确认跳过本轮复验，不再列为本轮待配置项。本轮数据库测试不等于外部验收；未在未确认额度时执行付费调用或替用户支付。
4. 需要同一候选产物的 GitHub CI、安全检查、镜像检查和测试服验证；当前不能批准正式发布。

真实验收应记录订单/请求/消息 ID、前后余额、平台流水、上游用量及最终收件状态，脱敏保存；不能只用 HTTP 200 或页面成功提示判定。
