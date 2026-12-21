# 功能接入核对与验收记录

日期：2026-11-30。当前既有工作区：main。本文是进行中的核查记录，不是全部完成或上线报告。

> 历史快照：本文只描述 2026-11-30 当日代码/验收状态，不是当前功能清单。后续已退役
> BEpusdt 运行时，以及渠道运维、优先调度、利润运维独立模块；本文对应条目只用于追溯，
> 不代表当前路由或页面仍存在。当前代码地图和退役状态以
> `docs/AIVOZA_CHANGELOG.md` 第 3 节、`docs/AIVOZA_BRANCH_CONTRACT.md` 第 4.13 节为准。
> 外部服务验收状态另按日期查阅后续台账，不从本快照推断。

## 验收口径

按用户历史需求核对前端入口、鉴权、生产依赖注入、运行时调用、数据库事务和测试证据。文件存在、单元测试通过、unused 数量下降都不能单独证明业务已接入。保留已有 GM 支付、旧 Key、账号优先级 1 最高、负并发拒绝及原数据库迁移。

## 已有功能与本轮验证

| 需求 | 当前证据与边界 |
| --- | --- |
| 内置 USDT 与 GM 独立、钱包/节点/汇率 | 现有 payment_bepusdt_embedded_test.go 和 BEpusdt 包回归通过；用户 /purchase/usdt 与 GM 并存。此次未执行真实链上付款。 |
| 充值抽奖、优惠券、签到 | 支付/兑换与抽奖事务已有调用；本轮补齐管理员余额调整路径。前端抽奖、优惠券及签到测试纳入全量回归。 |
| QQ 机器人、群运营、绑定、转账及发奖 | QQ 单元/前端回归通过，QQCommunity 绑定、事件幂等、转账真实数据库测试通过；真实 QQ 发送未在本轮执行。 |
| 渠道运维、供应商接入、利润运维 | 管理路由已注册；利润收入/成本/模型范围数据库测试通过，供应商与渠道前端全量回归通过。 |
| 优先调度 | 管理配置、快照/分析/重算路由已注册；暂停/恢复、成本倍率、财务范围与无性能数据数据库测试通过。 |
| Mihomo | 原项目节点/订阅配置入口保留，后端 mihomo 及项目订阅测试通过；未更改本机或线上代理配置。 |
| 防低流，同步/流式，阈值、探测豁免、两小时自动解除 | 生产 handler 和最终 usage 观测已接入。本轮修复 Redis 仅按用户导致跨组误伤，改为用户+分组；不禁用 Key。现行行为是 429+Retry-After，未实现历史提及的高 token 文本返回，不能将其宣称为已完成。 |
| IP 一键拉黑含 IPv6、关联 Key、紧凑行高 | 原请求历史入口和鉴权检查保留；IP 规范化、Key/Usage 前后端测试在全量回归内。 |
| Key 只显示一次、旋转、旧 Key 兼容 | 现有 Key/API 创建与智能路由回归通过；未批量轮换旧 Key，未向浏览器持久化新密钥。 |
| 多分组沿用生图智能路由 | 保留前轮生产接线；本轮再次通过 APIKeyMultiGroupHTTPRoundTrip PostgreSQL/Redis 测试。 |
| 模型广场、未定价模型、能力、特殊计费、默认价用户 | 现有模型广场与特殊计费测试纳入前后端全量回归；详细行为见 MODEL_PLAZA_BILLING_ACCEPTANCE_20261129.md。 |
| 渠道 USD/CNY 与峰谷时区/区间展示 | CNYServiceSaveCacheAndBilling、ChannelCurrencyAndPeakValleyDatabaseRoundTrip 通过；前端价表测试与构建通过。 |
| 用户导航福利分类、抽奖啦、签到/工单、余额公告 | 现有导航组件回归通过；此次未重新调整功能页内部布局。 |
| Astra Cookie Pool/节点路由 | 保留前轮适配器/运行时配置接线及模拟节点测试；真实上游未验证。 |

## 本轮修复的实际断点

