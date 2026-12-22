# Aivoza 合并与发布核对清单

> 2026-09-11 主线迁移：用户已授权以 `main` 为 Aivoza/Aivoza 唯一正式主线。
> `upstream/main` 保留上游身份；旧 `sub2api-flowai` 与主题分支作为历史归档。
> GitHub 测试通过后构建 `ghcr.io/aboutnb/aivoza-sub2api:sha-<sha12>`，生产固定 digest。
> 本次要求不停机：新旧容器并存、健康验证、代理热切换、旧连接排空；不得直接执行旧的重建发布脚本。
> 下文历史快照中的分支和旧镜像仅用于追溯，不再授权旧分支发布。


这份清单用于 main 的每次上游合并、功能发布和服务器更新。勾选项必须有
命令输出、测试结果、镜像标签或截图等证据；没有证据就视为未完成。

## v0.2.32 合并后的回归

- [ ] 分别冻结安装并审计主站、Image Studio 和 Infinite Canvas 的三个独立锁文件，含构建和测试依赖。核对 parse5 等传递依赖的实际解析版本，不以主站覆盖代替两套工作台复查；重跑工作台测试、生产构建及嵌入验证。
- [ ] 改动画布打包依赖时在 `infinite-canvas` 冻结安装 `--filter @infinite-canvas/desktop --ignore-scripts`，运行 `node --test apps/desktop/packaging.test.mjs`；三套 Electron 工具不再使用默认导入后才移除 plist 兼容补丁并调整测试。
- [ ] 复验 Kimi K3.1、K2.7 高速、GLM FlashX Legal 和 MiniMax M4：国内价卡、缓存读写、远端目录覆盖、复合组正价格识别与显式零价。检查 Claude 5.6、MiniMax 视觉及 M Plan、Antigravity 免费额度。
- [ ] 复验空响应、纯推理及有文本的账号测试、网关重试模型记录、复合无账号专用规则与本地 RPM 分类。确认会话刷新隔离、用量下界分页、钱包和两种工作台入口无回归。
- [ ] 核验标签对应同一 main SHA，单独检查标签 CI 和安全扫描；发布 Release 后核验 Latest、线上版本与容器的源提交及摘要。

## v0.2.31 及后续发布：51 生产环境

- [ ] 比对上游正式标签解引用、VERSION、已审 SHA 和合并第二父提交。核查三个自定义 README、所有自动合并路径及迁移校验和，重新生成 Ent/Wire 后确认没有依赖漂移。
- [ ] 复验普通和 Codex 多组目录、缓存副本隔离、认证快照 v30、GLM 国内价卡、公开报价不泄露 8K 私价、就绪与排空。三个前端构建后补跑 `go test -tags='unit embed' ./internal/web`。
- [ ] 核对同一 main SHA 的 CI、Security Scan、Aivoza Image 和 GHCR digest；核实 Termius 的 51 主机、实际端口和脚本校验值。检查备份权限及 PostgreSQL、Redis、数据目录、配置和持久化密钥可恢复性，不输出密钥。
- [ ] 仅用 51 的 aivoza profile 执行 prepare；核验新旧容器健康、候选版本及 `253_group_image_price_8k.sql` 和 `253_help_api_probe.sql` 并存。切流时连续探测外网，切流后按实际新端口核验版本、入口、认证、静态资源与日志。
- [ ] 保留在服版本和刚替换的健康回滚版。确认其余旧版本不在路由中、无连接，才定向删除旧应用容器及无引用镜像；不清理卷、备份或其他服务。下文 23 的历史名称不可照搬到 51。

## 同步上游后复验：钱包与创作入口

- [ ] 核对顶部余额旁无独立充值链接，悬浮或点击展开后仍可按权限进入在线充值。

