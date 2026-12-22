# Aivoza 分支契约

> 2026-09-11 主线迁移：用户已授权以 `main` 为 Aivoza/Aivoza 唯一正式主线。
> `upstream/main` 保留上游身份；旧 `sub2api-flowai` 与主题分支作为历史归档。
> GitHub 测试通过后构建 `ghcr.io/aboutnb/aivoza-sub2api:sha-<sha12>`，生产固定 digest。
> 本次要求不停机：新旧容器并存、健康验证、代理热切换、旧连接排空；不得直接执行旧的重建发布脚本。
> 下文历史快照中的分支和旧镜像仅用于追溯，不再授权旧分支发布。


> 适用分支：main
>
> 这份文档记录 Aivoza 分支相对于上游 main 的业务约定、必须保留的功能和
> 发布边界。它不是上游项目的通用说明。每次合并上游或发布前，必须先阅读
> docs/AIVOZA_CHANGELOG.md 第 3 节的当前功能地图，再执行 make check-aivoza-contract，
> 并按发布核对清单留下证据。此契约定义行为边界；台账记录路径、测试和逐次发布状态。

## 上游合并保护项：余额入口与创作分组

- 顶部余额收起时不并排展示充值链接；展开后按支付配置显示在线充值。

- 钱包：保留可用、冻结、总余额以及按权限显示的在线充值、USDT 充值、兑换中心和我的订单。仅充值菜单使用“在线充值”，保留订阅模式差异。USDT 依赖支付和余额充值开启且结算页返回可用 USDT 通道；通道查询失败时隐藏。使用 `/purchase?method=usdt` 预选实际通道，保留已有订单恢复优先级。
- 创作分组：画布与 AI 绘图共用 `shared/creativeModels.ts`。仅在授权可用组内按有效倍率降序排列，用户专属倍率优先。GPT 按能力分别取前三组，混合组保留非 GPT 模型。默认选入围的最新 GPT 版本，同版本优先高倍率组；不改变扣费或分组授权。

## 1. 分支关系和所有权

新增赠金核销契约（2026-11-18）：按用户默认关闭，仅登记同一有效配置版本下创建并入账的新充值，历史资金不回填；赠金核销独立管理员审计，不修改模型用量及 API 配额。保存配置终止旧批次、不追扣；图片冻结保护对应赠金，退款尝试返还原核销并终止批次。保留迁移 `260_recharge_bonus_writeoff.sql` 与相关集成测试，完整语义见 `RECHARGE_BONUS_WRITEOFF_PRD.md`。

| 引用 | 作用 | 规则 |
| --- | --- | --- |
| upstream/main | Wei-Shaw/sub2api 的上游代码 | 可以定期合并；合并前必须审阅差异 |
| origin/main | 唯一日常开发、上游合并和正式发布主线 | 本地审阅、测试后推送；完整 CI 通过后构建 |
| origin/sub2api-flowai | 原 Aivoza 定制主线 | 仅保留历史参照，不继续开发或发布 |
| origin/sub2api-flowai-theme | 原始主题及订阅策略实现 | 仅保留历史参照，不继续开发或发布 |
| 用户明确要求的临时分支 | 特殊隔离工作 | 不是每次修复或发布的默认步骤；清理前单独确认 |

必须遵守以下边界：

1. Aivoza/Aivoza 默认直接复用 main 及其已有工作区；普通修改、修复、上游同步和发布
   不新建分支或工作区。只有用户明确要求隔离工作时才创建临时分支。
2. 合并上游使用明确的 upstream/main 合并提交。禁止用
   git checkout upstream/main -- .、整树覆盖或无审阅的 rebase 丢弃本分支提交。
3. 冲突解决后按“上游新增行为”和“Aivoza 保留行为”逐项归类；不能只看最终能否编译。
4. 上游迁移文件和 Aivoza 迁移文件都必须保留。已有迁移文件不能为了消除冲突而重写，
   需要变更时新增迁移文件。
5. 若业务约定需要改变，先修改本契约、测试和发布清单，再改实现；不能在一次上游
   合并中顺手改变语义。
6. 每个新增或修改的功能提交都必须在变更台账中登记提交 hash、行为、受保护路径和
   验证方式；合并提交还必须记录冲突结论。没有台账记录的提交不得发布。
   记录必须在改动进入候选或发生冲突解决时同步维护，不得等到发布后补写。每个功能块
   都要单独列出行为、代码/迁移路径、兼容边界和针对性测试；提交 SHA 在提交前标记为
   `待提交`，提交后补为实际 SHA。上游同路径变更必须引用对应台账项，明确保留、吸收或
   有意替换的行为及理由；不得以“上游已实现”作为删除本站差异的唯一依据。
7. 上游合并前将共同祖先至 upstream SHA 的新增、修改、删除清单与受保护路径矩阵逐项
   对照；合并冲突逐块记录双方行为及解决结果。若冲突会改变现存本站功能，先补充对应
   契约/台账和回归测试，再继续整合。合并完成后复核所有登记的保护路径仍有实现和测试，
   并将合并提交 SHA、上游 SHA、冲突结论及验证结果一并写入台账。
8. 清理分支前先核对职责、独有提交、PR 和本地工作区，列出具体清单并取得用户确认。
   已确认清单不代表其他分支也可以删除；本地未提交改动和素材始终保留。
