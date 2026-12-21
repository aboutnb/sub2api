# 文档索引

本目录区分现行约束/指南与历史证据。目录内出现一份 PRD、验收记录或部署记录，不代表功能已发布或仍按文档执行；当前实现以代码为准，合并/发布不可破坏的行为以 [Aivoza 分支契约](AIVOZA_BRANCH_CONTRACT.md) 为准。

## 主线治理

- [Aivoza 分支契约](AIVOZA_BRANCH_CONTRACT.md)：必须保留的业务语义、迁移兼容和上游合并边界。
- [Aivoza 变更台账](AIVOZA_CHANGELOG.md)：主线定制变更、上游基线和发布历史。
- [Aivoza 发布检查清单](AIVOZA_RELEASE_CHECKLIST.md)：合并、CI、备份、发布和回滚门禁。

## 现行参考

- [支付配置（英文）](PAYMENT.md) 与 [支付配置（中文）](PAYMENT_CN.md)：同一支付系统的双语操作指南。
- [管理员 API Key](admin-api-keys.md) 与 [API Key 安全发布步骤](API_KEY_SECURITY_ROLLOUT.md)：日常使用说明与存储策略切换 runbook，后者的操作步骤须先核实当前部署状态。
- [管理员支付集成 API](ADMIN_PAYMENT_INTEGRATION_API.md)：支付相关管理接口。
- [异步图片任务](ASYNC_IMAGE_TASKS.md)、[批量图片 MVP](BATCH_IMAGE_MVP.md)、[Seedance API](seedance-api.md)：图片/视频任务接口与生命周期参考。
- [全局默认价格](GLOBAL_DEFAULT_PRICING.md)、[Provider 定价 API PRD](PROVIDER_PRICING_API_PRD.md)：默认定价口径与 API 设计；PRD 不是发布证明。已撤回的渠道模型展示/峰谷定价旧方案不列为现行规则。
- [组合分组](COMPOSITE_GROUPS.md)、[注册浏览器防护](registration-browser-protection.md)、[Channel Monitor V2 安全默认值](channel-monitor-v2-safe-defaults.md)：专项行为与兼容约束；以当前代码和分支契约校验具体版本。
- [每日签到 PRD](DAILY_CHECK_IN_PRD.md) 与 [签到设计稿](checkin-design/README.md)：业务规则和界面设计。
- [赠金核销 PRD](RECHARGE_BONUS_WRITEOFF_PRD.md)、[工单 PRD](SUPPORT_TICKETS_PRD.md)：详细产品/实现约束，是否启用或发布须另查代码配置与发布证据。
- [平台管理 MCP](mcp.md)、[插件开发](PLUGIN_DEVELOPMENT.md)、[Moego JSON batching](moego-json-batching.md)、[Agent 资源安全](agent-resource-safety.md)：开发和集成参考。
- [Codex GPT-5.5 退役说明](OPENAI_GPT55_RETIREMENT.md)、[Codex Images 超时说明](OPENAI_IMAGES_CODEX.md)：面向特定上游行为的专题说明，需随上游变化复核。
- [部署合规承诺（中文）](legal/admin-compliance.zh.md) 与 [英文版](legal/admin-compliance.en.md)：双语法律/运营文本。

## 历史材料

[历史验收、发布、专项排查与清理记录](archive/README.md)用于追溯当时的代码、测试和环境，不作为当前功能清单或部署指令。新文档先判断是否属于可长期维护的规则/操作指南；一次性快照归档，过期结论不得复制成当前状态。