- [ ] 合并前对照变更台账标出受影响的分支契约，合并后复查自动合并及手工解决冲突的文件，记录测试结果。
- [ ] 在 `frontend` 运行 `pnpm exec vitest run src/components/layout/__tests__/AppHeaderWallet.spec.ts src/components/layout/__tests__/AppHeaderAccessibility.spec.ts src/components/layout/__tests__/AppSidebar src/views/user/__tests__/PaymentView.spec.ts` 和 `pnpm run typecheck`。核对余额、在线充值菜单、兑换和订单入口。切换 USDT 可用状态，确认关闭时隐藏，开启后点击仅预选，不创建订单。
- [ ] 在 `backend` 运行 `go test -tags unit ./internal/server/routes -run 'Canvas|ImageStudio'`，在 `infinite-canvas` 运行 `pnpm --filter @infinite-canvas/workbench test`，在 `image-studio` 运行 `npm test`。复查用户倍率覆盖、GPT 分能力前三、混合组保留及版本 2.10 优先于 2.9。

## 1. 发布前冻结和识别

- [ ] 当前工作目录是 /Users/xiaobo/develop/sub2api（或已确认的同一仓库副本）。
- [ ] 日常修改、修复和上游合并直接复用 main；正式发布源为通过完整 CI 的 main。
- [ ] 不为每个版本新建分支或工作区。若当前目录有未提交改动，先保存并核对，优先复用已有干净 main 工作区；不重置用户文件。
- [ ] 已记录发布前的 HEAD、版本号、origin/main 和 upstream/main。
- [ ] 已确认 .playwright-cli/、data/、本地素材等未跟踪文件的保留/排除清单，未把它们
      顺手加入发布提交。
- [ ] 已完成数据库、Redis AOF、/app/data 和 Mihomo 状态备份或确认本次不涉及生产数据。

建议命令：

~~~bash
git worktree list
# 在已有 main 工作区执行；没有占用 main 且当前工作树干净时才切换。
git switch main
git fetch origin main
git merge --ff-only origin/main
git status --short --branch
git log -1 --oneline --decorate
git rev-parse HEAD
git rev-parse --verify upstream/main
grep -E '^[0-9]+\.[0-9]+\.[0-9]+$' backend/cmd/server/VERSION
~~~

## 2. 上游合并前核对

本清单必须与 `docs/AIVOZA_CHANGELOG.md`（变更台账）和
`docs/AIVOZA_BRANCH_CONTRACT.md`（行为契约）一起使用；只看上游 release note
不能替代分支台账核对。

- [ ] 已阅读变更台账第 3 节当前功能地图、对应分支契约条款、受保护路径和上游合并冲突矩阵。
- [ ] 已确认本次功能提交已先写入“功能与提交台账”；仅治理文档提交才可使用
      `[aivoza-governance]` 标记，且不得夹带业务代码（历史标记仅作兼容识别）。
- [ ] 本次每个功能块均有独立台账记录（行为、路径、兼容边界、目标测试）；尚未提交的 SHA
      明确标记为待提交，提交后已替换为真实 SHA。
- [ ] 已确认上游变更没有覆盖 Aivoza 的调度、并发、i18n、支付、签到、邮件、迁移或部署
      行为；有冲突时已在发布记录中写明保留哪一方及测试证据。
- [ ] 已按当前功能地图核对本次改动涉及的产品模块和代码入口；已移除的渠道运维、优先
      调度、利润运维及 BEpusdt 入口未被旧页面、路由或上游自动合并意外恢复。
- [ ] 已把代码/自动化验证与真实外部验收分开记录；未用模拟 QQ、测试供应商、HTTP 200、
      本机区域节点或构建通过来宣称真实群送达、链上结算、真实付费用量或远端故障验收。

- [ ] 已更新上游引用并记录明确 SHA；未审阅的上游代码尚未进入本地 main。
- [ ] 如果 `upstream/main` 已前进，已完成预审并用完整 SHA 显式确认；未确认时不得合并或发布。
- [ ] 已查看 git diff upstream/main...HEAD 的文件清单，标出 Aivoza 专属文件。
- [ ] 已按共同祖先到目标 upstream SHA 的实际差异逐一核对新增/修改/删除，并对照保护矩阵；
      计费、调度、安全、支付、i18n、迁移和部署路径均说明保留或替换理由。