9. GitHub 正式标签是对 main 已审提交的复检，不是新的发布分支。仅接受推送的
   `refs/tags/vX.Y.Z` 与该提交的 VERSION 一致、标签解引用和事件 SHA 均为检出提交、
   且该提交可从 `origin/main` 到达的情形。继续执行上游、台账、迁移及严格契约检查；
   镜像仍只从通过 CI 和安全扫描的 main 构建。不移动已发布标签来重试 CI。

当前代码检查基线是已审的上游 0.2.32
（`998890b2d8841464191cea06a297b27d39adb2f6`），与 `.github/aivoza-upstream-ref` 一致；
整合提交见 `docs/AIVOZA_CHANGELOG.md` 合并台账，正式镜像以对应发布记录为准。
上游引用可以暂时前进，但在预审、
冲突结论和契约检查完成前，不能把新上游当作已同步版本发布。版本号会继续变化，行为契约
不会因为版本号变化而自动变化。

### v0.2.32 兼容边界

- K3.1 Pro 及高速短名、Kimi Code 高速别名和 GLM-5.3-FlashX Legal 按本站对应国内价卡结算，动态目录、复合分组和兜底一致。保留管理员显式覆盖（含零价）与分渠道定价，不能将未知后缀当作已识别的标准型号。
- 账号测试只有收到可见模型文本才报告成功，保留 Chat 状态码、Responses 用量以及本站的测试入口。复合分组本地无账号错误仅按显式关键词规则改写，不吞掉 RPM 限流和真实上游错误。
- 会话刷新不得让旧用户的异步结果覆盖新会话或余额；后台用量下界分页保留本站响应式布局和双语标签。

### v0.2.31 兼容边界

- 普通与 Codex 多组目录先逐组执行模型白名单和渠道定价限制，再去重取并集；不可用首组过滤全部分组，空交集不得回退到默认目录。工作台继续使用授权候选组。
- 调度母本只读；候选和短期准入缓存隔离嵌套映射，副本原位改值仍校验签名。保留优先级 1 最高、负并发拒绝、会话回滚及安全拒答的本站计费规则。
- 8K 分组价格是可空的独立档位，不得向公开报价导出私有分组价；认证快照 v30 同时包含用户价卡和 8K 字段。GLM-5.4、5.3-FlashX 和 Flash 保留国内价卡，先精确匹配再做家族回退。
- 保留蓝绿启动跳过槽位清理、运行角色和后台领导锁。GET/HEAD /health 均需 Boot ID，排空或依赖未就绪时返回 503；主站和两个工作台缺失资源返回 404 + no-store，不回退到主站 HTML。

### 图片工作台（2026-09-21）

#### 2026-09-29 教程与工作台路由增量

- `/help` 使用已发布快照；管理员草稿与发布分离，版本冲突拒绝覆盖，Markdown 清洗后渲染。共享客户端配置保持上游 URL、模型目录和 Claude Code-only 约束。
- 工作台提示词托管 key（purpose=image_studio 且 group_id=NULL）允许跨平台候选、优先 OpenAI；最多 20 个候选，保留用户授权、同计费类型和运行时模型/账号检查。普通 API key 不允许跨平台。
- 工作台路由依赖既有工作台开关，不依赖普通智能路由开关；不会因发布启用任一开关。托管路由在密钥页可编辑，内部凭据始终隐藏且公网认证拒绝。首次初始化事务化，已有用户配置不得覆盖。
- 240_help_documents 至 254_smart_route_cross_platform 为新增完整文件名迁移；既有同编号不同名迁移保留。部署前备份，旧版本兼容新增表列，回滚不逆向删数据。

- Vue `/image-studio` 宿主负责登录；同源 React `/image-studio-app/` 通过受限消息协议调用既有图片网关，不接收 JWT、密钥或任意请求地址。
- `image_studio` 专用密钥仅供内部认证，普通密钥管理隐藏这些密钥，公网凭据入口必须拒绝它们。生成、任务查询和计费保持用户/分组归属校验。
- 保留独立后台开关，缺省关闭；发布代码不自动开启。真实生成及计费验收需另行授权，不以模拟测试代替。
- 保留 `239_image_studio_keys.sql` 增量迁移和并发唯一约束。回滚前关闭工作台，不删除迁移、用量或内部密钥。
- 先构建 Vue 再构建 React；CI 覆盖两套前端测试、构建和生产依赖审计。仅工作台静态路径允许同源嵌入，其他页面保持原安全策略。

## 2. 账号调度优先级

### 2.1 账号优先级的当前约定

Aivoza 账号调度采用**1 为最高优先级，数值越小越优先**：例如优先级 20 的账号
先于优先级 80 的账号进入调度。前端账号表单的有效起始值为 1。

在优先级相同的情况下，具体调度器再按各自策略比较负载、排队深度、最近使用时间、
OAuth 类型、重置时间或其他评分因子。不能把这些平局规则误写成优先级方向。

当前必须保持数值越小优先的代码路径包括：