1. 安全提示词：共享 store 接入生产 gateway 和 admin handler，注册配置及审计 API，接通后台入口；JSON/SSE 策略注入、回包审计、重启读回、关闭状态及 API Key 原报文保留测试通过。
2. 持久化计费：新增迁移 422、生产恢复 worker、原子用量与扣款事务、平台额度有效视图及缓存确认；handler 使用持久化提交路径，进程内排队不再作为唯一账单保管者。测试覆盖并发重复、失败回滚、重试、额度重置、旧账兼容。仍需生产容量验收，不能据此宣称任意进程崩溃时点零丢账。
3. 管理员充值抽奖：生产构造器使用已有 ProvideAdminService；流水仓库遵循外层事务，避免锁住用户后另开连接写流水。新增迁移 423 保留请求指纹，六个并发同键请求只加款/发奖一次，不同金额复用键报冲突。
4. 防低流隔离：Redis 样本、去重、暂停、过期截止按用户+分组隔离，原用户级旧暂停不复制到各分组，避免继承错误范围；旧状态按现有 TTL 自然淘汰。

## BPS、Prism、区域运行时与请求恢复补接

本次接入生产 Wire、Forward、实际发送边界和回包处理，不以独立 helper 测试代替运行时验证。

- BPS：生产 Forward 按账号与模型范围分流，独立 Excel 授权加密存储、刷新与读取；不会退用普通 Codex token。新增迁移 425、管理员授权导入 API，以及 GET/HEAD 图片中转路由。同步与 SSE 请求经过 Forward 验证；缓存写入按输入计费时同时修正日志字段，避免重复统计。
- Prism：生产 Forward 接入回环桥接服务，使用独立桥接密钥；错误不静默切回普通上游。参考桥接服务返回 `usage: None`，不能生成可信账单，因此普通收费请求在发送前返回 `503 prism_billing_unavailable`，不会先生成后漏记账。仅服务端受控实验可运行诊断，客户端请求头不能开启实验模式。该保护不等于完成商业计费。
- HTTP 历史恢复：400 仅在明确的 invalid_encrypted_content 后同账号、同凭证重试；409 可读历史重建在发送前完成，保留当前任务与可读历史并移除 provider continuation。同步/SSE、API Key/OAuth 均有生产 Forward 测试；恢复后的不确定失败阻止 handler 再换账号自动重放。
- 区域运行时：接通鉴权/调度快照、并发运行时、资金服务、启动与停止、健康检查。哈希存储的新 Key 与旧 Key 都通过派生摘要匹配，存储摘要本身不能登录；快照撤销和重启读取已测试。智能多分组 Key 不发布为区域单分组授权。
- 区域计量：新增迁移 424、426；原生 Responses 的 HTTP/SSE 与 WS 每轮都经过预留、发送前持久化标记、终态 usage 校验、结算。未发送可取消，已发送但缺少可信终态保留预留且不自动重放；普通记账跳过已区域结算的结果。支持有明确输出上限的字符串和纯文本消息数组；图片、工具、隐式历史及未经计量认证的适配器拒绝执行。

管理 API：`GET/PUT /api/v1/admin/settings/gateway-protocols` 配置 BPS、图片 origin、Prism 回环地址/密钥及 400/409 恢复开关；GET 不返回桥接密钥，PUT 留空保持原密钥。`PUT /api/v1/admin/accounts/:id/excel-grant` 导入独立 Excel credentials，校验账号身份并采用事务/CAS 防止旧值覆盖。OAuth 授权链接支持 `oauth_client=excel`。本轮未新增这些配置的前端表单。

## 剩余验收与范围边界

| 模块 | 已确认情况 | 待完成事项 |
| --- | --- | --- |
| Excel/BPS | 请求分流、独立授权存储/读取/刷新、管理员导入和图片路由已接入 | 尚未运行真实 Excel 账号付费请求；密码/TOTP 自动重登录完整 worker 和前端管理不属于此次已验证链路。 |
| Prism | 普通收费请求发送前拒绝，受控实验保留桥接诊断 | 仍需真实桥接服务及可信用量来源，不能宣称已完成可收费上线闭环。 |
| 区域计量 | 有界文本原生 Responses HTTP/SSE/WS、真实 PostgreSQL 双区域逻辑账本、mTLS 和丢确认重投已验证 | 还需真实远端节点故障验收；智能多分组、图片/工具及其它适配器明确不支持，不影响默认主站路径。 |
| HTTP/WS 加密历史恢复 | 原生 HTTP 恢复，以及托管 WS/HTTP bridge 的逐轮可读重建、交付归属、授权范围和失败禁止重放已接入并测试 | 全部 WS unsent/shadow 跨账号恢复仍未闭环；OAuth 工具历史和真实上游尚未完整验收。 |
| 其它未使用声明 | 上一轮 Linux 静态检查 993 项 unused；本轮未重新统计 | 逐模块核对需求和运行时关系，不批量删除或构造假调用来通过检查。 |