- [ ] 已查看上游新增迁移，并确认没有同名文件覆盖或丢失。
- [ ] 已阅读分支契约第 2 至第 6 节，尤其是账号优先级、-1/0 并发、邮件防重、i18n、支付
      和迁移 checksum 条款。
- [ ] 冲突解决保留了 Aivoza 行为；没有用上游文件整文件覆盖本分支实现。
- [ ] 每个冲突块均在台账记录上游行为、本地行为、解决结果及对应回归测试；合并后逐项复核
      台账中的保护路径仍有实现与测试。

建议命令：

~~~bash
git fetch upstream main
make review-aivoza-upstream
# 人工核对报告后才允许确认；SHA 必须是本次实际 upstream/main 的完整值
AIVOZA_UPSTREAM_REVIEW_ACK=<upstream-main-full-sha> make review-aivoza-upstream
git diff --stat upstream/main...HEAD
git diff --name-status upstream/main...HEAD
git log --oneline --no-merges $(git merge-base HEAD upstream/main)..HEAD
~~~

上游合并完成后，先保存冲突结论和新合并 hash，再更新
`docs/AIVOZA_CHANGELOG.md` 的合并提交标记区。功能代码提交不能用“以后补文档”放行；
若门禁提示提交未登记，停止发布并先补齐行为、路径、测试和迁移记录。

如果预审报告出现冲突、受保护路径变更或无法解释的删除，保持当前分支不变；不要用
`git checkout upstream/main -- .`、整树覆盖或“先合并再看测试”的方式处理。

确认无误后才允许执行：

~~~bash
git merge --no-ff <reviewed-upstream-full-sha> -m "merge reviewed upstream into Aivoza main"
~~~

合并后将该完整 SHA 写入 `.github/aivoza-upstream-ref`，更新台账并完成测试，随后执行
`git push origin main`。不要再创建同步分支、重复合并同一组代码或用空提交触发 CI；失败时先
诊断原因，再重新运行对应工作流。纯文档维护不要求替换正在健康运行的生产应用镜像。

若发生冲突，先暂停发布，按功能块解决并重新查看：

~~~bash
git diff --name-only --diff-filter=U
git diff --check
~~~

## 3. 自动契约检查

- [ ] make check-aivoza-contract 通过。
- [ ] `bash tools/test_aivoza_ref.sh` 通过。正式标签复检核对事件类型、完整引用、VERSION、
      事件 SHA、标签指向和 origin/main 祖先关系；错误版本、其他分支和非主线提交必须拒绝。
      复检与 main 的镜像发布权限分开，不能把标签伪装成 main 或覆盖旧标签重跑。
- [ ] 发布候选使用 `make check-aivoza-contract-strict`；该命令必须在工作树无暂存、未暂存
      和未跟踪文件时通过。
- [ ] 检查报告确认当前分支包含已获取的 upstream/main，与 .github/aivoza-upstream-ref 的已审 SHA 一致。
- [ ] 账号调度仍为 1 最高、数值越小越优先；没有把错误透传规则的优先级规则混入账号调度。
- [ ] -1 在用户槽位和等待队列前立即拒绝，0 保持不限制，小于 -1 不会写入。
- [ ] 风险注册在授权判断前仍为 -1，授权成功后才应用实际并发。
- [ ] i18n、Aivoza 迁移、预构建镜像脚本和工作流文件均存在。
- [ ] 已执行迁移的 checksum 保护代码仍存在。
- [ ] API key 智能路由默认关闭；启用时候选组不超过 20 个、平台/计费类型一致，且无效
      权重、倍率、模型或账号状态会被拒绝或安全排除。
- [ ] 渠道监控 V3 只改变用户端展示层；V2 API/权限裁剪不变，`monitor_view=v2` 回退路径
      可用且不会绕过后端模式守卫。

本地默认检查允许存在未提交的跟踪文件改动，但会明确警告。正式发布前使用严格模式：