- backend/internal/service/gateway_scheduling.go 的分层筛选、普通排序和混合调度；
- backend/internal/service/openai_account_scheduler.go 的评分、Top-K 和 compact 重试；
- backend/internal/service/openai_gateway_scheduling.go 的传统 OpenAI 选择；
- backend/internal/service/gemini_messages_compat_service.go 的 Gemini 选择；
- backend/internal/service/batch_image_public.go 的图片批量账号排序；
- backend/internal/repository/account_repo.go 中账号字段的 ASC 排序。

账号优先级和分组成员优先级是两个字段：查询中的 ag.priority ASC 是分组成员顺序，
a.priority ASC 是账号自身调度优先级。合并 SQL 时必须分别核对，不能因为看到不同
字段就把账号排序改反。

### 2.2 不同规则的优先级不能混用

错误透传规则的 priority 是另一套规则，当前设计是数值越小越先匹配，相关文案位于
frontend/src/i18n/locales/{zh,en}/admin/settings.ts 的 errorPassthrough 区域。
它不控制账号调度，不能用它推导账号优先级。

历史提交 562193408 曾将账号调度改成“1 最高”，后续上游合并提交
bd3b7b205 又恢复为 DESC。本分支现再次明确采用“1 最高、数值越小越优先”；后续
若出现 DESC 账号排序，必须停止发布并核对冲突，而不是按上游结果直接接受。

## 3. 用户和账号并发

用户并发值的含义固定如下：

| 值 | 行为 |
| --- | --- |
| -1 | 立即拒绝请求；不写入/读取用户 Redis 槽位，不进入等待队列 |
| 0 | 不限制用户并发，保持兼容逻辑；不访问用户槽位 Redis |
| 正数 | 作为用户最大并发数；占满后按现有等待策略处理 |
| 小于 -1 | 输入层拒绝，或在默认配置/风险路径安全归一化为 -1；不得写入无效值 |

这个约定适用于：

- 系统默认用户并发；
- 注册来源（email、LinuxDo、OIDC、微信、GitHub、Google、钉钉等）的默认并发；
- 管理员编辑用户；
- 管理员批量设置用户并发；
- 网关进入等待队列前的用户并发检查。

账号槽位也保留 0 不限制和负数拒绝的保护逻辑，但不要把账号并发、用户并发、
图片并发和 RPM 当作同一个配置。

风险注册的安全顺序不可改变：带有服务端风险身份的注册请求先以余额 0 和并发
-1 创建/进入授权判断，只有 ClaimSignupGrant 成功后才写入实际赠送并发（包括
0 不限制）。风险存储不可用时 fail closed，不能退回无限并发。

图片并发、RPM 限制和现有 API 路径不是本次用户并发功能的改动范围。上游合并如果
触碰这些区域，必须单独记录原因和测试，不得借并发改动顺手修改。

## 4. Aivoza 专属功能清单

以下功能来自 Aivoza 分支提交或其配套迁移，发布时必须保留后端、前端、文案、测试和
数据库迁移的完整链路。

### 4.1 USDT、GM/EasyPay 和发票

- 2026-12-06 用户要求移除 BEpusdt：删除内置引擎、专用收银台、管理接口及依赖。
  旧服务商实例不得参与新订单路由或出现在可用支付方式中；历史订单与配置保留供审计。
  此清理不迁入新的链上收款实现，不修改 GM/EasyPay 的支付、查单与幂等入账链路。
- `206_add_usdt_payments.sql` 作为历史数据库迁移保持不变，既有表和数据不在本次代码清理中
  删除或改写；后续历史数据处置必须单独设计迁移。
- 当前生产 USDT 方案是独立项目 GM：单独仓库和 `gm-epusdt` 分支、单独镜像、Compose、
  容器和数据目录。不得把 GM 文件覆盖到 BEpusdt 目录，也不得把 BEpusdt 数据目录直接
  当作 GM 数据目录使用。
- Sub2API 通过现有 EasyPay provider registry 接入 GM。自定义支付方式必须显式映射 GM
  selector，例如前台 `usdt_trc20` 映射上游
  `usdt.tron`；回调继续使用 /api/v1/payment/webhook/easypay。
- EasyPay USDT 成功回调只作为查单触发信号，不能直接把本地订单改为已支付。Sub2API 必须
  使用原订单绑定的 provider 实例同步查询 GM，并核对响应签名、PID、商户订单号、GM 交易号、
  支付类型、法币金额、成功状态和 64 位链上交易哈希；任一字段缺失或不一致时订单保持
  `PENDING`、写入审计并返回可重试响应。支付宝和微信 EasyPay 方式不受此 USDT 规则影响。
- GM 必须先提供 `/payments/epay/v1/order/create-transaction/api.php` 签名查单接口，再发布依赖
  主动确认的 Sub2API 镜像；反向顺序会使所有正常 USDT 回调暂时返回 503。查单接口必须验证
  PID/密钥、IP 白名单、参数唯一性和订单所属 API Key，且不得在失败响应中泄露订单详情。
- Sub2API 的 `USDT_MIN_RECHARGE_AMOUNT` 默认是 50，`0` 表示关闭 USDT 专属下限。
  用户可见 method limits 和创建订单后端必须同时执行该限制，不能只依赖前端禁用状态。
- GM checkout 桌面弹窗首选尺寸固定为 `625x900`，仍需根据可用屏幕空间缩小并居中；
  不得在上游合并时恢复为原 `1250x900`。