## 本机验证证据

最新上线验收补强（未部署）：

- 区域真实资金授权路径修复两个本站不存在的列引用：账号仅查询 `rate_multiplier`，用量结算通过已有 `group_id` 等字段关联归属，不写入不存在的 `usage_logs.platform`。
- `TestRegionalTwoNodesLostAcknowledgementAndIsolation` 连续三次通过，日志 `/tmp/aivoza-regional-fault.log`。使用同一真实 PostgreSQL 中两个隔离 schema、两张客户端证书及本地 TLS 控制端，覆盖错误节点/证书、结算成功后连接断开、重建本地账本重投、重复关账、篡改拒绝和余额竞争。12 笔各 1 单位申请在不足 10 单位时仅批准 9 笔；每次已完成事件仅落一笔账。不是两台远端机器或真实进程崩溃验收。
- WS 在开启现有 409 恢复开关时接入原生托管连接和 HTTP bridge；显式 passthrough 改走托管连接以执行逐帧检查。区域计量、Grok 和插件桥接不启用此恢复。记录实际发送凭证指纹，仅在终态成功交付后确认历史归属；已发送失败不自动重放。
- `/tmp/aivoza-ws-prism-final.log`：目标 `-race` 通过，覆盖两轮 WS 可读重建、已交付加密历史保留、HTTP bridge、提交后失败禁止重放、发送前用户/Key/分组变更拒绝，以及 Prism 同步/SSE 在发送前拒绝且无法用请求头绕过。
- 最后一次代码修改后的全后端 `go test -tags=unit ./... -timeout=8m` 通过，日志 `/tmp/aivoza-launch-final-unit.log`（service 包 300.383 秒）；服务构建通过，日志 `/tmp/aivoza-launch-final-build.log`。分支契约 0 失败、1 个未提交工作区警告，日志 `/tmp/aivoza-launch-final-contract.log`；`git diff --check` 通过。此前首轮全量记录保留在 `/tmp/aivoza-launch-acceptance-unit.log`。
- 本机未发现默认 8319 端口的 Prism 桥接服务。真实上游和远端区域验收环境信息尚待提供；未读取或发送生产账号密钥，未执行真实付费生成。

本次补接的验证：

- 全后端 `go test -tags=unit ./... -timeout=8m` 通过，日志 `/tmp/aivoza-runtime-final-unit.log`。
- 新增文本数组与真实客户端 WS 连续两轮测试通过，日志 `/tmp/aivoza-regional-ws.log`；上游使用可控 WS 测试连接，非真实付费账号。
- PostgreSQL：独立 Excel 授权加密导入/运行时读取/主凭证不变/CAS/错误账号拒绝/缺失加密密钥拒绝、区域账本并发发送和重启幂等结算、哈希 Key 发布与恢复，日志 `/tmp/aivoza-runtime-acceptance-db.log`。
- 本次链路 race 通过，日志 `/tmp/aivoza-runtime-final-race.log`；恢复后 502/连接中断不跨账号重放测试通过，日志 `/tmp/aivoza-recovery-failure.log`。
- `go build ./cmd/server` 通过，日志 `/tmp/aivoza-runtime-build.log`；分支契约 0 失败、1 个未提交工作区警告，日志 `/tmp/aivoza-runtime-contract.log`。`git diff --check` 通过。全量回归后的纯文本数组、WS 和智能路由快照防护补充均重新执行目标测试。

此前功能复核记录（前端本轮无修改，未重复执行）：

- 全后端：`go test -tags=unit ./... -timeout=8m`，通过；日志 `/tmp/aivoza-final-backend-unit.log`。
- 真实 PostgreSQL/Redis：管理员充值抽奖、普通抽奖重试/退款、持久化计费、平台额度、多分组、币种/峰谷、利润运维、优先调度、QQ 社区，全部通过；日志 `/tmp/aivoza-final-db-integration.log`。
- 前端：547 文件、4366 项通过；日志 `/tmp/aivoza-feature-closure-frontend.log`。
- 前端构建：i18n、TypeScript、Vite 通过，保留大分块提示；日志 `/tmp/aivoza-feature-closure-build.log`。
- 分组隔离回归通过；日志 `/tmp/aivoza-group-isolation.log`。
- 安全提示词、计费恢复、管理员余额和防低流目标竞态测试通过；日志 `/tmp/aivoza-closure-race.log`。
- 普通分支契约：0 失败，1 个未提交工作区警告；严格模式因工作区未提交失败。日志 `/tmp/aivoza-final-contract.log` 和 `/tmp/aivoza-feature-closure-contract.log`。
- Linux golangci-lint：993 项 unused，未通过；日志 `/tmp/aivoza-feature-closure-lint.log`。