~~~bash
make check-aivoza-contract-strict
~~~

`make check-aivoza-contract` 适合开发过程中保留本地素材时进行语义检查；正式合并或发布
使用 `make check-aivoza-contract-strict`。严格模式发现未跟踪文件时，先确认它们不属于发布
提交，不要用删除本地素材的方式清理工作树。

如果检查因有意的重构失败，先更新测试和本契约，再继续；不要通过删除检查项来放行。

## 4. 测试门槛

- [ ] git diff --check 通过。
- [ ] 后端并发、风险注册、调度、邮件广播、支付、签到和迁移相关测试通过。
- [ ] 签到 Turnstile 关闭时保持原流程；启用时缺 token、验证失败和验证依赖不可用均不结算，
      当天已结算请求仍幂等返回；关闭可编辑风控也不会关闭硬性同源/指纹保护。
- [ ] 邮件召回的未活跃天数筛选、事件模板和受众快照正确；`sent`/`sending` 防重语义未改变。
- [ ] 前端 lint、typecheck、关键 Vitest 和 i18n 测试通过。
- [ ] 本次触及模型广场/价格、QQ/工单/公告、创作应用/视频或协议/区域计量时，按台账第 3 节
      对应的代码入口运行定向回归；未触及的领域不要求重复跑其全量集成验收。
- [ ] Docker Compose 配置渲染通过，环境变量没有把生产密钥写入仓库。
- [ ] 若涉及上游协议或支付回调，已做真实配置下的连通性/回调状态核对；没有把 HTTP
      200、钱包存在或浏览器跳转当作链上结算证据。
- [ ] GM 签名查单端点已先于 Sub2API 上线；使用待支付/不存在订单的非破坏性查询确认不会
      入账，并验证成功证据必须同时绑定 PID、订单号、GM 流水、类型、金额和链上哈希。
- [ ] GM 保持精确金额匹配、最小精度递增和严格 `chain_tokens.min_amount`；不存在
      `system.usdt_underpayment_tolerance`、固定网络费或少到账补偿逻辑。
- [ ] 充值赠送默认档位为 50 赠 5%、100 赠 10%，后台可增删配置且空数组可关闭；快捷
      金额角标、到账预览和 `/api/v1/payment/checkout-info` 返回值一致。
- [ ] 已验证门槛前后、最高档位、手续费不参与赠送、余额倍率换算、重复回调幂等和配置
      修改不影响既有订单。

建议命令：

~~~bash
git diff --check
make check-aivoza-contract
make test-backend
make test-frontend
docker compose --env-file deploy/.env.preview -f deploy/docker-compose.preview.yml config --quiet
~~~

资源不足时可以先跑目标测试，但正式发布记录必须写明未运行的测试和剩余风险。

## 5. 镜像构建和取证

- [ ] GitHub Actions 的提交 SHA 与准备发布的 HEAD 相同。
- [ ] .github/workflows/preview-image.yml 的契约检查通过后才开始构建。
- [ ] GHCR 中确认 aivoza-sub2api:sha-<sha12> 标签；生产必须固定 digest。
- [ ] 记录镜像 digest、构建时间和提交 SHA，不只记录 latest 或可变标签。
- [ ] 确认镜像包含当前前端 locale、迁移文件和后端版本。
- [ ] 已确认 `backend/migrations/234_api_key_smart_routing.sql` 在镜像中，且
      `smart_routing_enabled` 默认值为 `false`；未启用前不改变既有 API key 路由。
- [ ] 23 服务器发布命令显式传入 `ghcr.io/aboutnb/aivoza-sub2api@sha256:<digest>`，没有依赖可变分支标签。

不要在 23 服务器上运行 docker compose build、pnpm build 或 go build 作为正式发布
步骤；服务器只拉取已验证镜像。

## 6. 23 服务器发布（Termius）

