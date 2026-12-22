# Aivoza 分支变更台账

### v0.2.32 工作台依赖复核（51 候选）

- 首轮 main 的上游预审和严格契约通过，GitHub CI #289 成功；Security Scan #313 在 Image Studio 的 parse5 审计失败。画布独立锁文件另有旧 parse5 和桌面打包间接依赖 plist。未改变审计阈值、例外或工作流。
- `image-studio/{package.json,package-lock.json}`、`infinite-canvas/{pnpm-workspace.yaml,pnpm-lock.yaml}`：对齐主站 parse5 8.1.1 及 entities 9；画布固定 plist 5.0.1。实测直接升级会令 Electron 工具加载失败，`infinite-canvas/patches/plist@5.0.1.patch` 仅恢复 parse/build 默认导出，保留新版解析逻辑。新增 `infinite-canvas/apps/desktop/packaging.test.mjs` 并更新 `docs/AIVOZA_RELEASE_CHECKLIST.md`。
- 冻结安装、审计规则单测 3 项和三端审计门槛通过，无高危或严重项；主站与画布仍各有 1 和 2 项 semver 中等级别提示。Image Studio 1535 项、画布类型与 243 项、Electron 实际加载与读写 3 项、两个工作台生产构建、Go 嵌入式 Web 测试与编译通过。未签名或分发桌面版；最终提交的 GitHub 检查、镜像与上线结果另验。

### v0.2.32 上游合并候选（51，合并 `3a40bebdf`）

- `.github/aivoza-upstream-ref` 从 `eb78a3370` 更新为上游 v0.2.32 正式标签解引用的 `998890b2d8841464191cea06a297b27d39adb2f6`，沿用 `backend/cmd/server/VERSION`。33 提交、105 文件，46 个共同修改路径，7 个文件手工解冲突；逐项核对其余 39 个自动合并路径，仅有已有导入和空行位置差异。三份自定义 README、旧迁移和本站钱包保留。
- `backend/internal/service/{billing_service*,domestic_balance_pricing*,ollama_cloud_pricing_test,pricing_service}.go`、`backend/resources/model-pricing/`：保留国内价卡，统一 Kimi K3.1、K2.7 高速及 GLM FlashX Legal 别名在目录、兜底、复合组及缓存结算中的口径；保留管理员定价。同步 Claude 5.6、GLM 视觉及 MiniMax 新型号，测试远端美元目录与零价覆盖。
- `backend/internal/{handler,service,config,pkg}/`、`deploy/config.example.yaml` 和 `docs/COMPOSITE_GROUPS.md`：合入复合无账号专用规则、重试模型记录、工具参数兼容、MiniMax 视觉与套餐、Antigravity 配额；保留 RPM 分类、优先级、负并发与脱敏。`account_test_service.go` 合并可见文本判断、Chat 状态码和 Responses 用量处理。
- `frontend/{package.json,pnpm-lock.yaml,src/{api,stores,views/admin,components,i18n,types}/}`：合并 parse5 覆盖、会话隔离、密钥模型白名单、用量下界分页、账号状态及中英文文案，保留本站样式和既有依赖约束。更新 `docs/AIVOZA_{BRANCH_CONTRACT,RELEASE_CHECKLIST}.md`。
- 首轮单测发现本站 `backend/internal/service/account_diagnostic_payload_test.go` 的成功样本没有可见文本。补充终态与增量文本样本，反向验证空响应保留用量但不报告成功，不放宽运行时条件。
- 首轮集成测试定位 `backend/internal/service/pricing_service_test.go` 的 Kimi 短名把 API 原价等同于本站结算。分别断言原始美元目录和国内余额价，保留缓存分档与渠道覆写校验。
- 本地复测通过：Go 全量 unit（88 包）与 integration（83 包）、4 包定向 race、golangci-lint 0 问题、嵌入式 Web 测试与服务编译；Ent 与隔离工具依赖的 Wire 重新生成无漂移。主站冻结安装、lint、类型、核心 731 项及完整 4515 项，Image Studio 1535 项、Infinite Canvas 类型和 243 项，三端生产构建通过。
- 部署 Shell、蓝绿 8 项、Scanguard 5 项、发布矩阵 16 项、Git 引用 18 项、Compose 配置（示例环境及在服摘要）和 diff 检查通过。合并前普通契约仅旧 HEAD 尚未包含待提交上游，工作树预期为暂存状态；合并后复查严格契约、GitHub 和生产。未调用真实收费模型或支付通道。

### 51 正式发布 v0.2.31 / b48062dca3c6 与标签复检

- GitHub 正式发布 `v0.2.31` 和 51 生产提交均为 `b48062dca3c6207bd43b1eddbd02046f1836ecfa`。main CI 50818130313、安全扫描 50818130457、镜像 50821125819 成功，固定镜像 `ghcr.io/aboutnb/aivoza-sub2api@sha256:f4ccbc81e1679a71ebd8f648d2a9c24ed09488aaae6e7bd2c5fec8d22db5a77d`。
- 发布前 PostgreSQL、Redis AOF/RDB、应用、Mihomo、部署配置及容器元数据备份完成，7 项校验通过。51 上 `state/aivoza-b48062dca3c6.json` 已 promoted；3002 提供服务，3004 保留上一版 `b1590d17a26c`，两处 Caddy 路由均指向新版。核验启动标识、版本、两项同编号 253 迁移及依赖未重启；切流期健康探测 56/56 成功。更早的 `60a0160105fc` 排空后移除容器及无引用镜像，保留卷和备份，公网健康复测 5/5 成功。
- 标签安全扫描 50823623712 成功，但 CI 50823623736 的上游预审把标签当作分支拒绝。统一 `tools/{review_aivoza_upstream,check_aivoza_branch_contract,check_aivoza_ref}.sh` 的入口校验；`tools/test_aivoza_ref.sh` 和 `.github/workflows/backend-ci.yml` 增加分支、PR、标签回归。更新分支契约和发布清单，不改变业务、镜像发布权限或已发布标签。
- 基于已发布提交的隔离 Git 引用回归 18 项通过，包括轻量及带注释标签、错误版本/指向、缺失引用、主线之外的提交及 PR 目标约束。上游预审和普通契约无失败，仅工作树待提交警告；严格契约及新 CI 在提交后验证。未做真实支付或收费模型调用；生产抽样中仍有上游 404/502/503 被网关转换为 502，切流前已有同类记录。

### v0.2.31 上游合并候选（51，合并 `2acd8ce57`）

- `.github/aivoza-upstream-ref` 从 `bbdd6de93` 更新到上游正式标签 v0.2.31 指向的 `eb78a3370021d777dba47b3c5774e8165c49eea3`（103 提交、380 文件，157 个共同改动路径，35 个文本冲突）。沿用上游 `backend/cmd/server/VERSION`。保留本站三份 README 和钱包归档，未重置工作树。
- 手工合并 `backend/cmd/server/wire*.go`、`backend/internal/{config,service}/` 与 `backend/ent/`：重新生成 Ent/Wire，保留发票、区域运行、性能保护、QQ 和邮件生命周期；接入优雅排空及任务领导锁，滚动启动不清空并发槽。健康检查兼容依赖探测和 GET/HEAD Boot ID。
- 网关 `gateway_handler.go`、`gateway_service.go`、`gateway_*passthrough.go`、`gateway_forward_as_*.go`、`gemini_messages_compat_service.go`、`openai_{gateway,ws,compact}*.go`：合并渠道过滤与多分组逐组授权、流式计时、终态及用量、错误脱敏、拒答识别和安全审计。保留本地优先级、负并发与账号性能暂停；复核自动合并的粘性会话回滚、账号快照、短期准入缓存和缓冲流返回值。
- `api_key_auth_cache*.go` 合并两种 v29 字段为 v30；`image_task.go` 保留分组和平台归属并增加超时终态；`billing_service*.go` 与 `provider_pricing*.go` 保留国内 GLM 价卡、8K 档位和公开价隔离。仅新增上游可空列，既有迁移不改。支付/赠金、签到、邮箱去重和工作台开关不变。
- `frontend/src/{main.ts,components/layout/AppSidebar.vue,components/admin/channel/IntervalRow.vue,views/admin/SettingsView.vue}`：保留主题、订阅、渠道和监控导航、无障碍标记，增加 8K 和版本切换资源恢复。修正合并后的导航、设置与账号撤销测试。`backend/internal/web/` 对主站及工作台缺失静态资源返回空 404 + no-store，保留 SPA 路由。
- 本地已验证：前端 lint、类型、4,497 项测试；图片工作台 1,535 项；画布类型与 243 项；三端构建、嵌入式资源与生产编译；Go 1.27.5 全量 unit 和 Docker integration，service/repository/handler/routes 定向 race，golangci-lint 0 问题。蓝绿脚本 8 项、Compose 配置、部署 shell、Scanguard、发布矩阵与 diff 检查通过。GitHub 检查与线上结果另记；未做真实支付、外部上游付费请求。

### v0.2.31 合并前：本地钱包调整与文档归档（`e25c45de5`）

- 顶部收起状态只显示余额，展开后仍按权限展示充值、USDT、兑换、订单；保留独立侧栏导航。路径：`frontend/src/components/layout/AppHeader.vue`、`__tests__/AppHeader{Wallet,Accessibility}.spec.ts`、`frontend/src/styles/flat-theme.css`。与下两项文档整理一同保存到现有 main，不包含忽略的本地报告，不改支付接口或迁移。
- 合并前复验：钱包、可访问性、侧栏及支付页 4 文件 82 项通过，`pnpm --dir frontend run typecheck` 与 `git diff --check` 通过。合并后还需复验侧栏简单模式和 CI；未进行真实下单。

### 2026-12-20 文档索引与历史材料归档

- 逐篇盘点 `docs/` 下现有 Markdown，将 33 篇一次性发布/环境验收、历史接入/计费快照、清理审计批次、性能记录及旧分支 PRD/撤回方案归入 `docs/archive/`；正文和验证摘要保留，不再作为当前功能清单。
- 新增 `docs/README.md` 与 `docs/archive/README.md`；更新根 `README.md`、分支契约和定价规则中的归档链接，并修正签到 PRD、渠道监控参考及注册旧 PRD 的状态提示。`.gitignore` 只放行索引及原本已跟踪的归档文件；其他本机忽略报告保留在工作区，但不扩展为版本控制内容。
- 本次仅整理文档路径和入口，不改业务代码、配置、迁移或运行行为。验证：`make check-aivoza-contract` 通过（0 失败、1 条工作区有未提交改动警告）；全目录 63 篇 Markdown 的 71 个本地 Markdown 链接均可解析；`git diff --check` 通过。未跑完整 CI 或站点渲染构建。

### 2026-12-20 主线定制功能与文档口径复核

- 以 `HEAD=b1590d17a26c5cb1f0bbf33ba3d44cd88a268849` 和已审基线
  `bbdd6de93857a7c3c1a678488f9a963ba4406896` 为比较口径；确认 merge-base 一致，基线
  对应 v0.2.30 合并提交 `3ccdbbbcf9198c958cca68bd1ead7511b572d7fe`。按改写、扩展、上游
  基础能力上的本站适配、外部项目集成、已退役五类整理当前功能、主要代码入口和验收边界。
- 更新 `docs/AIVOZA_BRANCH_CONTRACT.md`：修正已过期的 v0.2.7/v0.2.8 基线，补齐渠道计费、
  创作/视频、QQ、公告/工单、Key 安全及可选协议/区域计量契约；明确渠道运维、优先调度、
  利润运维和 BEpusdt 已退役，历史数据/迁移保留不代表入口仍存在。
- 更新本台账第 3 节当前功能地图及 `docs/AIVOZA_RELEASE_CHECKLIST.md`；为
  `docs/archive/FEATURE_INTEGRATION_AUDIT_20261130.md`、
  `docs/archive/MODEL_PLAZA_BILLING_ACCEPTANCE_20261129.md` 和
  `docs/archive/CHANNEL_MONITOR_V2_AIVOZA_PRD.md` 加入历史快照/后续规范提示，避免旧测试状态和旧分支
  结论冒充当前主线状态。
- 修正 API Key 安全说明：代码是服务端基于持久化 `TOTP_ENCRYPTION_KEY` 派生密钥做加密封存，
  密码/TOTP 是保存/取回二次验证；不是浏览器用密码加密备份。`shared/browser-crypto.ts` 不再
  被误作 Key 加密实现。
- 验证：`make check-aivoza-contract` 通过（0 失败，1 条既有工作区未提交警告）；
  `git diff --check` 通过；AppHeader 钱包/可访问性 2 个测试文件共 28 项通过，前端
  `pnpm run typecheck` 通过。当前表按 HEAD 快照说明，不含本地未提交代码行为。
- 范围与缺口：本次只改文档，未改业务代码、未 fetch 新上游、未跑完整 CI/全量后端回归，
  也未进行浏览器实机、真实 QQ/供应商、链上付款或远端区域验收。原有用户未提交工作均保留。
  归档和复核的提交见页首合并前记录。

### 51 上一次发布 v0.2.30 / b1590d17a26c

- 上次发布记录：Aivoza Image #236，固定摘要 `sha256:77429ab8ff0a3fcbd49bd1c0b0c48f915409426e30c68e1e2746bb564dc82959`，蓝绿状态 `state/aivoza-b1590d17a26c.json` 已 promoted。3004 为应用、3003 为上一版，末轮公网首页 5 次 HTTP 200。此前本机 5 次探测针对 3003，不能视为 3004 的连续探测；本次需重新核对实际端口。

### 余额快捷入口、创作分组与同步规则

- 功能提交：`e8f70e3319e217f3e4d22dbc52e4cc588954d480`。

- 变更管理：在 `AGENTS.md` 中要求每次修改随附变更记录。同步上游时按分支契约和发布清单复验行为，包括 Git 自动合并的文件。
- 余额入口：`frontend/src/components/layout/AppHeader.vue`、`AppSidebar.vue`、`frontend/src/i18n/locales/{zh,en}/common.ts`、`frontend/src/views/user/PaymentView.vue`。余额明细增加两列快捷入口，单独的充值菜单改为“在线充值”。USDT 依据结算通道状态显示，跳转后预选，不自动下单。钱包、可访问性、侧栏及支付页测试共 82 项通过，前端类型检查通过。未做浏览器实机验收。
- 创作分组：`shared/creativeModels.ts`、`backend/internal/server/routes/infinite_canvas.go`、`infinite-canvas/packages/workbench/src/`、`image-studio/src/`。按用户实际倍率和模型能力筛选 GPT 分组，默认选择入选分组中的最新 GPT 版本。画布 243 项、绘图 1,535 项测试通过；后端 handler/service/repository/routes 单元测试、前端类型检查及主前端和 Image Studio 构建通过。未运行完整后端 CI。
- CI 修复：API Key seal 使用标准库随机 nonce 的 G407 误报增加窄范围说明，事务 rollback 错误显式接收；repository 集成测试在 GitHub 失败，本机无 Docker，需由新 CI 复验。Go 定向测试通过。
- integration 夹具修复：API Key seal 集成用例改为使用普通 Ent client 并清理提交数据，避免在 `testEntTx` 中调用会自行开启事务的仓库方法；定向 unit 测试通过，GitHub integration 复验待完成。

### 51 正式发布完成 v0.2.30 / 60a0160105fc

- GitHub Latest Release 和生产镜像对应 `60a0160105fc58413915154547200eb6dd3ba17a`。CI 50039565535、安全扫描 50039565293、镜像 50042141374 全部成功。amd64 构建时间 2026-12-17T11:31:28Z，固定镜像 `ghcr.io/aboutnb/aivoza-sub2api@sha256:32b07610626607a44395f3f3827124e726c299778c3a6cd09d0d2dd244de300e`。
- `/root/aivoza-backup-60a0160105fc` 的 PostgreSQL 目录、Redis RDB 和 AOF、应用及 Mihomo、部署配置和容器元数据已核验，六项 SHA256 通过。
- `state/aivoza-60a0160105fc.json` 已 promoted。环境、挂载一致，依赖未重启，Caddy 两处路由指向新版 3003。3002 的 v0.2.29 回滚容器 `aivoza-app-rollback-e1a2240d1e76` 健康，3001 的旧容器排空后已移除并删除无引用镜像。
- 新旧端口及公网健康探测各 60 次均为 200。外部版本为 0.2.30，登录页 200，未认证请求 /api/v1/auth/me 和 /v1/models 均为 401。

### v0.2.30 发布候选（51）

- 从 f8eebb07a 合入上游正式标签对应的 bbdd6de93857a7c3c1a678488f9a963ba4406896，5 个提交、4 个文件，无删除及迁移。沿用上游 VERSION；README、支付、并发、i18n、邮件、签到及历史 SQL 不变。
- openai_account_scheduler.go、openai_gateway_scheduling.go 无文本冲突。按最终账号快照和传输能力绑定会话，保留本站优先级与利润门；补传请求模型以保留 Excel BPS / Prism 的 WS 限制，避免被拒候选覆盖 HTTP 绑定。
- openai_legacy_scheduler_decision_test.go 新增 ModelSpecificWSRejectionPreservesHTTP，unit 标签 LegacySchedulerDecision、Sticky、Priority、OpenAIAccountScheduler 通过。CI、安全、镜像和上线另记。

### 51 正式发布完成：v0.2.29 / c130c4200068

- 生产源码 `c130c4200068e12eec27b011fb5bac044f26c4e1`，CI 50023172123、安全扫描 50023172161、镜像 50025761567 全部成功。amd64 镜像 `ghcr.io/aboutnb/aivoza-sub2api@sha256:69553c8db76da246a102c598ba9085f53bea867c94316b82c5061610d5b1241a` 的 revision 一致。与原线上 ce3773c5e 相比无迁移。
- 发布备份 `/root/aivoza-backup-14ea447337b4` 沿用初次候选目录，数据库 TOC、应用和 Mihomo、部署配置、容器元数据、Redis RDB 和独立 AOF 副本通过检查，六项 SHA256 均通过。首次直接打包的 redis.tgz 遇到写入，恢复以清单中 redis-verified.tgz 为准。
- 51 的 `/root/aivoza-deploy/state/aivoza-c130c4200068.json` 为 promoted。环境与挂载一致，Caddy 两处路由均切到新版 3002，保留 3001 的 aivoza-app-rollback-6386d42ea96e；依赖未重启。旧 0e64a7b2d98a 排空后移除，清理无引用镜像 57e6d73553e5。
- 备份目录 probes-c130c4200068.log 记录新旧端口和主站各 40 次健康探测全部 200。主站登录页压缩请求 200，公开版本 0.2.29，未登录 auth/me 和 v1/models 均 401；未执行付费调用。仅补记发布证据，不替换已验收镜像。

### 51 发布候选：合并上游 `f8eebb07a09a23e2369623671d9fd8899193cb57`（合并 `510416ce8`）

基线 b0d971761，94 个提交，35 新增、126 修改、无删除、无迁移。保留 v0.2.29、自定义 README、支付、签到、邮件、并发拒绝和账号优先级。候选验证不代表已部署。

- api_key_auth.go：保留智能路由历史图片读取，增加暂存文件删除免余额检查，仍需鉴权。验证 middleware、routes。
- account.go、account_test_service.go：保留 Compact 能力、Pelican 与追踪，增加 video_read 和官方标准探测。验证 AccountTest、调度。
- billing_inflight_reservation.go：保留基础倍率、冻结计价时间和工具计费，合入逐轮预留。gateway_usage_billing.go 保留国内计价和赠金核销，合入量化余额提醒，新增 IncludesBonusWriteoff 回归。绑定账号缓存按实际服务账号判定。验证 Inflight、BalanceTransition、CNChannel、ForceCacheBilling。
- gemini_messages_compat_service.go 保留统一脱敏并支持亚秒重试；openai_gateway_forward.go 保留区域计量、计时、拒答、历史恢复，合入视频桥接与可缓存前缀。CC pipeline 和 raw 流读取回调保留拒答错误并兼容超时。验证 Gemini、OpenAI 和流式拒答。
- frontend/index.html 保留主题图标并增加 manifest；UsageFilters.vue 保留布局与国际化，只在用量和排名展示压缩过滤。UsageCleanupPreview 区分警告和范围，KeysView 通过模拟轮换验证一次性弹窗的 composite 导入，列表不恢复明文。验证 Vitest、类型和 lint。
- 合并提交：`510416ce8`；合入的国内渠道计价提交：`732c5a465`。

### 2026-12-17 本地功能发布候选（51）

- 本次仅发布本地修改，沿用 v0.2.29 和已审上游 `b0d97176144fddc6e860a011bb43e10397650165`。已抓取 origin/main 与 upstream/main，后者新增 58 个提交且存在业务冲突，未合入本次候选；保留本站 README。
- 完善 HTTP、SSE、WebSocket 请求计时及账号性能展示，分别记录推理、文本、工具、音频和图片首个输出；代理链路明确标识观测范围。
- DeepSeek/Grok 明确安全拒答接入分组免费、按可信用量或固定金额计费策略，默认免费；普通鉴权、限流和上游故障不归入安全拒答。新增 API Key 服务端加密封存：服务端保存 Key 摘要和密文，使用持久化 `TOTP_ENCRYPTION_KEY` 派生加密密钥；保存/取回需密码或 TOTP 二次验证，轮换或删除 Key 会清除旧封存。浏览器本身不负责加密封存。
- 追加 432/433 迁移，不修改历史 SQL。51 蓝绿布局使用既有 `aivoza-*` 容器、网络与 Caddy 路径，继承运行环境及挂载，保留 app.env；首次部署元数据 .env 可缺省，回滚恢复原有存在状态。23 不在本次发布范围。
- 本地后端全量测试、前端 546 文件/4429 项测试、类型检查、ESLint、生产构建及蓝绿脚本 8 项测试通过。GitHub 同源 CI、安全、镜像和生产备份及切流仍待执行，不将候选记录视为发布完成。

### 2026-12-12 合并上游 v0.2.29 发布候选

- 审阅并整合已发布上游 `b0d97176144fddc6e860a011bb43e10397650165`，版本沿用 `0.2.29`。正确比较基线为本站已审 `87d122ded648e96a74bcdb1c5ab92fabd29cc1b5`；本次 83 个文件变更，无文件删除、无数据库迁移，README.md、README_CN.md、README_JA.md 保留本站自定义版本。
- 接入 GPT-6.3/Astra 请求能力、推理档位与 persistent ceiling 控制、服务层计费档位兼容、账号创建/编辑/批量编辑相应选项，以及按 5h/7d 窗口管理 OpenAI 自动重置额度；依赖 Go 1.27.5 与上游安全修复。
- 冲突处理保留本站 `backend/Dockerfile` 的 PostgreSQL 客户端构建阶段，保留 `go.mod` 中 Gin/validator replace、本地依赖及本地特有模块；合并 `x/net` v0.64.0 和上游依赖锁定。保留 `ApplyReasoningEffortPolicy` 的可选有效模型覆盖参数，并复用上游统一策略实现 GPT-6.3 persistent 限制。
- 受保护行为复核：账号 SQL 仍使用 `a.priority ASC`（数值越小越优先）；`-1` 并发立即拒绝语义未改；本次上游未涉及注册、i18n 目录删改、支付结算、签到、邮件去重或迁移 checksum。上游仅新增专用 Service Tier 计费账户配置，不替换本站通用计费/充值/GM 链路。
- 本条仅记录合并候选审阅结论，不表示测试、CI、镜像或 23 服务器发布已通过。

### 2026-12-10 低流保护与账号性能更新已发布至 23

- 正式源码 `6b8f85cdeaf887391f6594e65df0ec2c000d1590` 已推送 main，版本保持 v0.2.28；保留自定义 README，已审上游为 87d122ded648e96a74bcdb1c5ab92fabd29cc1b5。严格契约 0 fail / 0 warn，同 SHA CI `48376342714`、Security Scan `48376342674`、Aivoza Image `48379365847` 全部成功。生产固定镜像 `ghcr.io/aboutnb/aivoza-sub2api@sha256:2111857a6a9560e0814e17dcbdbba95bbc9abbc040e3bc92621fa703055939a1`。
- 发布前完整备份 `/root/flowai/backups/aivoza-v0228-6b8f85cde-20261210`：PostgreSQL dump 1,236,665,766 字节、pg_restore 目录验证通过；Redis 实时 RDB 1,250,827 字节、5,900 个键且校验通过；部署配置和密钥、应用/Mihomo、Redis 文件及容器配置保留，六项 SHA256 校验通过。服务器 Python 不支持 hashlib.file_digest，最终改用系统 sha256sum 生成并校验清单；未改变服务持久化设置。
- 经 Termius 使用既有蓝绿 prepare/promote，新候选与旧应用环境变量及挂载一致；Caddy 候选校验、容器文件就地同步与内容比对、热重载通过。状态 `/root/flowai/deploy/state/aivoza-6b8f85cdeaf8.json` 为 promoted，当前应用位于 3034，上一版 `flowai-app-rollback-39bcdf42a8f7` 位于 3033。Caddy、PostgreSQL、Redis、GM、Mihomo 未重启，Guardian 内部健康正常，无新增或改写迁移。
- 新旧本机端口与主站/us/CDN 三域名各 30 次、共 150 次连续健康探测全部 200；结果保存在备份目录 probes.log。三个公网域名公开设置均返回 0.2.28，未登录 `/api/v1/auth/me` 与 `/v1/models` 均返回 401。候选启动日志无 panic、fatal、checksum mismatch 或迁移失败；未进行真实支付、扣费或付费模型请求。
- 更旧 `flowai-app-rollback-bb088d6db9bf` 确认无入站连接、无路由或其他容器依赖、镜像无其他引用后，移除该容器及 digest a14f54442741abfdca52e8347bf0e1ce47b163c831d13b5b55830b4e8aed90d2；当前与上一版健康。按本轮“先发布”要求，数据备份尚未删除。此纯发布记录提交不替换已验收镜像。本地 go test 全量通过，但 make test-backend 的随后 lint 因本地缺少 golangci-lint 未完成；GitHub 同 SHA 的 golangci-lint 已成功。

### 2026-12-10 上游赞助商更新合并

- 审阅并合入上游 `87d122ded648e96a74bcdb1c5ab92fabd29cc1b5`。该提交仅移除 Modelflare 赞助商图片及 README 中对应展示；按用户确认保留 Aivoza 自定义的中、英、日 README，冲突取本站版本。未触及服务代码、数据库迁移或受保护业务路径。
- 更新 `.github/aivoza-upstream-ref` 至该 SHA。正式 CI、契约、镜像及 23 部署验证另行记录。

### 2026-12-10 发布候选：低流保护、账号性能与用量展示

- OpenAI Chat Completions、Responses、Anthropic Messages 与 Responses WebSocket 接入按请求正文识别低流量的分组保护；仅在冷却期间拒绝命中低流阈值的请求，常规流量及未知/未限定输出请求放行。补充协议、重检、WebSocket turn、取消/截断及计时证据测试。
- 账号性能异常识别增加最小样本数与有效数据校验，错误率以进程内 HTTP 响应样本及原始计数计算，避免无效/缺失样本误报；后台显示加载状态和配置窗口。分组/模型图表交互披露样式及充值自定义金额提示同步修正。
- 版本保持 v0.2.28，不新增迁移；相关实现、测试和中英文案一并发布。后端全量 `go test ./...`、前端 31 个文件 692 项测试及 `git diff --check` 通过。严格契约、同 SHA GitHub CI/安全扫描、镜像 digest 与 23 蓝绿部署待完成。

### 2026-12-09 画布异步加载与菜单层级已切流至 23

- 生产源码 `103022843d6ffdd675fa0203429e520ac6bdde11` 已提交并推送 main，版本保持 v0.2.28，不移动正式 Release 标签。同 SHA 的 CI `48177203326`、Security Scan `48177203133`、Aivoza Image `48180086150` 全部成功；严格契约 0 fail / 0 warn。生产固定镜像 `ghcr.io/aboutnb/aivoza-sub2api@sha256:2fb6ff93d7ad39e62329490653e68d5890d4322c54069d50074f4ec39efe3e52`。本地前端 692 项、画布 238 项测试、类型检查及画布生产构建通过。
- 发布前备份 `/root/flowai/backups/aivoza-v0228-canvas-20261209`：PostgreSQL dump 1,224,449,377 字节且 pg_restore 目录验证通过；Redis 实时 RDB 1,195,474 字节、5,478 个键且校验通过；部署配置、JWT/TOTP、应用/Mihomo、Redis 文件及容器配置均保留，六项 SHA256 校验通过。应用日志归档有实时写入提示，归档目录读取验证通过；未改变 Redis 原有持久化设置。
- 经 Termius 使用现有蓝绿 prepare/promote，状态 `/root/flowai/deploy/state/aivoza-103022843d6f.json` 为 promoted。候选环境变量及挂载与原应用一致；沿用 Caddy 候选校验及容器文件就地同步方式完成热切流。新应用 `flowai-app` 位于 3033，上一版 `flowai-app-rollback-bb088d6db9bf` 位于 3032。新旧本机端口与主站/us/CDN 三域名各 30 次、共 150 次健康探测全部成功，结果保存在备份目录 `probes.log`。
- 线上浏览器确认画布页面可打开、顶部版本菜单正确覆盖侧栏；主站、us、CDN 公网公开设置与 Guardian 内部均返回 0.2.28，三个域名未登录认证接口均为 401。150 次连续健康探测全部通过；Caddy、PostgreSQL、Redis、GM、Mihomo 均保持运行且 StartedAt 与切流前一致；近 10 分钟应用日志未发现 panic、fatal、checksum mismatch 或迁移失败。未进行真实付费生成、支付或扣款测试，加载失败及未就绪门禁由自动化测试覆盖。
- 更早 `flowai-app-rollback-a41ff980c8ca` 确认无入站连接、无 Caddy 路由或其他容器依赖，且其 digest `ff1713ab8a841c4a23ed101c77adba379cda319891d8629905dd900d086a37d9` 仅由该容器引用；已停止并移除容器及该未引用镜像。仅保留当前 `flowai-app`（3033）及上一版 `flowai-app-rollback-bb088d6db9bf`（3032），未清理卷、备份或无关服务。

### 2026-12-09 画布异步加载与菜单层级发布候选

- 画布初始化本地存储和工作区后先展示界面，再异步刷新本站授权分组及模型；刷新期间或失败时拒绝新生成，顶部显示状态及失败重试入口，已有视频任务查询不受新生成门禁影响。bootstrap 请求使用 15 秒超时，失败不阻止本地编辑，不使用旧模型绕过授权。
- 桌面侧栏及折叠按钮位于顶部下拉菜单下层，手机抽屉保持原有模态层级。修正新画布入口引用未导出模块的路径，复用已有 @workbench 别名。
- origin/main 与本地基线一致，上游仍为已审 fa5fcab5f0e3f347aaed94ae038a2f7896b4932b；版本保持 v0.2.28，无数据库迁移或后端计费改动。前端关键 692 项与画布 238 项测试通过；完整 CI、安全扫描、镜像和生产验证另行记录。

### 2026-12-09 顶部品牌与控件对齐已发布至 23

- 生产源码 `f01079f2b0e0ea3a16f2364b4db4d5a6da5907b5` 已提交并推送 main，版本保持 v0.2.28，不移动正式 Release 标签。同 SHA 的 CI `48125840853`、Security Scan `48125840749`、Aivoza Image `48129090743` 全部成功；严格契约 0 fail / 0 warn。生产固定镜像 `ghcr.io/aboutnb/aivoza-sub2api@sha256:a14f54442741abfdca52e8347bf0e1ce47b163c831d13b5b55830b4e8aed90d2`。
- 发布前备份 `/root/flowai/backups/aivoza-v0228-c5a54d569-20261209`：PostgreSQL dump 1,222,835,825 字节且 pg_restore 目录验证通过；Redis 实时 RDB 1,237,742 字节、5,947 个键且校验通过；部署配置、JWT/TOTP、应用/Mihomo、Redis 文件及容器配置均保留，六项 SHA256 校验通过。应用日志归档有实时写入提示，归档目录读取验证通过；Redis AOF 原本关闭，未修改持久化设置。
- 经 Termius 使用现有蓝绿 prepare/promote，状态 `/root/flowai/deploy/state/aivoza-f01079f2b0e0.json` 为 promoted。候选环境变量及挂载与原应用一致，Caddy 候选校验、容器文件就地同步、宿主/容器内容比对和热重载通过。Caddy、PostgreSQL、Redis、GM、Mihomo 未重启，Guardian 内部上游健康。本次无新增或改写迁移。
- 当前 `flowai-app` 在 3032 健康，保留上一版 `flowai-app-rollback-a41ff980c8ca`（3031，源码 `776bafca631c0b5ee894e3b0605e67b6d286ad15`，digest `ff1713ab8a841c4a23ed101c77adba379cda319891d8629905dd900d086a37d9`）健康。新旧本机端口和主站/us/CDN 三域名各 30 次、共 150 次连续健康探测全部成功，结果保存于备份目录 `probes.log`。
- 收尾检查三个公网域名公开设置均返回 0.2.28，未登录用户及模型接口返回 401。主站 Python 客户端初测为 403，随后浏览器 UA curl 复查公开设置 200、认证接口 401；未改变防护配置，不将 Python 初测记为成功。近 10 分钟日志未见 panic、fatal、迁移失败或 checksum mismatch；未进行真实支付、扣费或付费模型调用。
- 线上浏览器确认 Logo、Aivoza 站点名称及 v0.2.28 已整合到顶部，侧栏重复品牌区移除。更旧 `flowai-app-rollback-0c659a61eb74` 确认无入站连接、无路由或其他容器依赖、镜像无其他引用后，移除容器及 digest `00d73094dbc96b57cbd271d56a8bf57f72b4ad64dbde51953222f70fbf3b58de`；仅保留当前与上一版应用，未清理卷、备份或无关服务。本次纯发布记录提交不替换已验收生产镜像。

### 2026-12-09 顶部品牌与控件对齐发布候选

- 首轮完整 CI 检出旧 Logo 安全结构测试仍绑定侧栏；将相同的共享 URL 清洗断言迁移至当前实际渲染 Logo 的 AppHeader，保留安全检查，不恢复重复品牌区。修正后以新 SHA 重新运行完整 CI。
- 将侧栏 Logo、站点名称和版本入口整合至顶部左侧，仅保留一组品牌信息；侧栏直接展示导航，保留折叠及手机端关闭操作。继续使用站点配置 Logo、深色主题适配和原有版本权限。
- 手机端品牌、账户操作和快捷导航分行排列，版本详情弹层向屏幕内展开。浏览器检查桌面、320/375 像素手机及 768 像素平板布局，侧栏开关、版本弹层和深色模式正常。
- 一并发布侧栏折叠图标居中和密码显示按钮对齐修复：收起时清除标签占位与水平内边距，输入框内图标不再受按钮最小高度和内边距影响。
- 相关 4 个测试文件共 50 项测试、31 个关键测试文件共 692 项测试、前端类型检查及完整 ESLint 通过。版本保持 v0.2.28；origin/main 与本地基线一致，上游仍为已审 fa5fcab5f0e3f347aaed94ae038a2f7896b4932b。无数据库、支付或后端逻辑变更；GitHub CI、安全、镜像与生产验收另行记录。

### v0.2.28 正式 Release 与 23 蓝绿发布完成

- 合并并提交至 main，正式源码 `776bafca631c0b5ee894e3b0605e67b6d286ad15`，已审上游固定 `fa5fcab5f0e3f347aaed94ae038a2f7896b4932b`。同 SHA 的 CI `48102053670`、Security Scan `48102053405`、Aivoza Image `48105250331` 全部成功；严格契约 0 fail / 0 warn。生产使用 `ghcr.io/aboutnb/aivoza-sub2api@sha256:ff1713ab8a841c4a23ed101c77adba379cda319891d8629905dd900d086a37d9`，revision 与源码一致。
- [Aivoza v0.2.28 正式 Release](https://github.com/aboutnb/sub2api/releases/tag/v0.2.28)已发布，非草稿、非预发布；origin 注释标签对象 `64c6c0f7d7d8c634fbb0f458326fe0a7913dd30b` 指向上述本站源码，未修改上游标签。附件 `aivoza-v0.2.28-image.json` 记录不可变镜像、源码、基线与三项成功工作流；另有 GitHub 源码归档，不宣称提供独立二进制包。
- 切流前完整备份 `/root/flowai/backups/aivoza-v0228-776bafca6-20261209`：PostgreSQL dump 1,224,517,432 字节，pg_restore 目录验证通过；Redis 实时 RDB 1,305,890 字节，redis-check-rdb 通过；部署配置、JWT/TOTP、应用/Mihomo、Redis 文件及容器配置已保存，六项 SHA256 校验通过。数据库与 RDB 权限 0600，应用归档无警告。Redis AOF 原本关闭，本次未改持久化设置；此前备份均保留。
- 经 Termius 执行现有 prepare/promote，3031 候选环境变量、挂载与旧版一致。新增 `243_ollama_cloud_channel_monitor_provider.sql` 已执行，checksum 为 `6d5c11e66f256cda8bd9faa0ae57cf30f06f62beb9341490a54e81e93c81cf5c`，历史迁移未改写。状态 `/root/flowai/deploy/state/aivoza-v0228-776bafca631c.json` 为 promoted；Caddy 候选配置校验、容器文件就地同步、宿主/容器内容比对与热重载通过。Caddy、PostgreSQL、Redis、GM、Mihomo 均未重启，Guardian 内部上游返回 0.2.28。
- 当前 `flowai-app` 在 3031 健康，保留上一版 v0.2.27 `flowai-app-rollback-0c659a61eb74`（3030，digest `00d73094dbc96b57cbd271d56a8bf57f72b4ad64dbde51953222f70fbf3b58de`）健康。新旧源站端口及 us 域名各 90 次探测全部成功；Python 客户端主站 90 次被 Cloudflare 403 / code 1010 拦截，CDN 有 6 次 456 和 2 次断连，不把这些记为成功。随后三个公网域名各 10 次 curl、共 30 次全部 200，最大耗时主站 1.954s、us 0.066s、CDN 2.507s；未改变 CDN 防护设置。
- 线上浏览器确认侧栏 v0.2.28、顶部重复版本入口已移除、使用记录中分组分布与模型分布均为纵向对齐布局。主站后台与用户概览可正常加载；us/CDN 未登录用户与模型接口返回 401。启动后日志未见 panic、fatal、迁移失败或 checksum mismatch。未进行真实付费模型调用、支付结算或用户扣费测试。
- 更旧 `flowai-app-rollback-58da96e808f9` 确认无入站连接、无 Caddy 路由引用且镜像无其他容器引用后，移除该容器及 digest `196dc10ef94d25cb5be68605f758e1a70682aea5677ef2d140d41d0e5d0d8e97`。仅保留当前与上一版应用，未清理卷、备份或无关服务。本次纯发布记录提交不替换已验收生产镜像。

### v0.2.28 发布执行器容量修复

- 最终业务候选的前后端、数据库集成、静态检查、安全扫描、契约和 release helper 均成功；macOS 脚本任务因 GitHub 托管 ARM 执行器容量不足而未获分配，重跑后仍持续排队。
- 将 shell 作业固定到官方 `macos-15-intel`，保留 macOS 环境与全部原测试步骤。这组生命周期测试使用模拟 container 命令，不要求 ARM 硬件；没有省略检查、改变生产脚本或绕过镜像门禁。新 SHA 重新运行完整 CI。

### 2026-12-08 v0.2.28 CI 队列顺序修复

- 首轮 GitHub CI 的集成阶段触发 `TestAPIKeyQueueFIFOForSameCredential`：请求在计入 users 后、登记 semaphore 前可被后到请求超越。其余 CI 项与安全扫描成功，未部署该失败候选。
- 同一 API Key 的队列登记、槽位发放和取消清理改为同锁维护 FIFO 链表，关闭计数与信号量之间的竞争窗口；保留每 Key 并发/等待容量、超时、凭据摘要存储及排队后的授权刷新。释放操作幂等，取消与发放同时发生时归还槽位。
- 补充取消/发放并发、取消后继续排队、多活动槽位和重复释放回归；目标竞态重复 20 轮、完整中间件 race 3 轮、全量 integration 通过。队列元素类型断言显式检查以满足静态门禁。最终同 SHA CI/安全与镜像重新验证后才发布，不以空提交重试。

### 2026-12-08 v0.2.28 上游合并与发布候选

- 按用户要求继续完成 main 合并，固定已审上游 `fa5fcab5f0e3f347aaed94ae038a2f7896b4932b`（v0.2.28，原基线之后 237 个提交）；版本号直接沿用上游，不自行递增。
- 冲突结论：接入 Ollama Cloud 平台及监控、复合平台候选池、命名空间/大请求转发优化、容量降载重试预算、迟到支付回调和用户用量排序。保留本站 priority 1 最高、负并发拒绝、智能路由、GM/优惠券/赠金核销、邮件去重、特殊模型端点、WebSocket 恢复及低流保护。国内模型沿用原币余额定价，新增上游测试按本站既有价格契约适配，不引入汇率折算。
- 前端保留 Aivoza 主题、侧栏版本入口、图表纵向布局和无障碍控件，合入新增平台和 CC Switch 传输选项；密钥导入仅在创建/轮换的一次性密钥窗口提供。平台用量详情支持点击与键盘关闭。
- 新增上游原始迁移 `243_ollama_cloud_channel_monitor_provider.sql`，只扩展两个监控 provider CHECK，保留本站同编号不同文件名迁移；所有已有 SQL 文件未改写，旧应用可继续使用新增约束。
- 增补候选池可用性探测、优惠券过期后到账及回调幂等回归；更新注入调用并重新生成 Wire。前端 543 文件 / 4,385 项、lint、类型检查和生产构建、后端全量 integration、关键竞态检查及 Linux 静态检查（0 issues）通过；单元测试末轮、同 SHA CI/安全扫描、镜像 digest 与 23 蓝绿发布结果待最终记录，此条不代表已经部署。

### 2026-12-08 v0.2.28 发布候选：后台版本入口与图表布局回归修复

- 修正后台版本入口应回到侧栏原有位置：从顶部导航移除版本标记，恢复玫瑰主题侧栏标题及版本标记显示，避免桌面和窄屏侧栏隐藏导致入口位置突兀或不可见。
- 分组使用分布图改为与模型分布一致的纵向图表/列表布局，增加分组名称展示宽度并保留溢出截断；补充布局与版本入口测试。受影响路径为 `AppHeader.vue`、`AppSidebar.vue`、`GroupDistributionChart.vue`、`rose-shell.css` 及对应测试。
- 不改变 API、版本来源、数据库迁移或业务数据。图表 16 项、侧栏及版本入口 39 项测试，前端类型检查、修改文件 lint 和 `git diff --check` 通过；待与上游 v0.2.28 合并后再执行完整发布门禁。
- 上游预审记录：`upstream/main` 为 `fa5fcab5f0e3f347aaed94ae038a2f7896b4932b`，版本 `0.2.28`，自已审基线有 237 个提交、450 个文件变更；发现 37 个内容冲突，包含计费/调度/账号池及 UI，另外新增 `243_ollama_cloud_channel_monitor_provider.sql`（与本站 `243_*` 文件名不同）。依据冲突矩阵，未完成逐项语义审阅和关键回归前不合并、不构建、不发布；未改写已执行迁移。

### 2026-12-08 v0.2.27 正式 Release 与后台版本入口上线

- [Aivoza v0.2.27 正式 Release](https://github.com/aboutnb/sub2api/releases/tag/v0.2.27)已发布，非草稿、非预发布并标记为 Latest。origin 新建独立标签对象 `4af7d7e7ce77ab49119b6c810eb0f04fda9614ed`，指向本站验收源码 `bd8de909c9dd5160038cf9736fb529546cd05680`；上游同名标签及本地原有上游标签未修改。版本仍为 0.2.27，已审上游保持 `667902572f6d8a064dd29cbdd05609acc549f7d6`，未合入 v0.2.28。
- 同源码完整 CI `48064542488`、Security Scan `48064542538`、Aivoza Image `48067216719` 均成功；生产固定镜像 `ghcr.io/aboutnb/aivoza-sub2api@sha256:00d73094dbc96b57cbd271d56a8bf57f72b4ad64dbde51953222f70fbf3b58de`。Release 附带镜像定位 JSON 和 GitHub 源码归档，不宣称提供未构建的独立二进制包。上游 Release 工作流保持 fork 禁用，本站使用已通过门禁的 Aivoza Image。
- 本次备份目录 `/root/flowai/backups/aivoza-v0227-bd8de909c-20261208`：PostgreSQL dump 1,222,322,155 字节，pg_restore 目录验证通过；部署配置和密钥、应用/Mihomo 数据、Redis 文件与实时 RDB 已备份。六项 SHA256 校验通过，实时 RDB 1,365,682 字节且 redis-check-rdb 通过，数据库与 RDB 文件权限 0600。应用日志归档存在实时写入提示，归档读取验证通过；Redis AOF 原本关闭，本次不改变持久化设置。
- Termius 执行现有蓝绿 prepare/promote，候选环境变量与原应用一致，状态 `/root/flowai/deploy/state/aivoza-v0227-bd8de909c.json` 为 promoted。沿用已确认的 Caddy 容器文件就地写入同步方式，配置校验、宿主/容器字节比对与热重载通过，未重启 Caddy；PostgreSQL、Redis、GM、Mihomo 的 StartedAt 与 prepare 快照一致。本次相对 `88dd19f18` 不新增或改写迁移。
- 新版 `flowai-app` 使用 3030 端口；保留上一版 `flowai-app-rollback-58da96e808f9`（3029，digest `196dc10ef94d25cb5be68605f758e1a70682aea5677ef2d140d41d0e5d0d8e97`）健康。主站、us、CDN 与新旧应用本机端口各 30 次、共 150 次健康探测全部通过；启动日志未见 fatal/panic。生产浏览器确认管理员顶部显示 v0.2.27，版本详情可正常展开；详情的 v0.2.28 为上游更新提示，不是本站部署版本。
- 更旧 `flowai-app-rollback-9d3c25adca2c` 确认无入站连接、镜像无其他容器引用后，删除该容器及 digest `579e647b47e6c3ae3c21a96592178a756ea890de3686e7aff257b266aab21830`。仅保留当前和上一版应用，不清理卷、备份或无关服务。未进行真实支付、用户扣款或付费模型调用；本次发布记录提交不替换已验收的镜像。

### 2026-12-08 发布候选：后台版本入口、图表与协议页面

- 管理员版本入口移至顶部导航，避免玫瑰主题隐藏侧栏标题及移动端版本区域后无法查看版本；继续复用已有版本详情和公开设置回退，普通用户不增加管理入口。
- 统一仪表盘、账号统计、运营与渠道监控图表的主题、提示框和布局，保留指标格式、交互及减少动态效果偏好；调整浅深主题边界与工作区适配。
- 首页展示客户端滚动列表及协议导航；为默认空协议提供八份内置文档，仅替换原始空占位，保留运营方已有自定义标题和内容；协议页支持文档切换。未修改数据库迁移和版本号，仍为 v0.2.27，已审上游基线保持 `667902572f6d8a064dd29cbdd05609acc549f7d6`。
- 本地前端相关 99 项测试、类型检查、版本入口定向 lint，后端默认协议与 API 契约测试通过。完整 GitHub CI、安全扫描、镜像及生产蓝绿验收完成前，不标记为已发布。

### 2026-12-08 23 正式发布：显示适配与画布启动

- 当前修改已提交推送，正式部署源码为 `88dd19f18fffeb1e7239d65ed4dfb40112d23f66`（功能提交 `e35bcd14b`）；版本保持 v0.2.27，未合入未审上游 v0.2.28，未改版本标签或数据库迁移。
- 同 SHA 的 CI `47992161687`、Security Scan `47992161561`、Aivoza Image `47994007425` 全部成功。23 固定部署 `ghcr.io/aboutnb/aivoza-sub2api@sha256:196dc10ef94d25cb5be68605f758e1a70682aea5677ef2d140d41d0e5d0d8e97`，镜像 revision 与源码一致。GitHub 严格契约按已审基线通过，本地仅因已抓取但未合入的新 upstream/main 报一项失败，未绕过检查或篡改引用。
- 完整备份保存在 `/root/flowai/backups/aivoza-v0227-88dd19f18-20261208`：PostgreSQL dump 1,210,807,496 字节且 pg_restore 目录验证通过；部署配置、JWT/TOTP、应用/Mihomo 数据、Redis 文件和实时 RDB 已备份，六项 SHA256 校验通过。Redis RDB 1,413,892 字节、7,159 个键，redis-check-rdb 通过；容器内既有客户端认证变量与无密码本地 Redis 不匹配，备份命令仅 unset 该客户端变量后成功，未修改服务配置。应用日志归档期间有实时写入提示，归档目录读取成功；备份目录权限 0700。
- 经 Termius 使用现有蓝绿 prepare 完成 3029 候选预热，候选与原应用环境变量一致。首次 promote 配置同步因 docker cp 无法替换目标文件而停止，确认 phase 仍为 ready、宿主及容器配置均未变、新旧应用健康；随后校验候选配置并就地写入容器内文件、比对内容、热重载，按同一蓝绿状态完成应用重命名、环境持久化和 promoted 状态记录。未重启 Caddy；此环境应使用原文件就地写入同步，不使用 docker cp 替换 `/etc/caddy/Caddyfile`，回滚同样必须同步实际容器内配置。
- 当前 `flowai-app` 在 3029 提供服务；上一版 `cff292e8eb89` 保留为健康的 `flowai-app-rollback-9d3c25adca2c`（3028，digest `579e647b47e6c3ae3c21a96592178a756ea890de3686e7aff257b266aab21830`）。状态文件 `/root/flowai/deploy/state/aivoza-v0227-88dd19f18fff.json` 为 promoted，宿主和容器 Caddy 配置与 after 一致。Caddy、PostgreSQL、Redis、GM、Mihomo 的 StartedAt 与 prepare 快照一致；Guardian DNS 和内部请求确认指向新版。
- 首轮主站及新旧本机端口共 180 次探测全部成功；切流后三个域名共 90 次探测全部成功，公开设置均为 0.2.27，本轮 CDN 未复现此前异常。未登录用户和支付管理接口返回 401，近期启动日志未发现 fatal/panic。公网登录页确认引用新版 JS，画布 HTML、入口 JS 与配置资源均返回 200，入口含并行启动代码；Mac 单次 Node 登录页读取超时，随后 curl 复查 200、耗时 6.78 秒，不据此声称所有网络请求零失败。
- 更旧 `flowai-app-rollback-f9f35c5ea399` 确认无入站连接、无其他容器引用后，已删除该容器及 digest `e827ee36069d0c509630226667899922dd29694f03c7210fd0dfd6856f89216c` 镜像；仅保留当前和上一版回滚应用，未清理数据卷、备份或无关服务。未进行真实付费生成、支付、扣款或不同系统缩放的人工验收；纯发布记录提交不替换此次验证过的镜像。

### 2026-12-08 23 发布候选：显示适配与画布启动

- 发布当前全部七个文件修改：主内容区域扩展至可用宽度，提高浅深主题的弱文本和分隔边界对比度，恢复卡片及对话框边界，保留嵌套卡片的简洁样式。
- 画布工作台模块下载与本站认证连接并行，仍等待两者完成后初始化浏览器存储、工作台和页面；不改变认证、用户隔离及模型请求权限。
- 版本保持 v0.2.27，沿用用户此前确认的已审上游 `667902572f6d8a064dd29cbdd05609acc549f7d6`。已抓取 origin/main 与 upstream/main；后者已到 v0.2.28 的 `aa5d53fe8`，未审新增代码不纳入本次功能发布。不新增或改写数据库迁移。
- 本地主题/布局 13 文件 99 项测试、前端类型检查和 diff 检查通过；完整 GitHub CI、安全检查、不可变镜像和 23 蓝绿发布尚待完成，不代表已部署。画布真实生成、不同系统缩放的人工验收仍在 pending-test 中保留。

### 2026-12-06 23 正式发布：BEpusdt 退役与充值布局

- 用户确认包含移除 BEpusdt 的当前全部修改，已提交并推送 main；生产源码固定为 `cff292e8eb89cf659b32f1ccad1d7ad2470eb950`。沿用已审上游 `667902572f6d8a064dd29cbdd05609acc549f7d6` 和 v0.2.27，不合入之后的上游提交，不移动版本标签。
- 同 SHA 的 CI `47646755646`、Security Scan `47646755624`、Aivoza Image `47648294501` 均成功。生产镜像固定为 `ghcr.io/aboutnb/aivoza-sub2api@sha256:579e647b47e6c3ae3c21a96592178a756ea890de3686e7aff257b266aab21830`，revision 与源码一致。本地严格契约仅因已抓取的新 upstream/main 未合入而失败；GitHub 按已审基线执行的严格契约通过，未改变引用或绕过检查。
- 发布前备份位于 `/root/flowai/backups/aivoza-v0227-6e2851afe173-20261206`：PostgreSQL 自定义格式备份约 1.2G 且 pg_restore 目录可读，部署配置及密钥、应用/Mihomo 状态、Redis 文件和实时 RDB 均保留；SHA256SUMS 六项校验通过，RDB 校验通过。Redis AOF 原本未启用，本次不改变持久化设置。
- Termius 核验生产仅有 5 笔 BEpusdt EXPIRED 历史订单，无待支付订单、无旧服务商实例；保留历史订单、配置、数据及迁移。新增 `431_payment_provider_supported_types_text.sql` 已应用，字段确认是 text；运行器 TrimSpace 后存储的 checksum 为 `213bd81c41138932fbba6f3b08d68f7899463066e3580109db09fb9d97d8d58a`，与源码一致，不将原文件含末尾换行的 SHA 混作迁移 checksum。
- 使用现有蓝绿 prepare/promote 完成热切流，状态文件 `/root/flowai/deploy/state/aivoza-v0227-cff292e8eb89.json` 为 promoted。新版 `flowai-app` 使用 3028 端口，保留健康的上一版 `flowai-app-rollback-f9f35c5ea399`（3027，源码 `adb0403d70783345e9ff2a412b95a5844b218726`，digest `e827ee36069d0c509630226667899922dd29694f03c7210fd0dfd6856f89216c`）。宿主与 Caddy 容器内实际配置一致，保留配置校验、同步、比对及原 promote 检查；Caddy、PostgreSQL、Redis、GM、Mihomo 的 StartedAt 未改变。
- 主站登录页和抽查的 4 个 JS 资源返回 200，未登录的用户及管理员接口返回 401；主站、CDN、us 域名公开设置均曾返回 0.2.27，Guardian 内部上游确认指向新版。最终连续探测中主站公网 37 次全部成功，新旧应用本机端口共 180 次全部成功。
- 验收保留问题：从 23 服务器访问备用 `cdn.aivoza.com` 的 36 次浏览器 UA 探测中，10 次出现 456、断连或 TLS/请求超时；相同域名通过本机源站解析直连返回有效 TLS 和 HTTP 200。收尾时另从本地 Mac 检查主站、CDN、us 三域名健康接口均为 200，耗时约 1.05–1.19 秒。该结果提示 CDN/边缘路径存在网络位置相关的间歇异常，尚未完成根因确认，不能记录为公网零失败；未擅自改 CDN 防护配置。原始统计保留在备份目录的 `health-browser-cff292e8eb89.log` 和 `health-origin-cff292e8eb89.log`。
- 确认更旧 v0.2.24 容器无入站连接后，移除 `flowai-app-rollback-18d29fc9539a` 及其无引用镜像；仅保留当前和一版回滚应用，未清理卷、备份或无关服务。未进行真实支付、GM 回调、付费模型调用或用户资金操作；后续纯发布台账提交不替换本次已验收镜像。

### 2026-12-06 23 发布候选：BEpusdt 退役与充值布局

- 用户明确确认发布当前全部修改，包含完整移除 BEpusdt；下方入口开关和内置服务商修复为历史过程，最终不保留专用入口及开关。保留通用支付方式 TEXT 扩容和充值布局优化。
- 沿用已审上游 `667902572f6d8a064dd29cbdd05609acc549f7d6` 与 v0.2.27，不合并新上游或移动版本标签。历史订单、配置与迁移不删除，GM/EasyPay 保持独立。
- 修复三份 Dockerfile 对已退役 third_party 目录的 COPY 引用，补充构建资源回归，避免干净 GitHub 构建缺失源目录。
- 完整前端 CI 暴露视觉覆盖清单仍要求旧页面数量，现同步 BEpusdt 两个已退役页面后的 125 页面清单，保留全部剩余页面、路由、覆盖层与主题校验。
- 本轮复验支付/服务商/优惠券/退款后端定向测试、前端 18 文件 242 项、类型检查和真实 PostgreSQL 431 迁移回归通过。Termius 只读检查确认生产仅有 5 笔 BEpusdt EXPIRED 订单，无待支付订单、无旧服务商实例。完整 CI、安全与镜像、生产备份尚待完成，不代表已部署。

### 2026-12-06 移除 BEpusdt（本地，未部署）

- 按用户要求移除进程内收款引擎、外接适配器、专用回调与收银台、钱包/节点/汇率管理、入口开关、相关前端文案及专属测试。清理 vendored 源码、仅供该引擎使用的 SQLite 适配器和 Go 依赖；暂不迁入新的链上充值实现。
- 新订单路由、可用支付方式、支付管理列表与用户退款资格仅接受仍支持的服务商。GM/EasyPay 自定义支付方式、充值金额改进、订阅、优惠券及通用订单处理保留。
- 不删除历史订单、服务商配置、引擎数据或已发布迁移；保留 supported_types TEXT 扩容迁移及通用回归。旧版部署前需核查遗留待支付订单，不能依赖已移除的扫描器继续入账。本地核查仅有 5 笔 BEpusdt FAILED 订单，无待支付订单。
- 验证：前端 19 文件 / 245 项测试、类型检查与生产构建通过；后端支付/服务商/公开设置相关定向回归及服务端构建通过。新增退役回归覆盖旧通道不参与路由、GM 正常选择和历史订单可读。本地已使用清理后的服务，健康检查正常，旧回调返回 404，公开设置不再暴露入口开关。
- 发布契约仅在既有 upstream/main 未合入检查处失败，其余检查通过；不绕过此发布门禁。本轮未提交、推送或部署服务器，未改生产环境与 GM 数据。

### 2026-12-06 充值金额区域布局（本地，未部署）

- 自定义金额仅在输入框内展示当前支付方式的最小至最大金额提示，未设置上限显示不限；不在框外重复说明。币种符号随支付方式切换，到账余额仍按 USD 展示。
- 快捷金额使用紧凑两行卡片，金额与优惠并排、到账说明在下方；桌面三列、手机两列，突出选中状态并缩减金额区留白。不修改后端计费、赠送或限额校验规则。
- 金额组件、充值页面与双语完整性 54 项测试及类型检查通过；实际组件在 1280px 与 375px 本地预览完成视觉检查。尚未提交或部署。

### 2026-12-06 USDT 充值入口显示开关（本地，未部署）

- 后台 USDT 设置页新增独立入口显示开关，保存至 `payment_usdt_recharge_entry_enabled`；未设置时保留现有显示行为，同时受在线支付总开关控制。
- 关闭后隐藏用户侧菜单并拦截专用页面路由，不修改支付服务商配置、不停止已有订单处理，也不关闭普通充值页面中的支付方式。同步公开设置 API、首屏注入与中英文文案，无需数据库迁移。
- 验证：前端 4 文件 / 86 项测试及类型检查通过；后端开关保存/省略保留、公开设置/首屏注入、单字段更新识别、API 契约回归通过。尚未提交或部署。

### 2026-12-06 BEpusdt 多网络保存修复（本地，未部署）

- 23 服务器新增支付服务商返回 500，日志确认为 `PaymentProviderInstance.supported_types` 超过旧 200 字符限制；BEpusdt 全部网络列表超过该长度。
- 将 Ent 字段和 PostgreSQL 存储统一为 text，新增 `431_payment_provider_supported_types_text.sql`，不改历史迁移，不截断网络列表，不变更支付配置、订单或退款规则。回滚旧应用时保留扩容后的字段，旧应用仍受其原有保存长度校验限制。
- 新增内置服务商全部网络的创建、更新、回读回归；修复前已复现与线上相同的校验错误。5 个相关后端包的支付服务商定向测试通过，PostgreSQL 迁移集成测试覆盖旧配置保留、重复执行和完整列表读写并通过。尚未提交或部署；版本保持 v0.2.27。

### 2026-12-06 23 服务器正式发布 v0.2.27

- 用户确认固定已验收基线 `667902572f6d8a064dd29cbdd05609acc549f7d6`，不合入其后 207 个上游提交；版本沿用上游 0.2.27，不移动已有版本标签。生产源码提交为 `adb0403d70783345e9ff2a412b95a5844b218726`。
- 同 SHA 的 CI `47631980302`、Security Scan `47631980288`、Aivoza Image `47633540803` 全部成功；生产固定 `ghcr.io/aboutnb/aivoza-sub2api@sha256:e827ee36069d0c509630226667899922dd29694f03c7210fd0dfd6856f89216c`，镜像 revision 与源码一致。本地严格检查仅因已抓取但未合并的新 upstream/main 失败；GitHub 按已审基线执行的严格契约通过，未篡改本地引用或跳过 CI。
- 发布前在 `/root/flowai/backups/aivoza-v0227-adb0403d7078-20261206` 保存 PostgreSQL 自定义格式备份（约 1.2G，pg_restore 目录读取成功）、部署配置、应用/Mihomo 状态、Redis 文件和容器配置；SHA256 校验通过。生产 Redis 的 AOF 原本未启用，另补实时 RDB，redis-check-rdb 验证通过，未更改持久化策略。
- 通过 Termius 执行现有蓝绿 prepare/promote，候选端口 3027；迁移到 `430_retire_provider_profit_runtime.sql`，历史迁移未改写，`api_key_storage_policy.hash_writes=false`。新旧容器同时健康，旧版仍可读取升级后的数据库。
- 首次使用历史 Caddy 同步 wrapper 在 remount 步骤失败，确认 phase 仍为 ready、路由配置校验值未变、旧版持续健康。现场 `/etc/caddy/Caddyfile` 已是可写普通文件而非有效挂载点，因此仅省略 wrapper 的两条 remount 调用，保留配置验证、同步、内容比对和原 promote 全部检查，随后热切流成功；未重启 Caddy。以后回滚也须同步容器内实际配置，不能仅写宿主文件。
- 主站、`cdn.aivoza.com`、`us.aivoza.com` 公开设置均返回 0.2.27，Guardian 内部上游也返回 0.2.27；切流期间两域名共 180 次健康探测无失败。Caddy、PostgreSQL、Redis、GM、Mihomo 的 StartedAt 均未改变。
- 保留健康的 `flowai-app` 和 v0.2.24 回滚容器 `flowai-app-rollback-18d29fc9539a`；确认更旧 v0.2.23 无入站连接后移除其容器及无引用镜像，不清理卷、备份或其他服务。
- 验收边界：未进行真实付费模型调用、真实支付/GM 回调或用户账号扣费测试；不将公开页面/健康探测视为这些业务的端到端验收。启动日志保留既有 URL allowlist、trusted proxies、CORS 未显式配置告警，本次未擅自改变安全及业务配置。此后纯台账提交不替换已验证生产镜像。

### 2026-12-06 正式发布候选：画布模型图标路径修复

- 模型图标直接使用资源解析器返回的部署路径，避免重复拼接画布目录导致图标 404；保留未知模型图标回退和深色主题处理。
- 资源路径、主题判断及重复前缀回归 3 项通过，`git diff --check` 通过；版本保持上游 v0.2.27，不创建新的应用版本号。
- 用户要求提交并发布至 23。当前仅为发布候选，须完成同 SHA 的 CI、安全扫描、不可变镜像、生产备份与蓝绿验收后才能标记正式部署完成。

### 2026-12-06 创作模型目录修复

- 画布与 AI 绘图内部凭据按当前授权分组读取账号明确配置的模型、分组白名单与组合路由，不再补入平台静态默认模型；每次请求重新读取，空候选保持空列表。
- 普通 API 模型目录兼容逻辑不变，无迁移、计费或 QQ 发送行为变更。
- 创作目录、智能路由、画布分组协议定向回归通过；本次仅更新 68 测试环境，完整 CI 和部署验收另行核实。

### 2026-12-06 测试候选：入口控制、公告与命名整理

- QQ 群成员转账入口同时受 QQ 运营和转账开关控制；抽奖入口独立默认关闭，保存后刷新公开设置。公告详情处理已下线记录，QQ 公告选择器展示群名称，修正帮助内容。
- 模型广场与渠道查询条件统一样式；创作凭据文案统一，画布进入时重新获取授权模型并清除失效选择。项目主动维护的命名与 README 统一为 Aivoza，保留旧资源及外部配置兼容。
- 按用户要求撤回本轮新增的 Seedance 按秒计费实现及配套改动，保留原有视频接入。本次没有数据库迁移变更。修复镜像发布脚本在 Bash 3.2 下的仓库名称小写转换。
- 主前端 544 文件 / 4327 项测试、类型检查、修改文件 lint、画布分组刷新回归、发布脚本 16 项测试通过。完整 GitHub CI、安全扫描、镜像及服务器验收须以本候选实际结果为准。
- 仅发布 68 测试环境，沿用用户确认的上游基线 `667902572f6d8a064dd29cbdd05609acc549f7d6`；未合并新上游，不部署 23，不改变支付或 QQ 的现有配置。

### 2026-12-06 项目命名统一（本地，未部署）

- 主动维护的文档、设计系统路径、检查脚本、Make 目标、CI 引用及默认图标统一使用 Aivoza；历史提交哈希和迁移文件保持不变。
- 旧图标 URL 与外部传入的旧检查环境变量保留兼容；历史分支名、既有域名、生产容器和数据路径不做字符串替换，避免破坏已部署实例及回滚状态。
- 新部署模板要求显式选择通过检查的 Aivoza 镜像，不再回退到旧分支镜像。此变更不执行服务器重命名、上游合并或部署。

### 2026-12-06 测试候选 CI 依赖修复

- `4e81c7c70` 完整 CI 与安全扫描通过；镜像构建再次在 goproxy.cn 下载 tonutils-go 时收到 HTTP/2 GOAWAY。GitHub 镜像工作流显式使用官方 Go 代理和 checksum 服务，不关闭校验、不更换依赖版本、不改变本地构建代理默认值；新增工作流配置回归通过，等待新 SHA 完整构建验证。
- `54286367c` 的完整 CI 与安全扫描通过；镜像首次因 Go 代理连接中断失败，同 SHA 重跑后暴露迁移台账管道提前关闭的偶发误报。改为 here-string 输入，保留缺失记录、已删除迁移及兼容性说明校验；新增大台账五种正反场景回归通过。未修改历史迁移，尚未替换 68 应用。
- `c44583c14` 的完整 CI 和安全扫描通过，但 GitHub 镜像构建发现 Dockerfile 下载 Go 模块前未复制本地 replace 模块；同时核查到部署版漏构建无限画布。三处源代码 Dockerfile 补齐模块复制，部署版补齐画布并删除重复 COPY，新增两项打包契约测试通过。本机镜像源连接超时，完整打包结果以修复后的 GitHub 构建为准，尚未替换 68 应用。
- `5376951f5` 的画布 CI 在插件隔离测试失败：仅安装 Web 工作区，未安装测试直接使用的 WebDAV 插件工作区依赖，导致无法解析其 SDK。补齐 CI 安装过滤器，不删除测试、不改变运行时功能。
- 从 Git 归档创建干净验证目录，冻结锁文件安装、Web 类型检查及生产构建通过；按画布仓库约定排除临时插件打包项后，237 项行为测试通过。GitHub 全量门禁及 68 部署仍待完成，不代表已发布。

### 2026-12-06 测试发布候选：运行时接入、功能保全与冗余清理

- 本次经用户确认，仅向 68 测试环境发布，固定已验收上游基线 `667902572f6d8a064dd29cbdd05609acc549f7d6`；新发现的 205 个上游提交留待另行审阅同步，不部署正式 23。CI 和安全扫描仍为镜像发布前置条件。
- 汇总此前未提交的运行时接入、QQ 公告/授权/签到抽奖、Seedance/H3、创作共享凭据及图片持久化修复；保留鉴权、计费、支付、基础调度和账号性能监控。移除已退役三项运维模块与确证无入口实现，不以虚假引用或关闭检查消除告警。
- 当前定价规则取代上文历史方案：有官方价时公开官方价及其乘适用倍率后的报价，渠道自定义基础价仅用于实际计费并仍乘适用倍率；无官方价时由显式公开开关决定是否公开手动价。国内余额计价不做外币折算，峰谷系数另行应用；分时同模型合并展示。渠道修改不默认发送 QQ 通知。
- 新增 422–430 九条迁移，历史迁移未修改；428/430 仅退役专属结构，保留共享账号、渠道及绑定数据。数据库回归覆盖空库、升级和重复启动，不代表已对服务器执行。
- 本地验证：全后端 unit、仓库及 QQ 独立数据库 integration、主前端 543 文件/4,314 项、绘图 1,529 项、画布 237 项、三前端类型检查、Linux 静态检查 0 issues、条件构建及现有 embed 资源检查通过。补回有效组件测试与价格输入可访问标签；详细证据和边界见 `WORKTREE_INTEGRITY_REVIEW_20261206.md`。
- 排除本地 data/work 配置、备份、参考仓库及运行产物，保留文件本体。当前为提交前记录；CI、安全扫描、不可变镜像及 68 部署结果另行核实，不代表正式上线已通过。支付/GM 按用户确认跳过本轮真实复验。

### 2026-12-05 上线阻塞修复与安全审计（本地，未部署）

- 第二批确证冗余再清理 24 项：旧调度反馈/罚分辅助、旧运维排队 SQL 聚合、未接线的账号列表绑定填充，以及已由当前路径替代的日期/配额/定价/工具名称包装。保留现有绑定接口、基础调度、RPM 原子预留、计费、质量检测及恢复链。新增独立时区回归；全量 unit 85 包、最终定向 race、隔离数据库和开发契约通过，稳定 Linux 扫描为 640 项 unused，无新增告警；详细测试范围见核查记录。不代表剩余项目全部核对或上线通过。
- 未使用声明按功能归类，首批只清理旧智能运维侧栏配置、已退役优先调度的性能评分辅助函数和已被共享接口替代的模型元数据包装。保留账号性能阈值监控、基础调度、模型能力信息及未核实的计费/恢复逻辑。全量 unit 85 包、定向 race、性能与退役迁移数据库回归通过；最终 Linux 扫描从 671 降至 664 项 unused，门禁仍未通过，未部署。
- QQ 主动公告及自动通知统一校验业务回执并保存任务关联消息 ID；空回执、业务错误及保存失败不再视为发送完成，不自动重发，不改变通知开关或保存正文。复用现有表及保留周期，无新增迁移。支付/GM 按用户确认跳过本轮真实复验，不能混同本轮实测。
- 批量绘图资金验收复现同任务结算、释放均成功并动用其他任务冻结额的问题；真实扣款入口加入事务内用户行锁及热表/归档终态互斥，拒绝无冻结收费结算、非法金额及非标准幂等键。独立终态错误避免被历史退款兼容逻辑吞没。保留免费任务、重试、充值赠送和旧配置兼容；仅清理已证实退役的旧参考价解析及无调用包装，不盲接缺迁移的遗留资金台账。
- 本轮全量 unit 85 包、最终四包数据库集成、资金与报表联合 race、时区并发初始化测试通过；修复测试启动全局时区竞态，保留报表所需应用时区名称。Linux 静态扫描仍有 671 项 unused，正式上线门禁未通过；详见核查记录中的前后失败与通过日志。
- 回归收尾：接通管理端单账号及批量手动调度取消待执行任务的事务链路，保留操作人审计、更新失败回滚及自动调度边界；单账号调度要求显式布尔值，避免空请求意外停用。清理仅被已退役利润模块使用的历史消费查询，保留供应商连接和余额查询。后端全量 unit、四包数据库集成及 admin 回归已收齐且退出码为 0；完整静态检查仍有 677 项 unused，尚未达到上线门禁。
- 继续核查：账号普通编辑在既有行锁内保留数据库最新 Codex 用量及版本，防止旧表单或伪造版本覆盖观测数据；身份变化仍沿用原处理。图片批量内联在部分失败时保留已保存原件，并按整个响应的剩余额度限制后续下载。清理未调用的 handler 层 RPM 重复预留代码，保留发送层实际限流及错误响应。
- 三套前端同时审计生产、开发和构建依赖；修复 DOMPurify、国际化、SheetJS、Vite/Vitest、Zod 及传递依赖告警，移除未使用的图标包。SheetJS 改用官方带校验锁定的发布包，画布完成 Zod 4 兼容调整。移除旧漏洞例外，CI 改为覆盖完整依赖树，不只检查生产依赖。
- Go 更新 OpenTelemetry、crypto 等关联依赖，源码及本轮构建的二进制漏洞扫描通过。修复类型断言、关闭资源和 WebSocket 测试清理错误处理，保留未使用声明检查，不通过批量删除未接线实现掩盖风险。
- AI 绘图和画布的站内图片网关在返回成功 JSON 前尝试下载原图并内联字节，复用公网地址与连接 IP 校验，限制响应与下载大小；兼容 JSON 保活，不修改公开 API、用量或重复发起生成。下载失败保留原响应，不将已付费生成改成自动重试。
- 画布手动加入图片资产时先保存原件；远程链接尚未持久化时明确提示可能过期。缺失的原件不以缩略图冒充。旧链接已经 404 且无备份时，本轮不能恢复原图。
- 完整验证和剩余阻塞见 `RELEASE_BLOCKERS_REMEDIATION_20261205.md`。本轮不代表 68 已更新，更不代表正式上线通过；未提交、推送或部署生产。

### 2026-12-05 无限画布与 AI 绘图共享凭证（本地，未部署）

- 两个入口复用每位用户自己的 `Infinite Canvas` 内部 Key，沿用原智能路由记录及 Key ID；不读取或轮换普通用户 API Key，不向浏览器返回密钥明文。
- 每次入口 bootstrap 在事务中轮换随机凭证并刷新当前获授权的候选分组，保留 Key 的状态、限额、用量以及已配置的路由策略/倍率保护。没有可用分组时清空候选，但仍可打开本地画布。
- 显式选择的渠道只绑定当前请求，不修改共享 Key 的数据库分组；继续走原授权、计费和协议处理。排队中的内部请求按稳定 ID 重读当前权限，避免另一个标签页轮换凭证造成误失败。
- 原分组内部 Key 不删除，仅用于校验历史图片/视频任务归属；新建任务统一使用共享 Key。旧任务仍要求用户、Key ID、分组一致，不放宽公开 API 的任务隔离。
- 测试覆盖原子更新、并发进入、失败回滚、分组撤销、跨用户隔离、旧任务兼容及桥接不泄露密钥。本轮不部署服务器，不代表此前安全审计及图片持久化上线阻塞已解决。
- 本地验证：后端全量 unit、repository 全量 PostgreSQL integration、共享凭证定向回归及前端 12 项桥接测试通过；补充确认请求分组各自加载 RPM 和模型禁用规则。日志位于 `work/local-main-20261204/creative-session-*.log`。

### 2026-12-04 恢复上游渠道管理与模型广场（本地，未部署）

- 按用户要求选择性恢复 Wei-Shaw/sub2api main@874e1b337a0d3b2c9c476454909cec1df119e8a7 的渠道管理、模型广场页面、API 客户端和配套测试；不是整仓合并或重置，保留支付、QQ、签到、画布和现有未提交工作。
- 默认价格查询恢复上游字段，不回填客户倍率、不自动安装峰谷模板。移除新加的隐藏计费开关、独立默认参考价视图和峰谷快捷配置入口。渠道价卡、上下文区间和分时时段重新各自独立；时段可继续添加，不限制为两个。
- 渠道解析恢复采用保存的价卡，不再受 custom_billing_enabled 控制，也不再清除管理员保存的上下文档位。广场按计费同源价卡展示，客户端应用用户适用倍率；保留已接入的模型映射、指定用户默认价例外和视频/工具适配。
- 不修改数据库迁移或已保存价格、不自动修正旧系数。发布前必须检查原先关闭自定义计费的渠道是否保留了不希望启用的价卡。此前“自定义计费与峰谷价格规则”为历史方案，不再作为发布依据。
- 恢复前备份与本次验收范围见 CHANNEL_PLAZA_UPSTREAM_RESTORE_20261204.md。当前仅本地修复，未提交、推送或更新任何服务器。
- 验证：全前端 541 文件/4,271 项、后端定向 145 个测试及子测试、2 项真实 PostgreSQL 闭环、定向 race、构建、lint 和开发契约检查通过。保留显式标准时段及一秒时段展示修复；三个既有 WebSocket EOF 测试在恢复前备份上也可复现，隔离后上述三个后端包的其余 unit 通过，不将此作为完整发布门禁通过。

### 2026-12-04 自定义计费与峰谷价格规则（68 测试验收）

- 替代此前的可编辑参考原价和展示开关。模型广场固定展示官方价、官方价乘用户适用倍率后的报价和倍率；官方基础价及上下文阶梯来自上游目录。目录缺价时保留模型并显示缺价。
- 渠道新增「启用自定义计费」开关，关闭使用官方价，开启使用管理员单价。新规则的高上下文价按官方分项比例继承，最后应用分组或用户倍率。新建默认关闭；旧渠道缺少字段时保留原有计费，编辑保存时采用新规则。
- 自定义单价不进入公开模型广场、可用渠道、供应商报价接口和 QQ 报价；自定义价变化不产生公开价格变更通知。实际扣款和用量日志继续记录真实金额。
- 峰谷系数相对基础价计算，例如谷时 1、峰时 2，再乘分组 0.3。峰时官方价同步展示 2x 单价，倍率列保持 0.3。金额统一使用平台余额 `$`，国内报价数字按 1:1，不做汇率换算。
- 已通过相关后端计费与接口回归、数据库保存/缓存刷新/重载测试、前端 199 项测试与类型检查。包括同步/流式实际入账、272K 档位边界、峰谷交界、开关切换后公开报价不变。详细规则见 `docs/CHANNEL_MODEL_PRICING_RULES.md`。
- 68 测试服通过 34 项服务测试、2 项 PostgreSQL 集成测试及部署后的 HTTP 开关往返/公开报价检查。使用已获授权的工作区专用测试镜像，未发布生产。浏览器验收发现国内原币模式遗留禁止默认价回填的限制，已移除并补齐自动/手动回填和加载期间切换计价方式的回归。

### 2026-12-03 视频 API 与无限画布接入 Seedance 和 MiniMax-H3

- 第三方客户端可用本站 Bearer Key 直连 Ark 任务接口和 H3 的 `/v1/videos`。站内 API 帮助提供双语创建、轮询、取消（Ark）及下载示例。
- Seedance 复用 OpenAI API Key 账号的 `Seedance (Ark)` 端点能力。在账号模型映射中将公开名（如 `doubao-seedance`）指向实际模型或 `ep-...`，加入允许媒体生成的分组。画布按所选分组创建、查询和取消 Ark 任务，按成功结果的 `usage.completion_tokens` 结算。
- MiniMax 按量账号将 `MiniMax-H3` 加入模型映射，在 MiniMax 分组开启 H3 并设置按秒或固定时长的按次价格。画布走本站 `/v1/videos` JSON。官方国内与国际地址走 V2，自定义地址走原兼容中转。原生任务时长 4–15 秒，画布的 720p 档对应官方 768P，480p 和自定义 2048p 分别对应 480P 和 2K。所有分辨率使用该分组的 H3 价目。
- 客户端查询到成功结果或取得可下载的 H3 成品时进行幂等结算。画布沿用任务创建时的分组。自定义公开模型名可以在画布中指定对应的视频脚本。

### 2026-12-03 同步上游 v0.2.27 与 main

- 发布标签 `4f41f253f4422753ce7ba16f7ad7ab5d0bdf05e5`，审阅并合入的上游 main 为 `667902572f6d8a064dd29cbdd05609acc549f7d6`，包括标签后的精简模式可选分组隔离。
- 三方合并保留本站 README、用量视图主题、账号性能状态及错误脱敏，接入上游用量缺失展示、账号风控豁免、SSE 安全审查字段过滤、账号分组隔离与缓存优化。双方的密钥使用说明测试均保留。
- 上游没有新增或修改数据库迁移。本次同步使用上游 VERSION 0.2.27。

### 2026-12-02 模型广场与画布能力适配（本地，未部署）

- 共享模型能力解析，补充简介、输入输出模态、结构化输出；加入带来源提交的 15 项独立能力目录，不写入价格、不改变模型授权。
- 画布根据已知输出模态初始化调用用途及上下文，保留用户已保存的设置；模型列表和可选能力查询加超时，不阻塞本地画布打开。
- 保留 CNY/USD、默认参考价和现有特殊计费规则，不迁入参考项目的官方价替换策略或 iframe URL 密钥传递。当前会话桥接无需轮换 Key。
- 修复画布嵌入路径下 Agent/模型图标与标志显示，移除渠道赞助商卡片、推广链接及预设。清除原有 23 项类型错误，并将画布类型检查与完整工作台测试纳入 CI，补齐被忽略的测试文件。
- 后端定向回归、主站前端 72 项测试和类型检查、画布构建及完整 224 项工作台测试通过。Chrome 本地模拟验收确认图标、无赞助渠道配置、模型能力识别及无余额打开；未做真实付费生成或部署，范围及后续项见 `MODEL_CANVAS_ADAPTATION_20261202.md`。

### 2026-12-02 移除渠道运维、优先调度与利润运维（本地调整，未部署）

- 移除三个独立模块的页面、导航、API 客户端、后端接口与专属统计/配置实现，清理跨页面入口及专属样式。
- 移除优先调度的评分、历史查询、延迟拦截和配置加载；遗留 priority_scheduling_v1 设置不再参与运行时。保留基础调度、账号优先级、负并发拒绝、会话归属及请求错误观测。
- 保留渠道定价、模型广场、账号分组、供应商接入和基础成本归属。新增迁移 428，升级时删除三个模块专属的 channel_operation_members、channel_operation_upstreams、provider_spend_snapshots 表、channels.operations_revision 字段及 priority_scheduling_v1 配置；专属历史数据随表删除。原迁移文件及校验值保持不变，共用表和数据保留。此迁移尚未部署至服务器。
- 回归补齐基础调度负并发过滤，并删除 AI 运维对旧优先调度配置的读取。前端 269 项相关测试、i18n、类型检查和生产构建通过；后端 service/repository/admin handler/routes 单元测试通过，旧接口 404 与遗留配置不生效回归通过。
- 迁移清理验收：隔离 PostgreSQL 15 全量迁移、新建库结构、含旧数据升级、重复执行、共享数据保留、账号性能暂停及供应商钱包采集测试通过（CI=1，禁止无 Docker 时静默跳过）；migrations 包测试通过。未对测试服务器或生产数据库执行此清理。
- 补充生产兼容场景：专属表、字段及旧配置全部不存在时清理成功，再次调用启动迁移入口校验通过。未直接核验生产数据库结构；历史迁移若未执行，仍会按顺序执行并由 428 清理，不改写历史迁移记录。

### 2026-12-02 站内公告与 QQ 推送授权追踪（本地接入，未部署）

- 站内公告保存后可明确选择 QQ 群发送；复用公告队列、确认与幂等，不自动群发。入队及发送前校验来源、全站可见性、生效时间和内容快照，已撤回或变更的来源取消发送，群通知失败不影响站内发布。
- 新增迁移 427，独立记录群允许/拒绝推送及订阅状态事件，处理验签、去重、乱序、未知时间和应用隔离；聊天关闭时仍可可靠接收回调，写入失败不会误确认。总览展示观察状态和事件历史，不用订阅事件推断授权或修改群权限。
- 本地自动化验证与真实外部验收分别记录在 `QQBOT_OPERATIONS_INTEGRATION_AUDIT.md`。本次未提交、推送或部署；不能据历史 QQ 送达记录宣称新功能已在线验收。

### 2026-11-30 上线验收补强（验收未全部通过，未部署）

- Prism 参考桥接没有可信 token usage，普通收费请求改为发送前返回 `prism_billing_unavailable`；仅保留服务端受控实验诊断，禁止客户端请求头绕过。没有用估算量替代账单。
- 真实 PostgreSQL 双区域逻辑账本与 mTLS 故障测试发现并修复账号 `group_rate_multiplier`、用量 `platform` 两处不存在的列引用。丢确认重投、重建本地账本、重复关账、跨节点拒绝及并发余额不足测试连续三次通过。
- 接入托管 WS 与 HTTP bridge 的逐轮可读历史恢复、实际凭证归属和成功交付确认；提交后失败禁止自动重放，发送前重新校验用户/Key/分组。开关关闭保持原行为；开启恢复时 passthrough 使用托管连接执行检查。
- 最终全后端 unit、目标 race、服务构建及分支契约通过（契约保留未提交工作区警告）。全部 WS 跨账号 shadow/unsent 恢复、真实上游及远端多节点仍未验收；不能据本地测试宣称达到完整上线标准。证据见 FEATURE_INTEGRATION_AUDIT_20261130.md。

### 2026-11-30 可选协议与区域运行时补接（未部署）

- 将 BPS/Prism 分流、独立 Excel 授权存储与刷新、图片中转路由接入生产组合根。新增管理 API 配置协议及恢复开关、导入独立授权；凭证读取脱敏，事务/CAS 防止覆盖并发更新，缺失加密密钥时拒绝重新生成。
- 原生 HTTP 接通 400 同账号恢复、409 可读历史重建，覆盖同步/SSE 与 API Key/OAuth；不确定恢复结果禁止跨账号自动重放。
- 接通区域鉴权/调度快照、并发、资金运行时和健康检查；区域资金计量覆盖有界文本 Responses HTTP/SSE/WS，逐轮预留/持久化发送/终态结算，与普通记账互斥。快照兼容哈希 Key，拒绝误发布智能多分组；默认主站路径保持原行为。
- 新增迁移 424-426，保留历史迁移。全后端 unit、目标 PostgreSQL、目标 race、WS 连续两轮与构建/契约验证见 FEATURE_INTEGRATION_AUDIT_20261130.md。
- 验收边界：Prism 缺少可信 usage，不能作为已完成的收费通道；真实供应商、多节点及完整 WS shadow/owner 恢复未验收。未新增协议配置前端表单，未提交、推送或部署；上一轮 993 项 unused 的静态检查结果未在本轮重计。

### 2026-11-30 需求链路复核与闭环补强（未部署）

- 将安全提示词策略接入生产 OpenAI OAuth 上游请求与同步/SSE 回包审计，补齐风险设置路由及后台审计入口；API Key 路径和关闭状态保留原报文。新增配置、注入、审计回读和访问控制测试。
- 将持久化用量恢复仓库、平台配额双账本、共享用量 worker 和网关 handler 的同步提交边界接入生产组合根。真实 PostgreSQL/Redis 测试覆盖并发重试、重复账单、失败回滚、缓存确认和跨窗口重置。
- 管理员正向余额调整在现有抽奖资格事务内入账；使用持久化幂等键阻止重复加款，并校验相同键不同请求冲突。真实 PostgreSQL 测试覆盖并发重试、负向余额拒绝及扣减不发抽奖资格。
- 防低流暂停 Redis 键改为用户与分组双重隔离，避免一个分组触发暂停影响该用户其它分组；不禁用或修改 API Key。
- 验证：全后端单元测试、前端 547 文件/4366 项测试、前端类型检查及生产构建通过；安全提示词、持久化计费、渠道币种/峰谷、利润运维、优先调度、QQ 社区和抽奖 PostgreSQL/Redis 闭环测试通过。
- 当时尚未闭环：全仓 Linux golangci-lint 有 993 项 unused，BPS/Prism、区域计量及请求恢复存在未调用实现。后续补接情况见本页“可选协议与区域运行时补接”；未执行生产迁移、真实供应商付费请求、提交、推送或部署。

### 2026-11-30 多分组与 Astra 运行时接线修复（未部署）

- API Key 的 `group_ids` 创建、修改和回读统一使用现有生图/密钥智能路由存储与解析器；保留智能路由开关、候选分组授权、同平台及计费类型约束，不启用独立的旧多分组辅助实现。单分组 Key 无需转换。
- 候选分组参与密钥列表筛选、分组计数和鉴权缓存失效查询；智能路由密钥不再归入“未绑定分组”。请求选组后加载该用户在目标分组下的 RPM 与模型限制，保持缓存对象和原密钥不变。
- 生产 Wire 注入 Astra 上游适配器，连接数据库配置读取、保存后的运行时更新、源账号准备回调、统一票据生命周期及历史记录；功能关闭时沿用普通 HTTP 传输。
- 新增 HTTP/PostgreSQL 闭环、运行时注册、配置切换和竞态回归；不修改历史迁移、不执行真实上游付费请求或生产部署。
- 验证通过：repository/service/handler/server middleware/cmd server 五个包完整 unit 测试、HTTP/PostgreSQL 多分组与生图路由集成测试、目标 race 测试、前端智能路由 6 项测试和类型检查。契约检查 0 失败，保留工作区未提交改动提示；Astra 节点失败切换与租约释放使用模拟节点验证。
- 发布复核：全后端 `go test ./...`、多分组 HTTP/PostgreSQL 闭环（`CI=1`，禁止无 Docker 时跳过）、Astra/选组策略目标 race、前端 lint/typecheck 与 650 项关键测试通过。补齐 Astra 测试的类型断言检查；MCP 授权弹层测试由固定 50ms 改为等待旧弹层移除，全前端复跑 547 文件/4366 项通过。
- 发布仍阻塞：固定 golangci-lint v2.14.0、Go 1.27.4，Linux/amd64 取消报告数量上限后有 1055 项 `unused`；此前 50 项是默认输出上限，不能视为全仓问题总数。这些声明须逐模块核对是否为遗留实现或缺失调用，不能据数量直接推断功能故障，也不能靠统一禁用检查器放行。当前未提交、未部署；真实 Astra 上游联通仍未验证。
- 后续清理：移除已被智能路由替代的四个独立多分组存储函数和一项重复参数校验，保留共享数量常量、QQ 授权校验及历史迁移。真实 PostgreSQL 多分组 HTTP 闭环复跑通过；完整 Linux lint 剩余 217 文件/1050 项 `unused`，配置未放宽。Termius 只读确认线上应用、回滚容器和公网健康正常；发布范围及已确认的未接线模块见 `RELEASE_V0.2.26_BLOCKERS_20261130.md`，尚未切流。

### 2026-11-30 v0.2.26 本站发布候选（版本号同步上游）

- 从已部署 v0.2.24 升级，包含已审上游 v0.2.26（`f53641e53c8da5efd959595c1eac696bdc0a3a57`）、社区支付与渠道运维、模型广场币种和峰谷计费、无限画布与绘图工作台 v0.9.8。版本号按上游同步为 0.2.26；不新建或覆盖上游标签。
- 修复发布门禁：登记无限画布视觉覆盖，显式处理 Go 资源清理返回值，将 golang.org/x/image 从 v0.41.0 升至 v0.45.0，修复 CI 报告的三项可达 WebP/VP8L 漏洞。
- 相比生产版本仅新增 SQL 迁移，历史迁移内容保持不变；发布前备份 PostgreSQL、Redis、应用和 Mihomo 数据、配置与密钥，通过同源 CI、安全扫描和镜像构建后再蓝绿切流。
- 本地目标回归和视觉覆盖测试通过，govulncheck 可达漏洞为 0；完整 CI 和生产验收待执行。本地 data/、work/ 保留不提交，严格清洁性由 GitHub 全新检出验证。

### 2026-11-30 AI 绘图上游 v0.9.8 同步（未部署）

- `aboutnb/gpt_image_playground/main` 通过合并提交 `a37198e5be7680913707e2120f8fc943dda68b98` 同步原作者 `CookSleep/gpt_image_playground/main@d1ecdaea88c9597687ca9a347e26987cc74e6720`，保留双方提交历史及本站赞助信息。
- 站内绘图从 v0.7.12 更新到 v0.9.8，接入新版图像参数、批量提示词、参考图画板/标注、图库与缩略图优化。保留同源认证桥接、渠道模型权限、用户存储隔离、原任务轮询归属及默认开启的提示词优化开关；不引入独立供应商设置、桌面打包或 Service Worker。
- 修复合并中的弹窗挂载层、尺寸弹窗重复滚动锁和短屏布局、折叠参数键盘可访问性、原渠道重试、上传图片 ID、Markdown ID 隔离及优化设置保存失败反馈。参考图标注合成后沿用现有 Images 编辑接口。
- 验证：原项目 84 文件/1,474 项测试及构建通过；本站绘图 94 文件/1,526 项测试和生产构建通过；宿主桥接与会话 12 项测试通过。依赖兼容补丁更新后 npm audit 为 0 漏洞。浏览器模拟验证优化开关、生成与恢复历史，以及 320×568 深色模式尺寸弹窗滚动和底部按钮可见。
- 本次不修改后端及数据库迁移，不执行真实付费生成或部署；保留本地 data/ 和 work/。

### 2026-11-30 画布适配范围纠正（未部署）

- 按用户确认，仅参考 Kedaya 的嵌入外框适配。撤回上一轮对画布内部菜单、工具栏、节点编辑器、侧栏和创作页的布局调整，恢复该轮之前的默认界面。
- 保留宿主实际可用高度计算，并增加适配明暗主题的圆角细边框；登录自动连接及已有本站导航图标保持原有功能。
- 上一节的六尺寸内部布局验证属于已撤回实现，不作为当前默认菜单的验证结论。

### 2026-11-30 无限画布嵌入布局与遮挡修复（未部署）

- 参考 Kedaya 嵌入页面的内容区边界，保留本站主题；iframe 根据实际宿主头部高度和页面留白计算可用空间，避免导航换行后底部被裁切。
- 节点编辑器与操作工具栏移出画布缩放层，按可用区域定位并避让；参数弹窗和右键菜单限制宽高并滚动，创建菜单不再使用易越界的横向子菜单。窄屏左右侧栏可关闭，小地图与缩放工具栏分层定位。
- 短屏节点编辑器提供收起入口；创作空状态与对话输入区支持垂直滚动，避免内容居中溢出后无法操作。
- 验证：主前端类型检查、画布会话 3 项测试和修改文件 ESLint 通过，画布生产构建通过。浏览器检查配置各页签、节点信息、图像参数、右键菜单、左右面板及创作/画布/资产/素材入口；1440×1000、1024×768、768×1024、390×844、320×568、844×390 六种窗口尺寸的节点编辑器均未越界或与工具栏相交。
- 画布源码仍有既有 23 项 TypeScript 诊断，本次修改文件无新增诊断。未执行真实付费生成、生产部署或浏览器数据迁移。

### 2026-11-30 无限画布功能复测与菜单图标（未部署）

- 无限画布菜单改为四角画布与无限符号组合图标，保持侧栏尺寸、颜色及选中态。
- 补充桥接回归：multipart 图片文件和字段完整转发、429 状态及 Retry-After 保留、Gemini 流式路径与 SSE flush、过滤 query 密钥并保留 alt=sse、无效分组拒绝。
- 验证：后端 routes/middleware/web 测试通过；前端画布会话、绘图工作台及侧栏 28 项测试、类型检查、修改文件 ESLint 通过。浏览器模拟文本生成、刷新恢复、429 失败与重试恢复通过，菜单截图已检查；429 仍显示上游通用插件失败提示。未执行真实付费生成或生产部署。

### 2026-11-29 无限画布嵌入（未部署）

- 固定引入 `aboutnb/infinite-canvas@a848b4694c81409992bff6950a188a8c97ec6e1b`，保留 MIT 许可证与来源；用户导航新增无限画布，同源静态资源纳入 Docker、CI 和发布产物。
- 登录后自动加载授权分组与模型；宿主传递当前会话请求，内部密钥留在服务端，通过原网关执行权限、并发与计费。支持流式文本、图片、Gemini 生成及视频任务查询/下载；不绕过余额和分组限制。
- 项目、素材和历史按用户分库存储在当前浏览器，暂不提供跨设备云同步。退出、账号切换及跨标签页会话变化取消在途请求；媒体 CSP 仅作用于画布静态目录，补齐窄屏工具栏布局。
- 验证覆盖后端桥接/静态资源/CSP、前端会话和 i18n 回归、183 项模型协议测试、生产构建及浏览器模拟生图与本地项目恢复。没有执行真实付费生成、迁移或部署。
- 原始画布源码复现 23 项 TypeScript 诊断，本次接入无新增诊断，不声明其类型检查通过。依赖高危修复已锁定；Zod 3 的浏览器大集合验证内存耗尽风险记录在 `.github/canvas-audit-exceptions.yml`，保留到期整改要求，未部署上游 Node 服务。
- 最终检查：后端 routes/middleware/web 测试与嵌入构建通过；前端会话、图片工作台桥接和语言键共 18 项回归及类型检查/lint 通过；主前端、图片工作台和画布生产构建通过；依赖例外校验通过（1 项已登记 high，0 critical）。契约检查 0 失败，本地 data/ 和 work/ 保留不提交。

### 2026-11-29 上游 v0.2.26 同步

- 上游固定为 `f53641e53c8da5efd959595c1eac696bdc0a3a57`；先将社区支付与渠道功能分支合入 main，再进行三方合并。
- 24 个冲突文件逐块整合：保留智能路由、专属分组授权、代理回退、错误脱敏、流式心跳记账及本站主题和键盘操作；接入请求头变量、上游分组同步、模型响应信息和提示框视口定位。双方新增回归用例保留并适配本站控件。
- 修复自动合并遗漏的接口兼容：请求头覆写上下文、HTTP 与 SSE 加密错误识别函数重名、心跳计数结构、网络错误分类枚举。
- 历史迁移未修改；本地 data/ 与 work/ 未纳入提交，本次不部署。
- 验证：后端 `go test -tags=unit ./...` 全量通过，最终心跳变更的 Keepalive/HeaderWait/Compact/ProxyRuntime 专项通过；前端 546 文件、4,363 项测试通过；图片工作台 43 文件、607 项测试通过；前端 lint、Vue/React 生产构建及后端构建通过。
- 契约检查通过，113 条定制新增迁移均已登记、历史迁移零修改。保留本地 data/ 和 work/ 未跟踪目录，因此工作区清洁性仍为警告，不声明严格发布门禁通过。未执行数据库集成、真实支付或生产部署。

### 2026-11-29 渠道 USD/CNY 与峰谷价格展示（功能分支，未发布）

- 渠道基础设置新增官方价格币种：USD 显示 `$ / 1M token`，CNY 显示 `¥ / 1M token`。沿用 features_config，旧渠道默认 USD，无数据库迁移。币种仅决定报价单位，不做汇率换算；相同数值按适用倍率扣平台余额。
- CNY Token 价卡要求明确填写输入、输出、缓存写入和读取价格（不计费填 0），不自动填入或继承美元目录价格；切换币种不修改已填数字。保留默认价格用户及分组价卡优先级。
- 模型广场按生效渠道标记 CNY 官方报价，平台余额价格继续用 $；峰谷行显示时间区间、时区、倍率和当前生效状态。流式、同步与在途余额预留使用同一请求时刻计价。
- 验证：全量后端单元测试、前端 541 文件/4,289 测试通过；补充组件回归通过，真实 PostgreSQL 币种与峰谷配置保存回读通过；前后端构建通过，Chrome 验证币种及峰谷表单。严格契约检查唯一失败为现有工作区未提交，其他项目通过；未部署，未重启现有本地后端。

### 2026-11-29 渠道模型峰谷计费（功能分支，未发布）

- 渠道定价的 Token 模型新增峰谷快捷设置：高峰开始/结束、高峰倍率、低谷倍率；其余时段自动作为低谷，可选择时区及每日/仅工作日。支持自定义多时段和一键恢复原价，应用后保存渠道才生效。
- 复用 `time_pricing` 存储与已有渠道计费链路，无新增数据库迁移。跨午夜区间按日拆分校验，拒绝重叠、零长度及非法倍率；工作日按配置时区的自然日判断，周末恢复原价。
- 模型广场标示跨日时间；并发余额预留补齐渠道分时倍率，并使用请求固定定价时刻，与流式/同步实扣一致。保留默认定价用户、分组价卡覆盖及非 Token 计费原有规则。
- 未配置时不改变价格；未启用线上配置、未发布。现有订阅分组高峰倍率仍可叠加，渠道表单已明确披露。
- 验证：后端 `go test -tags=unit ./...` 85 个测试包通过；前端 541 个测试文件、4,285 项测试通过；类型检查、本次修改 lint、前后端构建通过。Chrome 验证跨午夜峰谷生成与清空；契约检查 0 失败，仅保留未提交工作区提示。

### 2026-11-29 模型广场与特殊计费接入（功能分支，未发布）

- 在用户指定的 `feature/community-payments-channel-guard` 接入模型枚举补充、能力元数据、视频分辨率与特殊工具计费单位展示；无默认价模型保留展示，不伪造免费价格。
- DeepSeek search/fetch/OCR/TTS/ASR 接入鉴权、工具账号筛选、安全审计、并发释放、余额预留和实际用量结算；展示、预留和实扣共用精确工具价格规则，保留全局自定义价、默认价用户和显式零价。
- MiniMax-H3 接入分组定价表单及数据库回显，支持按秒/固定时长；创建时冻结报价，查询按任务归属和持久化去重结算。报价缺失时先拒绝结果获取，避免无报价放行；未配置价目时不向上游提交。
- 特殊模型规则按本分支语义适配：Codex 已知别名回落；Claude 保留选中分组的显式价格和倍率，不照搬参考分支按名称强制改组的逻辑。相关回归包含默认价用户与跨平台账号场景。
- 参考源码固定为 `kiss-kedaya/sub2api@43382e5`。没有修改历史迁移；没有切换、合并或推送 main。验收范围、配置方式及发布前剩余门禁见归档记录 `docs/archive/MODEL_PLAZA_BILLING_ACCEPTANCE_20261129.md`。

### 2026-11-21 内置收款功能开发中（未提交、未发布）

- 用户授权功能分支 `feature/community-payments-channel-guard`，新增内置 BEpusdt，与现有 GM/EasyPay 并存。
- 已移植独立引擎、钱包/节点/汇率管理、管理员授权路由、用户收银台和支付适配器；保留来源声明及第三方许可证。新增依赖使用本地引擎源码，不替换主仓库支付文件。
- 补充订单币种/模式快照、扫描器二次确认、用户归属和金额校验；修复本地过期误取消链上补查及确认中订单误取消。历史 SQL 迁移未改动。
- 已通过引擎单元测试、支付相关回归、到账恢复与幂等测试、前端相关测试、类型检查和后端构建。完整发布验收、真实链上支付、充值抽奖、QQ/渠道运维和 Mihomo 优化尚未完成；不得视为整项需求交付。
- 新增 OpenAI 分组低缓存探测保护：仅采纳成功文本请求中明确返回的缓存读取统计，Redis Lua 原子维护去重 20 请求窗口，18 条零缓存时短暂停止该用户在启用分组的新请求；增加 HTTP/流式及 WebSocket turn 检查、独立分组配置 API/UI。未记录请求正文，不改变账号健康状态或调度排序。
- 该保护复用 settings 与 Redis，不新增/改写数据库迁移。服务、解析器已知零值判定、Redis 状态与窗口、handler/WebSocket 回归和设置面板测试通过；更广的渠道运维等范围仍在开发中。

### 2026-11-21 v0.2.24 已发布至服务器 23

- 发布源码及标签 `9d9cab133ab8043f0625aa93f8cc242a25395cee` / v0.2.24；CI 44878503368、安全扫描 44878503314、镜像 44879444520 全部成功。
- 固定镜像 `ghcr.io/aboutnb/aivoza-sub2api@sha256:f6c3f29c990dae95db0141052491782120ea2b6222a1cb0f87146ff1b2684339`，3024 候选通过后经现有同步挂载包装器 promote；状态 `state/aivoza-v0224-9d9cab133ab8.json` 为 promoted。
- 备份 `/root/flowai/backups/aivoza-v0224-20261121` 包含约 947MB PostgreSQL dump（TOC 校验通过）、应用与部署配置、Redis、Mihomo、容器元数据和 Caddy 挂载配置；归档读取校验正常。
- 三域名公开版本均为 0.2.24；跨切流每域名 30 次健康请求全部 200（合计 90 次）。当前与 v0.2.23 回滚 `flowai-app-rollback-5c1d1aeb889e` 均 healthy；更旧 v0.2.22 确认无入站连接或当前代理引用后优雅移除，其无引用镜像同步删除，保留全部数据和备份。
- 未执行真实付费生成、支付或注册写入验收；生产核验覆盖健康、公开版本和启动错误日志。

- 合入上游 `328db26f450edbdf9f8d4344a3ea903ac6396842`，110 个提交、190 个文件：请求重复字段拒绝、请求体内存优化、OAuth 刷新持久化、图片超时切换、Exa 搜索和协议兼容修复。
- 冲突保留智能路由依赖、异常密钥拦截和 Aivoza 主题，同时接入平台默认配额、字段歧义检查和模型 ID 复制。新增上游测试适配定制构造参数，未放宽断言。
- 保留核销、充值、邀请、签到、邮件防重与既有迁移 checksum；没有新增数据库迁移。前端 3548 项测试、lint、构建与后端核心回归通过，完整 unit/integration 及严格契约由同源 CI 验证。

### 2026-11-18 v0.2.23 已发布到服务器 23

- 发布源码 `d6b6c42b0832a6f90b0efb7861e644d4a74b8d35`，标签 v0.2.23；同源 [CI 219](https://github.com/aboutnb/sub2api/actions/runs/44276519074)、[Security Scan 238](https://github.com/aboutnb/sub2api/actions/runs/44276519094)、[Aivoza Image 175](https://github.com/aboutnb/sub2api/actions/runs/44278742430) 全部成功，[正式版本](https://github.com/aboutnb/sub2api/releases/tag/v0.2.23)已发布。
- 生产固定镜像 `ghcr.io/aboutnb/aivoza-sub2api@sha256:0061cff098d0aa9aa98264e099b2274aaf87b753cdc29b8396c210b5ceec38a7`。Termius 执行现有 prepare，3023 端口候选健康后用既有 promote-sync 包装同步 Caddy 挂载并热切流；状态文件 `/root/flowai/deploy/state/aivoza-v0223-d6b6c42b0832.json` 为 promoted，主机配置与容器挂载一致。
- 备份 `/root/flowai/backups/aivoza-v0223-20261118` 包含可读取的 PostgreSQL dump（923897535 bytes）、应用配置与密钥、Redis RDB（当前 AOF 未启用）、Mihomo 状态、部署配置及容器元数据。数据库、Redis、Caddy、GM、Mihomo StartedAt 均未改变。
- 新迁移 252_channel_pricing_ultrafast_multiplier 与 260_recharge_bonus_writeoff 已执行，按迁移器 TrimSpace 后的 SHA256 分别为 `458752b3523254ee60ab4a821261ab64df9216a6f208c1960e7b816f8c7cfd1d`、`c7d09894811c5ee842a6fb6cc7b31ecbc1a989cba4cc283981d7aa9339e6e1ed`，与源码一致；核销启用账号和登记批次均为 0。
- aivoza.com、us.aivoza.com、cdn.aivoza.com 的公开版本均为 0.2.23。跨切流各 24 轮健康探测：主站和美国 API 全部 200；CDN 第 3 轮一次 502，后续连续 21 轮 200，未发现源站连接拒绝或 DNS 错误，不将此单次异常表述为零失败。
- 当前应用和回滚 `flowai-app-rollback-1180b15de226`（v0.2.22）健康；更旧 `flowai-app-rollback-edf072b72412` 确认无入站连接后移除，其唯一引用镜像同步清理。未删除卷、备份或其他服务。

- 已审并合入上游 `2af3f1e15c98c893a89255a037f551046883b8c0`，32 个提交、90 个文件：缓存 TTL/总量计费修复、首输出前 idle failover 的单次切换预算、流式 flush 与 reasoning 请求改写优化、GPT-6.2 Sol/Astra、渠道 Ultra Fast 自定义倍率。
- 合并 `121a096f87d7c74ab555e19ba0e5b4a71a41bd3c` 无文本冲突；逐项审阅网关、渠道表单及中英文重叠路径，保留定制错误脱敏、调度、充值与核销语义。新迁移 252_channel_pricing_ultrafast_multiplier 为独立文件，不改写旧迁移。
- 本地完整 unit、前端 447 文件/3509 测试、lint/build、图片工作台 599 测试通过。完整 repository 集成测试首次发现新增夹具外键阻止旧测试清理，修正测试生命周期清理及账号状态隔离后完整通过；没有修改生产外键或放宽断言。

### 2026-11-18 指定用户新充值赠金核销

- 用户编辑新增默认关闭的独立核销设置：生效时间、总额上限、同意依据，管理员专属分页流水；仅同一启用版本下新建并到账的充值登记批次，历史资金、兑换码和签到不登记。
- 新增迁移 `260_recharge_bonus_writeoff.sql`，使用 NUMERIC(20,8) 批次累计差额核销，原消费与核销同事务提交；单笔、批量、旧扣费入口与图片冻结结算接入，核销不计入模型/API 配额。图片任务预留对应赠金，历史冻结任务不核销。
- 每次保存设置终止旧批次；非用量减款终止当前批次；退款尝试一次性返还原批次核销，失败也不追扣。保留原模型费用透支策略，核销自身不额外透支。
- 受保护路径：`bonus_writeoff*`、`usage_billing*`、支付订单快照/履约/退款、`UserBonusWriteoff.vue`、中英文文案。数据库迁移零回填，随 v0.2.23 部署，未启用生产账户。
- 验证：后端 repository/service/admin/routes 完整单元测试；真实 PostgreSQL 核销、并发、幂等、冻结与入账边界集成测试；前端用户编辑/核销设置及国际化测试。完整发布仍须 CI 与蓝绿发布门禁。

### 2026-11-18 本地未提交改动合入主线与工作区收口

- 整合原工作区遗留未合入改动（`5fca2a579`）：
  1. 邀请返利同浏览器/自邀风控：新增 `backend/migrations/258_affiliate_risk_pairs.sql`、`backend/internal/repository/affiliate_risk.go` 及 PostgreSQL 集成测试，在 `AccrueQuota` 事务内对邀请人与被邀请人同账号或同签名浏览器标识阻断返利并记录 `AFFILIATE_REBATE_RISK_BLOCKED` 支付审计，不影响正常注册与充值到账。
  2. 图片工作台（Image Studio）会话切换保护与提示词路由显式错误校验：`ImageStudioView.vue` 接入跨标签会话变更提示与重载恢复（含 `zh`/`en` `imageStudio` 文案及单元测试）；后端 `handler/image_studio.go` 与 `routes/image_studio.go` 校验可调度渠道/Composite 模型、拒绝失效提示词路由/模型选择并透传上游计费/限流状态码与安全校验后的实际响应模型。
  3. 站内工单 `Server-Timing` 与前端用户态 UI 路由识别（`/tickets`、`/tickets/*`）及注册页 OAuth 启动单测补齐。
- 清理已完整合入 `main` 的 11 个本地历史分支与对应附属 worktree，将 `/Users/xiaobo/develop/sub2api` 主工作区切回 `main`，完整保留本地未跟踪的 `data/`、`work/`、`assets/` 数据文件。
- 本地后端 `repository` / `handler` / `routes` / `middleware` 单元测试、`go vet`、前端 81 项专项测试、`eslint`、`vue-tsc --noEmit` 与 `make check-aivoza-contract` 均通过。

### 2026-11-17 v0.2.22 已发布至 23 服务器

- 用户编辑新增充值优惠参与开关，默认参与；禁用时新订单跳过赠金和折扣阶梯，充值页隐藏阶梯和活动文案，既有订单金额不变。新增 259_user_recharge_bonus_disabled.sql，旧版本兼容新增列。
- 修复旧式开关被通用按钮最小高度撑成圆形的问题，保留 44px 点击区域；账号调度、账号表单、额度及支付等共用样式同时生效。
- 上游目标 15871f904056f548dd874a1d069ffc6cdf777b78：新增 Ultra Fast 模型门控、Gemini Vertex 区域和计费、调度与用量性能优化、额度刷新及流式错误修复。保持定制优先级、注册防护、支付及迁移校验不变。
- 发布源码 `167ddb1b5df61272dec856b83c5f578d4fb8c1e3`；同源 CI #213（44039318956）、Security #232（44039318766）、Image #169（44040900827）全部成功。固定镜像 `ghcr.io/aboutnb/aivoza-sub2api@sha256:96557a99905e063c0876e3709b0a27766de85ca58359b84fcfebfa657b246f4e`。
- 本地前端 444 文件/3494 项测试、lint、typecheck、build，图片工作台 599 项测试和 build，后端完整 unit、vet、embed 测试与严格契约全部通过。更新上游 Grok 测试以匹配已有地址脱敏契约，没有取消生产脱敏。
- 备份 `/root/flowai/backups/aivoza-v0222-20261117`：PostgreSQL 903182890 字节通过 TOC 校验，app-data-stable 24179 字节通过 tar 校验（排除正在写入的日志），Redis 2043454 字节通过 RDB 校验，配置、容器元数据及状态另存。新增三条迁移 251_group_force_openai_ultrafast、251_group_usage_rollup_nonblocking_build、259_user_recharge_bonus_disabled 的数据库 checksum 与源码一致。
- 状态 `state/aivoza-v0222-167ddb1b5df6.json` 已 promoted，当前应用端口 3022、healthy、重启 0；上一版 `flowai-app-rollback-edf072b72412`（3021）healthy。三个域名公开版本均为 0.2.22；主站/CDN 登录页 200，美国 API 域名登录页 404，未认证充值接口 401。
- Caddy 宿主文件与容器挂载 inode 不同（此前替换宿主文件导致）；本次通过备份目录 `promote-sync.py` 包装既有 prepare/promote 流程，先验证配置，同步挂载内容并恢复只读，再热加载。切流后宿主/容器文件 SHA256 均为 `63ac070393036e9ae3f417c82bb64085f83fb7590e34e814a5e65139e217e23d`，两处上游均指向 `aivoza-167ddb1b5df6:8080`。未重启 Caddy。未来发布/回滚仍须同步挂载内容，不能仅覆盖宿主文件后直接 reload。
- 主站与美国 API 域名连续 180 次健康探测全部 200；CDN 90 次密集探测中 83 次 200、6 次 456、1 次连接失败，随后单次复查及间隔 10 秒的 6 次低频复查全部 200。未取得失败响应体，不能确定是限流还是边缘故障，也未为此放宽 CDN 防护。原始结果保存在备份目录 cutover-probes.log 与 cdn-low-frequency.log。
- 非应用容器 ID/StartedAt 全部未变，Guardian 健康且可访问当前 flowai-app，scanguard timer active，源站扫描路径 404/9 字节；应用日志未检出 panic/fatal/migration failed/checksum mismatch。更早回滚 cb8a11fca7bb 确认入站连接 0、无其他容器/Caddy 引用，优雅退出（exit 0）后移除；仅删除其无容器引用的 6d2bf75446a7 镜像，保留当前与立即回滚版本、全部数据卷和备份。
- 本次未执行真实支付、付费生成、注册写入或管理员业务操作验收。

本次回滚须复用同步挂载的加载器（先检查当前状态和上一版健康，再执行）：

```bash
python3 - <<'PY'
from pathlib import Path
from types import SimpleNamespace
wrapper = Path('/root/flowai/backups/aivoza-v0222-20261117/promote-sync.py').read_text()
exec(wrapper.rsplit('deploy.promote(', 1)[0])
deploy.rollback(SimpleNamespace(state=Path('/root/flowai/deploy/state/aivoza-v0222-167ddb1b5df6.json')))
PY
```

### 2026-11-11 v0.2.21 已发布至 23 服务器

- 合并已审阅上游 `530c5e3a4f9c73ca2b0881191d0ef8e0d82c5484`，202 个文件变更。包含刷新令牌原子消费、调度槽位释放、请求体内存预算、Claude 5.2、OpenAI 缓存计费及 WebSocket 多轮兼容修正。
- 9 处冲突按功能处理：保留 Aivoza 主题、充值布局和模型容量故障转移测试；接入异步用量展示、12 小时缓存价格、主动查询和上游独立进程分配测试。
- 新增 `249_add_usage_logs_api_key_cost_index_notx.sql` 与 `250_openai_cache_write_ttl.sql`，历史迁移未改写；生产迁移记录与源码 TrimSpace 后 SHA256 一致。
- CI #208 的 unit 标签测试发现上游请求级临时错误早退绕过显式模型冷却；`762fe024e` 恢复容量降载的模型规则优先级，其他请求级错误保持无账号副作用。容量规则及临时错误专项测试、完整 `make test-unit` 均通过。
- Security #227 检出 Go 标准库 `GO-2026-6859`（net/http MaxBytesReader header race）；`bbfc765df` 将 go.mod、两份 Dockerfile 和 CI/发布校验同步升级至修复版本 Go 1.27.4。
- 发布源码 `0050dab590cd77d10f0bed3f56638a682b2c649b`；同源 CI #210（42952864736）、Security #228（42952864754）、Image #166（42954381019）全部成功。生产固定镜像 `ghcr.io/aboutnb/aivoza-sub2api@sha256:84a59f5e0138a026c9ac60541b128b45461c3021128a4d51bb2a05a1164ae07c`。
- 本地前端 442 文件/3460 项测试、lint、typecheck、build 与后端 vet 通过。Go 1.27.4 本地全量 unit 曾出现有界内存测试超阈值约 12KB，独立重复 3 次通过，同源 CI 全量 unit/integration 通过；未修改或放宽断言。
- 备份目录 `/root/flowai/backups/aivoza-v0221-20261111`：PostgreSQL 817977797 字节通过 TOC 校验，app-data 30262 字节通过 tar 校验，Redis RDB 1805467 字节通过完整性检查；生产配置、容器元数据与历史发布状态已保存。
- 蓝绿状态 `state/aivoza-v0221-0050dab590cd.json` 已 promoted；当前 `flowai-app`（edf072b72412，3021）healthy，上一版保留为 `flowai-app-rollback-cb8a11fca7bb`（3020）healthy。两个域名公开版本均为 0.2.21，健康接口 200，未认证用户接口 401；主站页面 200，美国 API 域名页面 404 符合既有隔离配置。
- 双域名连续健康探测共 180 次全部 200、失败 0，结果保存为备份目录 `cutover-probes.log`。所有非应用容器 ID/StartedAt 均未变化，Guardian 到 flowai-app 健康连接在清理前后正常，scanguard timer active；应用最近日志未检出 panic/fatal/migration failed/checksum mismatch。
- 更早回滚容器 `flowai-app-rollback-1440f6978a86` 无入站连接及其他容器配置引用，优雅退出（exit 0）后移除；保留其镜像及全部数据卷、备份。当前仅保留新版与上一版两个应用容器。
- 本次未进行真实付费生成、支付、注册写入或 Guardian 管理员认证验收；登录后账号调度和正负并发的生产业务请求未重新执行，相关行为由同源自动测试覆盖。

### 2026-11-07 v0.2.20 已发布至 23 服务器

- 审阅并合入上游 `6b4b37db43443b5e88e424fe3c69602cc3810dfb`，相对旧基线 107 个提交、458 个路径。接入 MCP 管理能力（默认关闭）、请求体/流式内存保护、GPT Image 2.6 与图片尺寸分档、Terra 兼容、管理员密钥权限及精确邮箱黑名单。
- 20 个冲突文件按功能合并，保留教程、生图智能路由与工作台归属、工单提醒、注册风控、支付查单、签到和账号优先级/并发契约；重新生成 Wire。精确邮箱黑名单与持久异常邮箱统一返回模糊拒绝。
- 同批包含 `395162f32` 的注册前拦截、后台手动关闭工单与新工单提示，以及已部署的扫描入口防护源码。新增 `249_mcp_oauth.sql` 与 `258_registration_email_blocks.sql`，既有迁移保持不变。
- 发布源码 `2884198266677df742757cb85f275c7ccefddf12`；同源 CI #205（42375179129）、Security #222（42375179104）、Image #161（42376197033）全部成功。固定生产镜像 `ghcr.io/aboutnb/aivoza-sub2api@sha256:6d2bf75446a7410f5e4f9defc2ed9be340ed82c4fb244be513dd0718197991b1`。
- 本地 Vue 442 文件/3439 项测试、lint、类型检查、生产构建通过；图片工作台 599 项测试与构建通过；后端测试、vet、golangci-lint（0 issues）及严格分支契约通过。修复上游分配测试受集成测试后台协程计数干扰的问题，改为独立测试子进程，保留零分配断言；使用 os.Executable 获取子进程路径，通过安全扫描。
- 23 服务器蓝绿状态 `state/aivoza-v0220-288419826667.json` 已 promoted，当前 `flowai-app`（cb8a11fca7bb，3020）healthy，Caddy 与目标配置一致。立即回滚保留为 `flowai-app-rollback-1440f6978a86`（3019，9e7f86bf6879，镜像 c7d31d5f009d），同样 healthy。
- 新增两条迁移数据库 checksum 与源码一致，持久异常邮箱表已有 37 条有效标记。两个公网域名均报告版本 0.2.20，MCP 默认关闭；页面入口 200，未认证工单接口 401，源站扫描路径 404/9 字节。真实后台可见待处理工单提示及“关闭工单”按钮；未关闭真实工单、发送邮件、创建新账号或进行付费操作。
- 备份 `/root/flowai/backups/aivoza-v0220-20261107`：数据库 782311741 字节通过 TOC 校验，应用数据 30096 字节通过 tar 校验，Redis 1596469 字节通过 RDB 校验，配置及容器元数据单独保存。应用日志未检出 panic/fatal/迁移失败/checksum mismatch；非应用服务 ID 与启动时间不变，Guardian 健康，scanguard timer active。
- 最终连续探测已完成：aivoza.com 与 us.aivoza.com 共 180 次健康请求全部 HTTP 200，失败 0；21:57 再次确认当前及立即回滚容器均 healthy。原始记录与最终 `release-verification.json` 保存在本次备份目录。
- 更早回滚 `flowai-app-rollback-1196b96821a0` 经连接与引用检查后优雅退出（exit 0）并删除；仅删除已无容器引用的 c215f227b296 镜像。保留当前与立即回滚两套应用、全部数据卷、备份和无关服务。

### 2026-11-07 自动化扫描入口防护（已在 23 生效）

- Cloudflare SaaS 所属 nodx.net 区域新增限定 Aivoza 主机的扫描阻止规则；保留原登录限速规则。源站 Caddy 热加载扫描路径小型 404，显式 route 保证直连/API 路由先经过防护，保留支付和证书验证路径。
- 仅信任 Cloudflare 官方 CIDR 的真实 IP 头；扫描日志单独脱敏轮转。新增每 10 秒扫描日志的 systemd timer，60 秒 10 次命中后临时封禁 30 分钟，排除私网/保留地址和代理网段，上限 1000 条。
- 公网边缘 403、源站 404/9 字节、双入口 health 200；隔离 Caddy 实测封禁/豁免、生产伪造 IP 头测试通过，5 项单元测试覆盖阈值、过期、失败恢复等。应用镜像未变；注册与工单未发布修改保留。
- 源文件与回滚说明见 `deploy/scanguard/README.md`；原入口备份 `/root/flowai/backups/scanguard-20261107-200720/Caddyfile.before`。


### 2026-11-07 工单关闭与新工单提醒（随 v0.2.20 发布）

- 后台详情新增直接关闭按钮，复用管理员状态接口；关闭失败保留回复草稿，成功刷新队列和待处理角标。
- 新增管理员工单统计接口，后台导航展示待处理数；每 30 秒检查新工单，首次显示待处理提醒，后续按总工单增量提示，页面切换不重复提醒。后台标签隐藏时暂停检查，账号切换取消旧请求并清空旧数据。
- 站内提示不强制切换或刷新当前会话。中英文文案、错误重试、通知去重及账号隔离已测试；本地浏览器使用模拟 API 验证新工单提示、草稿保留与关闭交互，真实 PostgreSQL 集成验证统计与关闭状态。


### 2026-11-07 注册前异常拦截（随 v0.2.20 发布）

- 新增持久邮箱异常表，在发送验证码前检查来源封禁、成功注册额度、跨 IP 特征批量注册和已人工确认的异常集群。规范化邮箱别名共享异常标记，更换 IP 或关闭自动检测不能绕过已标记邮箱。
- 最终创建事务再次校验，拒绝的注册不创建用户，邮箱标记独立保存。公开错误统一为模糊拒绝，不返回命中维度或重试时间；正常登录不加入注册检查。
- 同步中英文注册防护说明。service/handler/repository 单元回归、PostgreSQL 注册及跨 IP 并发测试、邮件调用前拦截测试、go vet、前端 8 项测试通过；分支契约 0 失败（1 项未提交工作区提示）。范围仅为本次注册拦截；已随 v0.2.20 更新线上。


### 2026-11-01 注册防护已发布至 23 服务器

- 仅合入用户确认的注册相关修改，版本保持 0.2.19。签名浏览器标识限制跨 IP 成功注册次数；相似设备特征仅在短时、多账号、多 IP 条件下记录观察，不自动限制并发或余额。
- Turnstile 配置读取失败、上游非 200、空结果及无效 token 均拒绝验证；新建账号服务要求服务端验证许可，邮箱验证码携带与来源及当前密钥绑定的许可。已有 OAuth 用户登录不要求注册验证，新用户在补全注册时验证。
- 保留主线原子验证码尝试计数、密码重置令牌哈希及原子消费、平台配额快照修复、会话刷新容错和注册页既有回归测试。新增 257_registration_browser_signals.sql，仅追加摘要列及索引，旧镜像兼容；回滚不删列。
- 验证：后端全量测试、go vet、注册 unit 专项、PostgreSQL 注册集成测试通过；前端 432 文件/3358 项、lint、类型检查和生产构建通过。发布源码 `9e7f86bf6879fa5c8416270a58012df4ca9fe21f` 的 CI `41303759755`、安全扫描 `41303759763`、镜像构建 `41304622332` 全部成功。
- 固定镜像 `ghcr.io/aboutnb/aivoza-sub2api@sha256:c7d31d5f009da34ee56891440c5391ccda39d0a142818343108baa9fc094fe94`。蓝绿状态 `state/registration-20261101-9e7f86bf6879.json` 已 promoted，当前应用 3019 healthy，Caddy 与目标一致；上一版保留为 `flowai-app-rollback-1196b96821a0`（3018）。非应用依赖容器 ID 与启动时间未变化，Guardian 正常。
- 新增迁移已执行，checksum `c7ae5b9d8b0c024c6ee64cb43527a2d5f4277eb9a0fadd0a2c79172ad61951ed` 与源码一致；候选健康、登录、注册、公开设置、注册 challenge 返回 200，日志无 panic/fatal/迁移错误。双域名各 30 次健康探测全部 200，主站版本 0.2.19。未执行真实新用户注册、邮件发送或付费操作。
- 备份 `/root/flowai/backups/registration-20261101`：数据库 694429716 字节通过 TOC 校验，应用归档 29052 字节通过 tar 校验，Redis 2038565 字节通过 RDB 校验；配置、Caddy、容器元数据及历史状态保留。更早 v0.2.18 回滚确认无入站连接和 Caddy 引用后优雅退出（exit 0）并删除，仅保留当前与上一版。

### 2026-10-29 v0.2.19 已发布至 23 服务器

- 已审阅并合并上游 `a3298b46ebe239fb0720b068a1eb3383955bdac2`（67 个提交、130 个变更路径）；上游版本为 `0.2.19`。新增 Grok 账号模型目录同步/诊断、Gemini 同账号重试与模型目录更新、OpenAI OAuth 非流式兼容、分页溢出保护、图片上传大小校验、国产 Coding Plan 频率型 429 冷却及多项计费/协议修正；本次上游无数据库迁移。
- 保留 Aivoza 主题、教程、生图智能路由、图片工作台、站内工单、充值签到、渠道监控、优先级/并发契约及 GMPay 主动查单。四处冲突按模块合并：账号仓储保留优先级排序并接入 Grok 管理目录持久化；Gemini Messages 合并模型/缓存安全与可配置同账号重试；账号编辑弹窗合并 Grok 诊断和自定义标识；密钥使用弹窗保留客户端配置/教程并接入分组模型列表。
- 保留本地 GMPay 查单修复：GMPay 仅通过 POST 表单传参，避免 URL 与表单重复参数；其他 PHP 易支付渠道行为不变。此项只影响主动查单请求，不修改订单余额或支付状态。
- 修复发布前安全扫描发现的 Vue I18n 高危 `srcdoc` XSS：从受影响的 9.14.5 升级至 11.4.16，并同步 `@intlify/message-compiler`；升级后修正支付套餐组件测试的本地化断言和英文单位空格。审阅确认当前 Composition API 用法兼容，前端 Node 20 本地验证及生产 Node 24 构建均通过。
- 发布源码 `a518e9258a9352d68698ff05a8a6c6a36dbaca47`；同源 CI #195、Security Scan #211、Aivoza Image #151 均成功。服务器仅使用不可变镜像 `ghcr.io/aboutnb/aivoza-sub2api@sha256:c215f227b2964c1e191e42a8997b6fd1e5704abb778072395189c79013316dc3`，与产物摘要区分；工作流 #151 的源 revision 与该提交一致。
- 发布前备份位于 `/root/flowai/backups/aivoza-v0219-20261029`：PostgreSQL custom dump 630615692 字节并通过 `pg_restore -l`，app-data 归档 28965 字节并通过 `tar -tzf`，Redis RDB 1422019 字节并通过 `redis-check-rdb`；服务器配置、蓝绿脚本及状态快照已另外保存。未将凭据写入记录。
- 23 服务器蓝绿 `prepare/promote` 均成功；当前 `flowai-app` 使用上述 digest、回环端口 3018、容器 healthy，发布状态 `state/aivoza-v0219-a518e9258a93.json` 为 `promoted`，Caddy 配置与目标一致。立即回滚保留为 v0.2.18 `flowai-app-rollback-b4444df731db`（3017）；旧 v0.2.17 容器在清理前已确认入站连接为 0，Caddy/Guardian 当前目标无旧别名引用，清理后仅保留当前和立即回滚两个应用容器。PostgreSQL、Redis、GM、Mihomo、Caddy、Guardian 等非应用服务容器 ID 与启动时间未变化，Guardian 健康。
- 公网 `aivoza.com` 和 `us.aivoza.com` 的 `/health` 各连续 90 次均为 HTTP 200（共 180 次，失败 0）；两个域名公开设置均报告版本 `0.2.19`。首页、教程、工单、图片工作台、渠道状态入口均 HTTP 200，未认证工单 API 按预期返回 401；近期应用日志未检出 panic/fatal/迁移错误。未执行真实付费生成、支付或生产写入验收。
- 最新验证：Vue 前端 431 文件/3,354 项测试、ESLint、类型检查、i18n 检查、生产构建通过；`pnpm audit` 保留的两条高危记录均是既有 `xlsx` 通告并被核准例外清单校验通过。后端 `go test ./...`、`go vet ./...` 及此前图片工作台 39 文件/599 项测试和构建通过；本机 `make -C backend test` 仅因未安装 `golangci-lint` 不能完成该 lint 步骤。GitHub 同源 CI、安全扫描与镜像构建均成功。

### 2026-10-29 GMPay 查单重复参数修复（尚未部署）

- 订单 `sub2_20261028UmdhK0Qc` 的回调已到达，但主动查单收到 `invalid request`。PHP 查单兼容改动同时发送 URL 与表单参数，与 GMPay 拒绝重复参数的规则冲突。
- GMPay 标准查单路径恢复仅 POST 表单传参，其他 EasyPay/PHP 通道保持原行为。保留上游签名、商户、订单、交易号、金额、支付类型、链上哈希校验及本地幂等入账，不放宽 GMPay 参数校验。
- GMPay 模拟服务改为检查合并后的参数唯一性，覆盖真实服务行为，防止双份参数再次漏测。尚未补确认生产订单，未改动余额。

### 2026-10-26 v0.2.18 已发布至 23 服务器

- 发布源码 `c79fe06716a52314957be6d32b89b1e6895292b6`；同源 CI `40303716905`、Security Scan `40303716906`、Aivoza Image `40305339104`（#148）均成功。生产候选固定为 `ghcr.io/aboutnb/aivoza-sub2api@sha256:1d5c95e4a2f665cdb2b07f45522702da42a587bcdd815059311be873e02ca9c7`。
- 通过 Termius 确认 23 服务器 `/root/flowai/deploy`；蓝绿脚本 SHA256 与源码一致。候选 `flowai-app-next-c79fe06716a5` 在回环端口 3017 启动，`state/aivoza-v0218-c79fe06716a5.json` 返回 ready，容器 healthy，二进制与公开设置均为 `0.2.18`，镜像 revision 与发布源码一致。
- 发布前备份 `/root/flowai/backups/aivoza-v0218-20261026`：PostgreSQL custom dump 596578426 字节并通过 TOC 校验，app-data 29514 字节并通过 tar 校验，Redis RDB 1743685 字节并通过 redis-check-rdb；生产配置、部署脚本、历史发布状态和容器元数据均已保存。应用日志不纳入 app-data 归档，原数据与依赖服务保留。
- 三条新增迁移已应用，数据库 checksum 与源码 TrimSpace 后 SHA256 逐条一致：`246_enable_gemini_image_generation_groups.sql`、`247_scoped_admin_api_keys.sql`、`248_group_image_count_billing.sql`。候选启动日志未检出 panic/fatal/migration failed/checksum mismatch。
- 蓝绿状态已确认 promoted，当前 `flowai-app`（`b4444df731db`，端口 3017）与状态文件 new_id 一致，Caddy 配置与预期 after 完全一致。上一版价格修正镜像 `4df9eb40ddf9...` 保留为 `flowai-app-rollback-e9df5963e1a6`（3016）；两者均 healthy。
- 候选首页、教程、工单、图片工作台、公开设置和价格 API 均 200；未认证用户/管理员工单 API 均 401。独立公网检查确认两个域名 `/health` 正常且公开版本均为 `0.2.18`，主站页面入口正常，价格 API 返回 success、schema 1.1、CNY 和 31 个模型；美国 API 域名页面 404 符合既有隔离配置。
- 服务器双域名连续探测覆盖北京时间 18:37:51 至 18:44:53，共 360 次（每域名 180 次）全部 HTTP 200，失败 0；任务正常完成，原始结果保存在备份目录 `switch-probes.txt`。PostgreSQL、Redis、GM、Mihomo、Caddy、Guardian 和 workbuddy2api 的容器 ID 与启动时间均未变化；Guardian 到 `http://flowai-app:8080/health` 在清理前后均正常。
- 更早回滚容器 `flowai-app-rollback-e1ce49badf70` 入站连接为 0，Caddy 无旧别名、容器配置无旧 IP 引用；优雅停止以 exit 0 退出后删除。仅在检查全部运行及停止容器均无引用后删除其 `f3e3b198ec7d...` 镜像；最终仅保留当前与上一版两个应用容器，数据卷、备份、回滚状态及无关服务均保留。最近应用日志未检出 panic/fatal/migration failed/checksum mismatch。
- 未执行真实付费生成、支付或生产写入验收；Guardian 管理员认证未在本次重新验收。

### 2026-10-26 v0.2.18 镜像构建修复

- 修正 `deploy/Dockerfile` Go builder 镜像版本为 1.27.3，与 `backend/go.mod` 的最低 Go 版本一致；此前 v0.2.18 候选镜像在 `go mod download` 阶段因 builder 为 1.27.2 确定性失败。
- 发布前需确认同源 CI、安全扫描及 Aivoza Image 成功，再使用不可变 digest 通过 23 服务器蓝绿流程部署。
- 修复提交：`f8daec67f`。

### 2026-10-26 v0.2.18 发布候选

- 已审并合并上游 `ba81c7fd758e425d67f856d601147ef0c5263d3f`（相对已发布 v0.2.17 共 54 个提交、244 个文件），合并提交 `5779f635a1f89a95babdc484dc9380c4dc0e9fc7`；版本为 `0.2.18`。
- 接入分范围管理员 API 密钥及审计/限流/事务保护、Vertex 账号配额上限、Gemini 分组生图开关、按实际返回图片数计费、OpenAI 请求级 Retry-After 退避、流式断开后的用量计费和调度快照优化；保留 Aivoza 主题、支付确认、教程、生图智能路由、站内工单、账号优先级与并发契约。
- 新增迁移 `246_enable_gemini_image_generation_groups.sql`、`247_scoped_admin_api_keys.sql`、`248_group_image_count_billing.sql`，均为增量文件，未改写既有迁移；旧镜像回滚不逆向删除新列/表或已入账数据。
- 图片工作台生产依赖升级至 `streamdown 2.7.1`、`@streamdown/math 1.0.3`、`katex 0.19.1`、`dompurify 3.4.17`，消除 Security Scan 报告的高危依赖；`npm ci`、生产 audit 结果为 0 漏洞，React 工作台 599 项测试和生产构建通过。
- 本地后端 `go test ./...` 与 `go test -tags=unit ./...`、Vue 账号/设置/管理员密钥专项 187 项、前端 lint/typecheck、React 图片工作台生产构建通过；本机未安装 `golangci-lint`，该门禁待同源 GitHub CI 验证。尚未部署 23 服务器。

### 2026-10-17 公开价格 API 报价修正已发布至 23 服务器

- 版本保持 `0.2.17`；origin/main 与 upstream/main 无新增业务提交，复用现有 main 整合原工作区 4 个价格 API 文件，未改动原工作区。
- 公开报价改为官方模型价格数字按站内 CNY 余额 1:1 口径乘公开分组倍率一次；官方目录优先，无官方价格的自定义模型回退分组/渠道配置。移除固定 7.5 汇率，不叠加用户专属或高峰倍率；不修改实际网关计费及生产分组配置。
- 图片按次报价遵循独立图片倍率，普通按次报价用分组倍率；token 保留一位小数，按次保留两位小数，避免 0.06 等低价舍入失真。无效、非有限或舍入为零的必要价格继续省略，独占组排除、禁用条目和 30 分钟缓存保持原规则。
- 受影响路径：`backend/internal/service/provider_pricing.go` 及 service/handler 测试、`docs/PROVIDER_PRICING_API_PRD.md`；无数据库迁移、前端或支付修改。
- 本地 ProviderPricing 服务/处理器专项、完整后端 unit、golangci-lint（0 issues）和严格契约（0 failure/0 warning）通过；同源 CI `38949586873`（含集成与前端全量）、Security Scan `38949586853`、Aivoza Image `38950943175` 均成功。
- 发布源码 `487cc0e94f05c1461c410bff9495baad4c489284`，固定镜像 `ghcr.io/aboutnb/aivoza-sub2api@sha256:4df9eb40ddf98c62259144c0c832f9437f6944996091bfcb1f1cf80cef1206d2`。蓝绿状态 `/root/flowai/deploy/state/aivoza-pricing-487cc0e94f05.json` 为 promoted；当前 `flowai-app` 端口 3016，上一版 `e4ea87bf7` 保留为 `flowai-app-rollback-e1ce49badf70`（3015）。
- 两公网域名健康与价格 API 返回 200，均导出 33 个模型；Pro GPT-5.5 输出报价为 7.5 CNY/1M tokens。当前 gpt-image2 渠道实际模式为 `per_request`、基础价 0.08、分组倍率 0.2，按次导出 0.02；文档中的 0.06 是精度示例，不是生产配置期望值。未修改线上计费模式或倍率，未执行付费生成。
- 首页/帮助页 200，未认证用户/管理员工单 API 401；Caddy 配置与发布状态一致，应用日志无 panic/fatal/迁移失败/checksum mismatch。数据库、Redis、GM、Mihomo、Caddy、Guardian 容器 ID 与启动时间保持不变；Guardian 到稳定 flowai-app 地址的 health 返回正常。
- 备份 `/root/flowai/backups/aivoza-pricing-20261017`：PostgreSQL custom dump 528630430 字节并通过 TOC 校验，app-data 29178 字节并通过 tar 校验，Redis RDB 1262578 字节并通过 redis-check-rdb；配置与容器元数据已保存。Redis 备份按实际无密码配置在单独进程清除继承的 REDISCLI_AUTH 后成功，未改 Redis 服务配置。

- 服务器双域名连续健康探测覆盖北京时间 02:53:41–03:11:35，共 798 次（每域名 399 次）全部 HTTP 200，失败 0；探测已停止，原始记录及 `probe-summary.json` 保留在备份目录。
- 更早 v0.2.16 `flowai-app-rollback-636b3301667b` 与 v0.2.15 `flowai-app-rollback-5f6b13d3ec6f` 入站连接均为 0，核对依赖无旧目标并备份元数据后优雅停止、删除，随后仅删除全部容器均无引用的对应镜像。最终当前与上一版共 2 个应用容器健康，数据卷、备份与其他服务保留。

### 2026-10-16 v0.2.17 与最新本地功能已发布至 23 服务器

- 已审上游 `b0a02a3304a0a78cdd003ddda1dd23ba02c03084`（47 提交、150 文件），合并提交 `0477bb8bfb648eddbd051bd6f6a59cceed0085fe`。接入 Gemini 4 Argon/思考档位、Vertex 429 重试、OpenAI 搜索模拟与模型退役、Responses created_at、退款 pending 扣减保留和 Stripe 本地快照。无新增或修改数据库迁移。
- 6 处冲突逐块整合：支付确认统一使用同一 provider，保留 USDT 签名/PID/订单/金额/币种/链上交易校验，普通易支付增加上游确认；查单兼容 GET 参数和 PHP 字符串状态，拒绝异常金额，失败保持未入账并返回 503。保留账号折叠筛选、可访问性测试及 Aivoza 主题；OpenAI API key 接入搜索模拟开关。
- 整合原工作目录最新生图更新：渠道与模型分开选择、提示词优化独立开关、失效选择显式报错、图片/遮罩预校验、提交锁、取消后不再提交生成、重试复用原异步任务；桥接检查跨标签账号连续性，路由初始化加行锁并保留用户编辑。原工作目录与未提交工作不改写。
- 新增公开只读 `GET /api/provider/pricing`，仅非独占分组，遵循 v1.1 协议、CNY 固定换算与 30 分钟缓存，受公开 IP 限流保护；按 PRD 不应用用户/分组倍率，不公开凭据，省略视频价格。Wire 已重新生成。
- 提交 `67054ae31` 接入最新图片工作台控件与公开价格 API；提交 `c76322ded` 在其他集成套件前清理工单测试夹具；提交 `97a9ba465` 修正工单断言并关闭仓储查询行，均已纳入本候选台账。
- 本地支付专项、供应商价格/生图/智能路由专项通过；Vue 427 文件/3205 项、React 39 文件/599 项、lint/typecheck 和两套构建通过。发布源码为 `e4ea87bf76e1cdb10e5994f1a9787961c2223354`，版本 `0.2.17`；同源 CI `38880178280`、Security Scan `38880178255`、Aivoza Image `38881413389` 均成功。
- 生产固定镜像为 `ghcr.io/aboutnb/aivoza-sub2api@sha256:f3e3b198ec7d4a66e0050a0987aeafa4a24054d4c5dd419bd8b6c0dbe1f0c969`。蓝绿 prepare/promote 已完成，当前 `flowai-app` 使用回环端口 3015，发布状态 `/root/flowai/deploy/state/aivoza-v0217-e4ea87bf76e1.json` 为 `promoted`；上一版 v0.2.16 保留为 `flowai-app-rollback-636b3301667b`。Caddy 两个应用上游均已切换到 `aivoza-e4ea87bf76e1:8080`，PostgreSQL、Redis、GM、Mihomo、Caddy 保持运行。
- 发布前备份位于 `/root/flowai/backups/aivoza-v0217-20261016`，PostgreSQL dump、app-data、Redis RDB、容器/配置/依赖状态均已完成并校验；本次无新增数据库迁移，未删除数据卷、备份或依赖服务。
- `aivoza.com` 与 `us.aivoza.com` `/health` 均返回 200；切流连续探测共 3728 次（每域名 1864 次），失败 0。公开价格 API 返回 HTTP 200、schema `1.1`、33 个模型并带 30 分钟公共缓存；未认证用户/管理员工单接口返回 401；首页、帮助页返回 200，图片工作台入口保持既有 301 跳转。启动日志未发现 migration failed、checksum mismatch、panic 或 fatal。

### 2026-10-14 v0.2.16 与站内工单已发布至 23 服务器

- 发布源码 `61579cd85606882feacec8198c3db8597f858742`，版本 `0.2.16`；固定 GitHub 镜像 `ghcr.io/aboutnb/aivoza-sub2api@sha256:b1145eb844046ce21753227762b7c0de9baf0f39019360ad60ebe45d92f4341d`。CI `38567146664`（含完整集成）、Security Scan `38567146685`、Aivoza Image `38568371535` 均成功。工单集成测试清理顺序已修复，安全扫描依赖下载错误诊断后重跑成功。
- 蓝绿 prepare/promote 完成，当前 `flowai-app`（3014），发布状态 `/root/flowai/deploy/state/aivoza-v0216-61579cd85606.json` 为 promoted；Caddy 路由新版本并热加载成功。上一版支付补丁 v0.2.15（`4daabff0855a9b9a9d261fe46dfad56cc1214c8b`）保留为 `flowai-app-rollback-5f6b13d3ec6f`（3013）。三个更早版本连接排空后优雅停止并删除，只删除无容器引用的对应镜像；数据卷、备份与无关服务保留。
- 两域名 `aivoza.com` / `us.aivoza.com` 健康与公开版本检查通过；切流连续探测 1902 次、失败 0（切流前 1628，切流后 274；每域名 951），证据 `probe-summary.json` / `switch-probes.jsonl` 位于下述备份目录。工单、管理员工单、教程、图片工作台与监控页面 curl 均 200；未认证的用户/管理员工单 API 均 401。未在生产创建真实工单或执行攻击测试。
- 5 条新增迁移（242_group_i18n、243/244/245_gemini_cached_contents 系列、256_add_support_tickets）已应用，并按应用 TrimSpace 后 SHA256 规则逐条核对数据库 checksum；证据 `migration-checksums.txt`。应用源码 label、发布状态、依赖启动时间核验一致，最终应用/数据库/Redis 健康，应用日志未检出 panic/fatal/迁移失败/checksum mismatch。
- Guardian 旧 hosts 指向旧应用 IP；备份元数据后使用同镜像/权限/端口/数据卷重建，仅修改 BASE_URL 为 `http://flowai-app:8080`。健康、DNS 与上游 0.2.16 版本读取通过；旧停止容器已删除，配置备份 `/root/flowai/backups/guardian-v0216-20261014` 保留。原持久监控连接 enabled=false，保存的管理密钥返回 401 Invalid admin API key；保留禁用状态，未修改凭据或声称管理员认证通过。
- 发布前备份 `/root/flowai/backups/aivoza-v0216-20261014`：PostgreSQL custom dump 515292958 字节并通过 TOC 校验，应用数据 29607 字节并通过 tar 校验，Redis RDB 1061114 字节并通过 redis-check-rdb；配置/容器/依赖启动时间已保存。持续写入日志单独保留在原目录，不纳入数据归档。

- 已审并合入上游 `9c2cca9e627291bc719bada3d57de23b625a4180`，219 文件，新增 4 条迁移。保留工单、教程、生图智能路由、主题和支付回调主动确认；Ent/Wire 生成保留全部定制 provider。
- 8 个冲突逐块处理，接入分组多语言、Vertex API Key、Gemini 缓存与运营账号名。API key 带路由的返回也执行请求语言本地化。本地后端全量 unit、Vue 427 文件/3201 项测试、React 37 文件/567 项测试、前端 lint/typecheck 及两套构建通过。全仓 PostgreSQL 集成、golangci-lint v2.14（0 issues）、严格契约（0 failure/0 warning）也通过；生产部署证据见上文。

### 2026-10-14 站内工单安全冒烟与本地加固（随本次 v0.2.16 发布）

- 工单采用 JWT 与管理员中间件、按用户隔离、参数化查询、事务锁及最多 10 个未关闭工单；工单正文与主题以纯文本显示。
- 本地实测后修复非法空字符及极大分页触发 500、超大无关 JSON 字段可被接受的问题。工单 JSON 写请求上限 64 KiB，拒绝未知字段、非法 UTF-8 和尾随 JSON；查询限制每页 100 条、页码 1000000、搜索 200 字符。
- 工单独立按用户限流：创建 5 次/分钟、20 次/小时，回复 20 次/分钟、120 次/小时；不受全局面板限流开关或管理员豁免影响。Redis 不可用时暂停工单创建/回复、保留读取；每工单最多 200 条消息，以事务内锁和计数保护并发边界。
- 修复顶部签到菜单焦点在触发按钮时 Esc 无法关闭的问题。新增错误文案保持中英文一致。
- 独立本地数据库及真实账号完成 133 项 API 检查、47 项浏览器断言，后端目标包及 race、6 项 PostgreSQL 集成测试、80 项前端测试、typecheck、ESLint、go vet 通过；具体范围、证据与限制见归档的 [工单安全冒烟报告](archive/SUPPORT_TICKETS_SECURITY_SMOKE.md)。
- 本地镜像 `sub2api-local:ticket-security-20261014` 已更新并通过健康、配置与数据计数核验。该记录原为本地验收；源码现已合入 main 并随上述 v0.2.16 发布，未执行线上攻击测试。

### 2026-10-14 EasyPay USDT 回调主动确认修复（GMPay 已部署，Sub2API 尚未部署）

- 复盘订单 `sub2_20261013lGNRzAmc` 确认线上无对应 GM 订单或链上收款，攻击者利用 EasyPay
  创建请求与回调规范串相同的缺陷复用签名。第一层修复已拒绝未知/重复/缺失字段、错误 PID、
  非 MD5 类型、未配置支付类型及 `return_url` userinfo 注入，并把回调支付类型绑定到本地订单。
- 第二层将 USDT 回调降级为触发信号：使用验证回调的同一 provider 实例主动查询 GM，只有响应
  签名、PID、`out_trade_no`、`trade_no`、支付类型、金额、成功状态和链上交易哈希全部匹配才入账。
  查单失败或不一致保持 `PENDING`，追加 `PAYMENT_UPSTREAM_CONFIRMATION_FAILED` 审计并返回 503
  触发 GM 重试；支付宝/微信 EasyPay 回调保持原路径。
- 配套 GMPay 提交 `20f52b07afbccfcca4b8c6a0ae10f34ec641faf8` 在 `gm-epusdt` 分支新增受 PID/密钥、IP 白名单和订单所属 API Key 保护的只读
  `/payments/epay/v1/order/create-transaction/api.php`，完整响应使用商户密钥签名。发布顺序固定为
  GM 先、Sub2API 后。GitHub Actions `docker-gm-epusdt` run `38441514491` 已成功构建
  `gm-epusdt-sha-20f52b0`，多架构镜像 digest 为
  `sha256:4c92dfc419f220e8bf53fae28a0907e5d4207deefe3aee421b2c50b2636a5cd2`。23 服务器的独立
  `flowai-gm` 已固定到该 digest 且健康，查单端点对非法凭据返回 HTTP 200 的安全失败响应；
  `flowai-app`、Caddy、PostgreSQL、Redis 未重建且保持健康。当前尚未执行真实链上支付。
- 本地已通过 GMPay 全仓 Go 测试、Sub2API 全仓 Go 测试、完整 unit service/handler/provider、
  漏洞碰撞、主动确认成功和九类不一致拒绝、RMB 旁路、待支付状态与审计专项测试；Aivoza
  严格契约检查以 0 failure/0 warning 通过。GMPay 镜像构建已通过，Sub2API GitHub CI、镜像构建
  和两端生产验证待补齐。

### 2026-10-10 v0.2.15 已切流至 23 服务器（Guardian 验收未完成）

- 发布源码 `fa80f638880a57ecb019c3b1a8ab6bda8ee059a1`，线上版本 `0.2.15`；同源 CI `38031782768`、Security Scan `38031782778` 和 Aivoza Image `38032373407` 成功。后端全量单测、前端 414 文件 / 3106 项测试、lint、类型检查及构建通过。
- 生产固定镜像 `ghcr.io/aboutnb/aivoza-sub2api@sha256:25e2b77ee91d7a16f81a31669ef27ba37950827b523bed76729643513252a6fd`；蓝绿状态 `state/aivoza-v0215-fa80f638880a.json` 为 `promoted`。当前 `flowai-app` 回环端口 3012，上一版 v0.2.14 保留为 `flowai-app-rollback-7dd817f3af17`（3011）。
- `242_drop_platform_check_constraints.sql`、`255_channel_monitor_platform_catalog.sql`、`255_remove_retired_help_clients.sql`、`256_channel_monitor_v0215_platforms.sql` 均已执行，数据库 checksum 与源码一致。监控配置从 6 扩充至 14 个平台，保留原有开关、模型及范围；后台实际显示 14 个平台选项，公网监控已有 Gemini、DeepSeek 等数据。
- 候选启动日志无 checksum 错误、migration failed、panic 或 fatal；Caddy 校验成功（仅既存格式告警），PostgreSQL、Redis、GM、Mihomo、Caddy 启动时间未变化。两公网域名健康及版本接口均正常；本地续接验收再次直连确认两域名返回 `status=ok`、版本 `0.2.15`。登录、帮助、监控、生图页面 200，未认证发票接口 401。切换前 26 次服务器探测全部 200；切换后连续探测最终统计尚未取回，不宣称全程零失败。
- 备份 `/root/flowai/backups/aivoza-v0215-20261010` 内 PostgreSQL、应用数据、Redis 已校验，并保留监控配置快照、探测和发布日志。
- 续接发现 Guardian 的 `SUB2API_BASE_URL=http://sub2api:8080` 无法解析；其健康状态不能证明上游连通。Guardian 内 `http://flowai-app:8080/health` 实测返回正常，当前应用 IP 为 `172.19.0.11`。以默认用户写入临时 hosts 映射被权限拒绝；后续修复输入没有可靠成功输出，不能视为已修复。应将 Guardian 持久配置指向蓝绿切流后稳定容器名称，并验证上游认证请求，避免仅写临时 IP 或中断当前应用网络。
- 旧 v0.2.10 `flowai-app-rollback-c8734dbe73a6`（3010）入站连接曾核验为 0，但在 Guardian 路由修复并复核前继续保留；尚未删除其容器或镜像。Termius 输入控制未可靠响应，直接 SSH BatchMode 认证被拒绝，收尾受阻。待恢复控制后结束/统计 `switch-probes.jsonl`、核实 Guardian、优雅清理 v0.2.10 及无引用镜像；保留 v0.2.14 回滚、备份和所有数据卷。

### 2026-10-10 v0.2.15 合并记录（已部署）

- 发布前复核原历史工作目录，发现 10-09 下午及 10-10 新增的发票/教程代码。按文件差异整合：发票实名认证语义 403 且不刷新 Token、保留错误码/request_id、取消固定 20 单限制、先保存申请再税费续付并刷新同一记录；保留主线支付限流、赠送/折扣字段、分页重置与鉴权回归。已付待确认记录不再显示第二次提交表单或收款入口。
- 教程清理 Read Frog/Roo Code、代码块行高及展示版号 v1；保留酒馆两种分类和现有共享配置。新增完整文件名 `255_remove_retired_help_clients.sql` 只清理两个退役教程，既有同编号监控迁移不动；发布前数据库备份可恢复相关内容。
- 审阅上游 `3a6fd1c9db07203ca308aaba69e502bc1f35b307`（22 个提交，含 2 个合并；140 文件），吸收平台清单、多协议 profile、Cline/Command Code、模型同步能力控制、Claude 计费/钱包冷却和 OpenAI 搜索历史修复。
- 11 个冲突文件逐块合并：保留 Aivoza 主题、教程共享客户端配置、Codex 模型发现、路由设置入口和 PostgreSQL 客户端构建；Go 保持 1.27.2、x/tools 0.51.0，接入 validator 直接依赖，lint 使用 v2.14.0。调度优先级、并发、支付/签到/邮件和旧迁移保持原语义。
- 新增上游 `242_drop_platform_check_constraints.sql`（平台校验转到应用目录）及本地 `256_channel_monitor_v0215_platforms.sql`（追加 Cline/Command Code）；已提交 255 文件不改写。监控设置按动态目录读取，未来平台不会因初始快照遗漏。验证和生产证据见上方发布记录。

### 2026-10-10 渠道监控平台目录修复（已随 v0.2.15 部署）

- 被动监控 V2/V3 的配置仍沿用最早六个平台，导致后续新增平台被后端配置范围排除；新增 `255_channel_monitor_platform_catalog.sql`，补齐 Kimi、Zhipu GLM、DeepSeek、MiniMax、OpenCode、TypeSafe / Jev。只追加缺失项，保留明确关闭的平台、模型列表、全局开关和分组范围；显式空平台列表不自动开启，重复执行不重复追加或增加版本号。新安装默认包含全部 12 个监控维度（含历史 Kiro）。
- 后台监控设置从共享平台目录补齐可选项，未知自定义平台继续保留；未来缺失项在界面默认关闭，管理员可自行启用。平台名称统一展示；V3 卡片使用平台和分组组合键，修复同一复合分组跨平台时刷新复用错误卡片的问题。
- 前端监控相关 13 个文件 / 55 项测试、类型检查和改动文件 ESLint 通过；后端监控相关 unit 通过，新增仓储 integration 测试编译通过。PostgreSQL PGlite 实际执行迁移验证通过，覆盖旧配置保留、显式空配置、幂等和新安装默认值。本机 Docker daemon 不可用，完整原生集成测试未执行；后续已推送并随 v0.2.15 发布到 23 服务器，见上方记录。

### 2026-10-09 v0.2.14 已完成 23 服务器发布

- 发布源码 `ab520b4c5c5dbe336b0f147f1adaa3c3074ba4a8`，版本 0.2.14；同源 GitHub CI `37875387481`（含集成测试）、Security Scan `37875387480`、Aivoza Image `37876158329` 全部成功。安全补丁后的本地完整 Go unit、golangci v2.14、严格契约均通过。
- 镜像 `ghcr.io/aboutnb/aivoza-sub2api:sha-ab520b4c5c5d`，固定 digest `sha256:ea1f175db7428423b890ca0be2ed2379ccbad8630c28451b32158cbfd0f219d7`；服务器核验 amd64、完整源码标签与发布状态一致。
- 2026-10-09 03:42:24 UTC 开始 promote，当前 flowai-app 在回环 3011；上一版 0.2.10 `flowai-app-rollback-c8734dbe73a6` 在 3010。Caddy 路由匹配，PostgreSQL、Redis、GM、Mihomo、Caddy 启动时间未变化，Guardian 健康且实际连接域名仍为 aivoza.com。
- 切换前后服务器 curl 探测覆盖 03:40:38–03:46:10 UTC，两个公网域名各 269 次全部 200。公网版本均为 0.2.14；主站登录/工作台入口 200，美国 API 域名对应页面 404（既有隔离），未认证 auth/me 与 bootstrap 均 401。一次本机代理链路 TLS 连接失败，随后主站直连版本验证成功；不将该本机失败混入服务器连续探测统计。
- 两条新迁移校验和与源码一致：241_add_payment_order_bonus_amount.sql `18b6a524a9873d3e4a45e6f9bd03b6e69f4384b701825c659817e017f2e8244f`，241_add_typesafe_platform.sql `b6559525bf8d0b5d7c617e7415944f0d1fae8c408e9131ace84139795f66dcd2`。充值赠送档位、手续费及工作台/路由数据库开关未修改；启动及切流后日志无 panic/fatal/迁移错误。未执行真实生图或支付。
- 完整备份位于 `/root/flowai/backups/aivoza-v0214-20261009`，回滚状态 `state/aivoza-v0214-ab520b4c5c5d.json`。更早 0.2.8 容器入站连接为 0 后优雅停止并移除，无容器引用后删除旧镜像；保留数据卷、备份和无关服务。终端控制中断前只准备候选，恢复后重新启动探测并切流；一次重复排队 prepare 因容器名冲突失败，原 ready 状态经复核完好。

### 2026-10-09 v0.2.14 合并记录（已部署）

- 恢复后的 Security Scan `37874088635` 拦截了上游自带的 Go/HTTP2 漏洞（如 GO-2026-6617）；前端安全检查成功。按漏洞数据库固定修复版本升级 Go 1.27.2、golang.org/x/net v0.60.0 及其最小依赖集，同步 CI/Release/Docker 构建版本。官方 Alpine 镜像 amd64 可用，本地 govulncheck 可达漏洞为 0；7 条仅位于未调用依赖模块，未新增豁免。后端测试及新同源 GitHub 门禁继续验证。

- Go 1.27.2 导出格式升级要求 x/tools v0.51.0 与 golangci-lint v2.14；上游出站 HTTP/2 健康探测改用标准库 HTTP2Config，协议协商与代理配置回归通过。服务端保留 x/net 兼容层以维持 H1/H2 独立 idle timeout，GOAWAY 旧类型识别保留重试；仅对这两处弃用告警作说明，不豁免漏洞。修补前 GitHub CI `37874088611` 全部成功（含集成测试），修补后须重新验证同源门禁。

- 合并提交 `09ab7ed2ef7d219576c00b1fc8614a1fe2fbfd06`，候选 `79b0c8c37a55ab5e21f13a6e3d1b5250a2363dbd` 与后续治理提交已推送；GitHub API 确认主线一致，但无 Actions run/check suite。最初怀疑上游四个 VERSION 提交含 `[skip ci]`；进一步用 Actions 页面确认真正阻塞为 fork 因 Actions 使用情况被 GitHub 暂停，需维护者重新启用。不能仅靠 workflow API 的 active 状态认定仓库可运行。已通过现有 Chrome 维护者会话恢复，页面明确显示 Actions Enabled；本次治理提交触发恢复后的完整门禁。
- 23 服务器发布前备份 `/root/flowai/backups/aivoza-v0214-20261009` 已完成：PostgreSQL custom dump 485 MB 且 TOC 校验通过、应用/Mihomo 状态 29 KB、Redis RDB 956 KB 且 redis-check-rdb 通过、配置及旧容器元数据；尚未启动候选或切换流量。
- 本地嵌入静态资源的 Go 构建通过，pnpm 生产依赖审计例外校验通过。原历史工作区跟踪改动未发现上次发布后更新；保留全部未提交文件，不回抄旧实现。

- 复用现有 main 工作区，从 `856a7146a2e66fa855f45ace7a6e67cbc5e3657b` 合并已审上游 `5fc0e486c3f6a8a191b8bd140f39b60457f611cf`（VERSION 0.2.14，包含 v0.2.14 标签后的修复）；上游增量 194 提交、389 文件。历史脏工作区及素材保留。
- 43 个冲突文件按功能块合并：支付保持 GM/USDT、发票、默认赠送、手续费选项，并接入上游赠送/折扣、活动文案、bonus_amount 返利剔除及 EasyPay 回调安全修复；邮件保留注册上下文与错误分类，吸收原子尝试计数及哈希重置令牌；Ent/Wire 重新生成。
- 前端保留 Aivoza 主题、弹窗层级与 pending 防关闭、金额布局、教程共享配置和工作台智能路由；补入 TypeSafe/System One、Codex 远程目录与新模型、TPS 和额度展示。测试跟随新平台、协议规则和控件可访问性更新，保留原行为断言。
- 赠送配置读写统一支持上游范围；缺失保持旧默认，[] 明确关闭。报价一次计算，手续费不参与赠送；新增组合回归测试。密码重置旧格式链接需重新申请，记录在契约与发布核对表。
- 新增两条上游 241 迁移（支付免费额度、TypeSafe 平台约束），已有迁移均不改写。数据库回滚通过旧镜像兼容新增列，不撤销数据。
- 本地后端完整 unit、后续支付专项测试、golangci-lint v2.13（0 issues）通过；Vue 408 文件/3046 测试与后续客户端专项 32 测试、React 37 文件/567 测试、前端 lint/类型检查及 Vue→React 生产构建通过。本机 Docker daemon 不可用，集成测试交由 GitHub CI 门禁；生产证据待补齐。


### 2026-09-29 v0.2.10 已完成 23 服务器发布

- 发布源码 `b55e31bd98688cdb069227ab7734882176721ddd`，版本 `0.2.10`。GitHub CI `36567062039`、Security Scan `36567061892`、Aivoza Image `36568315666` 均成功且 SHA 一致。
- 镜像 `ghcr.io/aboutnb/aivoza-sub2api:sha-b55e31bd9868`，生产固定 digest `sha256:3857c4d4ffcb8333b042af3f85ff98eeb5c98db8de20a2379cc8eeaa1f3bb40f`；服务器核验 amd64 与完整源码标签一致。
- 服务器 23 通过蓝绿 prepare/promote 发布，当前 `flowai-app` 在回环端口 3010，上一版 0.2.8 `flowai-app-rollback-8f0253ae4f4f` 在 3009。旧 0.2.7 回滚容器及未引用镜像已优雅清理；数据卷、备份和依赖服务未动。
- 发布前备份 `/root/flowai/backups/aivoza-v0210-20260929`：PostgreSQL custom dump 454 MB（TOC 校验通过）、应用/Mihomo 状态、Redis RDB 1.44 MB（4502 keys、redis-check-rdb 通过）、配置和容器元数据。3010 候选健康，启动日志无 panic/fatal/迁移或 checksum 错误。
- `aivoza.com` 与 `us.aivoza.com` 健康及公开版本均为 `0.2.10`；主站连续 20 次健康探测通过。工作台入口返回 200，未认证 `/api/v1/auth/me` 与工作台 bootstrap 返回 401；未执行真实生图、支付或计费请求。

### 2026-09-29 v0.2.10 合并候选（已部署）

- 本地功能增量：使用教程（客户端配置、模型选择、API 探测示例、Markdown 安全渲染）、后台教程草稿/预览/发布/回滚；生图提示词优化、多渠道智能路由与工作台细节。顶部旧社群入口按本地实现替换为教程，原客服联系方式保留。
- 采用原工作区 HEAD、本地文件、已发布 main 的三方合并；保留主线注册防护、复合图片模型、端点布局、订阅开关及上游客户端修复。原工作区和 data/、素材不改动。
- 新增 240_help_documents.sql 至 253_help_api_probe.sql，以及 254_smart_route_cross_platform.sql。已有迁移不改写；新表/列为增量，旧应用可继续运行，镜像回滚不会撤销数据库迁移。教程种子更新仅处理未被管理员修改的文档。
- 智能路由仅工作台托管 key 可跨平台，普通 key 保留同平台和全局开关规则；候选授权、计费类型、模型及账号可用性继续验证。托管 key 可在密钥页编辑路由但不暴露内部凭据，公网入口仍拒绝其凭据。初始化使用数据库事务及 key 行锁，不覆盖已有配置、不保留全局无限缓存；排除按分组名称绕过独占组授权的旧代码。
- 迁移 Ent/Wire 由合并后的 schema/provider 生成。修复教程 i18n 转义、酒馆文档分类编辑和客户端抽取中的 URL、Windows 目录及模型目录回归。后端 unit、Vue 384 文件/2826 测试、React 37 文件/567 测试、lint/类型检查、两套构建已通过；本机 Docker 不可用，集成测试明确跳过，GitHub CI 是部署门禁。

- 审阅并合并上游 `a60a29549f488a854966aaec9541abbe006cac22`，相对已发布 0.2.8 的上游基线共 103 个提交、214 个文件；无上游 SQL 迁移变化。跨分支整树差异不代表本次删除量。
- 五处冲突逐块处理：Wire 重新生成并保留定制服务；账号用量保留主题并接入稳定的 Claude 重置额度组件；账号编辑保留布局并传入模型映射；模型广场吸收视频独立倍率；后台趋势吸收 token/消费切换并保留主题。
- 保留账号优先级 1 最高、负并发拒绝、注册防护、GM、充值赠送、签到、邮件防重与既有迁移。Wire 生成补齐工具依赖 checksum，不升级依赖。
- 已通过五个相关前端测试文件共 132 项。完整验证、教程/工作台增量、GitHub 门禁和生产发布尚未完成。
- 合并提交 `2bc658f4e`；合并前基线治理提交 `d75d18387` 已纳入主线记录。后续功能提交继续按本台账登记。
- CI 首轮阻止了教程演示中的全角空格和教程仓储未检查 rollback 返回值；修复后重新跑同源门禁，不跳过检查、不使用空提交重试。严格契约已补齐 15 条新迁移和功能提交的完整登记。

### 2026-09-24 v0.2.8 已完成 23 服务器发布

- 发布源码 `6c9a9edb91be6c6fc71eef41bbe46e7685d66e99`；GitHub CI `35963082397`（含集成测试与 lint）、Security Scan `35963082357`、Aivoza Image `35963859072` 均成功且 SHA 一致。本地后端完整 unit、前端 2712 测试、图片工作台 565 测试、两套生产构建及严格契约通过。
- 镜像 `ghcr.io/aboutnb/aivoza-sub2api:sha-6c9a9edb91be`，生产固定 `sha256:6ef8397aedb4733ad12cfcee106a060342de2940a6c785eb7f9375824301b5ea`；已核验 amd64 与完整源码标签。
- Termius 蓝绿 prepare/promote 完成，当前 flowai-app 在回环端口 3009，上一版 `flowai-app-rollback-1c0133f0d69a` 在 3008；发布状态、实际镜像及 Caddy 路由一致。PostgreSQL、Redis、GM、Mihomo、Caddy 启动时间均未变化，新旧应用健康。
- 238b/239/240 三条新增迁移已登记，SHA256 分别为 `420af91eec85bdb60474640612a0f4d069db6ddfb21e6ed702b89713f3599287`、`66feb546785dfa385d8efd268a40276cd8ffdb0cead7026cd79e339a3b69edf1`、`3823bfea5f64feb58f5fcebc341c6877eaefc97834b4cd652c8e83ad08ed78da`，与源码去首尾空白后的校验和一致。启动前再次确认旧分组/渠道倍率命中均为 0；镜像回滚不撤销迁移，蓝绿并存期不调整推理倍率。
- 两个公网域名均返回 0.2.8；主站登录 200、美国 API 域名登录 404（既有配置）、未认证用户接口均 401。候选工作台入口 200、缺失资源 404、未认证 bootstrap 401，公网工作台入口 200。生产工作台开关实查为 true，本次未修改开关，未执行真实生成或支付。
- 切换期间 Python urllib 对主域名 30 次均被 Cloudflare 返回 403/1010，美国域名 30 次均为 200；不能宣称全程探测零失败。随后同服务器 curl 对两个公网域名连续 60 次全部 200，主域名源站 HTTPS 直连健康正常，本机另行确认公网版本 0.2.8。未更改 Cloudflare 安全策略。新应用日志未匹配到 panic/fatal、迁移失败或校验和错误。
- 备份 `/root/flowai/backups/aivoza-v028-20260924` 包含 450 MB PostgreSQL custom dump（TOC 校验通过）、应用/Mihomo 状态、Redis RDB（4437 keys，redis-check-rdb 通过）、配置和旧容器元数据。初次含活跃日志的 tar 返回文件变化提示，随后排除日志重新生成并校验 `app-state.tar.gz`。回滚状态 `state/aivoza-v028-6c9a9edb91be.json` 含敏感配置，不公开输出。
- 更早的 `7f5910da3385` 容器入站 HTTP 连接为 0 后已无限等待优雅停止并移除，确认无容器引用后删除 `e50e929269db` 旧应用镜像。仅保留当前及上一版，不动备份、数据卷和无关服务。

### 2026-09-24 v0.2.8 发布候选（尚未部署）

- 从 main `9b6b7259c3d116d784347cd44823f4457c70dc32` 审阅上游 `a3eb7ef302961cba716dc78b39b93b60c467db0e`，237 个新增提交、473 个文件变化。复用现有 main 工作区，原历史工作区未提交修改不纳入本次发布。
- 吸收 OpenCode Go 用量、模型目录、Claude 版本同步、备份归档、可配置推理倍率、线下提现幂等、调度及协议兼容修复。保留优先级 1 最高、-1 并发拒绝、GM/EasyPay、充值赠送、签到和邮件防重、图片工作台默认/现有开关以及 Aivoza 主题。
- 13 个文本冲突逐块处理：release 工作流保留 fork 禁用及不回写主线版本；Wire 同时接入定制与上游服务；图片模型保留 Studio 请求边界并吸收复合模型解析；dev compose 保留发票变量；界面保留主题、弹窗堆叠及可访问性，并吸收用量、空订单、备份和审核功能；测试保留模型候选模拟。
- 三条新增迁移不改既有文件：238b 审核来源元数据、239 推理倍率、240 提现 operation_id。239 会移除分组 JSON 旧倍率键，镜像回滚不等于数据回滚；23 只读统计旧分组/渠道倍率命中均为 0，正式启动前需再次核验并备份，蓝绿并存期不调整推理倍率配置。
- 合并提交 `002f9da298b0fa1d014826e4bc8d938dd9a9d7b5`；前端 373 文件 / 2712 测试及图片工作台 36 文件 / 565 测试通过。已修复上游用例与定制 i18n/Teleport/订阅开关不兼容及 Select 双 listbox。后端服务、处理器、仓储、迁移测试通过；本地 Docker 不可用，旧 lint 二进制不支持 Go 1.27，集成测试和 lint 必须由 GitHub CI 验证。GitHub CI、安全扫描、镜像及生产验收仍为发布前提。

### 2026-09-21 图片工作台代码已发布到 23

- 发布源码 `5d6884aa6f7fa7268909ee0f99253d71d8a2b5ce`，版本保持 0.2.7。GitHub CI `35614245418`、Security Scan `35614245343`、Aivoza Image `35615350414` 均成功；本地 golangci-lint 零问题。
- 镜像 `ghcr.io/aboutnb/aivoza-sub2api:sha-5d6884aa6f7f`，生产固定 `sha256:2fda538d38c716e72f6341c958b68def63f6da244a7e8853e644f13cbc0556af`；已核验 amd64 和源码标签。
- Termius 蓝绿 prepare/promote 完成，当前 flowai-app 在 3008，上一版 `flowai-app-rollback-7f5910da3385` 在 3007；Caddy 路由与发布状态匹配，依赖服务启动时间未变化。
- 239 迁移已登记，规范化 SQL 校验和为 `553fc522dbcc6190fa34a422a08b648b5b49d99be7c9a37d8913c11a530e0ccb`；purpose 默认 standard 和唯一索引均已核实。工作台开关仍为 false，未进行真实生成、支付或计费验收。
- 公网主站登录、工作台 index 和构建产物均 200；缺失静态资源 404、未登录 bootstrap 401；工作台返回 SAMEORIGIN 与 frame-ancestors self。两个域名版本均为 0.2.7。
- 本机代理探测 90 次中 83 次 HTTP 200、7 次 TLS/连接失败，不能据此宣称全程探测零失败；切换后从服务器直接连续探测两个公网域名共 30 次全部 200。候选与回滚均健康，启动日志未匹配到迁移失败或致命错误。
- 备份 `/root/flowai/backups/aivoza-studio-20260921` 包含 447 MB PostgreSQL dump（TOC 已校验）、应用/Mihomo、Redis RDB、配置和旧容器元数据；状态 `state/aivoza-studio-5d6884aa6f7f.json` 包含敏感配置，不公开输出。
- 更早的 e11335eb47f2 容器连接排空后已优雅移除，无引用的 748d3873238d 镜像已清理；仅保留当前及上一版，不动备份、数据卷和依赖服务。

### 2026-09-21 本地图片工作台发布候选

- 用户确认将旧工作目录中的新增代码整理到 main 发布，版本保持 0.2.7，不额外合入未经审阅的上游提交。
- 三方比对保留已发布的客服、订阅开关、API 端点和界面修复；注册防护差异为 main 已有修复，不用旧代码覆盖。原工作目录和未提交素材/数据不改动。
- 功能提交 `bfa65c190faa1c2124c719725435013eff93e0cb`：内嵌图片工作台、受限同源消息桥接、专用内部密钥、既有图片网关认证/调度/计费链路和后台独立开关。默认关闭，未授权真实付费生成，不在发布时自动启用。
- 新增 `239_image_studio_keys.sql`，为普通密钥增加默认 standard 的 purpose 字段，为工作台内部密钥增加有效用户/分组唯一索引；发布前备份，旧应用兼容新增字段，不逆向删表/字段。
- 本地 Vue 338 文件 / 2458 测试、React 36 文件 / 565 测试、两套前端生产构建、Vue lint、后端完整 unit/integration 和嵌入资源测试通过。CI 新增 React 测试/构建及生产依赖审计；本地生产依赖仅两项 moderate（未被 StudioApp 引用的 Agent 依赖链），无 high/critical。
- GitHub 完整门禁、镜像和线上迁移核验仍为发布前提，本候选记录不代表已经部署。

### 2026-09-20 v0.2.7 已完成 23 服务器发布

- 已发布源码 `acb2633ad064eba87e8a664afd82ba828801f0ca`；GitHub CI `35454631025`（含 Docker 集成测试）、Security Scan `35454631069`、Aivoza Image `35455222658` 均成功且源码一致。本地后端完整单元测试、前端 2454 测试、lint/构建及严格契约通过。
- 镜像 `ghcr.io/aboutnb/aivoza-sub2api:sha-acb2633ad064`，生产固定 `sha256:e50e929269dbadf33da95868c790cb76b243c691f9484cbc3ac35c47f66c1b84`；已核验 amd64 和完整源码标签。
- Termius prepare/promote 蓝绿发布完成，当前 flowai-app 位于回环端口 3007；上一版 `flowai-app-rollback-e11335eb47f2` 保留在 3006。数据库、Redis、GM、Mihomo、Caddy 启动时间未变化。
- 两个公网域名均返回 0.2.7，切换期间 60 次健康检查全部 200；主站登录 200、两个域名未认证用户接口均 401。us.aivoza.com 原配置仅提供 API，登录页 404 为既有预期。启动日志未匹配到 panic/fatal、迁移失败或校验和错误；未执行真实支付或付费模型请求。
- 发布前备份 `/root/flowai/backups/aivoza-v027-20260920`：PostgreSQL custom dump 446 MB（TOC 校验通过）、应用/Mihomo 数据、Redis RDB、配置及旧容器元数据。本次无 SQL 迁移变化。回滚状态 `state/aivoza-v027-acb2633ad064.json` 含敏感配置，不公开输出。
- 确认更早的 4263d8d81dca 容器无入站 HTTP 连接后优雅停止并移除；确认所有容器均无引用后删除 ac1658681f50 历史应用镜像。仅保留当前及上一版，不清理备份或数据卷。

### 2026-09-20 v0.2.7 发布候选

- 合并已审上游 `1a9d49e16f7a22c432b428fce4af8d731f1fa364`，包括 v0.2.7 标签及其后的版本号同步提交；无 SQL 迁移变化。
- 新增 Seedance Ark 视频适配和插件宿主能力，吸收协议兼容修复；未安装或启用额外插件。
- 两处冲突：媒体调度保留本分支四返回值接口并采用上游平台参数；顶部模型广场保留 Aivoza 配色，吸收移动端入口及可访问性标签。
- 保留优先级 1 最高、-1 并发立即拒绝、GM/EasyPay、充值赠送、签到和邮件防重、既有迁移校验和及已发布界面修复。
- 本地前端 337 文件 / 2454 测试、lint、类型检查及生产构建通过。本机 Docker daemon 不可用，集成测试以 GitHub CI 为发布门禁；镜像构建和生产验证尚待完成。

### 2026-09-18 23 服务器发布完成

- 已发布源码 `a66b14764ca4dcc796700cb7c5ca7ae008d7532b`，版本保持 0.2.5；包含本次界面修复及已审上游 efe9aab1e 增量。
- GitHub CI `35251518130`（含单元、集成、lint、前端完整测试/构建及严格契约）、Security Scan `35251518007`、Aivoza Image `35252637169` 均成功且 SHA 一致。
- 镜像 `ghcr.io/aboutnb/aivoza-sub2api:sha-a66b14764ca4`；生产固定 digest `sha256:748d3873238d0057055ef5e2e132da6d40c921e7a8b6bb9ef1ee1b79b2881187`，amd64 和源码标签核验一致。
- Termius 蓝绿 prepare/promote 完成，新 flowai-app 在回环端口 3006；上一版 flowai-app-rollback-4263d8d81dca 在 3005，保留 9109c663901d 对应镜像。Caddy 两个应用上游均指向 aivoza-a66b14764ca4:8080，依赖服务启动时间未变化。
- 切换期间 aivoza.com 与 us.aivoza.com 共 60 次健康探测全部 200；登录页 200、未认证 /api/v1/auth/me 为 401，公网主 JS 为 index-BcmwBKda.js，与本次构建一致。新旧应用健康，启动日志未见迁移/校验和/致命错误。本次无 SQL 迁移，未执行真实支付或付费模型请求。
- 备份 `/root/flowai/backups/aivoza-20260918`：PostgreSQL custom dump 442 MB 且 TOC 可读取，应用/Mihomo 数据、Redis RDB、.env、Caddyfile 和旧容器元数据。回滚状态 `/root/flowai/deploy/state/aivoza-a66b14764ca4.json` 含敏感配置，不公开输出。
- 已确认更早回滚容器 0708e8bab0dc 无入站 HTTP 连接，优雅停止并移除；核对所有容器无引用后删除 c4f2525fa369 历史镜像。仅保留当前及上一版，不动数据卷、备份或依赖服务。

### 2026-09-18 界面修复与上游增量发布候选

- 本地界面修复提交 `81ecaccffffe8ed38902a0271310cf15e6497253`：签到验证码铺满、统一开关、紧凑模型行及 API 端点；保持 0.2.5。
- 审阅并合并上游 `efe9aab1e4ec89a42ba45e8dac20e882c5409a6a`，合并提交 `8763b72af0a325f17f2656429ced6b60370118e9`。包含暂停账号 OAuth 刷新、分组用量查询、协议兼容、兑换分页及界面错误修复，无新增或修改 SQL 迁移。
- 冲突处理：BaseDialog 保留 Vue UID、弹窗堆叠和 i18n；充值金额测试同时保留赠送角标及上游非法输入回退；监控测试保留 PROVIDERS.length；订单页保留 Aivoza 布局与发票，仅同步筛选重置页码。
- 自动合并核对：模型输入紧凑样式与空输入 Tab 导航均保留；注册优惠码初始化不改风险授权；OAuth 刷新移除暂停过滤不改变账号调度优先级；GM、充值赠送、-1 并发、签到结算、邮件防重和既有迁移未改动。
- 合并前完整前端 325 文件 / 2387 测试、lint、类型检查及生产构建通过；合并后的完整验证及 GitHub 镜像为发布前门禁，不以候选记录代替生产完成证据。
- 合并后完整前端 337 文件 / 2452 测试通过，lint、类型检查与生产构建通过。新增上游测试已适配现有 i18n、跳转按钮与分页响应；本机 Docker daemon 不可用，集成测试必须由 GitHub CI 的 Docker 环境验证通过才允许发布。

> 2026-09-11 主线迁移：用户已授权以 `main` 为 Aivoza/Aivoza 唯一正式主线。
> `upstream/main` 保留上游身份；旧 `sub2api-flowai` 与主题分支作为历史归档。
> GitHub 测试通过后构建 `ghcr.io/aboutnb/aivoza-sub2api:sha-<sha12>`，生产固定 digest。
> 本次要求不停机：新旧容器并存、健康验证、代理热切换、旧连接排空；不得直接执行旧的重建发布脚本。
> 下文历史快照中的分支和旧镜像仅用于追溯，不再授权旧分支发布。


> 适用分支：`main`
>
> 这不是上游项目的 release note，而是 Aivoza 分支的业务上下文和所有权记录。
> 上游合并、功能调整和正式发布都必须以本台账与
> [AIVOZA_BRANCH_CONTRACT.md](./AIVOZA_BRANCH_CONTRACT.md) 为准。

## 1. 台账目的

### 2026-09-18 控件与模型密度修复（已发布）

- 创建及编辑账号的“临时不可调度”统一复用创建分组使用的公共 Toggle，保持原有布尔值绑定，不修改调度逻辑。
- ModelWhitelistSelector 已选模型行高在桌面收紧至 28px，下拉选择项同步收紧；删除按钮保留可访问名称，触屏点击区域至少 44px，长模型名可悬浮查看。
- 渠道 ModelTagInput 空输入框默认 44px，与标准 Select 等高，不再叠加全局输入最小高度和容器内边距；模型标签紧凑展示，回车添加、删除、粘贴去重逻辑不变。
- EndpointPopover 在桌面把端点名称、地址、复制和测速放在同一行，说明保留在下一行；窄屏换行，不改变端点配置及复制、测速行为。
- 受保护路径：frontend/src/components/account/{CreateAccountModal,EditAccountModal,ModelWhitelistSelector}.vue、frontend/src/components/admin/channel/ModelTagInput.vue、frontend/src/components/keys/EndpointPopover.vue。
- 验证：7 个相关 Vitest 文件共 121 项通过，包含新 ModelTagInput 测试、账号创建编辑及主题契约；ESLint 和 vue-tsc 通过。Playwright 使用真实组件核对 320/375/768/1440/2560px 无横向溢出、模型行高 28px、渠道空输入框 44px、开关状态切换。无后端、支付、迁移或服务器变更。

### 2026-09-17 签到验证码横向自适应（已于 2026-09-18 发布）

- 顶部快捷普通签到由 compact 改为 flexible，与签到页面及幸运签到保持一致。
- 共享确认弹窗移除验证码区域的 300px 最大宽度，默认铺满内容区；小于 Cloudflare 300px 最小宽度时按可用宽度等比例缩放，窗口变化无需重建验证组件或清空 token。
- 受保护路径：frontend/src/components/checkin/CheckinShortcut.vue、frontend/src/components/checkin/LuckyCheckinConfirmDialog.vue。仅调整呈现，不涉及签到结算、验证回调、接口或数据库迁移。
- 验证：4 个相关 Vitest 文件共 29 项通过，修改文件 ESLint、vue-tsc 通过；Playwright 使用模拟 Cloudflare 最小宽度的 iframe，在 280/320/375/445/768/1440/2560px 窗口下验证组件与内容区等宽且无横向溢出。未执行真实验证码或签到请求。

### 2026-09-17 固定 main 流程与历史版本保留

- 用户确认：普通修改、修复、上游同步及发布直接复用 main 和已有工作区，不再每次创建分支。
- 分支删除必须先查职责、独有提交、PR 与本地工作区，提交清单并取得用户确认。本次 6 个临时分支均已完整进入 main，无独有提交、无待合并 PR；本地工作区不删除。
- 本次经用户确认后已清理以下 6 个远端分支，删除时核对了完整 SHA 并使用原子推送和引用保护。其提交仍在 main 历史中，可据记录恢复引用；`sub2api-flowai` 和 `sub2api-flowai-theme` 暂留历史参照。

| 分支 | 最后提交 | 已完成职责 |
| --- | --- | --- |
| feature/aivoza-theme | 8d9dac698 | 主题整合、蓝绿部署与并发保护 |
| migrate/aivoza-main | 908e9424a | 主线迁移与 GitHub 镜像门禁 |
| fix/aivoza-controls-release | 76f3f2594 | 控件布局、筛选、客服入口 |
| fix/registration-protection-release | f391efeed | 注册保护及来源配额 |
| fix/support-contacts-release | b14afc5af | 客服配置整合发布 |
| sync/upstream-v0.2.5 | 9109c6639 | 已上线 v0.2.5 的上游同步 |

- 固定顺序：更新 origin/main、拉取上游、审阅差异和迁移、在 main 合并明确 SHA、登记台账、测试、推送 main、等待同 SHA 的 CI/安全/镜像、Termius 蓝绿发布。
- CI 失败先诊断再重跑工作流，不用空提交反复触发；纯文档维护不重新替换健康生产应用。
- 23 只保留当前应用与上一个回滚版本。更早的应用容器排空后优雅停止并移除，再清理无任何容器引用的旧应用镜像；不删除数据卷、备份或依赖服务。
- 已移除 4 个历史回滚容器：81b5412354e0、14da6bdbec46、0f4b25bca7fe、36ad45263a8e；逐个检查入站 HTTP 连接为 0，使用无限等待的优雅停止，再无强制、无卷删除地移除容器。
- 已清理 31 个无任何运行或停止容器引用的旧应用镜像，包括旧 sub2api-flowai 的 0.1.178 USDT 镜像。当前 ac1658681f50 和上一版 c4f2525fa369 镜像保留。
- Docker 镜像占用从 13.28 GB 降至 3.458 GB，减少约 9.822 GB；卷和构建缓存未清理。清理后仅有当前及上一版两个应用容器，两者健康，aivoza.com 与 us.aivoza.com 的 /health 均为 200，依赖服务未重启。
- 清理前发现 guardian 仍以 http://sub2api:8080 连接最早的历史容器。已在线备份其 SQLite 到 /root/flowai/backups/guardian-before-retention-20260917.sqlite，仅把持久连接地址热更新为 https://aivoza.com；密钥和自动调度关闭状态保持不变，guardian 未重启，旧连接排空后才移除旧应用。
- guardian 原有管理密钥在旧应用、新应用和正式域名均返回 401；这是清理前已存在的认证异常，本次未更换凭据。主站健康检查、当前及上一版应用健康检查通过。

### 2026-09-17 v0.2.5 已完成发布

- 已发布源码 `9109c663901dd50be6c6cf4d1e0431b7fd8df691`，应用版本 `0.2.5`。
- GitHub CI #152、Security Scan #162、Aivoza Image #112 均成功。
- 镜像 `ghcr.io/aboutnb/aivoza-sub2api:sha-9109c663901d`；生产固定 digest `sha256:ac1658681f50ff93d3b7ef1572899eec87d11d98ecc9919eb8a66f12b957a685`。
- 23 上新容器为 flowai-app，回环端口 3005；上一个版本为 flowai-app-rollback-0708e8bab0dc，端口 3004。下次发布重新检查端口，不照搬本次值。
- 回滚状态 `/root/flowai/deploy/state/aivoza-v025-9109c663901d.json`；数据与配置备份 `/root/flowai/backups/aivoza-v025-9109c663901d`。
- 两条上游 238 迁移执行成功，既有注册保护迁移保留；新旧应用健康，依赖启动时间未变化。
- aivoza.com 和 us.aivoza.com 均返回 0.2.5，切换期间共 60 次健康探测全部 200；登录页 200，未认证用户接口 401。未执行真实付费请求或支付交易。

### 2026-09-16 上游 v0.2.5 同步候选

从 Aivoza `main` 基线 `a92d3fc2eb129ad652c876d48f2486fb2fa897b9` 合并
`upstream/main` `881f3202694c6bc932446931a30c27d9675178b9`（tag `v0.2.5`
为 `86f93c28e`，主线另有 VERSION 同步）。逐块解决 51 个冲突文件，吸收
OpenCode Zen/GO、订阅与密钥批量操作、站点计费模式、精度和 WebSocket 修复；
保留 Aivoza 主题及 i18n、账号优先级 1 最高、-1 并发拒绝、GM/EasyPay、充值
赠送、智能路由、签到与邮件防重、注册防护、订阅有效期设置及滚动部署契约。
两条上游 238 迁移与既有 `238_registration_protection.sql` 以完整文件名共存；
清理空限额行前需确认生产行数并备份。验证为完整前后端测试、lint、类型检查、
生产构建、严格分支契约、GitHub CI/安全扫描及候选镜像健康检查；正式切换前
老容器保持服务。

### 2026-09-12 客服联系方式发布

客服配置沿用 contact_info 字段，支持版本化多项名称、标签、图标、账号和链接；兼容旧纯文本配置。顶部、个人资料和兑换页统一展示，链接仅接受 http/https/mailto/tel。保留注册防护及原有后台配置，版本保持 0.2.4，无数据库迁移。验证使用客服解析与编辑器测试、主题覆盖、完整前端检查和 GitHub CI。

### 2026-09-12 注册防护发布

新增注册来源成功配额、验证失败封禁、风险账号审核与后台注册防护页面。默认开启，24 小时同 IP 成功上限 10、同 IP/UA 上限 2；成功计数与用户创建同事务提交。保留风险授权前并发 -1、现有验证码和请求限流，邮件及 OAuth 注册入口统一核验。受保护路径为 registration_protection、registration_source_quota、auth_registration、signup_risk 及对应前端 API/页面和中英文 locale。238 迁移仅新增表和索引，旧镜像可共存，不回退删除表。验证覆盖原子配额集成测试、注册/验证码/封禁单测、前端测试、类型检查及 CI。

Aivoza 分支长期保留了一组与上游 `main` 不同的产品功能、调度语义、部署方式和
数据迁移。单纯执行 `git merge upstream/main` 或按文件选择一方，可能会出现以下
问题：

- 上游同名文件覆盖 Aivoza 的业务逻辑或 i18n key；
- 账号优先级方向被改回数值越大优先；
- 已执行迁移被重写，触发生产 checksum 错误；
- 邮件、支付或签到状态被当作普通重试而重复发送/重复结算；
- 只更新应用镜像，遗漏 Mihomo、Caddy、locale 或持久化配置；
- 服务器重新构建导致发布窗口不可控。

因此每次合并上游或发布前，按以下顺序执行：

1. 记录当前分支、HEAD、上游引用、应用版本和工作树状态。
2. 查看 `git diff upstream/main...HEAD`、上游新增迁移和本台账的受保护路径。
3. 对每个冲突按“上游新增行为 / Aivoza 保留行为 / 有意改变的契约”分类，禁止整树覆盖。
4. 如果语义发生变化，先更新契约、测试和本台账，再合并代码或生成发布镜像。
5. 执行 `make check-aivoza-contract` 和发布清单中的目标测试；证据写入发布记录。

自动检查会核对本台账中的提交索引。提交信息带 `[flowai-governance]` 的文档维护提交
可以不重复登记，但该提交只能修改 Aivoza 治理文档、部署说明、检查脚本、Makefile、
`.gitignore` 和对应工作流；任何代码、迁移或合并提交都必须在后续发布前补入索引。提交
索引和迁移索引之间的 HTML 标记是机器检查边界，不要删除、改名或把其他说明放进标记区。

## 1.1 每次上游合并的固定流程

1. 复用已有 main 工作区，先 fetch origin 并快进同步 origin/main。`git fetch upstream main` 后，记录 `upstream/main` 的完整 hash，然后执行 `make review-aivoza-upstream`。若有待合入提交，必须先完成人工
   核对，再用 `AIVOZA_UPSTREAM_REVIEW_ACK=<完整 hash>` 重跑并取得通过结果。
2. 合并前查看 `git diff --name-status upstream/main...HEAD`，并单独查看上游新增迁移、
   调度代码、i18n 聚合入口、部署 compose 和锁文件。
3. 在 main 使用 `git merge --no-ff <已审上游完整SHA>`，并更新 `.github/aivoza-upstream-ref`。冲突时按第 6 节矩阵逐项解决，禁止用
   上游文件整文件覆盖 Aivoza 实现。
4. 合并完成后，把合并提交 hash、每个冲突区域的保留结论和验证方式写入本台账；新增
   功能提交同时登记行为、受保护路径、测试和迁移影响。
5. 先运行 `make check-aivoza-contract`，再运行目标测试；发布候选最后运行
   `make check-aivoza-contract-strict`。任一门禁失败都不能生成发布镜像或切换生产流量；允许只读核对生产状态。

未来新增功能条目至少包含以下信息：

```text
提交 hash / 日期：
功能和用户可见行为：
必须保留的实现路径与 i18n key：
数据库迁移及是否可回滚：
正向测试、回归测试和未验证项：
与上游同名文件的冲突处理：
```

## 1.2 Aivoza 主线迁移（2026-09-11）

- 用户授权正式主线迁移到 main；旧分支归档，未重写其历史。
- 上游锁定 `98d86915becae9fe9491a91ffc6defd5235c8d2b`，版本 0.2.4；已审新增生图修复和版本同步，无新增上游迁移。
- CI 对 main 和候选 PR 做语义契约、完整前端、后端单元/集成、lint；同 SHA 的 CI 和 Security Scan 成功后才能构建 `ghcr.io/aboutnb/aivoza-sub2api:sha-<sha12>`。
- CI 使用 `.github/aivoza-upstream-ref` 固定已审上游，避免排队期间上游移动导致不可复现；下次同步 PR 必须更新该引用。
- GitHub PR 的最终 merge commit 只有在第一父提交已包含于第二父提交、文件树与第二父提交完全相同且来自本仓库命名候选分支时，才继承候选的台账；有冲突或树变化的合并仍必须显式登记。
- 旧 Release 不再在 fork 回写默认分支；不发布上游的通用二进制替换自定义版。
- 本次尚未切换生产；需完成主题 PR、镜像构建、迁移演练、灰度健康与代理热切换。

## 1.3 主题整合和连续服务发布（2026-09-11）

- 保留 `79c83f43d` 全部主题历史；424 文件改动含首页/图表/明暗模式、无障碍控件、订阅策略与单独 SQL 迁移，未将其误当作纯 CSS。
- 12 文件冲突按功能解决：`setting_public.go` 同时保留排名隐私与订阅设置；`GroupsView` 使用新 modelAllowlist 和 Toggle；登录受公开设置守卫；充值说明保留已净化 Markdown；MiniMax 平台分支与监控缺失值语义保留。
- 后端订阅策略在开关开启时与旧版本一致；默认 true。关闭后仅取消有效期判断，不能绕过 suspended/expired 状态或日周月额度；新旧应用并存期间不得切换此设置。
- 本地完整前端 304 文件/2179 测试通过；lint、类型、生产构建通过；后端 unit/integration 通过；新增滚动并发保护测试通过。GitHub 对最终提交仍需重新验证。
- `deploy/Dockerfile` 已补充主题首页资源；生产不使用本地构建镜像。
- `deploy/deploy-aivoza-bluegreen.py` 只接受 `ghcr.io/aboutnb/aivoza-sub2api@sha256:<digest>`。prepare 不改活动路由，promote 校验前置状态并热加载 Caddy，旧容器保持运行；依赖容器不重建。旧的 force-recreate 脚本不适用于本次连续服务发布。

## 1.4 控件和筛选布局修复（2026-09-11）

- `6c56e55eaffb7ebabcc6ba5c40bcdcfbe3e4a6cf` 发布现有本地前端修复；应用版本保持 0.2.4，无后端改动和数据库迁移。
- 筛选条件使用响应式网格，操作按钮独立排列；图表切换和 API key 开关使用统一控件，保留原事件和数据语义。
- DateRangePicker 弹层挂载到 body，按视口定位，保留 Escape、Tab 和关闭后焦点恢复；相关交互回归测试必须通过。
- 顶部社群入口保留在常用操作区，客服入口读取既有 contactInfo，通过弹窗展示和复制；兑换页面去除硬编码联系地址。
- 控件边框、桌面密度和键盘焦点统一；触摸按钮保持独立尺寸规则。必须保留 design-system/aivoza 文档及主题、日期和社群回归测试。
- 验证：完整前端 Vitest、lint、typecheck、生产构建和严格分支契约；正式镜像由 main 的 GitHub CI 与 Security Scan 成功后构建。

## 2. 最近一次生产发布快照

| 项目 | 值 |
| --- | --- |
| 开发及发布分支 | main |
| 核对日期 | 2026-09-21（Asia/Shanghai） |
| 已发布提交 | 5d6884aa6f7fa7268909ee0f99253d71d8a2b5ce |
| 已审上游基线 | 1a9d49e16f7a22c432b428fce4af8d731f1fa364 |
| 应用版本 | 0.2.7 |
| 发布镜像 | ghcr.io/aboutnb/aivoza-sub2api:sha-5d6884aa6f7f，部署固定 digest |
| 目标与保留规则 | 23 蓝绿部署，仅当前版本及上一个回滚版本 |

以下 0.2.3 表格及后续旧发布记录保留用于历史追溯，不能用作当前发布指令。

### 2.0 2026-09-09 历史快照

| 项目 | 值 |
| --- | --- |
| 发布分支 | `sub2api-flowai` |
| 本次核对日期 | 2026-09-09（Asia/Shanghai） |
| 业务代码基线 HEAD（本次上游合并前） | `04661fec1888ebdf93ab18d2736f9ab3329687b0` |
| 本次核对 HEAD（上游合并后） | `76b125bb16a5e5baf72e384f9372f0430e2d7f25` |
| Aivoza 0.2.3 版本提交 | `04661fec1888ebdf93ab18d2736f9ab3329687b0` |
| 最后已审并合入的上游基线 | `upstream/main` = `270eac6973049fe1b50eb75560a74a029e82884c`（0.2.3） |
| 上游合并提交 | `fa931c3458f91bb8cdc865d0ed77f791d22d34cf` |
| 应用版本 | `0.2.3` |
| 相对上游的非合并提交 | 当前业务修复提交后 114 个，其中 17 个治理提交按受限规则动态豁免 |
| 相对上游的文件差异 | 业务修复提交后 502 个文件，约 55002 行新增、1984 行删除 |
| 发布镜像 | `ghcr.io/aboutnb/sub2api:sub2api-flowai-<sha12>` |
| 生产发布目标 | 23 服务器，使用预构建镜像 |

快照值会变化，当前行为契约不会因上游版本号变化而自动变化。下一次发布必须重新
记录 HEAD、上游基线、版本、镜像 digest 和实际验收结果。

### 2.1 Aivoza 0.2.3 上游合并记录（已完成）

2026-09-09，GitHub API 确认 `upstream/main` 已更新到
`270eac6973049fe1b50eb75560a74a029e82884c`，已通过 SSH over 443 抓取并完成预审。
上游相对合并基点新增 260 个提交，已由明确的非快进合并提交
`fa931c3458f91bb8cdc865d0ed77f791d22d34cf` 合入；本地 `main` 未修改。

- 版本提交 `04661fec1` 已将 `backend/cmd/server/VERSION` 更新为 0.2.3；合并时必须保留
  上游同一版本的状态，不能用本地版本提交跳过上游代码审阅。
- 合并保留账号 priority、并发、GM/EasyPay、充值赠送、签到、邮件、i18n 与部署边界；
  账号优先级仍为 1 最高、数值越小越优先。
- 上游新增迁移按完整文件名保留：232/233 upstream request id、234 reasoning multiplier、
  234 Codex manifest、235/236 model allowlist、237 MiniMax platform；与 Aivoza 同编号
  迁移并存，未编辑已执行迁移。
- 冲突处理：网关路由、上游错误归因、WebSocket 失败事件、设置公开字段、wire 注入、支付
  页面和账号创建请求头均按功能块合并；旧 `ModelsListConfig` 已适配为上游
  `GroupModelAllowlist`，没有恢复已删除的旧 schema。
- 验证：后端 handler/server/service/cmd 测试通过；前端 Turnstile 与 PaymentView 25 项测试
  通过；完整契约、全量测试和 GitHub Actions 仍是发布前置门禁。
- 合并后的兼容提交 `af997094b` 仅调整上游路由测试断言、补齐 Pinia/API mock 夹具，以及补充
  英文账号管理表单/筛选 i18n key；不改变运行时调度、支付、并发或迁移语义。后端 `go test ./...`
  通过；前端 286 个测试文件、2091 项测试通过，`lint:check`、`typecheck` 和生产构建通过。
- 后续兼容提交 `76b125bb1` 仅补齐上游新增 `AdminService` 接口、`NewAdminService` 和
  `NewProxyHandler` 参数对应的单元测试夹具；`backend make test-unit` 已通过，不改变运行时行为。
- 仍只允许使用 GitHub Actions 为 `sub2api-flowai-<sha12>` 生成的不可变 GHCR 镜像；23
  服务器仅重建 `flowai-app`，不重建任何依赖服务。

### 2.2 本次上游合并审阅（已完成）

2026-09-02 刷新并审阅 `upstream/main` 完整提交
`5097b31457e6dc9f49e5f5c9c72b925ce79543b3`（0.2.0）。本次上游相对上一已审基线
`0d27f45ead1b58908548ec21afd923ecaf7339bc` 共新增 53 个提交，以
`88ad9b765e9a3fbeb7ea3265c9ef1f2874d4c037` 合并进入 `sub2api-flowai`。

- 上游的 53 个提交已完整进入一个明确的合并提交；本地 `main` 未修改。上游相对该基线实际
  变更 125 个文件（新增 4008 行、删除 433 行），没有 incoming 删除。新增的 4 个 SQL
  文件使用独立完整文件名保留，与 Aivoza 的 `232_checkin_turnstile.sql` 不冲突：
  `232_channel_cache_write_1h_pricing.sql`、`232_group_force_openai_fast.sql`、
  `232_group_reasoning_effort_over_limit.sql` 和 `233_group_free_openai_fast.sql`。
- 上游 0.2.0 的分组模型定价、按模型推理强度策略、OpenAI Fast/free Fast 控制、缓存定价、
  API key 缓存身份、WebSocket/Responses 转发和模型映射修复已合入；相关 Ent、handler、
  service、前端管理页和中英文 locale 均按 key/逻辑块合并。
- 合并没有文本冲突，也没有使用上游整树覆盖。重叠路径（Ent group、网关、DTO、迁移测试、
  dashboard/overview locale 等）已逐项核对；`deploy/README.md` 同时保留 Aivoza 预构建镜像/
  固定数据目录说明和上游数据库启动恢复说明。
- 提交 `213b3fcf7` 的签到 Turnstile、硬性批量防护和未活跃用户召回广播，以及
  `4dc03354a` 的普通/幸运签到确认弹窗校验，均在合并前独立提交并登记；邮件
  `sent`/`sending` 防重、签到幂等和迁移 checksum 约束没有改变。
- 账号调度仍为 priority 升序，即 1 最高优先级；`-1` 并发拒绝、风险注册、GM/EasyPay、
  充值赠送、签到、邮件、i18n 和独立部署边界未被上游覆盖。
- 本次发布候选提交 `beed8a2f4` 增加 API key 智能路由和渠道监控 V3 展示层；该提交未改变
  账号优先级、用户并发、支付结算或历史邮件/签到状态机。

合并前预审确认命令：

```bash
AIVOZA_UPSTREAM_REVIEW_ACK=5097b31457e6dc9f49e5f5c9c72b925ce79543b3 \
  make review-aivoza-upstream
```

确认值必须与当时的 `upstream/main` 完整 hash 一致；上游再次变化时必须重新审阅，不能
复用旧确认值。

## 3. 当前行为总表

代码口径：本站主线 `695efa98a` 合入上游 v0.2.32，已审基线为
`.github/aivoza-upstream-ref` 中的 `998890b2d8841464191cea06a297b27d39adb2f6`。
整合提交见合并台账。本表描述代码和兼容约定，不等同于生产部署或外部服务验收状态。

分类口径：括号标注区分上游既有基础上的行为改写、本站新增/扩展、外部项目二次集成、
展示层适配、可选运行时和已退役模块。未修改的上游通用能力、生成代码、锁文件和纯素材
不会在表中逐项伪装成独立业务定制；表内代码入口按功能主链列示，不是完整文件 diff 清单。

| 功能域 | 当前代码行为与边界 | 主要实现入口 | 回归入口 / 验收边界 |
| --- | --- | --- | --- |
| 账号调度（行为改写） | `priority=1` 最高、数值越小越先；同优先级才按调度器策略比较负载、LRU、OAuth 等。账号优先级与账号组成员优先级是不同字段 | `backend/internal/service/{gateway_scheduling,openai_account_scheduler,openai_gateway_scheduling,gemini_messages_compat_service}.go`、`backend/internal/repository/account_repo.go` | `gateway_account_selection_test.go`、`scheduler_layered_filter_test.go`、OpenAI scheduler 测试、`account_repo_sort_integration_test.go` |
| 并发与注册准入（安全扩展） | 并发 `-1` 立即拒绝且不触碰用户 Redis 槽位，`0` 不限，正数为上限；风险注册在一次性授权成功前保持余额 0/并发 -1。注册 challenge、邮箱策略、IP 封禁和 Turnstile 按各自开关/许可工作 | `backend/internal/service/concurrency_service.go`、`signup_risk_context.go`、`signup_risk_grant_repo.go`、认证 handlers/middleware | `concurrency_service_test.go`、`signup_risk_grant_test.go`、auth/Turnstile tests |
| API Key 路由与保护（新增/兼容） | 多分组智能路由默认关闭；开启后候选组最多 20 个且平台/计费类型一致。Key 创建仍兼容单分组；服务端封存密文需密码/TOTP 二次验证，轮换/删除清理旧封存；不是浏览器端加密备份 | `backend/internal/service/smart_route.go`、`backend/internal/server/middleware/smart_route_resolver.go`、`backend/internal/service/api_key_service.go`、`backend/internal/handler/api_key_handler.go`、`frontend/src/views/user/KeysView.vue` | `backend/internal/service/smart_route_test.go`、`backend/internal/server/middleware/smart_route_resolver_test.go`、`backend/internal/handler/api_key_seal_test.go`、`frontend/src/views/user/__tests__/KeysView.spec.ts` |
| Gateway 安全与观测（行为增强） | 低流保护按用户+分组隔离，只在冷却期拒绝符合低流阈值的请求并返回协议错误/Retry-After；可信安全拒答按单独规则计费且默认免费，不把普通鉴权、限流和上游错误当拒答。400/409 历史恢复须在发送前校验，已发送且结果不确定时不跨账号重放；账号异常要有足够有效样本 | `backend/internal/service/group_anti_distillation.go`、`group_anti_distillation_request.go`、`openai_400_omit_history.go`、`openai_409_omit_history.go`、`provider_refusal.go`、`account_performance.go`、`upstream_error_sanitize.go` | `group_anti_distillation_request_test.go`、`provider_refusal_test.go`、400/409 recovery tests、`account_performance_test.go` 与 scheduler integration、`upstream_error_sanitize_test.go`；受控上游测试不等于真实 provider acceptance |
| 模型目录与渠道计费（上游基础+本站改造） | 保留渠道管理和模型广场；分组/渠道价卡、单位、上下文档位、分时时段及倍率用于展示/结算，不能混成一个默认价。DeepSeek 工具、视频和国内模型映射各走明确的计费语义 | `backend/internal/handler/model_plaza_handler.go`、`backend/internal/service/model_plaza_service.go`、`gateway_request_pricing.go`、`gateway_usage_billing.go`、`backend/internal/repository/channel_repo_pricing.go`、`frontend/src/views/ModelPlazaView.vue` | `model_plaza_service_test.go`、`deepseek_pricing_test.go`、`channel_repo_pricing_time_test.go`、工具/视频计费及 PostgreSQL round-trip tests；规则见 `CHANNEL_PLAZA_UPSTREAM_RESTORE_20261204.md` |
| 支付、发票与赠金（新增/替换/退役） | GM 作为独立服务经通用 EasyPay 接入；USDT 最低充值默认 50、GM 精确匹配；充值赠送订单创建时固化。XZNOAuth 发票有本地申请状态。BEpusdt 运行时已退役，旧迁移/历史数据仍保留 | `backend/internal/service/payment_config_service.go`、`payment_recharge_bonus.go`、`payment_config_limits.go`、`payment_order.go`、`invoice_service.go`、`backend/internal/payment/provider/easypay.go`、`frontend/src/views/user/PaymentView.vue` | `backend/internal/service/payment_usdt_minimum_test.go`、`payment_recharge_bonus_test.go`、provider tests、`invoice_service_test.go`；实际链上结算不由单测或 HTTP 200 证明 |
| 签到与站点奖励（新增） | 每用户/业务日一次；普通/幸运奖励、精度、配置版本和风控受事务/幂等约束。Turnstile 可选；硬性同源/指纹防刷不受可编辑风控关闭影响 | `backend/internal/service/checkin_service.go`、`backend/internal/repository/checkin_record_repo.go`、`checkin_abuse_guard.go`、`backend/internal/handler/checkin_handler.go`、`frontend/src/views/user/CheckinView.vue` | `backend/internal/service/checkin_service_test.go`、repository/security/handler/Turnstile tests |
| QQ 社区机器人（新增/二次集成） | 包含账号绑定、群策略、命令/公告、邀请与转移、活动/奖励/抽奖、审核及记录。QQ 签到/抽奖可显式选择站点规则，默认仍独立；QQ 与站点结算共享时必须保留幂等和所有权 | `backend/internal/qqbot/`、`backend/internal/handler/qq_community_handler.go`、`frontend/src/views/admin/QQBotView.vue`、`frontend/src/components/admin/qqbot/` | QQ unit/real-PostgreSQL suites；外部群消息、授权回调等范围见 `QQBOT_OPERATIONS_INTEGRATION_AUDIT.md`，不得由自动化测试代替 |
| 公告、工单与邮件广播（新增） | 站内公告按受众/时间控制；发 QQ 需管理员明确选群和确认。工单覆盖用户/管理员处理与提醒。邮件广播固定收件人/模板快照，`pending -> sending -> sent/failed`，不自动重发不确定结果 | `backend/internal/service/announcement_service.go`、`support_ticket.go`、`email_broadcast_service.go`、`backend/internal/handler/admin/announcement_handler.go`、`support_ticket_handler.go`、`frontend/src/views/admin/AnnouncementsView.vue`、`SupportTicketsView.vue`、`TicketsView.vue` | `announcement_service_test.go`、`support_ticket_test.go`、`email_broadcast_service_test.go` 和对应 repository/API tests；邮件 `sending` 和已发送记录不可为计数而重置 |
| Image Studio、Infinite Canvas 与视频（外部项目集成） | 两个创作应用由 Vue 同源宿主接入，使用用户授权的分组/凭证并保留任务归属；模型分组排序共享 `shared/creativeModels.ts`。视频 API 接入 Seedance/Ark 与 MiniMax-H3，任务按创建时分组和可信用量结算 | `backend/internal/server/routes/image_studio.go`、`infinite_canvas.go`、`backend/internal/handler/seedance.go`、`minimax_h3.go`、`backend/internal/service/seedance.go`、`minimax_h3.go`、`image-studio/src/`、`infinite-canvas/`、`shared/creativeModels.ts` | route/handler/service and embedded-app tests/builds；真实付费生成须单独验收 |
| 协议、区域计量与安全审计（可选运行时） | BPS/Excel 授权独立加密保存；Astra 有生产路由接线；Prism 无可信 usage 时收费请求发送前拒绝。区域计量只覆盖明确支持的有界文本 Responses HTTP/SSE/WS，未确认终态保留预留、不自动重放。安全提示词当前限于接入的 OpenAI OAuth 请求/响应，不代表所有平台均扫描 | `backend/internal/service/openai_excel_grant_admin.go`、`openai_excel_bps_model_access.go`、`openai_prism_browser.go`、`backend/internal/mihomo/astra.go`、`backend/internal/regional/ledger/`、`backend/internal/securityaudit/prompt_guard.go` | 11/30 审计仅是历史快照；真实上游/Prism/远端区域验收状态须看最新日期的发布记录，不由本地定向测试推断 |
| 渠道监控（展示层适配） | V3 是 V2 用户侧展示模式，后端聚合/权限不因 UI 改版放宽；`monitor_view=v2` 只回退显示 | `frontend/src/views/user/ChannelStatusV3View.vue`、`frontend/src/components/user/monitor/ChannelMonitorV3Card.vue`、`frontend/src/components/user/monitor/ChannelMonitorV3Timeline.vue` | `frontend/src/views/user/__tests__/ChannelStatusView.mode.spec.ts`、V3 组件与 `monitorFormat` tests |
| Project Mihomo（运行时集成） | 管理订阅/静态源、节点检测、过滤、listener 和账号代理池，状态持久化；它不是上游供应商账号授权的替代品 | `backend/internal/service/project_mihomo_service.go`、`backend/internal/handler/admin/project_mihomo.go`、`deploy/docker-compose.preview.yml` | `backend/internal/service/project_mihomo_service_test.go`、`backend/internal/handler/admin/project_mihomo_test.go`；发布不得覆盖 `/app/data/mihomo` |
| 导入与账号测试（管理流程定制） | 导入可指定分组/代理池且返回本次新账号；批量测试需用户显式开始，不能自动向上游发探测请求 | `backend/internal/handler/admin/account_data.go`、`frontend/src/components/admin/account/BatchAccountTestModal.vue` | `frontend/src/__tests__/integration/data-import.spec.ts`、`BatchAccountTestModal.spec.ts`、账号测试 locale tests |
| 品牌、设置与 i18n（主题/兼容改造） | Aivoza 品牌/主题/法律文档、站点开关和中英文 locale 是一条前后端配置链；订阅有效期开关缺省为 true，关闭也不复活已明确过期/停用订阅。中文/英文 key 需同步；上游同名文件按 key 合并，不整目录覆盖 | `backend/internal/service/setting_service.go`、`backend/migrations/235_subscription_expiration_enabled.sql`、`frontend/src/App.vue`、`frontend/src/composables/useThemeMode.ts`、`frontend/src/i18n/`、`aivoza-home-pixel.html` | locale compile/collision/default tests、settings/router/branding/subscription tests |
| 已退役模块 | 渠道运维、优先调度、利润运维专用页面/API/运行时已移除；基础账号调度、渠道/供应商接入、模型价卡和必要成本归属仍在。BEpusdt 专用运行时也已移除 | 退役记录见 `backend/migrations/428_retire_operations_modules.sql`、`430_retire_provider_profit_runtime.sql`、`backend/internal/service/payment_retired_provider_test.go` | 迁移升级/重复执行/共享数据保留与 retired-provider tests；旧 changelog 条目仅是历史，不代表当前入口存在 |
| 发布与部署 | 先由 GitHub 对同一 SHA 通过 CI/security，再构建不可变 GHCR 镜像；51 通过既有蓝绿 prepare/promote 切流，不在服务器构建、不清理数据卷 | `.github/workflows/preview-image.yml`、`deploy/deploy-aivoza-bluegreen.py` | contract/workflow/compose tests 和逐次发布证据；本表不表示本 SHA 已部署 |

## 4. 功能与提交台账

### 国内渠道映射模型按请求名计费

- 本站提交 `732c5a465`。仅限 DeepSeek 等国内平台专属分组：
  渠道模型映射负责上游路由，不覆盖用户侧请求模型定价；显式 requested/upstream/response
  来源及非国内分组规则保持原语义。
- 代码路径：`backend/internal/service/gateway_usage_billing.go`、
  `backend/internal/service/openai_gateway_usage.go`；回归用例位于
  `backend/internal/service/deepseek_pricing_test.go`。
- 上游重叠保护：合并上游 `0b162c6aa` 的粘性账号缓存计费修复时必须保留；两项行为正交，
  需验证返回到绑定账号时不强制缓存计费，国内渠道映射仍按请求模型定价。
- 验证：定向 `go test ./internal/service -run 'Test.*(Pricing|Billing|Usage|Channel)'`
  已通过；完整契约、回归测试和发布验证待上游冲突整合后重新执行。

### 4.1 账号调度优先级

- 最终规则是**账号优先级 1 最高，数值越小越优先**。当前实现同时覆盖普通 Gateway、分层
  调度、OpenAI 高级 scheduler、传统 OpenAI、Gemini、图片账号排序和数据库查询。
- `account_groups.priority ASC` 是分组成员顺序；`accounts.priority ASC` 是账号自身
  调度顺序。两者不能互换。
- 错误透传规则的 `priority` 仍是数值越小越先匹配，位于
  `backend/internal/service/error_passthrough_service.go`，不属于账号调度。
- 历史提交 `562193408` 曾把“1 最高”实现为升序；后续合并和修复恢复为 DESC，本次
  Aivoza 重新确认升序为当前契约。这个历史过程必须保留在上下文里，避免再次无审阅地
  接受上游方向。

受保护路径：

- `backend/internal/service/gateway_scheduling.go`
- `backend/internal/service/openai_account_scheduler.go`
- `backend/internal/service/openai_gateway_scheduling.go`
- `backend/internal/service/gemini_messages_compat_service.go`
- `backend/internal/service/batch_image_public.go`
- `backend/internal/repository/account_repo.go`
- `frontend/src/i18n/locales/zh/admin/accounts.ts`
- `frontend/src/i18n/locales/en/admin/accounts.ts`

### 4.2 并发与风险注册

- `-1` 是 deny-all：在服务层和 Gateway 等待队列入口立即返回，不调用用户 Redis
  槽位，也不增加等待计数。
- `0` 保持历史 unlimited 行为；正数继续走 Redis 槽位和原有等待策略。
- 默认设置、各注册来源默认值、管理员编辑和批量设置都必须拒绝或安全归一化小于
  `-1` 的值。
- 风险注册在服务端风险指纹授权完成前必须使用 `-1`。授权失败、存储不可用或重复
  领取时 fail closed；只有 `ClaimSignupGrant` 成功后才应用 `0` 或正数等实际配置。

### 4.3 Project Mihomo 与账号代理池

Aivoza 的 Mihomo 控制面不是单一订阅 URL：

- 支持多个订阅 URL、稳定 key/name、URL/后端/静态三种获取模式和兼容请求头；上游
  返回 403 时要记录来源拒绝，不能把问题误判成 YAML 解析错误。
- 支持节点名称筛选、区域、延迟测试、自动路由容差/间隔、多端口 listener，以及
  在更新配置时复用现有 listener/账号绑定，避免无意清空生产代理。
- 创建/导入账号可从 Project Mihomo 池分配端口；已有直接代理 OAuth 流程仍需明确
  区分，不能静默改成池代理。
- Linux compose 中应用通过 `mihomo-sub2api` 网络别名访问 controller，运行时状态
  位于 `/app/data/mihomo`。发布只替换应用镜像，不用空目录覆盖该状态。

### 4.4 账号导入与批量测试

- 导入流程支持分组和代理池选择，后端返回本次新建账号 ID；前端批量测试只预加载
  这些账号，不把历史账号混入。
- 批量测试 modal 的开始动作必须显式触发；进度、失败原因、SSE 状态码和按钮文案
  使用 i18n key，不能在英文界面回显中文硬编码。
- 上游改动 `AccountTestModal.vue`、导入 DTO 或 SSE 事件时，先核对这条链路的返回
  ID、选中集合和 locale，再解决冲突。

### 4.5 支付、发票和费用策略

- 人民币支付的充值手续费率、手续费是否计入余额、订阅购买是否收手续费是独立的
  管理配置；前端展示和后端结算必须使用同一快照。
- 余额充值赠送档位由 `RECHARGE_BONUS_TIERS` 配置，默认 50 赠 5%、100 赠 10%，空数组
  关闭。按充值本金达到的最高门槛计算，手续费不参与赠送；最终到账金额在创建订单时固化，
  前端角标和预览只展示后端公开的同一档位配置。
- XZNOAuth 发票流程保存本地 `invoice_applications` 状态，覆盖草稿、校验、税费、
  申请、取消和 PDF 下载；client secret 只能留在服务端。
- 2026-08-29 起，23 服务器停止生产 BEpusdt；Sub2API 中专用 quote/order/reconcile/webhook
  代码已移除，`206_add_usdt_payments.sql` 保持原样用于历史数据兼容，不代表生产入口仍启用。
- GM 是独立项目：使用 `gm-epusdt` 分支的不可变 GHCR 镜像，独立 Compose、容器、配置
  和数据目录；域名由 Caddy 直接代理到 GM，不在 BEpusdt 目录上改造。
- Sub2API 使用普通 EasyPay provider 实例接入 GM。USDT 自定义方式需要把前台方式映射为
  GM 可用 selector，例如 `usdt_trc20 -> usdt.tron`，并使用 EasyPay 回调
  `/api/v1/payment/webhook/easypay`。
- GM checkout 使用 `popup` 模式时，桌面端在支付按钮点击事件内预打开窗口，订单创建后
  导航到 GM checkout；父页面立即并持续轮询本地订单状态，只有验签回调完成服务端入账后
  才显示成功。移动端、二维码/路由方式和恢复流程不自动创建窗口。
- 功能变更（2026-08-30）：Sub2API 新增 `payment_usdt_min_amount` 管理配置，后端键
  `USDT_MIN_RECHARGE_AMOUNT` 默认 50，`0` 可关闭；method limits 与创建订单后端共同拦截。
  GM checkout 桌面弹窗宽度由 1250 缩为 625，高度保持 900。
- 2026-08-31 取消 GM 网络费/少到账处理：`gm-epusdt` 恢复原有精确金额匹配、最小精度
  递增和严格 `chain_tokens.min_amount` 判断，不保留 `system.usdt_underpayment_tolerance`。
- GM 的 `supported_assets` 为空时不得启用 Sub2API 支付方式。启用前必须同时验证钱包、
  RPC/监听、创建订单、回调、两端订单状态和链上证明；容器健康、页面打开或 HTTP 200
  不能单独证明链上结算。

### 4.6 签到和奖励

- 业务日期唯一性、事务账务、重复请求幂等、负余额保护、风控指纹和审计不可被关闭
  某个模式绕过。
- 普通签到与幸运签到的奖励方向、概率、倍率/固定金额、正向阶梯、两位小数结算和
  未充值用户折减是独立配置；未充值策略不应误伤幸运签到。
- 配置版本和管理员确认/并发更新检查必须保留；损坏配置、风控依赖不可用时 fail
  closed。
- 可编辑风控关闭时仍执行硬性批量保护：10 分钟同源最多 5 个用户、24 小时同指纹最多
  1 个用户；管理员配置只允许收紧窗口或人数，不能放宽到硬下限之外。
- `checkin_turnstile_enabled` 默认关闭。启用后，新签到结算必须提交并服务端验证 Turnstile
  token；密钥未配置或验证依赖异常时不结算。当天已完成的幂等请求不重复消费 token。

### 4.7 邮件广播和通知

- 任务创建时固定受众、变量和中英文模板快照；发送状态由数据库驱动。
- 领取必须使用行锁和 `SKIP LOCKED`，状态路径为 `pending -> sending -> sent/failed`。
  已发送记录不能重置成 `pending`。
- SMTP 已接受但客户端得到错误时结果不确定，不能自动重发；`sending` 残留需先查
  provider/SMTP 证据再人工处理。
- 通知邮件模板、维护公告、登录/注册邮件和公告弹窗均属于用户可见功能，不能只合并
  后端发送逻辑而丢掉模板或 locale。
- `system.reactivation` 召回模板使用独立中英文官方模板；`inactive` 受众以最后活跃、最后
  登录、创建时间的首个非空值计算未活跃天数。任务创建后仍使用固定收件人/模板快照，
  不允许因受众类型不同而重发 `sent` 或结果不确定的 `sending` 收件人。

### 4.8 注册、访问和上游错误安全

- 注册 challenge 绑定请求指纹、最短耗时、陷阱字段和一次性消费；邮箱域名/别名/一次性
  邮箱策略在注册和 OAuth 补全流程都生效。
- 已认证邮箱换绑不属于新账号注册：仍执行注册后缀白名单、精确地址/别名占用查重和事务
  原子守卫，允许已验证的自身新别名参与换绑，但不会放宽其他用户已占用的收件箱。
- 登录失败 IP（或 IP+UA）封禁使用独立 Redis counter 和管理页面；清理或改 key 时
  不能影响并发槽位。
- 公开访问 guard 只保护配置指定的公开 POST/API 场景；发布密钥不得写入日志或客户端
  错误。Cloudflare Turnstile/site protection 配置和 CORS 规则一起核对。
- 上游 URL、token、query secret 和内部地址在同步/流式/多平台错误中必须脱敏，但
  管理端诊断仍要保留足够的 upstream status、request id 和分类信息。

### 4.9 i18n、站点配置和品牌

- 真正的 locale 来源是 `frontend/src/i18n/locales/zh/`、`frontend/src/i18n/locales/en/`
  及其 `index.ts` 聚合入口；不要因上游同名文件变化删除整个目录或 Aivoza key。
- 中文和英文必须同时更新。账号管理文案写“1 为最高优先级，数值越小越优先使用”；错误透传
  namespace 才能写“小数值优先”。并发文案必须解释 `-1/0/正数`。
- 社区群名称/图标/链接、用户订阅页开关、购买订阅入口、充值费用策略和公开设置注入
  是一条完整 API/store/router/UI 链路，缺少任意一层都会导致刷新后回显错误。
- 主题初始化、主题切换、Aivoza logo/favicon、法律文档构建输入和公告弹窗属于品牌
  约定；Docker ignore 变更要确保法律文档和 locale 仍进入镜像。

### 4.10 API key 智能路由与渠道监控 V3

- API key 未配置智能路由时继续使用原有单分组路径；智能模式只有在
  `smart_routing_enabled=true` 时可创建或更新，设置默认值为 `false`，因此本次发布不会
  自动改变现有 key 的路由行为。
- 智能模式候选组最多 20 个，必须属于当前用户可用的活跃非 composite 分组，且平台和
  计费类型一致。支持 `auto`、`price`、`speed`、`success` 和 `custom` 策略；自定义权重
  必须为 0-100 且总和为 100。速率护栏拒绝无效或超限倍率，不能用猜测值绕过价格约束。
- 候选组会同时检查订阅额度、图片能力、账号可调度性和请求模型支持；没有可用候选时
  fail closed。历史图片任务/批量任务读取按用户与 API key 所有权及已记录分组解析，不能
  因智能路由配置删除或缓存失效而使历史结果不可读。
- 智能路由请求只覆盖已声明的文本、消息、Responses、聊天、嵌入、Gemini 内容和图片
  入口；视频、音频、实时、搜索及其他未支持端点必须返回协议兼容错误，不得静默改路由。
- 渠道监控 V3 只替换用户端展示层，复用现有 V2 API、权限裁剪、聚合器和 locale；V2 模式
  默认显示 V3，`?monitor_view=v2` 仅回退展示，不绕过后端模式守卫。V1 模式和 V2 后端
  数据管线保持不变。
- 本次新增迁移为 `234_api_key_smart_routing.sql`，只新增智能路由配置表、候选组表和
  默认关闭的设置；已执行迁移仍按 checksum 保护，回滚应用镜像不逆向删除数据。

### 4.11 构建与发布

- `.github/workflows/preview-image.yml` 只从通过同 SHA CI 和 Security Scan 的 main
  构建 linux/amd64 镜像 aivoza-sub2api:sha-<sha12>，服务器固定对应 digest。
- 23 服务器通过 `deploy/deploy-aivoza-bluegreen.py` prepare/promote 连续服务发布；
  PostgreSQL、Redis、Mihomo、GM、Caddy 和 /app/data 不得被重建、删除或重置。
- 验收后仅保留当前及上一个回滚版本，更早的容器排空后清理；旧应用镜像无引用才删除。
- 服务器不得作为正式发布构建机执行 `docker compose build`、`pnpm build` 或 `go build`。
  回滚只切换已验证的镜像 tag；数据库迁移不能用回滚镜像盲目逆向。

## 5. Aivoza 迁移台账

以下文件是当前分支相对上游新增、修改或必须保护的迁移。数字前缀可能与上游其他功能
重复，必须以完整文件名识别，不能因为编号相同而覆盖或删除。

<!-- AIVOZA_MIGRATION_LEDGER_BEGIN -->
| `backend/migrations/253_group_image_price_8k.sql` | 上游 v0.2.31；groups.image_price_8k 可空，不覆盖同号的帮助探测迁移 | 不可编辑；文件 SHA256 `50556891b462e123d40c02d5f1cacc41de52ad07e17b1732cd8834e2b2ea5cec`；回滚旧应用不逆向删列 |
| `backend/migrations/276_scheduled_test_latency_budget.sql` | 功能分支新增：276_scheduled_test_latency_budget | 不可编辑；SHA256 `24f1f87ec2181bfca6b93bd1aa7f53fd0cef2aec6a8d93d0dd82168318adf8ea`；本次未执行数据库迁移 |
| `backend/migrations/277_api_key_hash_storage_compat.sql` | 功能分支新增：277_api_key_hash_storage_compat | 不可编辑；SHA256 `919900862d67752f09fab8a9f0ea91749f19da4d2f8a4b03584e1bc39678405b`；本次未执行数据库迁移 |
| `backend/migrations/278_user_default_model_pricing.sql` | 功能分支新增：278_user_default_model_pricing | 不可编辑；SHA256 `9e91eb18d1b53a19f7e7470b96093bcf97fbbb55a65d972a2f103b5258f26ddf`；本次未执行数据库迁移 |
| `backend/migrations/295_account_schedulable_timers.sql` | 功能分支新增：295_account_schedulable_timers | 不可编辑；SHA256 `3cbf0223d2bf260b43807f91fbf70b5f78318e1f904086d807aadab1d350ff72`；本次未执行数据库迁移 |
| `backend/migrations/302_usage_billing_quotes.sql` | 功能分支新增：302_usage_billing_quotes | 不可编辑；SHA256 `9fb617d1f624416d0a18e1c1233f84468c075cd431cb640fa424c20db4d37a6d`；本次未执行数据库迁移 |
| `backend/migrations/306_usage_billing_quote_precision.sql` | 功能分支新增：306_usage_billing_quote_precision | 不可编辑；SHA256 `1626a96733c2cba0d945539b41e79eae93f5acd9a636e6fc235b451ec251c74f`；本次未执行数据库迁移 |
| `backend/migrations/312_upstream_channel_entities.sql` | 功能分支新增：312_upstream_channel_entities | 不可编辑；SHA256 `aa720cdd57b42af7f55be55cd78354b2f6babab36dca2bcbb3a27bd5b9749b59`；本次未执行数据库迁移 |
| `backend/migrations/325_account_performance_monitor.sql` | 功能分支新增：325_account_performance_monitor | 不可编辑；SHA256 `48b2d197122cad44a055c666be36bb9f670fe2066bd99ac0f6b8c6a79da12721`；本次未执行数据库迁移 |
| `backend/migrations/325_lottery_invitations.sql` | 功能分支新增：325_lottery_invitations | 不可编辑；SHA256 `de6386cbd2eaaf17ce7847684de581078b536eb32b9240ea400bc8627a00452b`；本次未执行数据库迁移 |
| `backend/migrations/335_account_daily_schedulable_timers.sql` | 功能分支新增：335_account_daily_schedulable_timers | 不可编辑；SHA256 `dea8ca62fce4f5524f073fa1b116c72b4d85149c99f519f27f59a422aaaec58d`；本次未执行数据库迁移 |
| `backend/migrations/383_provider_profit_channels.sql` | 功能分支新增：383_provider_profit_channels | 不可编辑；SHA256 `53a072377bbca6d989ef332503087ecfdae520159a48fa33e056138ab7d6f0a4`；本次未执行数据库迁移 |
| `backend/migrations/384_provider_profit_charges.sql` | 功能分支新增：384_provider_profit_charges | 不可编辑；SHA256 `7a1763b56a7e5d34d6ee0ffbf481cf828a1f55d672681bd0d9dee516fa498f49`；本次未执行数据库迁移 |
| `backend/migrations/385_usage_wallet_debit_evidence.sql` | 功能分支新增：385_usage_wallet_debit_evidence | 不可编辑；SHA256 `8490be27960634491fddc831c2e073e2672bcb5f1307259ef63a9a721c0b7fcf`；本次未执行数据库迁移 |
| `backend/migrations/386_provider_profit_sync_runs.sql` | 功能分支新增：386_provider_profit_sync_runs | 不可编辑；SHA256 `ecbaff5e71d613783fab011a4c485a61ecd129df1e0726a4a0da0558ae08cd74`；本次未执行数据库迁移 |
| `backend/migrations/387_provider_spend_snapshots.sql` | 功能分支新增：387_provider_spend_snapshots | 不可编辑；SHA256 `6a041f4ad4060a730a7c6593312e83223bcf8a9af48cfc17cac6a0b6ccc460f9`；本次未执行数据库迁移 |
| `backend/migrations/388_payment_provider_fee_compat.sql` | 功能分支新增：388_payment_provider_fee_compat | 不可编辑；SHA256 `1647e77d048ba493df29e63b60f63074e77f92c8935cb00da42316599a96b2d5`；本次未执行数据库迁移 |
| `backend/migrations/389_account_group_model_scope.sql` | 功能分支新增：389_account_group_model_scope | 不可编辑；SHA256 `9fb14e8b8f383b39aec296832d8eea1f4c172b5604019d78a53377db361165a2`；本次未执行数据库迁移 |
| `backend/migrations/390_priority_performance_evidence.sql` | 功能分支新增：390_priority_performance_evidence | 不可编辑；SHA256 `2babebb1cdf93cd5d0c6fb16eea3d5ff92fc069aeb79dbad8450d88cf1f502ba`；本次未执行数据库迁移 |
| `backend/migrations/391_usage_queue_timing.sql` | 功能分支新增：391_usage_queue_timing | 不可编辑；SHA256 `bb5c5aef8d40d61d836b8d2759d3458c5c6d372663a6398fd33e844ee44040db`；本次未执行数据库迁移 |
| `backend/migrations/392_qq_bot.sql` | 功能分支新增：392_qq_bot | 不可编辑；SHA256 `a078b94b268edd58096fd45518fa949eec367d2373e44da15c589e5cc5c59d90`；本次未执行数据库迁移 |
| `backend/migrations/393_qq_bot_email_binding.sql` | 功能分支新增：393_qq_bot_email_binding | 不可编辑；SHA256 `ff51509086f286effcd17f3f22c4d8a895556b682b22d512654afdd2ee17c1af`；本次未执行数据库迁移 |
| `backend/migrations/394_qq_bot_activities.sql` | 功能分支新增：394_qq_bot_activities | 不可编辑；SHA256 `c8b7ee010030da40f5a435c5e97ac08beda8c2f45909d69f6356813e9df4a7f2`；本次未执行数据库迁移 |
| `backend/migrations/395_qq_bot_activity_record_indexes.sql` | 功能分支新增：395_qq_bot_activity_record_indexes | 不可编辑；SHA256 `02ed01ace8cbc0bd715da91929bdb19b9017e742ce471b4db4a9bdb625787c1e`；本次未执行数据库迁移 |
| `backend/migrations/396_qq_bot_message_references.sql` | 功能分支新增：396_qq_bot_message_references | 不可编辑；SHA256 `d5f92258e0821c1b25538e105ce2dccf1916f420bc1753945f04118ecd75d433`；本次未执行数据库迁移 |
| `backend/migrations/397_qq_bot_transfer_requests.sql` | 功能分支新增：397_qq_bot_transfer_requests | 不可编辑；SHA256 `a96748d654f651c5cfdda039974f75a7689c0aad02ba1bacf81c84171c43cfe3`；本次未执行数据库迁移 |
| `backend/migrations/398_qq_bot_group_history.sql` | 功能分支新增：398_qq_bot_group_history | 不可编辑；SHA256 `a03234e1743d2607f7a66251d041479be346ab4011ea88056b1f2d56496deb50`；本次未执行数据库迁移 |
| `backend/migrations/399_qq_bot_reward_redemption.sql` | 功能分支新增：399_qq_bot_reward_redemption | 不可编辑；SHA256 `4c3c891e5b470ffa8b0f1c618c8b3b1588727ee25a9b22ffd88df189f7519c16`；本次未执行数据库迁移 |
| `backend/migrations/400_qq_bot_price_notifications.sql` | 功能分支新增：400_qq_bot_price_notifications | 不可编辑；SHA256 `7f0d4bc5db7feffcf3ee236ae45dff9b1c22e3b11ea7265651b9f5f528b8896e`；本次未执行数据库迁移 |
| `backend/migrations/401_qq_bot_autonomous.sql` | 功能分支新增：401_qq_bot_autonomous | 不可编辑；SHA256 `6f512137b6d166abb44c826f3e483a516a88ee149a6aee748bb903d27b7985fd`；本次未执行数据库迁移 |
| `backend/migrations/402_qq_bot_health_notifications.sql` | 功能分支新增：402_qq_bot_health_notifications | 不可编辑；SHA256 `aca9d20618024ec3268aca2b98d8c252213e4307805476de4869e023cd3fa7e7`；本次未执行数据库迁移 |
| `backend/migrations/403_qq_bot_growth_rewards.sql` | 功能分支新增：403_qq_bot_growth_rewards | 不可编辑；SHA256 `b712b70a66a04fb31705df91ed187da4f66a80fed39e8495bde0fec6dacd8372`；本次未执行数据库迁移 |
| `backend/migrations/404_qq_bot_daily_rankings.sql` | 功能分支新增：404_qq_bot_daily_rankings | 不可编辑；SHA256 `8087732bad288a4cf1b342d908374cc0d89c96914d89ab9bc5c5a05302d938bf`；本次未执行数据库迁移 |
| `backend/migrations/405_qq_bot_ranking_claims.sql` | 功能分支新增：405_qq_bot_ranking_claims | 不可编辑；SHA256 `a410af5ff868ec4377c21d3abf034fabfd222dd3041b721156cc9f53cdcb1579`；本次未执行数据库迁移 |
| `backend/migrations/406_qq_bot_periodic_growth.sql` | 功能分支新增：406_qq_bot_periodic_growth | 不可编辑；SHA256 `9832b775898a6fef140e662683080e7ccb447b7bbed39a8429516b1dac7022ac`；本次未执行数据库迁移 |
| `backend/migrations/407_qq_bot_image_references.sql` | 功能分支新增：407_qq_bot_image_references | 不可编辑；SHA256 `bad8cf4b02798e30e7171743f891f809d410083be495d03e741258e89d8e5abd`；本次未执行数据库迁移 |
| `backend/migrations/408_qq_bot_moderation.sql` | 功能分支新增：408_qq_bot_moderation | 不可编辑；SHA256 `19f4887de37865ab822519ff8a52ed81190b1436cf7edb0cc4b447f1a4987fe6`；本次未执行数据库迁移 |
| `backend/migrations/409_qq_bot_member_hints.sql` | 功能分支新增：409_qq_bot_member_hints | 不可编辑；SHA256 `d8e442cb1595a57e54fc991d36966052aaab7f6eaf571761c093c70a97a20b55`；本次未执行数据库迁移 |
| `backend/migrations/410_qq_bot_transfer_history.sql` | 功能分支新增：410_qq_bot_transfer_history | 不可编辑；SHA256 `470f3f828f0098f2d42b8a73c91545aee63d1ef87686551c32d2a5a9f7b4404b`；本次未执行数据库迁移 |
| `backend/migrations/411_qq_bot_image_intent.sql` | 功能分支新增：411_qq_bot_image_intent | 不可编辑；SHA256 `d4e319e2995204df6c914fca0d1a0a1e024041fe8aa9904059cef22a5756e2bc`；本次未执行数据库迁移 |
| `backend/migrations/412_qq_bot_member_context.sql` | 功能分支新增：412_qq_bot_member_context | 不可编辑；SHA256 `225ad6d901c0110a74612ca814d6ccf1d7cba72293850e77ccec2c2778ab3ce9`；本次未执行数据库迁移 |
| `backend/migrations/413_qq_bot_spam_reports.sql` | 功能分支新增：413_qq_bot_spam_reports | 不可编辑；SHA256 `93047dd0baa7be468b31fa9b99400de56817a46ffc1d0a8c73ae443123e5dc2b`；本次未执行数据库迁移 |
| `backend/migrations/414_qq_bot_site_queries.sql` | 功能分支新增：414_qq_bot_site_queries | 不可编辑；SHA256 `eb9d1e0ea326dc3b823a4537505aa954fe69ba41c3c12f331e7706c7042ef22f`；本次未执行数据库迁移 |
| `backend/migrations/415_qq_bot_chat_execution.sql` | 功能分支新增：415_qq_bot_chat_execution | 不可编辑；SHA256 `ccb3ae4daf22c1f60273fb61c82a968ae06c1dcd60dc586bd6a86aa95db392e2`；本次未执行数据库迁移 |
| `backend/migrations/416_qq_bot_autonomous_followups.sql` | 功能分支新增：416_qq_bot_autonomous_followups | 不可编辑；SHA256 `3185dd6593af2bf42bb7d302defc785ca40e03cd21ac4701300f3ad302e399cd`；本次未执行数据库迁移 |
| `backend/migrations/417_qq_bot_autonomous_delivery.sql` | 功能分支新增：417_qq_bot_autonomous_delivery | 不可编辑；SHA256 `410d8628b697164fda1454404a7d0c841dfc3a07273b29593fe179bb39ec8ba9`；本次未执行数据库迁移 |
| `backend/migrations/418_recharge_coupons.sql` | 功能分支新增：418_recharge_coupons | 不可编辑；SHA256 `7352f4bfd4c7c311f8f29e78abdf848ee72733da0dab673cf3dcde2b3ef7c4c9`；本次未执行数据库迁移 |
| `backend/migrations/419_qq_bot_growth_amount_days.sql` | 功能分支新增：419_qq_bot_growth_amount_days | 不可编辑；SHA256 `821d5f750d816c971ef9d9193e65f37702df8a8f3cb48e063a0a920d46cbf249`；本次未执行数据库迁移 |
| `backend/migrations/420_qq_bot_lottery_chance_grants.sql` | 功能分支新增：420_qq_bot_lottery_chance_grants | 不可编辑；SHA256 `fcee6b73bb43b9cc72b1e769cb2ca8f85dc0aefe920b3cd1e06084b24e2ce3ac`；本次未执行数据库迁移 |
| `backend/migrations/421_qq_bot_community_upgrade.sql` | 功能分支新增：421_qq_bot_community_upgrade | 不可编辑；SHA256 `c743190ef27cc7388f0a70ec97e64d72d094593d9b45452b4f87d119c02c3e34`；本次未执行数据库迁移 |
| `backend/migrations/422_usage_billing_delivery.sql` | 持久化用量交付与平台额度双账本 | 不可编辑；SHA256 `43ca9392e0b4d871701c22b17619a2d8f041ac03c0b2b8a972ab096ec21c9654`；本次未执行数据库迁移 |
| `backend/migrations/423_admin_balance_operations.sql` | 管理员余额操作幂等回执 | 不可编辑；SHA256 `eb12b142cff39ebd59ead165707b9f4e7cba5b30de8c57cd79e33b17e903b396`；本次未执行数据库迁移 |
| `backend/migrations/424_regional_runtime_ledger.sql` | 区域租约、发送账本、结算与投递 | 不可编辑；SHA256 `69d37c9c6474de5548ba53fa2674e8f3ebdbe2d8b7dcb2fc6455e747c3d1b4fe`；仅测试库执行，未执行生产迁移 |
| `backend/migrations/425_excel_oauth_credentials.sql` | 独立 Excel 授权密文与刷新守卫 | 不可编辑；SHA256 `180aa8f6f606ffb52a50365626e8cd73e3144b5c817c7331b7167e87182b38e1`；仅测试库执行，未执行生产迁移 |
| `backend/migrations/426_regional_snapshot_streams.sql` | 区域鉴权与调度快照发布序列 | 不可编辑；SHA256 `317bf30878aba6863228050aba81a6d740ea3b98cbaeaf8193a24cb6a38affa0`；仅测试库执行，未执行生产迁移 |
| `backend/migrations/270_mature_providers.sql` | 供应商目录 | 新增迁移 |
| `backend/migrations/271_mature_providers_credentials.sql` | 管理凭据 | 新增迁移 |
| `backend/migrations/272_mature_providers_key_operations.sql` | 远端建 Key 幂等记录 | 新增迁移 |
| `backend/migrations/273_mature_providers_refresh.sql` | 余额刷新与告警 | 新增迁移 |
| `backend/migrations/274_supplier_cost_snapshots.sql` | 采购成本和钱包快照 | 新增迁移 |
| `backend/migrations/275_qq_ranking_settlements.sql` | QQ 日榜发奖和通知状态 | 新增迁移 |
| `backend/migrations/262_recharge_lottery_core.sql` | 充值抽奖、奖池与流水 | 功能分支新增迁移 |
| `backend/migrations/263_qq_community_finance.sql` | 群绑定、发奖和转账流水 | 功能分支新增迁移 |
| `backend/migrations/264_qq_community_event_ingress.sql` | 加密应用配置、回调去重与成员事件 | 功能分支新增迁移 |
| `backend/migrations/265_qq_community_binding_requests.sql` | 一次性绑定申请 | 功能分支新增迁移 |
| `backend/migrations/266_qq_community_group_rewards.sql` | 群签到设置 | 功能分支新增迁移 |
| `backend/migrations/267_channel_operations.sql` | 人工上游分类、映射与版本检查 | 功能分支新增迁移 |
| `backend/migrations/268_qq_group_activity_rewards.sql` | 每日群活跃计数和奖励配置 | 功能分支新增迁移 |
| `backend/migrations/269_group_probe_decisions.sql` | 分组保护触发原因、策略快照和暂停期限 | 功能分支新增迁移 |

| `backend/migrations/252_channel_pricing_ultrafast_multiplier.sql` | v0.2.23 渠道 Ultra Fast 倍率 | 新增可空倍率及正数约束；默认沿用模型价格，旧版本兼容新增列 |

| `backend/migrations/260_recharge_bonus_writeoff.sql` | 指定用户新充值赠金核销 | 新增配置、批次、冻结归属及独立审计；零历史回填、默认关闭，回滚保留新增对象，启用前必须完成新版切流 |

| `backend/migrations/261_recharge_coupon_core.sql` | 充值优惠券核心 | 新增券模板、用户券、订单预留与幂等发放记录；不修改充值赠送/核销历史迁移，已接入订单报价、预留、取消释放与到账核销 |

| `backend/migrations/258_affiliate_risk_pairs.sql` | 邀请返利同浏览器/自邀风控对记录 | 新增完整文件名表，保留同编号邮箱拦截迁移；仅拦截返利发放，不影响注册或充值入账 |

| `backend/migrations/259_user_recharge_bonus_disabled.sql` | 用户充值优惠参与开关 | 新增非空布尔列默认 false；旧应用兼容，回滚保留列和既有订单 |

| `backend/migrations/258_registration_email_blocks.sql` | 注册前持久邮箱异常拦截 | 新增表并回填已审查封禁邮箱；保留旧表及余额，回滚应用不删除标记 |

| `backend/migrations/257_registration_browser_signals.sql` | 注册浏览器摘要与观察信号 | 新增列默认空字符串及部分索引；不修改历史迁移，旧应用兼容，回滚不删列 |

| `backend/migrations/245_gemini_cached_contents_mutation_lease.sql` | v0.2.16 上游分组译文/显式缓存 | 新增完整文件名，既有同编号迁移不改写；生产备份后执行 |

| `backend/migrations/244_gemini_cached_contents_channel_usage.sql` | v0.2.16 上游分组译文/显式缓存 | 新增完整文件名，既有同编号迁移不改写；生产备份后执行 |

| `backend/migrations/243_gemini_cached_contents.sql` | v0.2.16 上游分组译文/显式缓存 | 新增完整文件名，既有同编号迁移不改写；生产备份后执行 |

| `backend/migrations/242_group_i18n.sql` | v0.2.16 上游分组译文/显式缓存 | 新增完整文件名，既有同编号迁移不改写；生产备份后执行 |

| `backend/migrations/256_add_support_tickets.sql` | 站内工单与消息表 | 新增完整文件名，保留其他同编号迁移；外键、索引和作者约束 |
| `backend/migrations/255_remove_retired_help_clients.sql` | 清理 Read Frog/Roo Code 教程 | 新增；删除两类教程及对应 slug，发布前备份，可从备份恢复；不改历史种子与同编号监控迁移 |
| `backend/migrations/242_drop_platform_check_constraints.sql` | 上游平台约束转应用校验 | 新增；配额和复合路由平台由应用/Ent 目录验证，监控主动探测约束不动；回滚不逆向恢复旧白名单 |
| `backend/migrations/256_channel_monitor_v0215_platforms.sql` | v0.2.15 被动监控 Cline/Command Code | 新增；仅追加缺失项，保留禁用/模型/分组/空配置，默认 14 维度；不改 255 |
| `backend/migrations/255_channel_monitor_platform_catalog.sql` | 被动监控新增平台目录补齐 | 只追加六个缺失平台并更新版本；保留禁用状态、模型、分组及显式空列表，幂等；旧迁移不改写 |
| `backend/migrations/241_add_payment_order_bonus_amount.sql` | 支付免费额度字段 | 新增文件；旧订单默认 0，旧应用兼容，不逆向删列 |
| `backend/migrations/241_add_typesafe_platform.sql` | TypeSafe 平台约束 | 新增文件；允许平台集合扩展，旧应用兼容 |
| `backend/migrations/240_help_documents.sql` | 教程表或内置教程种子增量 | 新增文件；保留已有同编号迁移，发布前备份，不逆向删除 |
| `backend/migrations/241_help_client_guides.sql` | 教程表或内置教程种子增量 | 新增文件；保留已有同编号迁移，发布前备份，不逆向删除 |
| `backend/migrations/242_help_desktop_clients.sql` | 教程表或内置教程种子增量 | 新增文件；保留已有同编号迁移，发布前备份，不逆向删除 |
| `backend/migrations/243_help_extended_clients.sql` | 教程表或内置教程种子增量 | 新增文件；保留已有同编号迁移，发布前备份，不逆向删除 |
| `backend/migrations/244_help_protocol_specific_guides.sql` | 教程表或内置教程种子增量 | 新增文件；保留已有同编号迁移，发布前备份，不逆向删除 |
| `backend/migrations/245_help_channel_protocols.sql` | 教程表或内置教程种子增量 | 新增文件；保留已有同编号迁移，发布前备份，不逆向删除 |
| `backend/migrations/246_help_gui_client_guides.sql` | 教程表或内置教程种子增量 | 新增文件；保留已有同编号迁移，发布前备份，不逆向删除 |
| `backend/migrations/247_help_translation_client_guides.sql` | 教程表或内置教程种子增量 | 新增文件；保留已有同编号迁移，发布前备份，不逆向删除 |
| `backend/migrations/248_help_zcode_window_guide.sql` | 教程表或内置教程种子增量 | 新增文件；保留已有同编号迁移，发布前备份，不逆向删除 |
| `backend/migrations/249_help_tavern_clients.sql` | 教程表或内置教程种子增量 | 新增文件；保留已有同编号迁移，发布前备份，不逆向删除 |
| `backend/migrations/250_help_tutorial_review.sql` | 教程表或内置教程种子增量 | 新增文件；保留已有同编号迁移，发布前备份，不逆向删除 |
| `backend/migrations/251_help_faq_troubleshooting.sql` | 教程表或内置教程种子增量 | 新增文件；保留已有同编号迁移，发布前备份，不逆向删除 |
| `backend/migrations/252_help_quick_start.sql` | 教程表或内置教程种子增量 | 新增文件；保留已有同编号迁移，发布前备份，不逆向删除 |
| `backend/migrations/253_help_api_probe.sql` | 教程表或内置教程种子增量 | 新增文件；保留已有同编号迁移，发布前备份，不逆向删除 |
| `backend/migrations/254_smart_route_cross_platform.sql` | 托管工作台跨平台路由字段与唯一索引 | 新增文件；保留已有同编号迁移，发布前备份，不逆向删除 |
| `backend/migrations/239_image_studio_keys.sql` | 图片工作台专用密钥 purpose 字段和有效用户/分组唯一索引 | 仅新增，普通密钥默认 standard；回滚应用前关闭工作台，不逆向删除字段或密钥 |
| 文件 | 功能域 | 发布注意事项 |
| --- | --- | --- |
| `backend/migrations/001_init.sql` | 已执行迁移 checksum 兼容 | 只能保留已登记的兼容改动，不能继续直接编辑 |
| `backend/migrations/185_auth_ip_bans.sql` | 登录 IP 封禁 | 与独立 counter、管理接口一起验证 |
| `backend/migrations/191_daily_checkin.sql` | 签到基础表/索引 | 只追加，不改已执行内容 |
| `backend/migrations/192_checkin_abuse_guard.sql` | 签到滥用防护 | 核对业务日期和指纹约束 |
| `backend/migrations/193_checkin_security_integrity.sql` | 签到安全完整性 | 失败时保留数据库状态 |
| `backend/migrations/194_checkin_flexible_lucky_rewards.sql` | 幸运奖励配置 | 与配置版本测试配套 |
| `backend/migrations/195_checkin_mode_switches.sql` | 模式开关 | 关闭模式不能绕过唯一性 |
| `backend/migrations/196_checkin_lucky_positive_probability.sql` | 幸运正向概率 | 核对概率边界 |
| `backend/migrations/197_checkin_two_decimal_precision.sql` | 两位小数 | 与账务精度测试配套 |
| `backend/migrations/198_checkin_positive_tiers.sql` | 正向阶梯 | 检查连续覆盖和权重 |
| `backend/migrations/199_checkin_default_lucky_distribution.sql` | 默认分布 | 不覆盖管理员已有配置 |
| `backend/migrations/200_checkin_balance_history.sql` | 余额历史 | 核对 history mode 和展示 |
| `backend/migrations/201_checkin_balance_history_mode.sql` | 历史模式标记 | 与回放/审计一致 |
| `backend/migrations/202_checkin_unrecharged_reward_policy.sql` | 未充值奖励策略 | 普通/幸运模式影响范围不同 |
| `backend/migrations/203_add_email_broadcast_tasks.sql` | 邮件任务/收件人 | 与状态机和快照一起迁移 |
| `backend/migrations/204_generalize_email_broadcasts.sql` | 通用广播字段 | 不重置已有 sent 状态 |
| `backend/migrations/205_add_invoice_applications.sql` | 发票申请 | 与 Ent 生成代码和 XZNOAuth 流程一致 |
| `backend/migrations/206_add_usdt_payments.sql` | 历史 USDT quote/order/event 表 | 保持迁移内容不变，不再由新的 BEpusdt 应用链路写入 |
| `backend/migrations/206_checkin_fingerprint_guard.sql` | 签到指纹防护 | 与同编号 USDT 文件并存 |
| `backend/migrations/207_tighten_checkin_ip_guard_default.sql` | 签到 IP 默认策略 | 不要误认为上游同编号迁移 |
| `backend/migrations/208_signup_risk_grant_guard.sql` | 注册赠送一次性领取 | 与 `-1` 初始并发顺序一致 |
| `backend/migrations/231_add_usage_log_requested_reasoning_effort.sql` | 记录映射前请求推理强度 | 本次上游 0.1.183 新增；可空字段，不改历史数据 |
| `backend/migrations/231_user_restrict_public_groups.sql` | 用户公开分组访问限制 | 本次上游 0.1.183 新增；默认 false，保留现有用户行为 |
| `backend/migrations/231_add_usage_log_native_compaction_v2.sql` | 标记原生 OpenAI remote compaction v2 请求 | 本次上游 0.1.184 新增；默认 false，不改历史请求状态 |
| `backend/migrations/232_checkin_turnstile.sql` | 签到独立 Turnstile 开关 | 默认 false；只新增设置，不覆盖现有全局 Turnstile 配置或签到状态 |
| `backend/migrations/232_channel_cache_write_1h_pricing.sql` | 上游 0.2.0 渠道缓存写入定价 | 与同编号 Aivoza 签到迁移按完整文件名并存，执行前核对 checksum |
| `backend/migrations/232_group_force_openai_fast.sql` | 上游 0.2.0 分组 OpenAI Fast 强制策略 | 新增字段迁移，不改 Aivoza 账号优先级或并发语义 |
| `backend/migrations/232_group_reasoning_effort_over_limit.sql` | 上游 0.2.0 分组推理强度超限策略 | 新增字段迁移，按完整文件名执行并保留历史迁移不可变性 |
| `backend/migrations/233_group_free_openai_fast.sql` | 上游 0.2.0 分组免费 OpenAI Fast 策略 | 新增字段迁移，不覆盖支付/充值赠送配置 |
| `backend/migrations/234_api_key_smart_routing.sql` | API key 智能路由配置、候选组和功能开关 | 新增表和 `smart_routing_enabled=false` 默认值；只追加迁移，回滚镜像不得逆向删除 |
| `backend/migrations/232_add_usage_log_upstream_request_id.sql` | 上游请求 ID 记录 | 上游 0.2.3 新增；只追加字段，不改历史迁移 |
| `backend/migrations/233_add_usage_log_upstream_request_id_index_notx.sql` | 上游请求 ID 索引 | 上游 0.2.3 新增；按完整文件名执行并核对 checksum |
| `backend/migrations/234_channel_max_reasoning_effort_multiplier.sql` | 渠道推理强度倍率 | 上游 0.2.3 新增；不改变 Aivoza 账号调度语义 |
| `backend/migrations/234_group_codex_models_manifest_config.sql` | Codex models manifest 配置 | 上游 0.2.3 新增；保留与 Aivoza 智能路由的兼容处理 |
| `backend/migrations/235_group_model_allowlist.sql` | 分组模型白名单 | 上游 0.2.3 新增；替代旧模型列表配置并由新 Ent 字段承载 |
| `backend/migrations/236_group_model_allowlist_repair.sql` | 旧模型列表字段修复迁移 | 上游 0.2.3 新增；只做兼容性迁移，不删除生产数据 |
| `backend/migrations/237_add_minimax_platform.sql` | MiniMax 平台支持 | 上游 0.2.3 新增；平台列表和迁移按完整文件名保留 |
| `backend/migrations/235_subscription_expiration_enabled.sql` | 新增 | 仅在不存在时写入 true，保留既有配置，旧版本忽略此设置；不修改已执行迁移 | 迁移及订阅策略测试 |
| `backend/migrations/238_registration_protection.sql` | 注册来源、风险事件、封禁及风险账号表 | 新增结构；旧实例兼容，不做逆向删除 |
| `backend/migrations/238_opencode_go_platform.sql` | OpenCode GO 平台约束 | 新增平台值，保留 MiniMax；与同编号注册防护迁移按完整文件名分别执行 |
| `backend/migrations/238_purge_unlimited_user_platform_quotas.sql` | 清理三档限额均为空的记录 | 上线前确认受影响行数并备份；仅删除等价于不限额的无效记录，不改已有额度 |
| `backend/migrations/427_qq_bot_push_events.sql` | QQ 推送授权事件持久化 | 新增；SHA256 `272f1bad09a6e6515dba34f84010d8a58558fe614e2a0e13947f7ec0a533ae3f`，保留已有 QQ 配置 |
| `backend/migrations/428_retire_operations_modules.sql` | 退役渠道运维、优先调度与利润运维专属结构 | 发布前备份；保留共享账号、渠道和业务依赖；SHA256 `26169ad140bfe59008ddf5ef45f44cc33021e01eff13042b8246e54c99912f47` |
| `backend/migrations/429_channel_publish_custom_price.sql` | 无官方价模型的手动价格公开开关 | 新增；保留现有价格与计费规则；SHA256 `989469cb7124519afdec68219d06b4133c0b64c122c5b9d90b9d48e1285915c1` |
| `backend/migrations/430_retire_provider_profit_runtime.sql` | 退役供应商利润运行时专属结构 | 发布前备份；保留共享供应商连接及绑定；SHA256 `d33474405768b104cdcff9100bd3fdc529d8eb8057a79d41fb1e25ddc8870e3e` |
| `backend/migrations/431_payment_provider_supported_types_text.sql` | 支付方式列表扩容 TEXT | SHA256 `805e4f9992ed7a0f4d560b1c679173a1d5b9d02d9efdf7277777a9c55a38ae12`；保留旧配置，旧应用可读；真实 PostgreSQL 重复执行与超 200 字符读写通过 |
| `backend/migrations/432_group_refusal_billing.sql` | 分组安全拒答计费配置 | SHA256 `6b94117979c0353fa6458f782d6370426ab2cda260ea4cf7708bf4982a34ff8e`；只追加默认免费字段，旧应用兼容，不逆向删除 |
| `backend/migrations/433_api_key_secret_seal.sql` | API Key 加密备份及失效触发器 | SHA256 `e09492c5be8996e94e3fb469317895cae6c3fe704fe2c7a4d1fd3d24117ad0f1`；只追加可空密文和凭据变更清理触发器，保留历史密钥与 checksum |
<!-- AIVOZA_MIGRATION_LEDGER_END -->

`backend/migrations/001_init.sql` 的内容曾为保留生产 checksum 做兼容性修复（提交
`71a8c43ea`、`aeac5e5d3`）。已经执行的迁移原则上不可编辑；必须通过新增迁移或
明确的 `migrationChecksumCompatibilityRules` 处理历史误改，不能删除
`schema_migrations` 或手工改 checksum。

## 6. 上游合并冲突矩阵

| 冲突区域 | 合并前必须回答的问题 | 放行证据 |
| --- | --- | --- |
| 调度代码/SQL | `a.priority` 是否仍为 ASC？`ag.priority` 是否仍独立为 ASC？OpenAI score 是否把较小 priority 映射为更高分？ | 目标单测 + `make check-aivoza-contract` |
| 并发/注册 | `-1` 是否在 Redis/等待队列前拒绝？风险账号是否先创建为 `-1`？ | concurrency、hotpath、signup risk tests |
| i18n | zh/en key 是否都存在？聚合入口是否仍加载模块？是否把错误透传文案复制到账号文案？ | locale compile/collision/default tests |
| 迁移/Ent/wire | 是否保留所有完整文件名？是否修改了已执行 SQL？生成代码是否与 schema 一致？ | migration runner、schema、backend tests |
| 支付/发票 | 普通支付、XZNOAuth、USDT 是否仍为正确的独立链路？回调是否幂等？ | payment/invoice/USDT tests + 配置核对 |
| 签到/邮件 | 唯一结算和 at-most-once 发送是否仍成立？是否把 `sending`/已发送重置？ | integration tests + 数据库状态核对 |
| Mihomo/部署 | controller 别名、Caddy、locale、`/app/data/mihomo` 和环境变量是否同时存在？ | compose config + 服务日志/health |
| 依赖/构建 | Go/Node 版本、锁文件、Docker build context 是否兼容？ | lint/typecheck/build/Actions |

遇到无法确认的冲突，停止发布并保留冲突文件、数据库日志和上游 commit；不能以“测试
通过”替代业务语义审阅。当前没有未完成的上游待审快照。

## 7. 历史提交索引（非合并提交）

下面的索引覆盖当前快照中相对 `upstream/main` 的全部 112 个非合并提交，其中 17 个治理
文档提交按上面的受限规则动态豁免，但仍会被路径检查；脚本会逐个检查功能提交 hash
是否存在于标记区，新增代码提交未登记时，CI/发布门禁失败。

<!-- AIVOZA_LEDGER_NON_MERGE_BEGIN -->
| 2026-12-22 | `c7d332160` | v0.2.32 两套工作台升级 parse5，画布升级 plist 并保留 Electron 默认导出 | 三端审计门槛、工作台测试和构建、打包工具加载及嵌入验证通过 |
| 2026-12-21 | `e25c45de5` | 收起钱包时移除重复充值链接，保留展开权限和侧栏，归档文档及索引 | 合并前 82 项和类型检查通过 |
| 2026-12-20 | `c5725014a` | 修复 API Key seal 集成夹具；用普通 Ent client 测试会创建事务的 repository 更新并注册数据清理 | unit repository 通过；Docker 集成需 GitHub CI 验证 |
| 2026-12-20 | `e69b1c488` | 将 G407 精确标注放在 API Key seal 的 Seal 调用处，说明随机 nonce 由 AEAD 内部生成 | 本地 golangci-lint 复验与 GitHub CI 待验证 |
| 2026-12-20 | `06c790251` | 窄范围修正 G407 随机 nonce 误报并显式接收事务 rollback 返回值 | unit APIKey/LoginSeal 与 repository 测试通过；完整 CI 待验证 |
| 2026-12-17 | `e8f70e331` | 余额入口与创作分组；API Key 登录封存和验证调整；Infinite Canvas/ Image Studio 更新 | 后端 handler/service/repository/routes 单测、前端定向 124 项与类型检查、Image Studio 1,535 项、Infinite Canvas 243 项及前端双构建通过；完整 CI 待验证 |
| 2026-12-17 | `563b0d2b7` | 可用分组接口契约快照补齐拒答计费模式及价格两个新增字段，不改接口实现 | unit 标签下 TestAPIContracts 通过；完整 CI 再验证 |
| 2026-12-17 | `732c5a465` | 国内渠道按请求名计价，补强合并保护记录 | CNChannel 和计价回归，无迁移 |
| 2026-12-17 | `3fd4085d0` | 画布 pnpm-workspace.yaml 和 pnpm-lock.yaml 限定 Vite 7.3.8，修复 50021942266 审计失败，不增加例外 | 冻结锁与画布审计通过，后端 unit 86 包通过；无迁移 |
| 2026-12-17 | `edd1f84a7` | 补记合并决策和计费修复来源 | 仅台账，无迁移 |
| 2026-12-17 | `d48e9fa3f` | account_test_service.go 保留 Pelican 指令，普通官方探测保持标准格式；account_diagnostic_payload_test.go 区分协议，gateway_video_read_test.go 补路由参数 | unit DiagnosticPayloadReachesUpstream、VideoRead 通过，无迁移 |
| 2026-12-17 | `6c07a007c` | Grok 安全拒答判定使用德摩根等价表达式，修复 GitHub staticcheck QF1001，判定条件不变 | Refusal 专项测试通过；等待同源 CI 重新验证 |
| 2026-12-17 | `f5a1f71fb` | 请求输出观测与性能统计、安全拒答分组计费、API Key 加密备份、51 蓝绿部署适配 | 后端全量、前端 4429 项、lint/typecheck/build、部署脚本 8 项通过；新增 432/433 迁移，未改历史 SQL；同源 CI、安全、镜像和部署另记 |
| 2026-12-10 | `cce5eafd9` | OpenAI 兼容 API 低流请求保护；完善请求完成度采集与账号性能最小样本判断；修正性能后台状态、图表交互及充值输入提示 | 后端全量 `go test ./...`、前端 692 项测试及 diff 检查通过；无迁移；同 SHA GitHub CI 与生产发布待验 |
| 2026-12-09 | `14ba35dc129388a081ae5ab60613cc84a3391201` | 画布先打开后刷新本站模型，刷新未就绪禁止新生成并允许失败重试；修复桌面菜单遮挡 | 画布 238 项协议及插件测试、类型检查和生产构建通过；前端关键 692 项、lint/typecheck 通过；无迁移，v0.2.28 不变 |
| 2026-12-09 | `44a352e78ca9bbd5a4438cb8c7447f59c5bcad31` | Logo 安全结构断言从已移除品牌的侧栏迁移至 AppHeader | 完整前端测试其余 4382 项通过；修正后定向 4 项与 lint 通过；共享 URL 清洗检查保留，完整 CI 新 SHA 复验 |
| 2026-12-09 | `4f481719629d8e72e3f69e48e19800eae418d02d` | 顶部统一 Logo、站点名称和版本，移除侧栏重复品牌，修复折叠图标及密码按钮对齐 | 前端 692 项关键测试、50 项布局测试、完整 lint 与类型检查通过；桌面、手机和平板视觉验证；无迁移，v0.2.28 不变 |
| 2026-12-08 | `af87671954d506322c4d31dc946fe57ffa1b6cdc` | macOS ARM 托管执行器容量不足后，将脚本测试固定为 macos-15-intel | 保留全部脚本测试与 macOS 环境；同 SHA 完整 CI 重新运行；不改变业务或生产配置 |
| 2026-12-08 | `2290a1007e713b8808c554221cb9427f4a73f361` | 显式校验 FIFO 链表元素类型不变量，满足 errcheck 门禁 | 不改变正常队列行为；中间件回归与 Linux 静态复验 |
| 2026-12-08 | `497361918406cf9aef6646d7b2c918e9f276d135` | API Key 排队登记和槽位交接同锁维护 FIFO，修复 CI 暴露的超越窗口；取消与发放并发时正确归还槽位，释放幂等 | 定向 race 20 轮、完整中间件 race 3 轮及 integration 通过；无迁移；同源 CI 与镜像重新验证 |
| 2026-12-08 | `aa31697fd` | 恢复侧栏版本入口，修复分组图表纵向布局与名称截断 | 图表 16 项、侧栏/版本入口 39 项测试、类型检查、修改文件 lint 与 diff 检查通过；无迁移；v0.2.28 上游合并及生产发布未完成 |
| 2026-12-08 | `bf4228f37` | 恢复管理员顶部版本入口，统一图表主题和布局，完善首页客户端及内置协议文档与导航 | 前端相关 99 项、类型检查、全量 lint，后端默认协议及 API 契约通过；无迁移，版本保持 0.2.27；完整 CI 与生产验收另记 |
| 2026-12-08 | `e35bcd14b` | 提高浅深主题文字与边界对比度，扩展内容宽度，画布模块与认证连接并行且初始化仍等待认证完成 | 主题/布局 99 项、前端类型检查、修改组件 lint 和 diff 检查通过；无迁移，完整 CI 与生产部署另行取证 |
| 2026-12-06 | `3db615e9a` | BEpusdt 两个页面退役后同步视觉覆盖清单为 125 页面，维持剩余页面与主题覆盖门禁 | 视觉覆盖 6 项通过；前一轮完整前端 CI 其余 4320 项通过，修正后重跑完整 CI |
| 2026-12-06 | `4798dc5fd` | 用户确认完整退役 BEpusdt，保留历史订单与 GM/EasyPay；充值金额提示与紧凑布局，支付方式 TEXT 扩容，清理镜像失效 COPY | 后端支付定向、前端 242 项及类型检查、PostgreSQL 431 迁移、发布打包 16 项通过；生产仅 5 笔已过期旧订单，无待支付和旧实例；CI/部署另行取证 |
| 2026-12-06 | `5ac15d0f0` | 创作内部模型目录仅取当前授权分组配置，不补平台默认模型 | 后端目录/路由与画布协议定向回归通过；无迁移，普通 API 兼容不变 |
| 2026-12-06 | `e6714fcb8` | 画布模型图标使用已解析的资源地址，消除重复部署目录前缀 | 3 项资源路径与图标回归通过；无迁移，版本保持 0.2.27 |
| 2026-12-06 | `ec633e7d2` | Compose 简单模式配置测试显式提供不可变镜像占位符，兼容发布模板的必填校验 | 四种 Compose 模板、四种配置值渲染检查通过；不拉取镜像，不改变部署限制 |
| 2026-12-06 | `76d38db4e` | 功能入口开关、公告下线处理与 QQ 群名称、画布模型刷新、查询样式及 Aivoza 命名整理；修复 Bash 3.2 发布脚本兼容 | 前端 4327 项、类型检查、修改文件 lint、画布分组回归、发布脚本 16 项通过；不包含撤回的视频按秒计费，无迁移变更；仅 68 测试发布 |
| 2026-12-06 | `1bcd8915a` | GitHub 镜像构建显式使用官方 Go 代理及校验服务，规避区域镜像连接中断 | 工作流配置回归通过；完整 CI 和镜像重新验收 |
| 2026-12-06 | `cfad49b55` | 修正迁移台账 grep 提前关闭管道造成的 Linux 偶发误报 | 大台账五种正反场景、bash 语法及 diff 检查通过；保留完整 CI 门禁 |
| 2026-12-06 | `b32700aa6` | 修复三个源代码 Dockerfile 的本地 Go 模块复制顺序，补齐部署镜像画布构建与回归检查 | 两项打包契约测试通过；本机完整构建受 Docker Hub 连接超时阻断，需 GitHub CI/镜像重新验收 |
| 2026-12-06 | `50c8018ce` | 修复画布 CI 未安装 WebDAV 插件测试依赖；只调整 .github/workflows/backend-ci.yml 安装范围 | 干净 Git 归档安装、237 项测试、类型检查及生产构建通过；保留 GitHub 全量测试门禁 |
| 2026-12-06 | `ddc925e87d1df5b07e434f6b76e2dea7b8d395d0` | 汇总运行时接入、QQ 与创作功能修复、公开/计费价格隔离、依赖安全更新及确证冗余清理；保留受保护业务与 422–430 迁移 | 后端 unit、仓库/QQ 数据库集成、主前端 4314/绘图 1529/画布 237 项通过；Linux 0 issues；见 WORKTREE_INTEGRITY_REVIEW_20261206.md，真实外部验收另记 |
| 2026-11-30 | `3e1cfe897` | 同步绘图上游 v0.9.8，保留本站认证、渠道及用户隔离，修复小屏滚动与优化开关适配 | 上游 1474、站内绘图 1526、宿主 12 项测试及构建通过；浏览器模拟生成/下载/画板/短屏滚动通过；npm audit 0 漏洞 |
| 2026-11-30 | `0fd34c46e` | 补充社区功能及币种/时段计价文档 | 既有 README 文档提交，补登记 |
| 2026-11-30 | `62cdfdfea` | 按用户要求恢复画布默认内部界面，仅保留宿主高度适配及圆角细边框 | 画布源码与 260970736 一致；3 项会话测试、修改文件 lint、画布生产构建通过 |
| 2026-11-30 | `ffad1448a` | 无限画布宿主高度适配、节点面板与工具栏避让、弹出菜单限界、窄屏侧栏和短屏滚动 | 主前端类型检查、3 项会话回归、修改文件 lint 与画布构建通过；六种窗口尺寸编辑器无越界及工具栏重叠；保留原有 23 项画布类型诊断 |
| 2026-11-30 | `09c8fa5d0` | 无限画布独立菜单图标；补充网关 multipart、SSE、查询密钥过滤和限流错误回归 | 后端 routes/middleware/web、前端 28 项测试、类型与修改文件 lint 通过；浏览器模拟文本生成/保存恢复/失败重试通过 |
| 2026-11-29 | `3d857f04d` | 嵌入无限画布并自动连接本站授权分组，服务端保管内部密钥、按用户隔离浏览器数据，接入构建与依赖扫描 | 后端桥接/CSP/静态测试、前端 18 项回归、183 项模型协议、嵌入构建及浏览器模拟生图通过；保留上游类型诊断和 Zod 例外 |
| `6d409d487` | 社区支付、渠道运维及模型计费功能快照 | backend、frontend、image-studio；保留业务定制和测试 | 本次合并全量单元测试与构建 |

| 2026-11-18 | `7ebd379ed` | 核销集成夹具清理自身外键记录并停用测试账号，避免污染后续全量套件 | 完整 repository 集成测试通过 |
| 2026-11-18 | `b7c29ae25` | 显式忽略事务提交后 deferred rollback 清理错误，保持原业务事务错误传播 | Go vet 与测试 |
| 2026-11-18 | `e6092e423` | 检查设置写入前查询行关闭错误，显式清理读取行并等价展开模型字符校验，修复 CI lint | 仓储及路由单元回归 |
| 2026-11-18 | `cbfacf960` | 登记 v0.2.23 静态检查修正的发布台账 | 契约登记 |

| 2026-11-18 | `0530ce671` | Vitest 使用含编译器的 i18n 构建支持纯字符串测试消息；Ultra Fast 断言覆盖新模型与时段文案，生产构建不变 | 33 项原失败相关测试通过，全量回归 |

| 2026-11-18 | `cf4567b774aa8c98125b56a1bd0254bbd8d4635b` | 指定用户按新充值各批次实际赠金/本金比例核销；独立管理员审计、默认关闭、冻结归属与幂等退款保护 | 后端单元/PostgreSQL 集成、前端测试与构建、契约检查 |
| 2026-11-18 | `5fca2a579` | 整合邀请返利同浏览器/自邀风控与 258_affiliate_risk_pairs 迁移、图片工作台跨标签会话切换提示与提示词路由显式错误校验、工单接口 Server-Timing 与前端 UI 路由标记及注册页 OAuth 测试 | 后端 repository/handler/routes/middleware 与前端 81 项专项、ESLint、vue-tsc 通过 |
| 2026-11-17 | `559fe2832` | SSE 心跳前后与 Grok 规则透传测试均验证客户端地址脱敏，不更改生产安全行为 | service 两组专项通过 |
| 2026-11-17 | `36479bb89` | Grok 同步和异步图片错误测试遵循客户端地址脱敏契约，保留原因和错误码 | 四种账号及路由组合专项通过 |
| 2026-11-17 | `00b20960e` | 用户级充值优惠开关与旧式开关轨道样式修复 | 用户编辑 4 项测试与前端构建通过 |
| 2026-11-11 | `5d9818afb` | 保持上游新增缓存迁移字节一致，不修改 checksum；补充 v0.2.21 合并记录 | 发布前检查 |
| 2026-11-11 | `762fe024e` | 恢复显式模型冷却优先级，兼容上游请求级临时错误隔离 | unit 容量降载与临时错误专项通过 |
| 2026-11-11 | `bbfc765df` | Go 1.27.4 修复 GO-2026-6859；同步源码、镜像与 CI 工具链 | 重新运行 CI 与安全扫描 |
| 2026-11-07 | `502dee90932123d2edbb6430bd4911981909aadc` | 独立测试通过 os.Executable 获取当前二进制，不信任 argv 路径 | golangci-lint v2.14.0 全量 0 issues；分配测试连续 10 次 |
| 2026-11-07 | `8626f21cf958579760f508fd0771cea1a8c2db2c` | 大请求零分配测试独立进程测量，排除集成测试后台任务污染，保留零分配断言 | 孤立预检集成用例连续 10 次及完整 CI |
| 2026-11-07 | `8c492c7ba4ebfc92479939fe49c12cfd860f129d` | 新建 OAuth 用户复用完整邮箱注册策略，保持域名限制并消除未使用辅助函数 | 注册回归及 golangci-lint |
| 2026-11-07 | `33272ea5cd5247f38dec39e5b2ab824ae1d1a574` | 邮箱黑名单优先于别名提示；OAuth 已有用户登录仅保留域名规则，新注册继续执行风险检查 | service 注册/别名/OAuth 黑名单回归 |

| 2026-11-07 | `395162f32` | 注册前拒绝与持久邮箱标记、工单关闭提醒、扫描入口防护 | 专项单元/集成/浏览器和源站验证 |

| 2026-11-01 | `2c1cdc64f19ffef8d661df9cfd6e4a09c31728a7` | 恢复注册防护缓存类型断言检查，保留主线 fail-closed 行为并修复 errcheck | CI 修复 |

| 2026-11-01 | `e7b26c66e2fd2be8518ebeea47cdfe94e0e03c50` | 修复生产依赖安全门禁：follow-redirects 1.16.2、decode-uri-component 0.5.1，仅更新必要锁文件项 | 生产依赖审计例外校验通过 |

| 2026-11-01 | `8b4eae232e7afee1b730ef0b43d111fe20d68c64` | 注册服务端 Turnstile 许可、OAuth 新用户验证、签名浏览器成功注册额度及特征观察；保留主线安全修复；新增 257 浏览器摘要迁移 | unit 专项、PostgreSQL 集成、前端 3358 测试、lint 和构建通过 |

| 2026-10-29 | `2739490583d153e2f713c7dae4d78d2637078836` | 升级 Vue I18n 与 message compiler 至 11.4.16，修复高危 srcdoc XSS；更新套餐组件本地化测试与英文时长单位间距 | 安全修复；前端全测/ESLint/类型检查/生产构建通过，GitHub CI/安全扫描待完成 |

| 2026-10-26 | `f8daec67f` | 修正 v0.2.18 部署镜像 Go builder 为 1.27.3，匹配 backend/go.mod | 镜像构建修复 |

| 2026-10-26 | `b65d97539` | 对齐 v0.2.18 新增管理员服务/代理处理器/支付路由参数的 unit 测试夹具；`go test -tags=unit ./...` 全量通过 | CI 修复 |

| 2026-10-26 | `c83a78b88` | 图片工作台 Markdown 依赖安全升级：streamdown/math、KaTeX、DOMPurify 锁定修复版本并通过生产 audit/599 项测试 | 安全修复 |

| 2026-10-26 | `823e1ca7d` | 登记 v0.2.18 上游合并候选、版本同步与本地验证结果；待 GitHub 门禁和 23 服务器发布 | 发布候选台账 |

| 2026-10-17 | `d4d3da27dcb0be57b5f3d601ebfaad5cdab0a2c0` | 公开价格按官方目录与分组倍率报价，图片独立倍率及按次两位小数；保留公开范围、缓存和鉴权边界 | 公开价格修正 |

| 2026-10-16 | `3ae19569fb96ddf58e2e7047b917bf877130ac1a` | 记录 v0.2.17 生产镜像、蓝绿状态、备份、探测和线上验收证据 | 发布证据 |

| 2026-10-16 | `67054ae3170f7cfebc9238e1589d5e9d280a7c92` | 最新生图渠道/优化开关/取消与提交保护、用户隔离桥接、原子路由初始化及公开价格 API；Wire 重生成 | 生图/价格接口 |
| 2026-10-16 | `cec41bb961868af820cd08a41124f5b4196b96e6` | 清理导入生图源码尾随空白，不改变行为 | 格式 |
| 2026-10-16 | `b0a02a3304a0a78cdd003ddda1dd23ba02c03084` | 已审上游 v0.2.17：chore: sync VERSION to 0.2.17 [skip ci]；随 0477bb8bf 合并 | 上游同步 |
| 2026-10-16 | `71e6b6a9717064b61826d7e5bc480a5f4b50d9cf` | 已审上游 v0.2.17：test(responses): 模型改写转发测试夹具补齐上游 created_at；随 0477bb8bf 合并 | 上游同步 |
| 2026-10-16 | `f2e5b55f3e8069df1c02a9a27af537b5fdefa64e` | 已审上游 v0.2.17：test(responses): 模型改写转发测试夹具补齐上游 created_at；随 0477bb8bf 合并 | 上游同步 |
| 2026-10-16 | `bdfe215cbb06f5089112873b14c34c538fc37118` | 已审上游 v0.2.17：fix(responses): 网关送出的 Responses 对象一律带 created_at，修复 grok-build 反序列化失败；随 0477bb8bf 合并 | 上游同步 |
| 2026-10-16 | `1b92038eaf60674e622dcd90d13d79642c422a6f` | 已审上游 v0.2.17：fix(payment): fix EasyPay order queries and confirm notifications before crediting；随 0477bb8bf 合并 | 上游同步 |
| 2026-10-16 | `86f844304591800be66bafa4454c4a5bc8e02514` | 已审上游 v0.2.17：fix(openai): evaluate retirement after public alias projection；随 0477bb8bf 合并 | 上游同步 |
| 2026-10-16 | `f37b69b77934ab2479b41178ef65ea337cc18041` | 已审上游 v0.2.17：fix(payment): treat Alipay refund query errors as pending and delay not-found failure；随 0477bb8bf 合并 | 上游同步 |
| 2026-10-16 | `83337a0c6547037fbd122a6dcf0f6cc71679db08` | 已审上游 v0.2.17：fix(payment): query Alipay refund status and close unsupported order types；随 0477bb8bf 合并 | 上游同步 |
| 2026-10-16 | `44e35fbf844059c9937c8d910f3da5fdfe0810dc` | 已审上游 v0.2.17：fix(payment): finalize failed pending refunds atomically；随 0477bb8bf 合并 | 上游同步 |
| 2026-10-16 | `f996b0bfaae10d0894aaf7edced956805ad4229f` | 已审上游 v0.2.17：fix(payment): load Stripe client secret from the local order snapshot；随 0477bb8bf 合并 | 上游同步 |
| 2026-10-16 | `7c6f70680d76faf2b8e0a2df3669b8966c410f97` | 已审上游 v0.2.17：fix(payment): validate order types and keep refund deductions while pending；随 0477bb8bf 合并 | 上游同步 |
| 2026-10-16 | `26aab6dc076059efb919d8b88ce33b2b27fde246` | 已审上游 v0.2.17：fix(openai): respect GPT-5.5 retirement on ChatGPT upstreams；随 0477bb8bf 合并 | 上游同步 |
| 2026-10-16 | `c2cca510f2dc46f400bd8f9dcc4a5de55859cf51` | 已审上游 v0.2.17：revert(accounts): restore inline account filters (#7853)；随 0477bb8bf 合并 | 上游同步 |
| 2026-10-16 | `64211de8defd7144c1e99f72770278adeae3c2a5` | 已审上游 v0.2.17：feat(gemini): 兼容入口转发思考档位并流式返回思考摘要；随 0477bb8bf 合并 | 上游同步 |
| 2026-10-16 | `9d3cc4507ff773e8f52e7340f20a5ffcfe8df22f` | 已审上游 v0.2.17：fix(antigravity): keep legacy default passthroughs and bill Claude 5.5 tier IDs at base rates；随 0477bb8bf 合并 | 上游同步 |
| 2026-10-16 | `d19265ddb218c79e951011e6dec54fe17a215223` | 已审上游 v0.2.17：fix(gateway): 拒绝含 OpenAI 网关 OAuth 的 composite 歧义路由，防止凭据误入 Anthropic 管线；随 0477bb8bf 合并 | 上游同步 |
| 2026-10-16 | `1774b79dcbf9ba25a007772c015d29758b7fdbc2` | 已审上游 v0.2.17：fix(zhipu): 修正 GLM Coding Plan 5h/weekly 用量窗口标反；随 0477bb8bf 合并 | 上游同步 |
| 2026-10-16 | `92c9433d40db69b00f8e158fc573e2b796c4a678` | 已审上游 v0.2.17：chore: update sponsors；随 0477bb8bf 合并 | 上游同步 |
| 2026-10-16 | `feab6d80dc09fa2d64894d20cdca64fb4e460931` | 已审上游 v0.2.17：fix(antigravity): preserve tool_result images, native Gemini functionCall/thoughtSignature, and composite /v1beta routing；随 0477bb8bf 合并 | 上游同步 |
| 2026-10-16 | `2a8cb088af205586b514a27f6a63e9bcf7adb4e6` | 已审上游 v0.2.17：feat(apicompat): configure minimum output token floor；随 0477bb8bf 合并 | 上游同步 |
| 2026-10-16 | `373d43533a0fa06e1993af1eedd61154db8ebfb0` | 已审上游 v0.2.17：feat(antigravity): support Gemini 4 Argon and accurate upstream model catalogs；随 0477bb8bf 合并 | 上游同步 |
| 2026-10-16 | `16611a8ee0b459ee002d50efb5a90d9d06d92ff0` | 已审上游 v0.2.17：fix(openai): isolate Codex imports by workspace；随 0477bb8bf 合并 | 上游同步 |
| 2026-10-16 | `7de15113c77cf6d3c431b1840c6997d561cc634d` | 已审上游 v0.2.17：fix(openai): exclude OAuth accounts from web search emulation；随 0477bb8bf 合并 | 上游同步 |
| 2026-10-16 | `26e55cf332e73ae25ae0e17f1e0ef90bcbf03e54` | 已审上游 v0.2.17：fix(openai): emulate web_search on /v1/messages for OpenAI API Key accounts；随 0477bb8bf 合并 | 上游同步 |
| 2026-10-16 | `867563ae76f3ff99ed20dfed93ee216a7939ce3f` | 已审上游 v0.2.17：fix(gateway): honor Anthropic protocol base URLs；随 0477bb8bf 合并 | 上游同步 |
| 2026-10-16 | `c6c9935ae37035ba69555701e2fb103ab4993f5e` | 已审上游 v0.2.17：feat(gemini): 补齐 Gemini 4 Argon 计费；随 0477bb8bf 合并 | 上游同步 |
| 2026-10-16 | `14cd5871752dabfc38069e9a7d87f282da0c9eda` | 已审上游 v0.2.17：fix(gemini): 每个上游错误响应只检查一次错误策略；随 0477bb8bf 合并 | 上游同步 |
| 2026-10-16 | `20c4bf5ae59e4cb94669165436bb57ee16c41cb3` | 已审上游 v0.2.17：fix(gemini): Vertex SA 已不存在时账号置为 error 并换号；随 0477bb8bf 合并 | 上游同步 |
| 2026-10-16 | `89ad4c2caa0a2c9f5a393f9d1c9c7e3c73f7c3b3` | 已审上游 v0.2.17：fix(gemini): Vertex 共享容量不足的 429 不冷却账号，改为同号退避重试；随 0477bb8bf 合并 | 上游同步 |

| 2026-10-14 | `c76322ded955b66ad10063cf168c430d5a15abbb` | 工单 PostgreSQL 测试按外键顺序清理消息、工单和用户；避免新非级联外键阻断后续用户/订阅套件清理 | 工单集成测试隔离 |

| 2026-10-14 | `b219ac6b4675e4e7c82ea82907cd990ee957367b` | 工单上限 metadata 断言检查类型转换 | 工单测试 |

| 2026-10-14 | `29eecc52dc734a22fd1e58379b07986074dca312` | 用户工单列表及回复断言检查实际响应结构 | 工单测试 |

| 2026-10-14 | `baff4612d6217f54e72d33716a97cc0257330e0f` | 补齐用户与管理员工单剩余响应类型检查，保持实际响应断言 | 工单测试 |

| 2026-10-14 | `97a9ba465d775896c99f9afab90acfa2f9509704` | 工单 SQL rows 关闭返回值按仓储惯例处理，管理员测试断言检查类型转换；针对仓储/管理员重新测试及完整 lint | 工单发布质量门禁 |

| 2026-10-14 | `8ac38996b738dfa2263c01fe4a58bf44c17e110e` | 工单主题覆盖登记、运营移动卡片与桌面键盘滚动区并存；监控测试验证动态目录默认关闭、配置保留及失败恢复，含 Kiro 维度 | 工单/监控/运营主题回归 |

| 2026-10-14 | `9c2cca9e627291bc719bada3d57de23b625a4180` | 已审上游 v0.2.16：chore: update sponsors；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `4d9ac3e482106d2da3a39fe3e546d8d6801f1cc1` | 已审上游 v0.2.16：chore: sync VERSION to 0.2.16 [skip ci]；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `b669dc6daf1a9909b02ecf1f9cb692d88875e086` | 已审上游 v0.2.16：test(frontend): 将模型白名单回归用例纳入 CI；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `c4bdc484753acc95f9a775854af303146389286c` | 已审上游 v0.2.16：fix(haiku): 修正采样边界、默认模型配置与 lint；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `26f70c6a873bbeed126f1944068a7eb183c89f16` | 已审上游 v0.2.16：fix(gateway): wire Claude Haiku 5.5 into Responses bridge；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `cfbbfd6b3b41bbdeee748e25d8aa3de866b811c7` | 已审上游 v0.2.16：fix(antigravity): isolate image model rate limits；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `43a3c197cb7663582ad1b6b21c761b84776193c9` | 已审上游 v0.2.16：fix(gemini): 显式缓存恢复流程区分账号已删除与暂不支持缓存，上游必已过期后作废意图；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `2023c290e1bbfa63e3f05bdddeeae1f264b8e637` | 已审上游 v0.2.16：fix(account): 计数、Bedrock 与重试耗尽入口把上游模型交给错误处理；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `492c63059980ea5797cc2c34ba642ffee9a56aee` | 已审上游 v0.2.16：fix(gemini): satisfy test lint；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `ba2a71733272b75e948c28a6fb41ffa506a40edc` | 已审上游 v0.2.16：fix(gemini): preserve images from tool results；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `8b74741efe35a42c67bbb35b821af9a12aca2c24` | 已审上游 v0.2.16：fix(groups): 广场 Vary 保留 Origin，分组译文语言代码统一大小写；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `fc82e831026a15eaf609cc1f7cd4d4a3690e5cad` | 已审上游 v0.2.16：fix(account): 显式模型级 401 规则在网关故障转移入口生效；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `26b31a83e4190a3b38bce112fc597defbfb9515b` | 已审上游 v0.2.16：fix(gemini): 显式缓存修改串行化、失败回滚，确定金额费用按 Key / 订阅预留；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `43768680d38ccdbd8fffc2cb91d3c1fc778a61c6` | 已审上游 v0.2.16：fix(billing): 取消 GPT-6.1 Sol 订阅长上下文附加费；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `07185812655ec2e0740ca76882879c0b9ae5ee0a` | 已审上游 v0.2.16：fix(codex): raise GPT-6.1 Sol generated context default to 500k；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `daebb7a80c720763a01e5cef8799c030aed0b058` | 已审上游 v0.2.16：fix(gemini): 模型列表与模型详情接口支持 Agent Platform (Vertex) 账号；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `4426593e9d7dc38a009f28da038ac2906a57c17e` | 已审上游 v0.2.16：fix(gemini): 3.6 Flash 兜底价改为官方优惠价；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `f0ee427f0ad2f7eab6ab8f095ba05041af3a48f8` | 已审上游 v0.2.16：feat(gemini): 显式缓存存储价内置官方价并按 Pro / Flash 系列兜底；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `05d7946af84228589e5a6a8d8b6bc08d686ba778` | 已审上游 v0.2.16：fix(gemini): 显式缓存错误透传收窄到上游网关账号，延长沿用创建时计费口径；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `c9e4b267b6fac1f00060eab983e606f7a2b2d4fc` | 已审上游 v0.2.16：fix(account): 同步上游模型失败时显示后端返回的错误原因；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `6f9b02f12c3d414ed324460a0e82d7793a471f72` | 已审上游 v0.2.16：feat(gemini): Vertex 服务账号支持同步上游模型列表；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `1c68f9996df8e0bd7933d94d4ca826bc3dc570c7` | 已审上游 v0.2.16：feat(gemini): 适配 AI Studio AQ. 格式 Key；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `2588675ce7c0fa13189379489cc4edabe48f6fcd` | 已审上游 v0.2.16：fix(gemini): 第三方上游 API Key 与 Vertex 不再套用 AI Studio 等级和模拟配额；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `81e6ec5346c645fa03d794495198e32e4b910598` | 已审上游 v0.2.16：feat(gemini): Vertex 账号支持 API Key 认证；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `64331a97921bd5a43e7b54ba6a517476c985e8e5` | 已审上游 v0.2.16：ui(gemini): Vertex 显示名改为 Agent Platform (Vertex)；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `3abd64658297f5ec47ad09120a0a26d6081d42de` | 已审上游 v0.2.16：fix(ops): Gemini 原生路由的网关本地错误按错误类型归类；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `d5a802f84a6ae3405bee2a6e0160675785abf237` | 已审上游 v0.2.16：feat(gemini): 支持显式上下文缓存（AI Studio / Vertex / 自建网关上游）；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `3bfd40f5afd820ff7fae32f3f26c75fe3e0dd504` | 已审上游 v0.2.16：fix(gemini): 引用缓存不存在的 403 不再停用账号并换号；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `0f189af8de8374cca7ddd4095a39135fe4725814` | 已审上游 v0.2.16：fix(groups): ignore stale RPM override loads；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `ce6242fca1ef84da4855a92cd80117028b3a99c0` | 已审上游 v0.2.16：fix(quota): recognize international coding endpoints；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `66b7ce08e710ec5f9c5206c292ffcf3972fbe8cc` | 已审上游 v0.2.16：fix(frontend): show full account group names；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `29b2d721f46bddf5dc2555aad4adc063e0181d3b` | 已审上游 v0.2.16：test(web): use shipped SVG asset in embedded frontend tests；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `5753552b958084a7695fec7dfd923e30304ee108` | 已审上游 v0.2.16：fix(gemini): preserve authorization URL error messages；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `8e3d75b57b59b6bf8e9e695af27dab70ac360109` | 已审上游 v0.2.16：fix(monitor): refresh cached availability on automatic reload；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `bd2f53b855b79c6c20f9dee2187c78fa4ab7158c` | 已审上游 v0.2.16：fix(groups): reject nonpositive rate multiplier edits；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `d01628975d9f4d2d3ac9f9792df1bc5946a87061` | 已审上游 v0.2.16：fix(select): preserve keyboard input during IME composition；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `2bfc49477c0860058d2ff27d8ca40b0c3a1ca31c` | 已审上游 v0.2.16：fix(ops): initialize custom time ranges in local time；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `9a51333101a849bb948abf94c5ed53682e373edd` | 已审上游 v0.2.16：feat(groups): 分组名称与描述支持多语言；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `d56f5e787976c8b2a7bd471b9a3c30b0ccee50c1` | 已审上游 v0.2.16：feat(gateway): adapt Claude Haiku 5.5；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `ba280b3d5ea4d71e2f15fdb56ce60c4a05f422c1` | 已审上游 v0.2.16：feat(ops): show account names in request details table；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `daa79157491f25939b502f5c040eb11768a46e30` | 已审上游 v0.2.16：fix(deps): update SheetJS past expired security exceptions；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `63800c50d462efc6436e96b9dd46ae8f98a054bc` | 已审上游 v0.2.16：fix(gateway): guard structured-input fallback against unsafe retries；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `f7f1112cdab09e9bee982d77ae253d5d20a56e73` | 已审上游 v0.2.16：fix(deps): update Vue and source map security patches；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `c15d858eca81b269c41ba3bc161f923b179a860c` | 已审上游 v0.2.16：fix(gateway): preserve Responses semantics in chat fallback；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `a46249aac5611fca71fb0d955ad19be7602aca71` | 已审上游 v0.2.16：test(account): 补充临时不可调度作用范围单元测试；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `5a25507dcbb33fc40e3ef0659af210f206229a31` | 已审上游 v0.2.16：feat(account): 临时不可调度规则新增作用范围 scope 选项；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `983cf297da59e3be23b5e3f2c4eded945b53f408` | 已审上游 v0.2.16：fix(gateway): retry rejected structured input through chat endpoint；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `69d6d106fd365d8ed23b5a1c82eb3a968acc1454` | 已审上游 v0.2.16：fix(monitor): allow adding missing platforms in v2 settings；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `c4224045dc5cbf16f40c7b31aeb639aa0e211101` | 已审上游 v0.2.16：fix(payment): calculate QR countdowns from elapsed time；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `27de27ac6496e647c59866d9ba57de61ac356771` | 已审上游 v0.2.16：fix(risk-control): remove deleted groups from moderation scope；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `a56720855cf0c3ca38aea6da2a24c73e57ec1342` | 已审上游 v0.2.16：fix(ui): refresh countdown when tab becomes visible；随 1905ee5ce 合并并跑完整回归 | 上游同步 |
| 2026-10-14 | `f48866958b1ddcda57dab6844b6a3ade7783bc2d` | 已审上游 v0.2.16：fix(openai): only inject the Codex image generation bridge for OpenAI accounts；随 1905ee5ce 合并并跑完整回归 | 上游同步 |

| 2026-10-14 | `68ebc5b1235ba937df54703f5538d93ce24901e8` | 站内工单用户隔离、管理员队列、事务并发边界、严格 JSON、独立 Redis 限流和顶部导航；本地安全冒烟报告见 `docs/archive/SUPPORT_TICKETS_SECURITY_SMOKE.md` | 工单/导航 |
| 2026-10-14 | `92ed23164b716dc19015519dbc3addb74fafb6eb` | 支付查单测试使用 any 满足仓库 gofmt rewrite 规则；同版本 golangci-lint 全仓 0 issues，provider unit 通过 | 支付安全 CI |
| 2026-10-14 | `910c44bc2af2250760ee24fbc13dd8e6147f01eb` | EasyPay USDT 回调通过同一 provider 实例主动查单；签名、PID、订单号、GM 流水、类型、金额、支付状态和链上哈希全部匹配后才入账；失败保持 PENDING、写审计并返回 503；RMB EasyPay 保持原路径 | GM/EasyPay USDT 回调安全 |
| 2026-10-14 | `9d9e982f62ef395c8248fd21f56bf83ac21a173d` | 修复 EasyPay 创建签名重组为成功回调：拒绝未知/重复/缺失字段、错误 PID/签名类型/支付类型，绑定订单支付方式并拒绝 return_url userinfo 注入；真实攻击载荷回归通过 | EasyPay 回调防重放 |
| 2026-10-10 | `e13f039def8150f4c0f5d9b2cb9ed272bded612e` | 整合上次发布后的发票实名认证/先保存后税费续付、移除固定单数上限与最新教程调整；保留支付限流、赠送与主线分页/鉴权/酒馆；新增 255 退役教程迁移；89 项相关前端回归及后端发票/教程 unit 通过 | 最新本地代码/发票/教程 |
| 2026-10-10 | `de64c5d652adbb3b1b61e4e6444242ee1c933f0b` | 验证 256 迁移的禁用平台/模型/空范围保留、幂等与 14 维度默认值；账号筛选测试等待延迟重载并卸载组件，避免测试结束后遗留请求；专项 6 测试通过，集成测试编译通过 | 发布回归测试 |
| 2026-10-10 | `9ca791252b453f8fa7d793880e776333a2f8c2fc` | 被动监控平台目录补齐、后台完整开关及 V3 跨平台分组卡片键；保留禁用/模型/分组/空配置；55 项前端监控测试、后端监控 unit、类型/lint 和 PostgreSQL SQL 验证通过 | 渠道监控 |
| 2026-10-09 | `f3c44168d41b3d8e7be60ac42724b716ae08a7f5` | Go 1.27.2、x/net 0.60.0 安全修复与工具链适配；出站 HTTP2Config 健康探测保留协议/代理行为，服务端独立超时和旧 GOAWAY 重试兼容；govulncheck 零可达漏洞、golangci v2.14 零问题、协议及内存专项通过 | 安全/HTTP2/CI |
| 2026-09-29 | `856a7146a2e66fa855f45ace7a6e67cbc5e3657b` | 登记 v0.2.10 服务器发布、镜像与备份；无业务改动 | 发布记录 |
| 2026-09-29 | `173eb0aa3034c053972d2590ceb04e1d28f0dea4` | 修复教程组件全角空格和事务 rollback errcheck；保持发布与权限语义 | CI 修复 |
| 2026-09-29 | `0b7ab5f1cec997440fd851282ab8558c9e3c6e1a` | 教程发布管理、共享客户端配置、工作台提示词优化和跨平台托管路由；初始化事务保护，保留授权/计费及上游修复；新增 240_help_documents 至 254_smart_route_cross_platform，验证见本日候选记录 | 功能整合 |
| 2026-09-24 | `d75d183871a2d7e08e7a7fe531f395e5dac2a6c9` | 记录 0.2.8 生产镜像、备份、蓝绿切换与验收；无业务代码变更 | 发布记录 |
| 2026-09-21 | `d2a747d7e7ba24bf9d6ce9e4a4dfee32aa3bdfbc` | 显式忽略 multipart 校验后临时文件清理错误，保持原行为并通过 errcheck | 图片工作台/CI |
| 2026-09-21 | `bfa65c190faa1c2124c719725435013eff93e0cb` | 内嵌图片工作台、受限桥接和隔离内部密钥；保留既有网关计费与优先级；新增 239 迁移和两套前端 CI | 图片网关/密钥/前端/部署 |
| 2026-09-18 | `fa40c17b2003bb3c0db38de6b0ba31a0e3147cd2` | 上游测试适配 Aivoza i18n 弹窗、分页跳转按钮及签到历史分页响应；保留行为断言 | 测试 |
| 2026-09-18 | `81ecaccffffe8ed38902a0271310cf15e6497253` | 签到验证码自适应、统一开关、模型列表及端点紧凑布局 | 前端/主题 |
| 2026-09-17 | `502c64c966e4a8064f5c3cbb3dbfc7a86901cd1b` | 触发 v0.2.5 发布候选的完整 CI 重跑；不改变代码树和业务行为 | CI/发布 |
| 2026-09-17 | `567959c0433a1d402734c7303acf164c847d981e` | 修复 v0.2.5 CI 测试夹具参数并升级 gRPC 依赖至无已知可修复漏洞版本；不改变业务行为 | CI/安全 |
| 2026-09-12 | `76f3f2594dc44790dcb6201231ac8f4e41a3bbdb` | 多项客服配置、旧文本兼容、统一客服弹窗和链接协议校验 | 前端/客服 |
| 2026-09-12 | `4d4419f1b7dbaf2b337c808f0b8300c80083a792` | 处理配额查询 Close 错误及缓存类型异常，测试连接清理显式处理；通过 errcheck | 注册/质量 |
| 2026-09-12 | `ce3d39a4d9eac521bbb73625d259c3289f0f58a9` | 登记新增注册防护页面，视图覆盖从 90 更新至 91，保留完整性断言 | 测试/主题 |
| 2026-09-12 | `ac36c2401a3bf6c2bd502fa557bc17ed80740ad8` | 注册防护、原子来源配额和管理页面；包含上次界面快照 | 注册/风控 |
| 日期 | 提交 | 说明 | 责任域 |
| --- | --- | --- | --- |
| 2026-09-11 | `6c56e55eaffb7ebabcc6ba5c40bcdcfbe3e4a6cf` | 统一筛选/控件布局，日期弹层视口定位及焦点恢复，顶部客服与社群入口 | 前端/主题 |
| 2026-05-19 | `9c65bb8d6` | feat: add theme-aware logo and preview deploy config | 品牌/部署 |
| 2026-05-20 | `9a05e6d83` | feat: add project mihomo proxy management | Mihomo |
| 2026-05-21 | `625f2ff3a` | feat: refine multi-port proxy management | Mihomo |
| 2026-05-21 | `e3c1062b7` | chore: update default multi-port proxy ports | Mihomo/部署 |
| 2026-05-22 | `332921be4` | fix preview mihomo controller deployment | Mihomo/部署 |
| 2026-05-27 | `1a04f35aa` | feat: improve project mihomo proxy routing | Mihomo |
| 2026-05-27 | `822b4a87f` | feat: assign accounts from project mihomo pool | Mihomo/账号 |
| 2026-05-28 | `72e9ed14a` | fix: improve project mihomo proxy handling | Mihomo |
| 2026-06-11 | `455f3a2a3` | feat: add account import groups and batch testing | 账号管理 |
| 2026-06-11 | `f738f7a70` | fix: include legal docs in docker build | 构建/法律文档 |
| 2026-06-12 | `c1c65040f` | feat: add public access guard | 访问安全 |
| 2026-07-01 | `b310b6801` | fix: prefer higher account priority | 账号调度 |
| 2026-07-02 | `3373360fc` | chore: set preview domain to flowai.cyou | 域名/部署 |
| 2026-07-02 | `bf465a3c3` | fix: improve project mihomo subscription compatibility | Mihomo |
| 2026-07-03 | `7e6a21a45` | fix: qualify grouped account scheduling query | 账号调度/SQL |
| 2026-07-03 | `4bb0ec81e` | chore: bump version to 0.1.142 | 版本 |
| 2026-07-06 | `3cb924ad9` | feat: improve upstream tracing and announcement popup | 诊断/公告 |
| 2026-07-07 | `dd945ded6` | feat: harden registration and deploy contact updates | 注册/部署 |
| 2026-07-07 | `38a8f8dc3` | feat: support static project mihomo sources | Mihomo |
| 2026-07-08 | `5a05a2d96` | feat: improve project mihomo proxy management | Mihomo |
| 2026-07-08 | `a7f544b54` | feat: redesign notification email templates | 邮件 |
| 2026-07-08 | `551e2c533` | chore: use prebuilt preview image deployment | 部署 |
| 2026-07-08 | `491c656d7` | fix: use semver for preview image builds | 构建 |
| 2026-07-10 | `ad5816474` | fix: align flowai priority semantics after upstream sync | 账号调度 |
| 2026-07-10 | `dcccd801c` | fix: restore low-value account priority | 账号调度 |
| 2026-07-10 | `5f08828fa` | fix: satisfy ci lint after upstream sync | CI |
| 2026-07-10 | `fd0874431` | feat: add configurable community group link | 站点配置 |
| 2026-07-11 | `4dbc8c83f` | feat: improve community settings and database backup image | 站点/备份 |
| 2026-07-11 | `0b92464bb` | feat: add user subscriptions feature flag | 订阅 |
| 2026-07-11 | `68f8815c0` | test: update settings API contract | 设置测试 |
| 2026-07-13 | `80275b533` | fix: prefer higher account priority values | 账号调度 |
| 2026-07-13 | `71a8c43ea` | fix: preserve applied migration checksum | 迁移 |
| 2026-07-13 | `562193408` | fix: define priority one as highest | 历史语义漂移 |
| 2026-07-13 | `2977d946a` | test: align priority ordering after upstream sync | 账号调度测试 |
| 2026-07-15 | `91d6a3d64` | fix: preserve Aivoza compatibility with v0.1.156 | 兼容性 |
| 2026-07-16 | `eda0be6aa` | feat: improve account testing and registration flow | 账号/注册 |
| 2026-07-16 | `d27697bc6` | test: update Project Mihomo admin service stub | Mihomo测试 |
| 2026-07-16 | `0f97772e0` | test: complete Project Mihomo admin service stub | Mihomo测试 |
| 2026-07-17 | `6bc2766a2` | build: increase frontend heap for Docker images | 构建 |
| 2026-07-18 | `f9957a098` | feat: optionally credit recharge fees to balance | 支付 |
| 2026-07-21 | `e50df5a50` | feat(payment): allow disabling subscription fees | 支付 |
| 2026-07-21 | `696af4af3` | fix(security): upgrade axios to 1.18.1 | 依赖安全 |
| 2026-07-22 | `ea2ed4fcf` | feat(security): add automatic login IP bans | 访问安全 |
| 2026-07-22 | `a3076680d` | fix(security): upgrade x/text for GO-2026-5970 | 依赖安全 |
| 2026-07-22 | `d8c9b6f42` | refactor(security): isolate auth ban Redis counter | 访问安全 |
| 2026-07-23 | `4cf5d6265` | fix(security): redact upstream addresses from client errors | 错误安全 |
| 2026-07-24 | `9e30d4e88` | fix(payment): clarify recharge fee notice | 支付/i18n |
| 2026-07-26 | `ba2dea7ba` | feat(checkin): add secure daily balance rewards | 签到 |
| 2026-07-26 | `843443b7b` | fix(checkin): handle query row cleanup | 签到 |
| 2026-07-26 | `e38b0974a` | feat(checkin): add configurable reward modes and shortcuts | 签到 |
| 2026-07-26 | `4e02a67d6` | refactor(checkin): polish navigation entry points | 签到/UI |
| 2026-07-27 | `8e93556fa` | feat(checkin): separate lucky odds and settle to cents | 签到 |
| 2026-07-28 | `8797a4ef2` | feat(checkin): add weighted lucky reward tiers | 签到 |
| 2026-07-31 | `fa72c3c6b` | feat(checkin): show rewards in balance history | 签到/UI |
| 2026-07-31 | `e0c7e13b3` | feat(checkin): label lucky balance history | 签到/UI |
| 2026-08-02 | `f7a9bb86c` | feat(checkin): reduce rewards for unrecharged users | 签到/风控 |
| 2026-08-03 | `710b1bc92` | feat: add admin email broadcasts | 邮件 |
| 2026-08-03 | `cdffe4a5e` | fix: prevent duplicate email broadcast delivery | 邮件/幂等 |
| 2026-08-03 | `afc7f17cd` | fix: make email broadcast delivery at-most-once | 邮件/幂等 |
| 2026-08-05 | `0bf8327c9` | fix: retry OpenAI model capacity failures | OpenAI调度 |
| 2026-08-08 | `d85df51f4` | feat: add self-service invoice applications | 发票 |
| 2026-08-08 | `79959dba2` | fix: satisfy invoice lint checks | 发票/CI |
| 2026-08-08 | `2b91558e1` | feat: make invoice integration settings editable | 发票 |
| 2026-08-08 | `ae9d2066d` | feat: apply invoice fee payer policy | 发票 |
| 2026-08-08 | `bc1434464` | fix: update nanoid security patch | 依赖安全 |
| 2026-08-08 | `1623194bb` | feat: show invoice status on payment orders | 发票/订单 |
| 2026-08-09 | `bfadfec88` | feat: harden signup and check-in grant controls | 注册/签到 |
| 2026-08-09 | `8674c62c2` | test: check abuse guard interface assertion | 签到测试 |
| 2026-08-12 | `b91f93064` | fix(i18n): restore account threshold translations for 0.1.175 | i18n |
| 2026-08-12 | `96082d695` | chore(i18n): deduplicate merged threshold copy | i18n |
| 2026-08-16 | `ec0198a11` | fix: align Docker Go toolchain with go.mod | 构建 |
| 2026-08-18 | `826326132` | fix(auth): enforce registration email risk policy | 注册 |
| 2026-08-20 | `6a711a76e` | feat: add invoicing and USDT payment flows | 发票/USDT |
| 2026-08-23 | `16517e464` | chore: snapshot sub2api-flowai local changes | USDT配置快照 |
| 2026-08-23 | `69ba15b7a` | feat: consolidate USDT payment integration | USDT |
| 2026-08-23 | `9013ea7f0` | fix: complete merged USDT cashier wiring | USDT |
| 2026-08-23 | `cd6e05c6e` | feat: finalize USDT payment gateway deployment | USDT/部署 |
| 2026-08-24 | `c9d406e28` | fix(usdt): harden payment gateway configuration | USDT |
| 2026-08-24 | `783426c12` | fix: satisfy backend CI checks | CI |
| 2026-08-24 | `d5bf81b58` | fix: make nil assertions lint-safe | CI/测试 |
| 2026-08-24 | `720ffa185` | fix: keep sqlmock cleanup from failing unit tests | CI/测试 |
| 2026-08-24 | `106676f6a` | test: align failover fixtures with priority policy | 调度测试 |
| 2026-08-24 | `87ece0b48` | test: align schedulable projection integration order | 调度/SQL测试 |
| 2026-08-25 | `aeac5e5d3` | fix: preserve production migration checksum | 迁移 |
| 2026-08-25 | `453ffc9fa` | fix: support deny-all user concurrency | 并发/注册 |
| 2026-08-29 | `f6828cd9c` | fix: make account priority 1 highest | 账号调度 |
| 2026-08-29 | `b77636d2c` | feat(payment): replace BEpusdt with GM through EasyPay | 支付/GM |
| 2026-08-30 | `52d8138e2` | test: align schedulable projection with priority policy | 调度/SQL测试 |
| 2026-08-30 | `e3fd418b7` | feat(payment): open GM checkout popup and sync status | 支付/GM |
| 2026-08-31 | `444c961a4` | feat(payment): add recharge bonus tiers and USDT limits | 支付/GM |
| 2026-09-01 | `213b3fcf7` | feat(flowai): harden check-in and add reactivation broadcasts | 签到风控/邮件召回 |
| 2026-09-02 | `4dc03354a` | feat(flowai): verify check-in modes in confirmation dialog；普通/幸运签到确认弹窗分别完成 Turnstile 校验 | 签到/i18n |
| 2026-09-03 | `beed8a2f4` | feat(flowai): add API key smart routing；新增智能路由、渠道监控 V3 展示层和中英文 locale | API key/渠道监控/i18n |
| 2026-09-03 | `46d3b617e` | fix(flowai): satisfy smart routing lint；修正 De Morgan 表达式和测试类型断言错误检查，不改变运行时路由语义 | CI/智能路由 |
| 2026-09-03 | `6c16703c7` | fix(flowai): update settings API contract；补齐 `smart_routing_enabled=false` 的公开设置契约测试 | CI/智能路由 |
| 2026-09-09 | `04661fec1` | chore: release Aivoza 0.2.3；仅更新嵌入式应用版本，不改变上游基线或 Aivoza 业务契约 | 版本/发布 |
| 2026-09-09 | `af997094b` | test: align upstream 0.2.3 fixtures；适配上游路由认证链、Pinia/API mock 和英文账号管理 i18n key，不改变运行时业务契约 | CI/测试/i18n |
| 2026-09-09 | `76b125bb1` | test: update upstream 0.2.3 service fixtures；补齐上游接口变更后的单元测试夹具，不改变运行时业务契约 | CI/测试 |
| `ef38fe7a6eb19ed15171af535e941c0176da765e` | Revert "chore: sync VERSION to 0.1.163 [skip ci]" | 历史版本同步及回退，最终版本以 0.2.4 为准 | 契约及完整 CI |
| `e63167456673345a31e0c63eed9ef91bee7ceba1` | chore: sync VERSION to 0.1.163 [skip ci] | 历史版本同步及回退，最终版本以 0.2.4 为准 | 契约及完整 CI |
| `79c83f43d4261420fe92e47092c5a4e3c1ed2d29` | Aivoza 主题、首页、明暗模式、可访问性、订阅有效期开关；保留全部素材和独立迁移 | 前后端/部署测试与迁移验证 |
| `fc9632b9038aa583fbaa30b996e0aa0cc1ab9b7b` | 合并适配：开关可访问名称、订阅测试夹具、中英状态 key、实际发布 Dockerfile 首页资源 | 前后端/部署测试与迁移验证 |
| `cb4d0bf57b8b9fb1ac44764e9db25200c7f29684` | AIVOZA_ROLLING_DEPLOY=true 跳过启动时跨进程并发槽清扫，TTL 清理保留；保护滚动部署中的旧请求 | 前后端/部署测试与迁移验证 |
| `b4a79197bf011474137a633cdb0d7ce6be689996` | 两阶段蓝绿发布：验证 digest 和健康后热切 Caddy，只替换应用，保留旧容器并记录回滚状态 | 前后端/部署测试与迁移验证 |
<!-- AIVOZA_LEDGER_NON_MERGE_END -->

## 8. 历史合并提交索引

合并提交本身也要记录，因为冲突解决可能改变文件内容，即使没有新增 feature commit。
以下是当前分支基线之后的合并提交；下一次执行上游合并后，必须把新的 merge hash 和
审阅结论加入标记区。`git merge-base HEAD upstream/main` 变化后，以命令输出为准补齐。

<!-- AIVOZA_LEDGER_MERGE_BEGIN -->
| `3a40bebdf` | 上游 v0.2.32 998890b2d，第一父提交 695efa98a | 逐项核对 7 个冲突文件及 39 个自动合并的共同修改路径；保留国内结算、诊断、RPM、双语分页和自定义 README，无迁移变更 | 已验两父提交、前后端全量回归、定向 race、部署脚本和嵌入式构建；GitHub 与生产另验，见页首 |
| `2acd8ce57` | 上游 v0.2.31 eb78a3370，第一父提交 e25c45de5 | 逐项解决 35 个冲突并核对自动合并，保留三份自定义 README、价格、路由、缓存与生命周期；只新增 253_group_image_price_8k.sql | 仅索引合并 SHA；本地全量 unit、integration、定向 race、三端测试和嵌入式构建通过，发布门禁及线上记录见页首 |
| `3ccdbbbcf` | 上游 v0.2.30 bbdd6de93 | 无文本冲突，保留账号优先级及模型级 WS 限制，见页首；无迁移 | 调度及会话回归通过 |
| `510416ce8` | 合入 f8eebb07a，保持 v0.2.29 | 9 个冲突文件和流式回调处理见页首；无迁移 | 前端 4463 项、类型、lint 通过，后端和 CI 另验 |
| `51e9c5583` | 合并已审上游 v0.2.29，基线见页首审阅记录 | 83 个文件逐块审阅；保留优先级、并发、README 与支付定制，合并 GPT-6.3/Astra、Service Tier 及自动重置更新；无迁移 | 后端全量测试、前端 4417 项、typecheck/lint/build、严格契约与同 SHA CI/安全扫描待核验 |
| `34eac1f49` | 合并已审上游 SHA 87d122ded648e96a74bcdb1c5ab92fabd29cc1b5；仅接收 Modelflare 赞助商资源删除，按用户确认保留 Aivoza 自定义 README | README 三语冲突采用本站版本；服务代码与迁移无上游变更；严格契约通过 |
| `1c8869c827d0f83e216d1f8ad16cdb96f1d64380` | 同步已审上游 v0.2.28（基线见页首及 aivoza-upstream-ref） | 逐块保留本站调度、计费、注册保护、支付、主题与蓝绿发布，接入 Ollama Cloud 和复合平台候选池；已有迁移不变 | 全前端 4385 项、构建、后端 integration、关键 race、Linux lint；同源 CI 完成前不部署 |
| `7dca3758d` | 同步上游 v0.2.27 及其后的 main | 保留本站调度、脱敏、主题与发布流程，补齐上游精简模式分组隔离 | 独立源码副本全量测试、构建及分支契约 |
| `1648c3ee5` | 合并上游 v0.2.26 | 24 文件冲突逐块解决；保留定制鉴权、脱敏、计费和主题，修复心跳跨重试累计 | 全量前后端测试、构建和契约检查 |
| `74bd06ab8` | 功能分支合入 main | 无冲突，保留完整功能分支历史 | 本次合并全量单元测试与构建 |

| 2026-11-21 | `f0c6e6d95` | 合入已审 v0.2.24；7 处冲突保留定制智能路由、密钥拦截及主题；后端核心回归、前端 3548 项测试及构建通过 |

| 2026-11-18 | `121a096f87d7c74ab555e19ba0e5b4a71a41bd3c` | 合入已审上游 v0.2.23；无文本冲突，保留全部 Aivoza 定制；缓存计费、首输出 idle failover、GPT-6.2 与渠道 Ultra Fast 定价 |
| 2026-11-17 | `16736015c` | 合入已审 upstream v0.2.22，保留支付、主题、错误脱敏与 HTML 无缓存约定 | 类型检查、11 项专项与前端构建通过 |
| 2026-11-11 | `b1ca12218` | 合入已审 v0.2.21；9 处冲突保留定制界面及容量切换测试，接入缓存价格与加载状态 | 前端 3460 项及后端专项通过 |
| 2026-11-07 | `f351b8d00` | 合入已审 upstream v0.2.20；20 文件逐块整合，保留注册拦截、工单、教程、生图路由、支付和并发约定；MCP 默认关闭 | 完整测试、严格契约及同源 CI |

| 2026-10-29 | `234c14a61753c7438450fd6053178014b40a9b93` | 合并已审上游 a3298b46 v0.2.19；四处冲突逐块整合 Grok 模型目录诊断、Gemini 同账号重试、分组模型教程及客户端配置，同时保留 Aivoza 教程、图片工作台、站内工单、支付/签到/邮件、渠道监控和调度并发契约；无新增上游 SQL 迁移，GMPay 查单重复参数修复随候选保留 | 上游同步/发布候选 |

| 2026-10-26 | `5779f635a1f89a95babdc484dc9380c4dc0e9fc7` | 合并已审上游 ba81c7fd7 v0.2.18；4 处冲突保留 Aivoza 主题、请求级容量判定与旧管理员密钥兼容入口，接入 Retry-After 退避、Vertex 配额、分范围管理员密钥、Gemini 分组生图开关及按返回图片数计费；新增 246/247/248 增量迁移 | 上游同步/发布候选 |

| 2026-10-16 | `0477bb8bfb648eddbd051bd6f6a59cceed0085fe` | 合并已审上游 b0a02a330 v0.2.17；支付确认保留 USDT 强校验并接入普通易支付查单，保留账号筛选/主题；其余模型协议、退款和计费修复完整接入 |

| 2026-10-14 | `1905ee5ce3359087262204b653430b935a7565c3` | 合并已审上游 9c2cca9e6 v0.2.16；8 个冲突保留智能路由、错误清洗、主题及拖拽 JSON，并接入分组本地化、Vertex API Key、运营账号名称；Ent/Wire 重新生成 |

| 2026-10-14 | `4c969884663455fddf57270a5d0b46700239feea` | 工单主线合入远端支付回调主动查单修复；仅台账追加冲突，保留双方记录 |
| 2026-10-14 | `5e6e51570088647627cc7339ce9f2f65f7867cc9` | 合入当前 Aivoza `origin/main` 的 v0.2.15 生产治理记录；仅 `AIVOZA_CHANGELOG.md` 冲突，保留既有部署/Guardian 证据并追加 GMPay 已部署、Sub2API 待发布状态，支付业务代码无冲突 | 支付安全候选/主线同步 |
| 2026-10-10 | `5481cb33749398679c91cf4a4e8c000e505af2eb` | 合并已审上游 3a6fd1c9d v0.2.15；11 个冲突逐块保留主题、教程共享配置、模型发现、设置路由和较新工具链；接入平台目录及两新平台，新增 242/256 迁移；审阅结论见本日候选 | 上游同步/渠道监控 |
| 2026-10-09 | `09ab7ed2ef7d219576c00b1fc8614a1fe2fbfd06` | 合并上游 5fc0e486c3 v0.2.14；43 个冲突文件逐块保留 Aivoza 支付/邮件/主题/教程/工作台，统一优惠报价与校验，吸收安全修复、TypeSafe 和模型目录；两条增量迁移、测试结果及冲突结论见本日候选记录 | 上游同步 |
| 2026-09-29 | `2bc658f4e2ecee46b7766047f3891870570e56c3` | 合并已审上游 0.2.10，五处冲突逐块保留定制服务与主题；无新增上游迁移，客户端配置验证通过 | 上游同步 |
| 2026-09-24 | `002f9da298b0fa1d014826e4bc8d938dd9a9d7b5` | 合并已审上游 v0.2.8；保留 Aivoza 主题、Studio、支付/签到/邮件/并发契约；逐块处理 13 个冲突及测试适配，新增 238b/239/240 上游迁移，生产旧倍率配置命中为 0 | 上游同步 |
| 2026-09-20 | `e8821fe0db36d24edea75b2b65f9976e076ab094` | 合并已审上游 v0.2.7；保留定制调度接口与 Aivoza 主题，吸收平台参数和移动端模型广场入口；无 SQL 迁移 | 上游同步 |
| 2026-09-18 | `8763b72af0a325f17f2656429ced6b60370118e9` | 合并已审上游 efe9aab1e；四处冲突保留 Aivoza 弹窗、充值赠送、监控和发票，吸收增量修复；无迁移 | 上游同步 |
| 2026-09-16 | `76f1cec2eae3d7a9d8026026fb011f4cbf24a75a` | 合入上游 v0.2.5；逐块解决 51 个冲突文件，保留 Aivoza 主题、优先级 1 最高、-1 并发拒绝、GM/EasyPay、充值赠送、智能路由、签到/邮件防重、注册防护和滚动发布契约；新增两条 238 迁移按完整文件名登记 |
| 2026-09-12 | `469d3af9146bb364c043dc7ca0f12a6a8224d468` | 合入 fix/aivoza-controls-release 新客服功能，无冲突；保留注册防护和视图登记 |
| 2026-09-12 | `081aa696696108b6c59643336350228bf04e2424` | PR 4 合并注册防护及原子配额，保留 Aivoza 契约，238 迁移已上线 |
| 2026-09-12 | `5eb066016e84f0abfff653a5c4b0fa61d54660fd` | 合并已发布 main，无冲突；保留注册功能和上次界面变更 |
| 2026-09-11 | `f7518913e4c56f69102d95715fb1ebf0d0f819c5` | PR 3 合并控件布局发布；保留 Aivoza 行为 |
| 日期 | 合并提交 | 说明 |
| --- | --- | --- |
| 2026-09-09 | `fa931c345` | Merge upstream main 0.2.3；完整合入 260 个上游提交，逐项解决 13 个冲突文件；保留 Aivoza 账号优先级 1 最高、-1 并发拒绝、GM/EasyPay、充值赠送、签到/邮件防重、i18n 和预构建部署，适配上游 GroupModelAllowlist、Codex manifest、MiniMax、上游请求 ID 与渠道策略 |
| 2026-09-02 | `88ad9b765` | Merge upstream main 0.2.0；完整合入 53 个上游提交，无文本冲突和 incoming 删除；保留 Aivoza 优先级、并发、GM/赠送、签到 Turnstile、邮件防重、i18n 和预构建部署，吸收分组定价、推理强度、Fast/free Fast、缓存定价及 WebSocket/Responses 修复 |
| 2026-09-01 | `651b92209` | Merge upstream main 0.1.185 hotfixes；保留 Aivoza 错误脱敏、Project Mihomo、优先级、并发和支付行为，吸收 Kimi 原生 Responses 与 Anthropic fallbacks 清理 |
| 2026-09-01 | `41fda3b26` | Merge upstream main 0.1.185；保留 Aivoza 优先级、并发、GM/赠送、签到 Turnstile、邮件召回和 i18n，吸收定价目录、数据库重试及 Codex/WebSocket 修复 |
| 2026-08-31 | `03c0c8289` | Merge upstream main 0.1.184；保留 Aivoza 优先级、并发、GM/充值赠送和 i18n，吸收 TTFT、compaction、Ollama 与稳定性更新 |
| 2026-08-29 | `ea2096d33` | Merge upstream main 0.1.183 updates；保留 Aivoza 支付布局、i18n 和账号调度，吸收上游流式/定价/智谱团队版更新 |
| 2026-08-29 | `828348048` | Merge upstream main 0.1.183 into sub2api-flowai；保留 Aivoza 调度/i18n/支付/并发，并修正邮箱换绑与注册别名规则冲突 |
| 2026-08-25 | `1e1b7e9ed` | Merge upstream main 0.1.181 into sub2api-flowai |
| 2026-08-24 | `bd3b7b205` | merge upstream main 0.1.180 into sub2api-flowai |
| 2026-08-24 | `75c324cf3` | Merge branch Wei-Shaw main into sub2api-flowai |
| 2026-08-24 | `98aa5c4e7` | Merge upstream main for 0.1.179 release |
| 2026-08-23 | `e95e5c793` | Merge origin/sub2api-flowai into sub2api-flowai |
| 2026-08-20 | `80404e162` | Merge branch Wei-Shaw main into sub2api-flowai |
| 2026-08-20 | `2f8e9a3d8` | Merge origin/sub2api-flowai into codex/usdt-bepusdt-integration |
| 2026-08-20 | `ade58371b` | Merge upstream main into codex/usdt-bepusdt-integration |
| 2026-08-18 | `07530219f` | Merge upstream v0.1.178 into sub2api-flowai |
| 2026-08-16 | `5c797fdec` | Merge upstream main into sub2api-flowai |
| 2026-08-13 | `c27407454` | Merge upstream main into sub2api-flowai |
| 2026-08-12 | `ff655f5e0` | Merge upstream main into sub2api-flowai |
| 2026-08-09 | `a3b4d092d` | merge upstream 0.1.173 into flowai |
| 2026-08-08 | `42657445b` | Merge upstream main into sub2api-flowai |
| 2026-08-05 | `c53613da4` | Merge upstream main into sub2api-flowai |
| 2026-08-03 | `906a07793` | Merge upstream main into sub2api-flowai |
| 2026-07-31 | `02bac999e` | Merge upstream v0.1.169 into sub2api-flowai |
| 2026-07-29 | `95cf05b72` | Merge upstream v0.1.168 into sub2api-flowai |
| 2026-07-27 | `7e360d053` | Merge upstream v0.1.166 into sub2api-flowai |
| 2026-07-26 | `f5f370d65` | Merge upstream v0.1.165 into sub2api-flowai |
| 2026-07-23 | `3c49e128b` | Merge upstream v0.1.164 into sub2api-flowai |
| 2026-07-22 | `bdba2af2a` | Merge upstream main into sub2api-flowai |
| 2026-07-22 | `c834f933d` | Merge upstream v0.1.163 into sub2api-flowai |
| 2026-07-20 | `ee2229043` | Merge upstream v0.1.162 into sub2api-flowai |
| 2026-07-19 | `97ada00f1` | Merge upstream v0.1.161 into sub2api-flowai |
| 2026-07-17 | `b72cf8fff` | Merge upstream v0.1.160 into sub2api-flowai |
| 2026-07-17 | `4777921b9` | Merge upstream v0.1.159 into sub2api-flowai |
| 2026-07-16 | `679f63b4c` | Merge upstream v0.1.158 into sub2api-flowai |
| 2026-07-16 | `8a6dacc08` | Merge upstream v0.1.157 into sub2api-flowai |
| 2026-07-15 | `464096cf5` | Merge upstream v0.1.156 into sub2api-flowai |
| 2026-07-14 | `33348dd72` | Merge upstream v0.1.155 into sub2api-flowai |
| 2026-07-13 | `fdf28670b` | Merge upstream v0.1.153 into sub2api-flowai |
| 2026-07-13 | `bbcf05df3` | Merge upstream main into sub2api-flowai |
| 2026-07-10 | `68b10d81d` | Merge upstream main into sub2api-flowai |
| 2026-07-10 | `56b4c23d3` | Merge origin/main into sub2api-flowai |
| 2026-07-10 | `d55704df9` | chore: sync upstream 0.1.150 |
| 2026-07-10 | `2bfb4f4e0` | Merge origin/main into sub2api-flowai |
| 2026-07-08 | `673e7459f` | Merge origin/main into codex/flowai-theme-deploy |
| 2026-07-06 | `5ed689e30` | Merge origin/main into HEAD |
| 2026-07-04 | `43338ffd0` | Merge branch Wei-Shaw main into codex/flowai-theme-deploy |
| 2026-07-03 | `97e7ae573` | Merge origin/main into codex/flowai-theme-deploy |
| 2026-07-01 | `58f311002` | Merge origin/main into flowai theme deploy |
| 2026-06-22 | `ec51b4112` | Merge origin/main into flowai theme deploy |
| 2026-06-11 | `76525d7d7` | Merge origin/main into flowai theme deploy |
| 2026-06-08 | `438a24d56` | Merge upstream main into flowai theme deploy |
| 2026-06-06 | `3939cccd3` | Merge branch Wei-Shaw main into codex/flowai-theme-deploy |
| 2026-06-03 | `efe64b783` | Merge branch Wei-Shaw main into codex/flowai-theme-deploy |
| 2026-05-30 | `5ac674002` | Merge branch Wei-Shaw main into codex/flowai-theme-deploy |
| 2026-05-29 | `7ed6edabe` | Merge branch Wei-Shaw main into codex/flowai-theme-deploy |
| 2026-05-28 | `56e77c9ff` | Merge branch Wei-Shaw main into codex/flowai-theme-deploy |
| 2026-05-27 | `4b8644cb4` | Merge branch Wei-Shaw main into codex/flowai-theme-deploy |
| 2026-05-26 | `85295c2f6` | Merge branch Wei-Shaw main into codex/flowai-theme-deploy |
| 2026-05-24 | `a993d72e4` | Merge origin/main into codex/flowai-theme-deploy |
| 2026-05-22 | `7e63ea74e` | Merge branch Wei-Shaw main into codex/flowai-theme-deploy |
| 2026-05-20 | `78ed94741` | Merge origin/main into codex/flowai-theme-deploy |
| `d9af7dfe5b744b034cc353d43da68b0aade1538d` | merge: sync upstream 0.2.4 before Aivoza mainline migration | 上游 98d86915b 仅更新版本为 0.2.4，无冲突、无新增迁移 | 契约及完整 CI |
| `70f1706307d26bf7373e217db6131f195522080d` | merge: preserve fork main history for Aivoza mainline | 合入 fork main 历史，无文本冲突、最终文件树未变化 | 契约及完整 CI |
| `511ee924b154c0dbb2e9742b543e8588522fbb1a` | Merge branch 'Wei-Shaw:main' into sub2api-flowai | 保留 Image 2.5/OAuth 生图修复，与优先级及支付无关 | 契约及完整 CI |
| `1239bc23053c9c76492b58d8a32c2a831f5d808b` | Merge branch 'Wei-Shaw:main' into main | 保留既有分支历史；以本次完整契约和 CI 验证最终树 | 契约及完整 CI |
| `ba457492f18fea409c6210d7859b834a4afd9d66` | Merge branch 'Wei-Shaw:main' into main | 保留既有分支历史；以本次完整契约和 CI 验证最终树 | 契约及完整 CI |
| `5bf0543409ee6e8df716774defedcec96e7a62f0` | Merge branch 'Wei-Shaw:main' into main | 保留既有分支历史；以本次完整契约和 CI 验证最终树 | 契约及完整 CI |
| `a67681f5c4a6740d0b4a73567b2e1d782ea2beef` | Merge branch 'Wei-Shaw:main' into main | 保留既有分支历史；以本次完整契约和 CI 验证最终树 | 契约及完整 CI |
| `db0955f68d2494305644c6528229b2ef37635a3b` | Merge branch 'Wei-Shaw:main' into main | 保留既有分支历史；以本次完整契约和 CI 验证最终树 | 契约及完整 CI |
| `199f886533a997fc667e4d2eb27cf25e7c230557` | Merge branch 'Wei-Shaw:main' into main | 保留既有分支历史；以本次完整契约和 CI 验证最终树 | 契约及完整 CI |
| `87b04f16f427d4fcd82686c88083df3cb1897795` | Merge branch 'Wei-Shaw:main' into main | 保留既有分支历史；以本次完整契约和 CI 验证最终树 | 契约及完整 CI |
| `1f2711f042a468719afa478d5cc3cbb2a87223d1` | Merge branch 'Wei-Shaw:main' into main | 保留既有分支历史；以本次完整契约和 CI 验证最终树 | 契约及完整 CI |
| `6c7fcef9a514648fe2aec1715c5e230721ffca8a` | Merge branch 'Wei-Shaw:main' into main | 保留既有分支历史；以本次完整契约和 CI 验证最终树 | 契约及完整 CI |
| `74468f31938e205290e9716c4bf734dab9f3766a` | 主题合并到上游 0.2.4；12 文件逐块解决，保留模型白名单/Toggle/菜单滚动/注册开关/Markdown/MiniMax/排名隐私开关，套用主题样式 | 完整 CI 和严格契约 |
| `0efaa80cefa284cf0f7d423bdfa348f6b95bd6bb` | 合入第一份 PR 的 GitHub 临时 merge ref 检查；无业务变更 | 完整 CI 和严格契约 |
| `3ab944445a425e010cc2b25cd4fe78d488b0dd92` | 合入已通过 GitHub CI 的 main PR #1；无文件变化，保留完整分支历史 | 完整 CI 和严格契约 |
<!-- AIVOZA_LEDGER_MERGE_END -->

## 9. 发布记录模板

每次发布在工单、PR 或发布记录中复制以下字段；不要把密钥、JWT、TOTP、支付 secret
或 SSH 私钥写入文档。

```text
日期/时区：
发布人：
分支：main
发布前 HEAD：
上游基线：
应用版本：
本次 Aivoza 变更（提交 hash + 功能）：
上游合并提交及冲突结论：
契约检查：PASS / FAIL（命令与输出）：
提交台账检查：PASS / FAIL：
测试结果与未运行项：
新增迁移及 checksum/执行结果：
镜像 tag：
镜像 digest：
23 服务器部署目录：
上一版本镜像 tag/digest：
health/settings/public/容器日志：
业务 smoke test：
异常、回滚和未验证风险：
```
