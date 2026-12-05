# 渠道管理与模型广场恢复记录

## 范围与来源

- 用户要求恢复 Wei-Shaw/sub2api 上游 main 的渠道管理和模型广场。
- 2026-12-04 通过 SSH 获取的参考 SHA：874e1b337a0d3b2c9c476454909cec1df119e8a7。
- 在现有 main 工作区选择性恢复；不新建分支、不执行整仓覆盖、不修改上游集成基线文件。此次不是完整的上游 main 合并。
- 恢复前工作区已有大量未提交变更。备份位于 /tmp/aivoza-channel-plaza-restore-20261204/before.tgz，另保留 worktree-before.patch。支付、签到、QQ、无限画布及模型端点适配保留。
- 保留本站 public-shell、标题字号、主题颜色和开关无障碍标签，不把本站主题整体改回上游默认皮肤。删除全局价格弹窗后，视觉覆盖清单同步由 91 调整为 90，不放宽覆盖校验。

## 原因与修复

1. 管理界面叠加了隐藏自定义计费开关、默认参考价视图和峰谷快捷设置。默认价格查询还附带峰谷模板，手动新增“上下文区间”又创建独立价格表，混淆了上下文和时间两个维度。恢复后默认查询不再附带时段配置。
2. “仅两个时段”来自默认模板的两个高峰窗口，不是数据结构上限。恢复通用的新增/删除时段入口，无固定数量上限；上下文档位仍是独立的可选配置。
3. 旧解析器按开关跳过渠道价，并在启用新规则时丢弃显式上下文档位；公开报价又被强制换成目录参考价，造成维护、展示和扣费三者不一致。恢复采用实际渠道价卡，并由计费函数生成广场档位。
4. 管理员编辑的是未乘客户倍率的单价。单价 0.6、客户倍率 0.3 时，后台仍为 0.6，用户折后价为 0.18。默认价格接口的回填没有查分组倍率；不能仅凭数值小就认定是折后价，目录价、单位换算和自定义默认价必须分别核对。

## 兼容边界

- 保留本站已有指定用户走默认价、默认价格服务、映射计费模型、工具/视频计费和 QQ 手动通知后端能力；不把这些功能的实现整体替换为上游。
- 管理默认价查询不接收分组折扣。当前默认价服务保留已存在的全局默认价格兼容；其配置值不是客户折扣，也不应写成折后价。
- 不删除或转换已保存价卡、旧 features_config、余额或历史账单。custom_billing_enabled 不再影响恢复后的渠道解析；旧“原价”元数据也不控制模型广场报价。
- 分时时段没有匹配时使用基础价。新管理界面按上游要求将跨午夜配置拆成两段；服务端保留读取旧跨午夜时段的兼容。
- 保留已有的时段展示修复：倍率为 1 的显式时段、仅持续 1 秒的时段都正常列出。使用与扣费相同的配置校验，不采用开始后 1 秒的抽样，避免抽样越过短时段。
- 发布前必须逐条核对曾关闭自定义计费但保留价卡的渠道：恢复上游后，已保存价卡参与计费。不能未经确认直接把旧系数 0.3/0.6 改成 1/2，也不能把之前删除的价卡自动恢复。
- 无数据库迁移，不更改现有迁移校验值。本轮不提交、不推送、不部署；68 测试服仍保持本轮开始时的版本。

## 验收

测试日志目录：/tmp/aivoza-channel-plaza-restore-20261204。

- 全前端：541 个文件、4,271 项测试通过（frontend-all-final.log）。
- 恢复模块及主题/无障碍契约：147 项测试通过（frontend-contract.log）。另有渠道页面/API 配套回归覆盖在全量前端测试中。
- 前端定向 ESLint、i18n 校验、TypeScript 检查和生产构建通过；保留既有构建分包体积警告（frontend-lint.log、frontend-build-final.log）。
- 后端定向回归：145 个测试及子测试通过，无失败（final-tests.jsonl）。覆盖未乘倍率默认价和后台回读、价卡缓存、模型广场同源报价、上下文档位、三个分时时段及边界、同步/流式入账、指定用户默认价与 QQ/供应商报价兼容。
- 真实 PostgreSQL：2 项集成测试通过，CI=1 禁止无 Docker 时静默跳过。覆盖保存、缓存刷新、重新加载、广场报价及扣费（postgres-final.log）。使用独立测试容器，不操作现有站点数据库。
- 定向竞态检查通过（race-final.log），服务端构建通过。
- make check-flowai-contract：0 失败、1 脏工作区警告（contract.log）；不将开发检查通过表述为严格发布门禁通过。

service、handler、handler/admin 三个包的完整 unit 检查仍有三个既有 WebSocket 测试失败：TestCodexResponseMetadataModelsETagIsTranslatedOverWebSocket、TestCodexResponseMetadataUnknownModelsETagIsRemovedOverWebSocket、TestCodexResponseMetadataETagNotRewrittenAfterConfiguredManifestOverWebSocket，错误均为读取帧头 EOF。使用恢复前源码备份的 Go overlay 复测也能复现（websocket-baseline.log），不是本次渠道定价恢复引入。没有删除或改写这些测试，不声称完整后端全绿。

最后隔离复跑 `go test -tags unit ./internal/service ./internal/handler ./internal/handler/admin -skip 'TestCodexResponseMetadata.*WebSocket' -count=1`，三个包均通过（backend-without-baseline-ws.log）。该命令仅用于验证其余回归；不会写入 CI 配置或作为排除上述失败的发布豁免。

外部付费上游、68 浏览器和正式环境不是本轮本地回归的已验证范围。无提交、推送、服务器部署或数据迁移。