- [ ] 通过 Termius 连接目标 23 服务器，确认主机、用户和部署目录无误。
- [ ] 发布前查看容器、磁盘、最近错误日志和当前镜像标签。
- [ ] 已确认 23 服务器 `/root/flowai/deploy/.env` 仍使用生产配置，未用示例文件覆盖它。
- [ ] 使用已测试镜像 digest 执行 deploy/deploy-aivoza-bluegreen.py prepare；候选验证后再 promote。
- [ ] 候选与旧应用并存，启用 AIVOZA_ROLLING_DEPLOY=true；代理热切换期间连续健康探测无失败；依赖未重启。
- [ ] 迁移执行成功；检查日志中没有 checksum mismatch、migration failed 或数据库连接错误。
- [ ] 发布后核对健康、公开设置、登录、账号调度、-1 并发拒绝和一个普通正数并发请求。
- [ ] 若本版本涉及支付/签到/邮件，完成对应的非破坏性 smoke test，并记录数据库/日志证据。
- [ ] Sub2API 应用仍使用 `flowai-app`、`flowai-postgres`、`flowai-redis` 和
      `/root/flowai-data/{app,postgres,redis}`；不得误用通用 `docker-compose.yml` 创建
      另一套 `sub2api*` 容器或空命名卷。
- [ ] BEpusdt 退役后无内置扫描器、管理接口或新订单入口；旧实例不参与支付选择。
      历史 206 迁移、配置和订单保留。部署前核对并单独处理遗留待支付订单，避免付款后
      无自动查链入账；保留旧引擎数据备份，不恢复旧独立服务或 Caddy 上游。
- [ ] GM 使用独立 `gm-epusdt` Compose、`flowai-gm` 容器和独立数据目录；更新 GM 时不得
      重建 `flowai-app` 或复用 BEpusdt 数据目录。
- [ ] 启用 GM/EasyPay USDT 前，`/payments/gmpay/v1/config` 返回非空
      `supported_assets`，钱包、RPC/监听和回调 smoke test 均有证据；为空时保持前台方式禁用。
- [ ] `/payments/epay/v1/order/create-transaction/api.php` 已返回业务响应而非 404；Sub2API 对
      未支付或查单失败回调返回 503、订单仍为 `PENDING` 且有 `PAYMENT_UPSTREAM_CONFIRMATION_FAILED`
      审计，真实链上成功订单才返回 EasyPay `success`。
- [ ] `/api/v1/payment/limits` 中 USDT 方式的 `single_min` 与后台
      `payment_usdt_min_amount` 一致（默认 50），低于下限的直接创建订单请求也被后端拒绝。
- [ ] 桌面端 GM checkout 弹窗约为 `625x900` 且居中；小屏会自适应缩小，父页面订单轮询
      和服务端回调同步未受影响。

23 服务器只执行下面的蓝绿流程。候选端口先检查是否空闲，不能固定复用仍被回滚容器占用的端口：

~~~bash
cd /root/flowai/deploy
docker ps --filter name=flowai-app
python3 deploy-aivoza-bluegreen.py prepare \
  --image ghcr.io/aboutnb/aivoza-sub2api@sha256:<tested-digest> \
  --port <free-loopback-port> --state state/aivoza-<sha12>.json
# 候选健康、版本和迁移检查通过后，开始连续探测，再切换流量。
python3 deploy-aivoza-bluegreen.py promote --state state/aivoza-<sha12>.json
curl -fsS https://aivoza.com/health
curl -fsS https://aivoza.com/api/v1/settings/public
~~~

实际域名、目录和端口以服务器 `.env`、Caddy 配置及变更记录为准；不要把密码、
JWT、TOTP、支付密钥或 SSH 私钥写入本清单。

### 6.1 只保留上一个回滚版本