- TRON 链上 TRC20 资源费由付款方使用 TRX/能量承担，不从收款 USDT 中固定扣除；交易所
  提现费动态变化，不得写死或估算后放宽订单匹配。GM 保持原有精确金额匹配、按最小金额
  精度递增冲突订单，并严格执行 `chain_tokens.min_amount`，不启用少到账容差或网络费补偿。
- 余额充值赠送使用 Sub2API `RECHARGE_BONUS_TIERS` JSON 配置，默认 50 赠 5%、100 赠
  10%，显式空数组关闭。按充值本金满足的最高门槛生效，手续费不参与赠送；订单创建时
  必须把最终到账余额固化到订单，后续配置变化不得改写已创建订单，重复回调不得重复赠送。
- `/api/v1/payment/checkout-info`、后台设置、快捷金额角标和到账预览必须使用同一档位数据；
  后端仍是最终结算权威，不能依赖前端展示决定赠送金额。
- GM 只有在公开配置返回非空 `supported_assets`，对应钱包、RPC 和链监听均通过检查后，
  才能在 Sub2API 启用 EasyPay USDT 方式。容器健康或页面 HTTP 200 不能代替收款就绪。
- 发票申请使用本地 invoice_applications 状态和 XZNOAuth 外部服务；订单校验、税费
  状态、申请、取消和 PDF 下载流程必须一起保留。
- 迁移入口至少包括 205_add_invoice_applications.sql 和历史保留的
  206_add_usdt_payments.sql；支付配置说明见 docs/PAYMENT.md 和 docs/PAYMENT_CN.md。

钱包存在、支付容器运行或浏览器跳转成功，都不等于链上结算成功。发布验收只能把 GM
公开资产/RPC 状态、回调 HTTP 状态、两端订单状态、provider 日志和链上证明分别记录，
不能用其中一项代替全部证据。

#### 2026-10-09 v0.2.14 优惠整合

- 吸收上游赠送/折扣模式、活动文案与免费额度列；默认仍为赠送模式，保持既有 50/5%、100/10% 档位，显式 [] 关闭，发布不改生产配置。
- 统一读写校验支持上游 0–1000% 赠送范围、零门槛和零百分比；折扣必须小于 100%。不得出现后台保存成功、下单读取却回退默认档位的差异。
- 单次报价固化 pay_amount、amount、bonus_amount；手续费按既有开关可入账但不参与赠送，免费额度不参与推广返利。GM/USDT 50 下限与订阅手续费开关继续保留。
- 新增 `241_add_payment_order_bonus_amount.sql` 和 `241_add_typesafe_platform.sql`；按完整文件名区分已有教程迁移，不修改历史 checksum。回滚旧镜像不删除新列或已入账数据。
- 密码重置令牌改存哈希并原子消费；升级前签发的旧明文格式链接需重新申请，不能为兼容旧链接放宽哈希验证。蓝绿候选验证不发送邮件、不创建支付或生图订单。

#### 2026-10-10 v0.2.15 发票协议升级

- 订单验证使用 `createTaxPayments=false`，沿用现有 fee_payer 逐请求策略，不因部署改变费用承担方。固定 20 单上限移除，仍校验非空、重复和本地订单归属。
- 先保存完整申请，再按原申请 ID 获取税费入口；`awaiting_tax_payment` 保留本地所有权与订单占用，可续付或取消。支付确认刷新同一申请，禁止重新验证已占用订单或再次提交。
- 已付但状态待确认时隐藏支付入口及买方提交表单；税费结账失败保留申请。`IDENTITY_VERIFICATION_REQUIRED` 映射 403，保留安全 reason/request_id，不刷新有效 Token，客户联系应用运营者处理。
- 历史已付税单与 pay-first 草稿继续兼容；公开支付查询限流、充值赠送和 PDF/取消归属校验保持。

### 4.2 每日签到和奖励

- 用户每天每个业务日期最多结算一次，普通签到和运气签到共享唯一性约束。
- 普通/运气模式、正向概率、倍率/固定金额、正向阶梯、两位小数结算和未充值用户
  奖励策略均可由管理员配置。
- 余额结算、历史记录、配置版本、审计和防批量/防滥用检查必须保持事务和幂等性。
- 风控配置读取或参数损坏时 fail closed；关闭某个模式不能绕过每日唯一和账务约束。
- 签到批量防护不能被后台风险开关完全关闭：即使可编辑风控关闭，仍保留 10 分钟内同源
  最多 5 个用户、24 小时内同指纹最多 1 个用户的硬下限；后台配置只能收紧该限制。
- 签到可单独启用 Cloudflare Turnstile，并复用全局 Turnstile site key/secret。新结算必须
  先验证 token；缺少密钥、验证服务异常或验证失败时 fail closed。当天已结算请求继续按
  原有幂等路径返回，不额外消费 token。
- 相关迁移为 191_daily_checkin.sql 至 202_checkin_unrecharged_reward_policy.sql
  中的签到文件以及 232_checkin_turnstile.sql（迁移编号与上游同编号文件交错存在），产品规则见
  docs/DAILY_CHECK_IN_PRD.md。

### 4.3 管理员邮件广播

- 广播任务和收件人快照持久化在 email_broadcast_tasks 与
  email_broadcast_recipients，创建时固定受众、模板快照和变量。
