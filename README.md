# Aivoza

Aivoza 是基于 Sub2API 持续维护的 AI API 网关与运营管理平台，提供多上游接入、账号调度、额度计费和用户管理。本仓库包含 Aivoza 的定制功能与部署流程，不是上游项目的镜像副本。

## 核心功能

- 多模型 API 接入，统一管理上游账号、分组、渠道和 API Key。
- 账号优先级、并发控制、智能路由和渠道监控。
- 用户余额、订阅、用量统计与费用管理。
- 在线充值、GM/EasyPay 支付，以及独立的内置 BEpusdt USDT 收款。
- 充值赠金、每日签到、充值抽奖、优惠券与邀请奖励。
- QQ 群运营、成员绑定、活跃奖励和群成员转账。
- 渠道定价、账号分组、供应商接入及 Mihomo 订阅与节点管理。
- 模型广场、渠道 USD/CNY 报价、上下文区间价格与峰谷计费。
- API Key 安全管理、请求 IP 审计与拉黑，以及可配置的低流请求保护。
- 图片工作台、无限画布、站内工单、管理员邮件广播及注册风控。
- Aivoza 定制界面与中英文国际化。

功能边界与兼容约定见 [分支契约](docs/FLOWAI_BRANCH_CONTRACT.md)，变更记录见 [更新日志](docs/FLOWAI_CHANGELOG.md)。

## 功能配置说明

### 支付与运营

内置 BEpusdt 在后端进程内扫描链上收款，用户通过 `/purchase/usdt` 进入独立收银台；与原有 GM/EasyPay 渠道并存。管理员需配置钱包、链节点及汇率，仍需可用的外部区块链 RPC。部署时保留引擎数据和扫描锁，蓝绿切换需核对扫描器归属与订单恢复，不能假设两个实例可以同时扫描。

充值抽奖、优惠券、签到与 QQ 群奖励由各自后台配置。QQ 功能需配置机器人及验证事件回调。接入范围、账务幂等要求和测试边界见 [社区支付与渠道保护说明](docs/COMMUNITY_PAYMENTS_CHANNEL_GUARD.md)。

### 币种与峰谷定价

在渠道定价的基础设置中选择官方价格币种：

| 币种 | 后台 Token 报价单位 | 使用方式 |
| --- | --- | --- |
| USD（旧渠道默认） | `$ / 1M token` | 填写美元报价数值 |
| CNY | `¥ / 1M token` | 明确选择后填写人民币报价数值，不按模型名称自动切换 |

平台余额符号 `$` 是站内余额单位。按人民币充值 `1 ¥ = 1 $` 到账的规则，渠道报价数值直接乘适用倍率扣余额，**不做外汇换算**。例如 CNY 输入价为 `10 / 1M token`、分组倍率为 `0.3`，百万输入 Token 扣余额 `$3.00`；叠加高峰倍率 `1.2` 后为 `$3.60`。充值赠金按独立配置计算。

CNY Token 价卡必须明确填写输入、输出、缓存写入和缓存读取价格，不计费填 `0`，不会自动套用美元默认价格。切换币种不会转换已有数字，保存前应核对。指定用户使用默认价及分组价卡的既有优先级保持不变。

在模型价卡中设置峰谷时间、时区、高峰/低谷倍率及生效日，保存渠道后生效。支持跨午夜和自定义时段；仅工作日模式下周末使用原价。流式与同步按请求开始时刻确定时段，倍率与适用的分组、用户倍率叠加；默认价或分组价卡覆盖渠道时不叠加渠道分时设置。模型广场展示生效渠道的报价单位、时间区间、时区、倍率和当前生效时段。

### 安全与工作台

低流保护按配置的样本窗口和次数识别异常请求，覆盖同步与流式。触发后限制对应范围内的新请求，默认冷却 120 分钟自动解除，不禁用共享 API Key；可为合法可用性探测指定专用探测 Key。缺失用量、取消请求和上游错误不直接当作零 Token 滥用，具体规则见社区功能说明。