- [ ] 从本次 promoted 状态文件读取当前 new_id 和上一个 old_id；两者及各自镜像均保留。
- [ ] 新版健康、版本、迁移及公网探测通过，依赖容器启动时间未变化。
- [ ] 列出其余 flowai-app-rollback-* 容器，核对它们未被当前代理或其他服务路由使用，且旧连接已排空。
- [ ] 检查 guardian 等旁路服务的实际连接配置，不能仍指向旧容器的 sub2api 别名；比较清理前后的连通性与认证结果，记录已有异常。
- [ ] 只对明确列出的旧容器执行优雅停止，再执行 docker rm；不使用 docker rm -f 或 -v。
- [ ] 只清理本应用的旧镜像，删除前核对全部运行及已停止容器的 Image 引用；当前与上一版本镜像不删除。
- [ ] 不执行 docker system prune、docker volume prune 或无差别 image prune；数据备份和依赖服务不在清理范围。
- [ ] 清理后应用容器数量为 2，当前及上一版仍健康，记录释放空间和保留的回滚状态文件。

分支整理是独立操作：先查职责、独有提交、PR 和工作区，提交精确清单并取得用户确认；
不能因分支已合并就自行扩大清理范围。

## 7. 回滚和异常处理

- [ ] 已记录上一版本不可变镜像标签和 digest。
- [ ] 健康检查失败时先保留 docker compose ps、应用日志和迁移日志。
- [ ] 应用镜像可以切回上一版本；数据库迁移不执行盲目逆向，按备份和兼容性方案处理。
- [ ] 邮件任务出现 sending 时，先查 SMTP/provider 结果再决定是否人工处理，禁止全量
      重置为 pending。
- [ ] 支付订单、签到账务或迁移状态异常时暂停后续重试，保留订单号、任务 ID、迁移名和
      时间戳，避免重复结算或重复发送。

## 8. 发布记录模板

~~~text
日期/时区：
发布人：
分支：main
HEAD：
上游基线（upstream/main）：
应用版本：
Aivoza 专属变更：
契约检查：PASS / FAIL（命令与输出位置）
测试结果：
新增迁移及执行结果：
镜像 tag：
镜像 digest：
服务器：23
部署目录：
发布后 health/settings/public：
业务 smoke test：
上一版本回滚 tag：
异常/未验证风险：
~~~

## v0.2.15 合并专项

- 核验平台目录、Cline/Command Code、被动监控 14 维度与明确关闭配置保留；242 平台约束迁移以应用校验接替，不逆向改旧迁移。
- 发票用 mock 验证无税与税费分支、实名认证拒绝不刷新 Token、先保存后续付、失败保留记录、全额确认不重复提交和旧税单兼容；不执行真实支付。
- 新增 255 渠道目录、255 退役教程和 256 两新平台迁移按完整文件名登记，数据库/Redis/应用状态备份成功后才启动候选；核对原监控配置保存。

## v0.2.14 合并专项

- 核验默认赠送、显式空数组、赠送/折扣模式、零门槛与高比例配置读写一致，手续费不重复获得赠送。
- 核验免费额度持久化与返利剔除、GM/USDT 下限、订阅手续费开关，以及旧订单回调幂等。
- 核验 TypeSafe/System One、Codex 远程/本地模型目录及共享教程配置；保留工作台隔离认证和跨平台授权。
- 两条 241 上游迁移按完整名登记。重置密码改为哈希令牌后，旧格式链接重新申请，不能启用明文兼容绕过。
- 切换前启动两个公网域名连续探测，切换后汇总 HTTP 状态；保留唯一上一版回滚并排空更早版本连接。

Actions 不启动时，核对 remote SHA、Actions runs/check suites 与登录后的 Actions 页面。workflow API 的 active 状态不能排除仓库级停用。上游 VERSION 提交的 `[skip ci]` 仅作为可能原因排查；先处理页面明确的暂停原因，再通过登记实际合并/验证证据的治理提交触发检查，不创建空重试提交。

## 内部依赖蓝绿验收

- Guardian 的 SUB2API_BASE_URL 使用稳定 Docker 名称 flowai-app，禁止绑定旧容器 IP 或版本别名。
- 切流后从 Guardian 容器读取上游健康和公开版本，核对 DNS IP 与当前 flowai-app；自身 healthz 成功不代表上游连通。
- 清理旧容器前再次核对入站连接和所有依赖目标；不移除数据卷。