- 领取使用事务、FOR UPDATE SKIP LOCKED 和 pending -> sending 状态，多个实例不能
  领取同一个收件人。
- 只有处于 sending 的收件人可以转为 sent 或 failed；sent 收件人不会再次进入
  领取查询。
- SMTP 已接受但客户端观察到错误时，不能自动重试该收件人，因为结果不确定；该收件人
  进入失败/人工核对路径。人工重试只允许明确的 failed 收件人，不能把已发送记录批量
  重置为 pending。
- 进程在 SMTP 成功后、数据库完成前崩溃时，可能留下 sending 状态。这是防重复优先的
  保护状态，处理前必须结合 SMTP/provider 日志核对，不能为追求计数而直接重发。
- 相关迁移为 203_add_email_broadcast_tasks.sql 和
  204_generalize_email_broadcasts.sql；重复发送保护实现位于
  backend/internal/repository/email_broadcast_repo.go 和
  backend/internal/service/email_broadcast_service.go。
- 管理员可使用 `system.reactivation` 模板向未活跃用户发送召回广播；未活跃受众按
  `COALESCE(last_active_at, last_login_at, created_at)` 与配置天数筛选，创建任务时仍固定
  收件人和模板快照，并复用同一 at-most-once 状态机。该功能不能绕过已发送防重规则。

### 4.4 注册风控和安全控制

- 注册 challenge 绑定请求指纹、最短耗时、陷阱字段和一次性消费，并使用 Redis 频率控制。
- 注册邮箱策略覆盖域名白名单、可注册主域归一化、明显别名和一次性邮箱域名。
- 登录失败可按 IP 或 IP+UA 作用域形成自动封禁，管理员可以审阅和释放记录。
- 风险身份的一次性注册赠送记录使用服务端 HMAC 指纹，不保存原始 IP/UA 作为业务身份。
- 208_signup_risk_grant_guard.sql、185_auth_ip_bans.sql、认证路由和相关测试必须
  与前端注册流程一起核对。

- 签名浏览器标识参与成功注册额度的事务锁与计数；客户端特征结合短时账号数量与不同 IP 数阈值用于发送验证码前的注册拦截；单独相似特征或缺失信号不构成异常。命中来源封禁、注册额度或确认批量注册后，持久标记规范化邮箱，换 IP 和邮箱别名不可重试；最终创建事务再次检查，拒绝事务回滚不能清除标记。所有公开拒绝统一为 REGISTRATION_UNAVAILABLE，不泄露原因和重试时间。
- 启用 Turnstile 时，所有新建账号入口必须持有服务端验证许可；邮箱验证码只能恢复与当前密钥和来源绑定的有效许可。已有 OAuth 用户登录保持原行为。配置故障或验证服务异常不得绕过验证。

### 4.5 Project Mihomo / Aivoza 部署配置

- 管理端 Project Mihomo 支持订阅源、静态 YAML、节点测试、同步和多端口 listener 配置。
- 应用通过 mihomo-sub2api 网络别名访问 Mihomo controller；运行时状态持久化在
  /app/data/mihomo，不能在发布时用空目录覆盖。
- 相关管理路由为 /api/v1/admin/proxies/project-mihomo 及其 sync、节点测试接口。
- deploy/docker-compose.preview.yml、deploy/Caddyfile.aivoza 和对应环境变量是
  Aivoza 预构建发布的一部分，不能只更新应用镜像而漏掉部署配置。

### 4.6 i18n 和前端契约

- 中文和英文 locale 必须同时维护；新增功能不得以另一语言的硬编码文本替代 locale key。
- 账号优先级文案必须表达“1 为最高优先级，数值越小越优先使用”；用户并发文案必须明确 -1 拒绝、0
  不限制、正数为上限。
- 错误透传规则的“小数值优先”文案只允许出现在其自身 namespace，不得污染账号管理文案。
- i18n 目录、locale 注册入口、相关测试和构建产物均属于发布文件。合并冲突时不能因为
  上游文件同名就删除 Aivoza key；应先做 key 级合并，再执行 locale 测试。

### 4.7 API key 智能路由与渠道监控 V3

- API key 未配置智能路由时必须保持原有单分组行为。智能模式是显式 opt-in，仅当
  `smart_routing_enabled=true` 时允许创建或更新，默认值为 `false`，不能因部署新镜像
  自动改变既有 key 的路由。
- 智能模式最多选择 20 个候选组。候选组必须是当前用户可用、活跃且非 composite 的组，
  并且平台和计费类型一致；候选组不满足条件时拒绝保存或从运行时结果中排除。
- 支持 `auto`、`price`、`speed`、`success`、`custom` 策略。自定义价格/速度/成功率
  权重必须各在 0-100 且总和为 100；速率护栏的倍率必须是有限非负数，超过上限的候选
  不得参与选择。
- 运行时选择还必须核对订阅额度、图片能力、账号可调度性和请求模型支持；无候选时
  fail closed。历史图片任务和批量任务读取按所有权及已记录分组解析，不得因智能配置
  删除或缓存异常阻断用户读取自己的历史结果。
- 智能路由只覆盖代码明确支持的端点；视频、音频、实时、搜索和未声明端点不能静默
  进入候选组。协议错误需保持对应客户端可识别的错误格式。
