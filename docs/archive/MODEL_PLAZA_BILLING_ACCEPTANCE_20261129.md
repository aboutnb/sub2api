# 模型广场与特殊计费验收

日期：2026-11-29。开发分支：`feature/community-payments-channel-guard`。
参考代码：`kiss-kedaya/sub2api@43382e5`，不是对参考仓库当前最新版的声明。
本记录只覆盖这次模型广场与计费接入，不把历史上其它功能的开发记录视为已验收。

> 历史验收快照：2026-12-04 主线选择性恢复上游渠道管理/模型广场后，价格查询、价卡解析
> 和展示规则有后续调整。本文保留当日 DeepSeek 工具及 H3 特殊计费测试证据，但不能单独
> 作为当前模型广场默认价格或渠道价格解析的规范；当前规则以
> `CHANNEL_PLAZA_UPSTREAM_RESTORE_20261204.md` 和分支契约第 4.8 节为准。

## 已接入链路

- 模型广场补入网关可枚举但未配置渠道价的模型，保留无价状态，去重并遵守分组白名单。
- 能力信息来自现有价格数据源，展示输入/输出上限、视觉、工具调用、推理；未知字段不猜测。
- 默认参考价格不乘渠道或用户倍率；全局自定义价格保留。指定默认价用户不被分组工具价格覆盖。
- 视频按秒显示 `/ 秒`，分辨率分档保留显式零价；固定时长 H3 按次显示，并使用视频倍率。
- DeepSeek 五个原生工具通过 `/v1/tools/{search,fetch,ocr,tts,asr}` 转发，包含鉴权、平台/模型准入、工具能力筛选、并发、请求体限制、安全审计、预留和结算。
- 错误、空搜索/抓取结果、无有效识别结果不扣费；TTS 的 HTTP 200 JSON 错误不当作音频计费。上传二进制不写入提示词审计，查询/文本仍审计。
- 不自动重放可能已被上游接受的付费工具任务。成功使用量经现有强制记账与数据库幂等链路处理。
- H3 创建时按时长校验并冻结报价；任务归属按用户、Key、账号隔离；重复查询通过认领和数据库稳定任务标识去重。报价丢失时在获取上游结果之前返回暂不可用。
- Codex 使用已知模型名归一化回落，保留显式配置优先级。Claude 使用当前请求选中组的价格和倍率；不同账号所属组不隐式改变客户计费。未复制参考分支不兼容的跨组改价行为。

## 管理方式

H3：在分组创建/编辑中选择 MiniMax，开启 MiniMax-H3。选择按秒，或按次并指定 1–15 秒固定时长，填写价格。关闭开关会清除 H3 价目；已有 Grok/其它视频价目保留。配置存入现有 `video_model_prices`，不增加迁移。

H3 只用专用价目启用；无需开启图片生成功能。默认价用户如果有全局 H3 `video` 或 `per_request` 卡，则采用该默认价并冻结报价；无全局卡时保留已配置组价。全局有时长层级时使用 `6s` 这样的标签，未匹配时拒绝提交。

DeepSeek 工具使用现有分组、渠道和全局模型价格管理，不增加配置页面。使用精确模型 ID 和 `per_request` 模式：

| 模型 ID | 单价单位 |
| --- | --- |
| deepseek-tools-search | 每次有效搜索 |
| deepseek-tools-fetch | 每次有效抓取 |
| deepseek-tools-ocr | 每页 |
| deepseek-tools-tts | 每百万计费字符，汉字计两字符 |
| deepseek-tools-asr | 每小时，识别时长向上取整到秒 |

普通用户优先采用精确分组模型价，其次分组已有工具价字段、精确渠道价、精确全局价、内置参考价。fetch 未独立配置时回落 search。通配价格不跨这些不同单位套用；明确的 0 表示免费。默认价用户跳过组价和渠道价。内置数值沿用参考代码，不代表对供应商现价的实时核实。

## 验证证据

- 前端全量：`pnpm test:run`，541 个测试文件、4,279 项测试通过。
- 前端构建：`pnpm run build`，含 i18n 完整性、TypeScript 和 Vite 构建通过。
- 后台全仓：`go test -tags=unit ./...` 全部通过；最后的 H3 默认价调整另跑定向价格/预留/H3/DeepSeek 回归通过。最终 `go build ./cmd/server` 通过。
- 实际 PostgreSQL/Redis 测试容器：`go test -tags=integration ./internal/repository -run 'TestMiniMaxH3TariffDatabaseRoundTrip|TestUsageBillingRepositoryApply_' -count=1` 通过。覆盖 H3 价目创建、更新、零价、轻量读取和关闭，以及实际余额/额度记账和幂等。
- 五类工具的受控上游响应通过转发进入 `RecordUsage`，校验账单金额、倍率、模型标识；handler 测试验证请求准入、只转发一次、失败后的槽位释放。
- Chrome 验证分组新增入口、H3 开关、按秒/按次切换、6 秒输入和金额预览，未写入现有分组配置。
- `git diff --check` 通过；开发态 `make check-aivoza-contract` 通过，保留工作树有改动警告。

日志在本机 `/tmp/plaza-final-frontend-tests.log`、`/tmp/plaza-final-build.log`、`/tmp/plaza-all-backend-tests.log`、`/tmp/plaza-final-go-regression.log`、`/tmp/plaza-final-focused-go.log`、`/tmp/plaza-final-db-tests.log`、`/tmp/plaza-contract-check.log`。

## 发布门禁与边界

- 当前仍为未提交功能工作区，包含大量其它历史改动。本地通过不能替代整理发布提交、严格干净工作树检查、GitHub CI/安全扫描和不可变镜像验证。
- 没有执行生产部署、推送 main 或真实供应商付费请求。转发测试使用受控上游；上线前仍需用实际供应商账户进行小额验收，核对上游实际计量。
- H3 仍沿用已有 Redis 任务归属/报价存储及有效期。Redis 丢失时安全拒绝获取，不具备独立数据库任务恢复能力；不得宣传为 Redis 全丢失后的无损恢复。
- 本地构建存在已有的大分块提示；不影响构建通过，但不是性能优化完成的声明。