## 68 隔离 Docker 验收进度

用户明确允许本次在 68 使用工作区构建的专用测试镜像；正式发布仍要求 GitHub CI/security 通过的不可变镜像。未修改 23 服务。

- 新增 `deploy/acceptance/` 配方，应用仅绑定 `127.0.0.1:18088`，数据库和 Redis 不发布端口，凭据与数据独立。应用限制 512 MiB；数据库 384 MiB；Redis 96 MiB。
- 修复集成测试 harness：测试端口限定回环地址；通过返回测试退出码再调用 `os.Exit`，确保正常退出时执行容器清理。目标测试通过，日志 `/tmp/aivoza-loopback-harness.log`。
- 同一 Linux amd64 测试镜像已在本机独立 Compose 项目 `aivoza-acceptance-local-smoke` 启动：三项服务 healthy，`/health` 正常，数据库记录 423 项迁移（最新 426）。登录和 `/api/v1/auth/me` 返回 200。管理员协议设置返回 423，已确认是首次合规确认门禁，未绕过该门禁。
- 已在 `--network none`、512 MiB 限额的 Linux amd64 容器中执行归档内 `service.test`：16 项 HTTP/WS 恢复、区域计量与 Prism 目标测试通过，退出码 0，日志 `/tmp/aivoza-linux-artifact-gateway.log`。本机冒烟项目已停止，数据保留。
- 首次本机启动发现 PostgreSQL digest 缺一个字符，已修正仓库配方。上传中的原始归档保留不变；68 另收 `compose.verified.yml`，SHA-256 已远端验证为 `673c71ebc682989603f755e41c0d803cfd897671601c4158fcf5a025be72ba9c`。本次远端必须使用 `docker compose -f compose.verified.yml`，不得直接使用归档内旧配置。
- 359.35 MB 测试归档经 Termius SFTP 上传中；归档 SHA-256 为 `7d1ab55f059a8dfd5c8571c2e849f39f10ce1a07958d2a60a065beefce6bb8b4`。网络速度波动，远端尚未验证启动成功。
- 23:36（Asia/Shanghai）远端复核发现传输停滞：文件为 275,820,000 字节，最后写入 23:28:40；SFTP 显示的速度/剩余时间不能作为进度证据。已准备剩余 100,984,051 字节的续传文件 `/tmp/aivoza-68-correction-20261130/bundle-tail-from-275820000.bin`，SHA-256 `74547df0136afbe6641c09ee05b2d4569dae81c844264d120de140ecf459bb97`；本地前 275,820,000 字节摘要为 `3b592c5ff7f8e0e1ac40638ae6896c191c6e258d821efebd4ae554b141e8b65a`。续传文件尚未上传或拼接；必须核对远端前缀并完成整包校验，不能直接解包。Termius 后续鼠标/键盘操作未响应，已请求用户恢复窗口操作。
- 68 的目录为 `/opt/aivoza-acceptance-20261130`。已启动限时 4 小时的后台任务（PID 1335572）：等待归档校验通过，校验修正配置、解包、核对内部清单、加载镜像、初始化独立环境、启动并检查健康，再顺序运行数据库和网关目标测试。日志分别为 `deployment-verified.log`、`db-acceptance.log`、`gateway-acceptance.log`。必须读取最终退出情况及实际测试名称后才能认定通过；任务启动不代表部署或验收完成。
- 续传恢复：远端前 275,820,000 字节摘要与本地一致。原 Termius SFTP 窗口停滞后，新建窗口和独立 SFTP 连接仅上传尾段；12 月 1 日 00:09（Asia/Shanghai）远端尾段已写入 67,920,000 字节，传输继续。限时合并任务先验证尾段摘要，再将原文件前缀和尾段写入新文件；仅在完整归档 SHA-256 一致后原子替换目标路径，触发已有部署任务。此时尚未确认远端部署或测试通过。
- 12 月 1 日 00:40:53（Asia/Shanghai）完成整包校验。第二次传输停在尾段 100,110,000 字节，另开连接补传最后 874,051 字节（SHA-256 `7cb9c958d037ac4e83f1444fd4102aa1442666d1d970d4234dc3b0fd571df95e`）；重建尾段和完整归档的摘要均通过，再原子替换目标文件。`resume-verification.log` 保留尾段及整包 `OK` 记录。
- 12 月 1 日 00:41:48（Asia/Shanghai）远端任务输出 `ACCEPTANCE_COMMANDS_PASSED`。6 项真实数据库集成测试全部通过：多分组 HTTP 往返、Excel 加密授权导入与运行时读取、哈希 Key 区域发布、本地账本并发重启、Excel 独立存储 CAS、双逻辑节点丢确认与隔离。`gateway-acceptance.log` 的 16 项顶层测试全部 PASS，覆盖 HTTP/WS 恢复、发送前授权变更拒绝、区域预留/发送/结算、缺终态保留预留、Prism 不可信计费发送前拒绝及失败不重放。
- 部署后复核：应用/PostgreSQL/Redis 均 healthy；仅应用发布 `127.0.0.1:18088`，测试临时数据库容器已退出清理，原 `workbuddy2api` 仍 healthy。运行镜像 ID 为 `sha256:4c82107d14180f7515b4eb117d885074021a80cf4a3a61a3f6fc49d4e87a4eec`，应用 `RestartCount=0`、`OOMKilled=false`。数据库共 423 条迁移记录，最后五项为 426、425、424、423、422。健康接口正常，首页、登录和 `/api/v1/auth/me` 均 HTTP 200；未打印密码或令牌，`.env` 权限 600。空闲内存快照为应用 40.18/512 MiB、PostgreSQL 98.67/384 MiB、Redis 31.26/96 MiB，不代表负载容量验收。
- 真实上游凭据与 Prism 桥接服务尚未提供。即使上述可控上游测试在 68 全部通过，也不代表真实付费上游、两台物理节点故障或完整 WS shadow/unsent 恢复验收通过。