- 渠道监控 V3 只改用户端展示层，复用现有 V2 API、聚合器、权限裁剪和 i18n。V2 模式
  默认进入 V3 紧凑视图；`?monitor_view=v2` 可回退完整 V2 页面，但不能绕过后端监控
  开关或模式守卫；V1 模式行为不变。
- `backend/migrations/234_api_key_smart_routing.sql` 只新增智能路由表、候选组表和默认
  关闭设置；已有迁移不可改写，回滚不能盲目逆向删除这些数据。

### 4.8 渠道计费与模型广场

- 渠道管理、模型广场和价格 API 是上游基础能力上的 Aivoza 适配，不应误记成全部由本站
  新建；本站保护的是价格来源、用户倍率、渠道模型映射和实际扣费之间的一致性。
- 分组价卡、渠道价卡、上下文档位、视频/工具计费单位和分时时段是不同价格维度。已保存
  的有效渠道价卡参与计费；分时配置未命中时使用基础价。不能恢复已移除的隐藏计费开关、
  把管理员原价误当折后价、或自动改写已保存系数和历史价格。
- 模型广场公开价格不能泄露渠道自定义基础价；有官方价时展示公开参考价和适用倍率后的
  用户报价，实际扣费按请求时选中渠道/分组的规则计算。国内余额价不做隐式汇率换算。
- 渠道映射只决定上游模型路由，不当然覆盖客户请求模型的计费标识；DeepSeek 等国内渠道
  的特殊计费以请求模型和可信 usage 为准。DeepSeek 工具及视频的按次、按秒、按页、按字数
  或时长单位不能互相套用，失败或不可信 usage 不得估算收费。
- 主要实现：`backend/internal/repository/channel_repo_pricing.go`、
  `backend/internal/service/gateway_request_pricing.go`、`gateway_usage_billing.go`、
  `model_plaza_service.go`、`deepseek_pricing_test.go`、`video_billing.go`；前端入口为
  `frontend/src/views/ModelPlazaView.vue` 和 `frontend/src/views/admin/ChannelsView.vue`。
  当前渠道/模型广场规则以本节和现行代码为准；上游恢复过程见归档记录
  `docs/archive/CHANNEL_PLAZA_UPSTREAM_RESTORE_20261204.md`。
  `docs/archive/MODEL_PLAZA_BILLING_ACCEPTANCE_20261129.md` 是较早的专项验收快照，只供 DeepSeek
  工具/H3 特殊计费回归追溯；若与 12-04 恢复记录或当前代码冲突，以后者为准。

### 4.9 Image Studio、Infinite Canvas 与视频 API

- Vue 用户页承载同源 Image Studio 和 Infinite Canvas 应用；两个嵌入应用不能拿到 JWT、
  普通 API Key 或任意请求地址。后台 image-studio 专用密钥与用户普通密钥隔离，任务/历史
  读取必须按用户、Key 和已记录分组校验。
- Infinite Canvas 与 AI 绘图共用 `shared/creativeModels.ts`。候选只来自该用户授权可用组，
  应用实际倍率、模型能力和请求平台约束；GPT 按能力各取前三，混合模型组不能因 GPT 过滤
  被清空。默认模型选择与扣费/权限校验分离，不能借默认模型选择放宽授权。
- 视频 API 对 Seedance/Ark 和 MiniMax-H3 的创建、查询/下载及取消（按接口能力）沿用任务
  所属用户、Key、创建分组和报价快照。Seedance/Ark 按成功任务返回的可信 usage 结算；H3
  按组级按秒/固定时长价目结算。H3/Ark 不可按查询次数重复收费；没有可信成功结果或
  usage 时不能按估算量收费。
- 主要入口：`backend/internal/server/routes/image_studio.go`、
  `infinite_canvas.go`、`backend/internal/handler/image_studio.go`、
  `backend/internal/handler/seedance.go`、`minimax_h3.go`、`openai_video_files.go`、
  `backend/internal/service/seedance.go`、`minimax_h3.go`、
  `frontend/src/views/user/ImageStudioView.vue`、`InfiniteCanvasView.vue`、`image-studio/`、
  `infinite-canvas/` 和 `shared/creativeModels.ts`。对应嵌入权限、路由、任务和构建测试需
  与主站前端、两个子应用一起复验。真实付费生成须单独授权和验收。

### 4.10 QQ 社区、公告和工单

- QQ 机器人拥有独立配置、群策略、绑定、幂等任务/回执和管理记录；转账、抽奖、签到、
  邀请、增长奖励、审核和 AI 功能不得被描述成一个普通通知 webhook。权限检查需绑定 QQ
  群、用户与站内账户，重试不能重复结算或重复发奖。
- QQ 签到/抽奖默认使用独立规则。只有管理员显式开启 `use_site_rules` 并选择站点奖池时，
  才与网站共用记录/票券；共享结算期间仍受群白名单、账户绑定和事务幂等保护。切换模式
  不是历史奖励转换。
- 站内公告保存本身不群发 QQ。只有公开、有效且内容快照未改变的公告才可由管理员选择
  目标群并再次确认发送；群推送失败不回滚站内公告。群推送授权事件是观察记录，不可被
  推断成已获得发送许可。