无限画布通过同源桥接调用本站网关，沿用权限、分组和余额计费。项目、素材与历史保存在当前浏览器，暂不支持跨设备云同步。图片工作台与无限画布分别位于 `image-studio/` 和 `infinite-canvas/`；其来源、依赖例外和验证限制以更新日志为准。

第三方服务和脚本可用本站 API Key 直接生成视频。Seedance 使用 Ark 任务接口 `POST /api/v3/contents/generations/tasks`，MiniMax-H3 使用 `POST /v1/videos`。创建、查询和下载示例可在站内「帮助文档 → API 调用」或[视频 API 指南](frontend/src/components/help/video-api.zh.md)中找到。

以上为代码功能说明，不代表全部功能已在生产启用。真实链上收款、QQ 回调和付费模型调用需在目标环境验收；合并代码不等于部署。

## 部署

运行依赖 PostgreSQL 和 Redis。部署配置与脚本位于 `deploy/`，环境变量和配置字段分别参考 [.env.example](deploy/.env.example) 与 [config.example.yaml](deploy/config.example.yaml)。

### 新环境

1. 准备 Docker 与 Docker Compose，复制 `deploy/.env.example` 为部署目录的 `.env`。
2. 配置数据库密码、`JWT_SECRET` 和 `TOTP_ENCRYPTION_KEY`，妥善保存密钥与持久化数据。
3. 将 `SUB2API_IMAGE` 指定为通过同源 CI 和安全检查的 `ghcr.io/aboutnb/aivoza-sub2api@sha256:<digest>`，替换占位符，不使用 Compose 的历史默认镜像。
4. 按 [部署文档](deploy/README.md) 选择持久化方式并启动，检查日志与健康状态后完成管理后台配置。

### 生产更新

生产发布以 `main` 为源，只部署 GitHub 构建并通过检查的固定镜像 digest，不使用 `latest`。服务器 23 通过 Termius 使用既有蓝绿脚本执行 `prepare`、验证和 `promote`，不要用新环境安装步骤覆盖现有部署。

升级前备份数据库、Redis 持久化数据、应用数据、Mihomo 状态、配置及密钥。验证与连接排空后只保留当前应用和上一版回滚应用；不清理数据卷、备份或无关服务。完整流程见 [发布检查清单](docs/FLOWAI_RELEASE_CHECKLIST.md)。

## 本地开发

后端使用 Go，管理前端使用 Vue 与 TypeScript。Go 版本以 [backend/go.mod](backend/go.mod) 为准，前端依赖与命令以 [frontend/package.json](frontend/package.json) 为准。开发前需配置可用的 PostgreSQL、Redis 与后端配置。

```bash
# 安装管理前端依赖
pnpm --dir frontend install --frozen-lockfile

# 启动管理前端开发服务
pnpm --dir frontend dev

# 后端测试
make test-backend

# 前端静态检查与关键回归测试
make test-frontend

# 定制功能契约检查
make check-flowai-contract
```

图片工作台为独立的 `image-studio/` 工程，构建前需单独安装其依赖。根目录 [Makefile](Makefile) 提供构建和检查入口；发布前还需完成检查清单中的完整验证，不能以关键测试替代全部发布检查。

## 目录

| 目录 | 内容 |
| --- | --- |
| `backend/` | API 服务、网关、业务逻辑和数据库迁移 |
| `frontend/` | 用户端与管理后台 |
| `image-studio/` | 图片工作台 |
| `deploy/` | 部署配置与运维脚本 |
| `docs/` | 功能说明、维护契约与发布记录 |
| `tools/` | 开发、检查与维护工具 |

## 维护约定

日常开发、上游集成和发布复用 `main`。合并上游前审阅差异，保留 Aivoza 定制行为，不以整树覆盖代替合并。账号优先级以 1 为最高，负并发表示拒绝访问；支付、国际化和历史迁移校验等约束以分支契约为准。

## 来源与许可

本项目基于 Sub2API，保留上游及第三方代码的版权与许可声明。许可证为 [GNU LGPL v3.0 或更高版本](LICENSE)。

上游版权声明：Copyright (c) 2026 Wesley Liddick。