## 12 月 1 日 WS 发送前准入补接

- 确认另一个未接入点：`admitOpenAITurn` 原本没有接到 WS 实际发送路径，生产构造器也未启用 `requireLatestTurnAdmission`。现接入原生托管 WS、HTTP bridge 每次发送、透传首帧及后续生成帧、HTTP 转 WS 的预热前与正式发送前。沿用既有主库准入读取和配置的短期缓存，不改变正常 OAuth 刷新语义。
- 检查账号可调度状态、所属分组、模型策略、路由与授权连接绑定；API Key 类型上游凭证变更后停止旧连接发送。主库读取失败时拒绝继续发送，非 OpenAI 路径保持原行为。
- 本地准入拒绝保留错误类型，不包装为上游可重试故障；handler 不将其计为账号健康失败。已发送失败仍禁止自动重放。
- 验证：`/tmp/aivoza-ws-attribution-final-race-20261201.log` 中 service/handler 目标竞态测试通过；`/tmp/aivoza-ws-admission-db-20261201.log` 中真实 PostgreSQL 已提交状态读取测试通过；`/tmp/aivoza-ws-all-paths-20261201.log` 中 WSv2、客户端 WebSocket、原生恢复、透传准入与 HTTP bridge 隔离回归通过。编译通过（`/tmp/aivoza-ws-admission-build-20261201.log`）；分支契约 0 失败、1 个未提交工作区警告（`/tmp/aivoza-ws-contract-20261201.log`）。
- 最终完整后端 `go test -tags=unit ./... -timeout=8m` 通过，退出码 0，日志 `/tmp/aivoza-ws-release-regression-20261201.log`。此前全量运行暴露的分组缺失和模拟仓库接口缺失均已修正，并经过此次完整重跑；不是仅重跑失败用例后将全量标记通过。
- 新增原生 WS/HTTP bridge 双轮测试，覆盖首轮成功后账号停用、分组移除、路由变更、上游 Key 更换、准入存储不可用；透传模式补充账号停用后下一轮零发送测试。旧执行作用域/图片桥接/会话隔离测试补齐实际分组，handler 模拟仓库补齐准入读取接口，未放宽生产检查来兼容测试。
- 这不等于完成跨账号恢复：`restoreUnsentHistory` 的退出调用、未发送证明和 handler 恢复后重新鉴权/选号仍需一并完成。当前继续安全终止连接，不擅自把历史恢复为新的付费请求。
- 本节改动尚未部署至 68；68 已验收镜像仍是前节记录的版本。完整上线缺口仍包括真实供应商、Prism 可信计费、物理多节点及完整 WS 恢复。