- 工单包含用户提交、管理员处理/关闭、速率限制、待处理数和站内提醒；关闭失败须保留
  工单与草稿。站内提醒不能强制刷新正在编辑的工单。
- 主要实现：`backend/internal/qqbot/`、`backend/internal/handler/qq_community_handler.go`、
  `qq_bot_announcements_handler.go`、`support_ticket_handler.go`、
  `backend/internal/service/support_ticket.go`、`announcement_service.go`、
  `frontend/src/views/admin/QQBotView.vue`、`SupportTicketsView.vue` 和 `TicketsView.vue`。
  QQ 外部事件、实群送达及各子功能的历史验收证据见
  `docs/archive/QQBOT_OPERATIONS_INTEGRATION_AUDIT.md`；
  站内工单历史实现记录见 `docs/archive/TICKET_MANAGEMENT_PRD.md`。

### 4.11 邮件广播与 Key 安全

- 邮件广播快照与防重复语义见 4.3；SMTP 结果不确定不等于可安全重试，`sending` 残留必须
  先查 provider 证据。
- API Key 登录封存由服务端使用持久化 `TOTP_ENCRYPTION_KEY` 派生密钥加密；交互式密码或
  TOTP 只作为保存/取回时的二次验证，不是密文加密密钥。列表不返回 Key 明文，轮换或删除
  Key 会使旧封存失效。不得将此功能描述成浏览器端密码加密备份。
- 主要实现：`backend/internal/handler/api_key_handler.go`、
  `backend/internal/handler/api_key_rotation_verification.go`、
  `backend/internal/repository/api_key_repo.go`、`backend/internal/service/api_key_service.go`、
  `frontend/src/api/keys.ts` 和 `frontend/src/views/user/KeysView.vue`。迁移
  `backend/migrations/433_api_key_secret_seal.sql`
  不得改写；密钥轮换和删除需验证旧密文不能再恢复。

### 4.12 可选上游协议与区域计量

- BPS/Excel 授权独立于普通 OAuth 凭证加密保存，读写需按账号归属、CAS 和授权状态校验；
  模型发现、代理池和图片短期 capability URL 不能泄漏原始凭证。相关授权 API 为
  `PUT /api/v1/admin/accounts/:id/excel-grant`。
- Astra 适配器在生产组合根按配置启用；功能关闭或配置无效时不得静默改变普通 OpenAI
  请求。真实上游联通需单独验收。
- Prism 参考桥接当前无法提供可信 token usage；普通计费请求必须在发送前以
  `prism_billing_unavailable` 拒绝，不能先生成再用估算量结账，也不能由客户端请求头开启
  受控诊断路径。
- 区域计量只接受代码明确支持的原生 Responses 有界文本请求，按轮预留、记录发送、验证
  终态 usage 后结算；未发送可取消，已发送而终态不可信时保留预留并禁止自动重放。图片、
  工具、隐式历史和未认证适配器不能进入区域收费链路。区域账本/rpc/节点本地测试不等于
  两台远端机器或真实上游故障验收。
- 安全提示词扫描目前仅按已接入的 OpenAI OAuth 请求/响应协议执行；不能据此声称所有平台
  和所有 API Key 流量均经过扫描。注册 challenge/Turnstile 在要求验证时 fail
  closed；上游错误只做结构化安全脱敏。不得将这些机制统称为一套全局 fail-closed
  策略，不得扩大拦截面或把内部地址、token 和原始用户内容写入普通日志。细节与当前外部
  历史验收缺口见 `docs/archive/FEATURE_INTEGRATION_AUDIT_20261130.md`，不代表当前缺口。

### 4.13 已移除功能与历史数据

- 渠道运维、优先调度、利润运维作为独立产品模块已从当前路由、页面和运行时移除；不能
  在功能总表中写成仍可操作。基础账号调度、渠道/供应商连接、价卡，以及用量账单已有的
  成本归属能力不是这些模块，仍按代码保留。
- BEpusdt 内置 provider、专用页面和扫描/结算路径已移除。历史支付配置/订单和迁移
  `206_add_usdt_payments.sql` 保留仅用于兼容审计，不代表当前可新建或处理 BEpusdt 订单。
- 退役迁移只清理已确认的专属运行时数据，不修改既有迁移文件及 checksum；历史台账中的
  开发、测试或上线记录不作为当前入口存在或当前生产状态的证据。

## 5. 数据库迁移和不可变性

1. 应用启动时通过 backend/internal/repository/migrations_runner.go 按文件名执行迁移，
   已执行迁移会校验 SHA-256 checksum。
2. 已执行迁移内容原则上不可编辑；新需求必须新增迁移文件。
3. 代码中的 migrationChecksumCompatibilityRules 只允许明确登记的历史误改兼容，
   不是修改任意旧迁移的通行证。
4. 001_init.sql 中关于优先级的旧注释曾为保留生产 checksum 被调整过；它不是运行时
   调度实现的权威来源。判断优先级必须看本契约、调度代码和测试。
5. 发布前备份 PostgreSQL、应用数据、Redis AOF 和 Mihomo 状态；迁移失败时先保留日志
   和数据库状态，不要删除 schema_migrations 或手工改 checksum。
6. 迁移编号可能与上游同编号但不同文件名并存，冲突解决必须以完整文件名为键。

## 6. Aivoza 主线与连续服务发布

- 日常开发、上游同步和发布统一复用 `main`，不为每次工作创建分支。旧 sub2api-flowai 与主题分支保留历史，不再作为发布源。
- 已审上游 SHA 记录在 `.github/aivoza-upstream-ref`，当前值和对应 main merge commit 见第 1 节。只有在 main 完成预审并合入明确 SHA 后才更新该文件；CI 不追逐移动中的上游。
- CI 与 Security Scan 必须在同一 main SHA 成功，然后 Aivoza Image 构建 linux/amd64 镜像 `ghcr.io/aboutnb/aivoza-sub2api:sha-<sha12>`；生产使用对应 digest。
- 保留 BUILD_TYPE=source，避免内置上游二进制更新覆盖自定义版。版本文件对应已合入的上游版本，Aivoza 发布身份由仓库、镜像名及源码 SHA 确定。
- 23 的 `/root/flowai/deploy/.env` 和持久化数据目录保持原生产配置。发布前在线备份 PostgreSQL、应用配置及数据，记录镜像和依赖容器启动时间。
- `deploy/deploy-aivoza-bluegreen.py prepare --image <digest引用> --state <私有状态文件>`：复制当前应用的运行配置，在独立回环端口启动候选；不会停止现服务或切换路由。
- 必须启用 `AIVOZA_ROLLING_DEPLOY=true`，防止启动时清理旧进程的并发槽位；正常 TTL 清理继续运行。SQL 迁移带 advisory lock；广播领取、支付/签到结算继续使用原事务幂等规则。
- 候选健康、版本、迁移、关键业务验证完成后执行 promote：验证 Caddy 配置并热加载，仅改应用上游。GM 路由不变；PostgreSQL/Redis/Mihomo/Caddy/GM 容器不重建。
- 新容器接管 `flowai-app` 名称，旧容器改名保留，记录回切所需 image/digest/config。旧连接排空且无后台任务进行时才可退役旧容器；不以固定短等待强制断开旧请求。
- 验收后只保留当前应用和上一个回滚版本。依据本次 promoted 状态文件的 new_id/old_id 确定保留对象，不能按镜像日期或名称猜测。更早的回滚容器先核对路由和连接，优雅停止后删除；镜像仅在没有任何容器引用且不属于保留版本时删除，不使用强制删除或全局 prune。
- 数据库、Redis、GM、Mihomo、Caddy、持久化卷和数据备份不属于历史应用版本清理范围；最近一次可用的回滚状态文件与配置必须保留。
- rollback 热切回已验证旧容器；不能靠换镜像撤销数据库迁移。禁止修改迁移 checksum 或重置邮件 sent/sending 状态。

## 6.1 主题与订阅策略

- Aivoza 首页、登录、用户/管理页面、明暗主题、图标、图表与中英文 locale 一起发布；构建必须包含 `aivoza-home-pixel.html`。
- 订阅有效期开关 `subscription_expiration_enabled` 默认 true，保持历史行为；关闭不会恢复明确 expired/suspended 订阅，也不会取消额度检查。
- 新增 `235_subscription_expiration_enabled.sql` 只插入缺失设置，不更新已有值；蓝绿并存期间保持默认/现有开启策略，避免两版本解释不同。
- CSP nonce-bearing HTML 使用 no-store 保持 HTML/CSP 配对，不能恢复旧 304 行为。

## 7. 契约变更规则

### 2026-12-06 发布候选补充约定

- 有官方价格的模型，模型广场展示官方价及其乘适用倍率后的报价，不公开渠道自定义基础价；实际计费采用保存的渠道自定义基础价并乘适用倍率。无官方价时，只有显式公开标记才向用户展示手动价。峰谷系数另外应用，不重复乘分组倍率；国内余额报价不做汇率折算。
- 渠道价格或模型修改仅生成可选 QQ 通知草稿，未显式选择发送不得入群发送。公告发送继续校验来源快照、授权与业务回执，未知结果不得自动重发。
- 绘图和画布复用用户自己的 `Infinite Canvas` 内部凭据，每次进入刷新获授权分组及凭据，保留额度、禁用状态和任务归属。不得轮换普通用户 API Key，不向浏览器返回内部密钥明文；无余额或无候选组不得阻止打开本地画布。
- 渠道运维、优先调度与利润运维三项独立模块退役，不连带删除基础调度、账号性能阈值监控或共享渠道/供应商绑定。428/430 是前向迁移，发布前备份；不得删除历史迁移或修改 checksum。
- 保留已接入的 BPS/Astra、区域计量和请求恢复链，默认配置与原路径兼容；Prism 无可信用量的付费请求必须拒绝，不能将估算量当作真实账单验收。

当业务确实要改变本契约时，变更必须同时包含：

- 本文件中对应条目的更新；
- 后端和前端实现；
- 正向测试和回归测试；
- 迁移/数据兼容说明（如涉及数据）；
- 发布清单中的验收项和回滚说明；
- 一条明确的提交说明，说明这是有意的 Aivoza 行为变更，而不是上游合并副作用。

只修改代码、不更新本文件或变更台账的提交，不能作为 Aivoza 发布候选。