## 12 月 1 日 Chrome 公网验收

- 按用户要求在 Google Chrome 已登录会话操作 68 测试站点。测试应用发布到 `0.0.0.0:18088`，PostgreSQL/Redis 仍无宿主发布端口；不是 23 的生产发布。
- 实测系统设置、USDT 钱包校验、优惠券、渠道定价表单、峰谷区间、QQ 群运营、QQBot 概览、渠道运维、优先调度、利润运维、API Key 表单、抽奖空态、使用记录与操作审计。未将空态或表单展示视为真实业务调用验收。
- 钱包非法地址返回格式错误且未落库。新增禁用优惠券 `QA-20261201-禁用验收券`，面额 5、门槛 20、30 天有效期，刷新后保留且发放数为 0；该测试模板留在 68。CNY 模型单价及跨天峰谷表单显示正确，取消创建，未保存渠道。未发起支付、抽奖、QQ 消息或付费上游请求。
- 发现工作区测试镜像只包含宿主前端，绘图/画布静态入口 404。新增完整三前端构建脚本及嵌入产物测试，先验证失败再补齐产物通过；已更新 68，两个嵌入应用进入各自启动流程。
- 修复系统设置切换页签未同步 URL，刷新回到通用设置；68 Chrome 复验 `?tab=payment` 刷新后仍选中支付设置。利润快照固定英文币种说明改为中英本地化；68 中文页面已复验。
- 新发现公网 HTTP 不提供 `crypto.randomUUID`，导致绘图初始化失败；补充基于 `getRandomValues` 的 UUID v4 兼容实现用于绘图和画布，不使用弱随机数。画布 0 余额访问模型列表返回 403，保留余额准入并明确提示充值，不再笼统要求刷新。
- 本轮目标前端回归 108 项通过：设置 53、利润与 i18n 35、绘图桥接与 UUID 20；三前端构建与嵌入产物 Go 测试通过。日志 `/tmp/aivoza-settings-browser-test-20261201.log`、`/tmp/aivoza-browser-fixes-test-20261201.log`、`/tmp/aivoza-http-crypto-tests.log`、`/tmp/aivoza-http-studio-build.log`、`/tmp/aivoza-http-canvas-build.log`。
- 初次修复部署前备份测试数据库、应用目录、`.env` 与 Compose 到 `backup-browser-repair-20261201/`。HTTP 兼容修复二进制 SHA-256 `46b3cd33d9eaec47fbc27a4cedfeb8ca54b36e118ed8ea6f6fabddf9e8dca733`，采用已在本地还原验证的差分包传输，远端上传摘要一致；此项仍须以部署后的浏览器复验为准。
- 最终部署与复验完成：68 应用镜像 `sha256:42a6cb2776c296f7f36f74d2deb50029572604ad94ba561dd23f36bbc6885bd3`，应用/PostgreSQL/Redis 均 healthy，应用重启数 0、OOM=false，健康接口返回 ok。Chrome 公网 HTTP 的绘图工作台成功渲染，正确显示未开放及无可用模型；画布显示明确的余额不足提示。此镜像也包含前节 WS 发送前准入修复，但未增加真实上游验收证据。
- 真实供应商、Prism 可信计费、物理多节点及完整 WS 恢复的既有验收缺口未因本轮 UI 测试消除。

## 画布打开与模型准入解耦

- 根据用户反馈修正上一轮处理：余额不足等模型列表拒绝不得阻止打开画布。各分组模型发现独立降级为空列表，保留其他分组；生成接口、登录会话及用户隔离校验不变。
- 9 项临时行为回归通过：401/403/429/500/503、网络失败、非法 JSON、非法模型数据均不会使渠道加载失败，健康分组仍返回模型；跨用户 bootstrap 继续拒绝。画布构建与 Linux 后端构建通过。
- 已部署 68 镜像 `aivoza-acceptance:canvas-open-20261201`，Compose 固定镜像 ID（前缀 `d12ff6c4cd4b`），健康检查通过、重启数 0。Chrome 实测新建画布、添加文本节点、自动保存，刷新后存在 1 个节点的画布记录。测试时用户余额已为 $100，未改余额；零余额拒绝路径由模拟 403 回归覆盖，未宣称零余额浏览器实测。

未提交、未推送，未部署生产、未执行生产迁移。保留原有未提交改动、data/ 和 work/。
