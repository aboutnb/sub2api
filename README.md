# Aivoza

**基于 Sub2API 的多模型 API 网关与运营管理平台。**

Aivoza 面向自托管 AI 服务场景，提供上游账号接入、模型路由、额度计费、用户管理及运营功能。项目在 Sub2API 基础上持续维护，包含独立的业务扩展、界面与发布流程，并非上游仓库的镜像。

本说明适用于当前仓库代码。具体版本的可用能力以对应提交、配置及部署记录为准；代码合入不代表目标环境已启用或完成验收。

## 目录

- [功能概览](#功能概览)
- [关键行为与配置边界](#关键行为与配置边界)
- [部署](#部署)
- [本地开发](#本地开发)
- [测试与发布](#测试与发布)
- [项目结构](#项目结构)
- [文档索引](#文档索引)
- [贡献与维护](#贡献与维护)
- [来源与许可](#来源与许可)

## 功能概览

| 模块 | 主要能力 |
| --- | --- |
| API 网关 | 多上游账号接入、模型映射、分组授权、同步与流式请求处理 |
| 路由与调度 | 账号优先级、并发控制、智能路由、渠道状态监控与账号性能监测 |
| 用户与凭据 | 用户管理、API Key 管理、权限限制、用量查询与审计 |
| 计费与订阅 | 余额计费、订阅额度、分组及用户倍率、自定义模型单价、上下文区间与分时定价 |
| 模型广场 | 模型筛选、能力信息、公开报价、折后报价及已配置的峰谷时段展示 |
| 支付与充值 | GM/EasyPay 接入、独立内置 BEpusdt 收款、充值赠金与订单管理 |
| 用户运营 | 签到、充值抽奖、优惠券、邀请奖励、站内公告与工单 |
| QQ 群运营 | 成员绑定、签到与抽奖接入、活动奖励、成员转账、公告及渠道通知 |
| 创作工作台 | AI 绘图、无限画布、共享内部凭据、按授权分组调用模型 |
| 安全与网络 | 请求 IP 审计及黑名单、低流请求保护、注册风控、Mihomo 配置与节点管理 |
| 界面与国际化 | 用户端与管理端、统一主题、中英文界面 |

模型协议、输出模态和计费单位并非全平台通用。实际可调用能力取决于上游接口、账号端点配置、模型映射及用户分组权限。

## 关键行为与配置边界

### 功能开关

可选功能由管理员显式配置。以下默认值适用于未配置状态，不覆盖已有明确设置。

| 功能 | 默认状态 | 生效条件 |
| --- | --- | --- |
| QQ 运营 | 关闭 | 启用机器人并完成相应凭据、群组及回调配置 |
| 群成员转账 | 关闭 | QQ 运营与转账开关同时开启；QQ 运营关闭时隐藏用户入口 |
| 站内抽奖 | 关闭 | 独立开启抽奖活动；不依赖 QQ 运营开关 |
| AI 绘图 | 关闭 | 开启工作台功能并配置可用模型与授权分组 |
| QQ 公告及模型变更发送 | 不默认发送 | 显式选择发送及目标群组，并满足推送授权条件 |

隐藏用户入口不替代后端权限校验。管理员配置入口保持可访问，便于启用、停用和维护功能。

### 支付与资产安全

内置 BEpusdt 在后端进程内运行，通过独立收银台 `/purchase/usdt` 提供收款，与 GM/EasyPay 接入并存。管理员需要配置收款钱包、链节点及汇率；“内置”不代表无需外部区块链 RPC。

部署和升级时应保留引擎数据、订单状态与扫描锁。多实例或蓝绿切换必须核对扫描器归属与订单恢复，不应假定多个实例可同时处理同一收款任务。支付通知需经过校验与幂等处理，不能以客户端跳转结果作为入账依据。

### 创作工作台

AI 绘图与无限画布共用用户专属的 `Infinite Canvas` 内部凭据，浏览器不接收完整密钥。进入工作台时刷新凭据及当前授权分组，模型列表依据分组可用能力加载；该机制不轮换普通用户 API Key。

无限画布通过同源接口访问本站网关，沿用用户权限、分组及计费规则。项目、素材与历史主要保存在当前浏览器，不能视为跨设备云备份。临时图片链接可能失效；历史原图已不可访问且无本地原件或备份时，无法仅凭缩略图恢复原文件。

视频接口同时面向外部 API 客户端开放，不限于画布使用。Seedance 与 MiniMax-H3 的端点、任务处理和调用示例见[视频 API 指南](frontend/src/components/help/video-api.zh.md)。

### 请求保护

低流保护依据配置的采样窗口、Token 阈值及请求次数识别异常行为，覆盖同步与流式请求。保护作用于请求处理，不通过禁用共享 API Key 影响其他合法调用。缺失用量、取消请求及上游错误不应直接等同于零 Token 滥用。

账号调度保留以下约定：优先级 `1` 最高，数值越小越优先；负并发值表示拒绝访问。详细约束见[分支契约](docs/AIVOZA_BRANCH_CONTRACT.md)。

## 部署

### 运行依赖

| 组件 | 用途 | 配置依据 |
| --- | --- | --- |
| 应用服务 | API 网关、业务接口与静态资源 | 已验证的应用镜像 |
| PostgreSQL | 业务数据与迁移记录 | 所选 Compose 文件及数据库配置 |
| Redis | 缓存、限流及运行时协调 | 所选 Compose 文件及 Redis 配置 |
| HTTPS 反向代理 | 公网访问与外部服务回调 | 站点域名及代理配置 |
| 可选外部服务 | 邮件、支付、QQ、模型上游及区块链节点 | 对应功能配置 |

环境变量模板见 [`deploy/.env.example`](deploy/.env.example)，完整配置示例见 [`deploy/config.example.yaml`](deploy/config.example.yaml)。不要将开发数据库、生产密钥或测试账号随应用文件分发。

### 新环境初始化

1. 准备 Docker、Docker Compose 及独立的持久化存储。
2. 从目标版本取得部署文件，并基于环境变量模板创建 `.env`。
3. 设置数据库凭据、`JWT_SECRET`、`TOTP_ENCRYPTION_KEY` 和管理员初始化信息，妥善保存密钥。
4. 显式设置 `SUB2API_IMAGE`，使用同一提交已通过 CI 与安全检查的镜像 digest。
5. 校验配置、拉取镜像并启动服务，确认健康状态、数据库迁移及登录流程。
6. 配置 HTTPS、邮件与所需业务模块，再执行目标环境验收。

以下命令仅适用于使用命名卷的**新环境**，执行前需完成 `.env` 配置：

```bash
cd deploy

# 将占位符替换为已验证的镜像 digest，并写入 .env：
# SUB2API_IMAGE=ghcr.io/aboutnb/aivoza-sub2api@sha256:<verified-digest>

docker compose --env-file .env -f docker-compose.yml config --quiet
docker compose --env-file .env -f docker-compose.yml pull
docker compose --env-file .env -f docker-compose.yml up -d
docker compose --env-file .env -f docker-compose.yml ps
docker compose --env-file .env -f docker-compose.yml logs --tail=100 sub2api
```

部分部署模板保留历史默认应用镜像，因此必须显式配置 `SUB2API_IMAGE`，不能依赖默认值。`docker-compose.local.yml` 用于有状态恢复，不应作为复制开发环境数据到新生产实例的依据。

### 升级与回滚

正式发布以 `main` 为源，部署 GitHub 构建且通过同提交检查的 `ghcr.io/aboutnb/aivoza-sub2api` 固定 digest，不使用 `latest`。

升级前备份 PostgreSQL、Redis 持久化数据、应用数据、Mihomo 状态及配置密钥。既有蓝绿环境使用候选启动、健康验证、流量切换和连接排空流程，不使用上述新环境命令直接覆盖服务。

验证完成后保留当前应用与上一版回滚应用，不删除数据卷、备份或无关服务。应用回滚不等于数据库回滚，必须先确认迁移兼容性。具体步骤见[发布检查清单](docs/AIVOZA_RELEASE_CHECKLIST.md)和[部署文档](deploy/README.md)。

## 本地开发

### 工具链

- **后端**：Go，版本以 [`backend/go.mod`](backend/go.mod) 为准。
- **主前端**：Vue、TypeScript、Vite；依赖与脚本以 [`frontend/package.json`](frontend/package.json) 为准。
- **创作子项目**：AI 绘图与无限画布分别维护依赖和构建流程，不与主前端共用一套安装命令。
- **数据服务**：可复用本地 Docker 中的 PostgreSQL 和 Redis，但必须使用正确的数据库、端口和凭据。

### 启动后端与主前端

先根据配置模板准备本地后端配置，设置独立数据目录，并确认不会连接生产数据库。在仓库根目录启动后端：

```bash
cd backend
export CONFIG_FILE=/absolute/path/to/local-config.yaml
go run ./cmd/server
```

另开终端，在仓库根目录启动主前端：

```bash
pnpm --dir frontend install --frozen-lockfile
pnpm --dir frontend dev
```

主前端默认使用端口 `3000`，代理后端 `http://localhost:8080`。自定义开发端口及代理目标时使用 `VITE_DEV_PORT`、`VITE_DEV_PROXY_TARGET`。以上流程启动主站，不自动启动或构建两个创作子项目。

创作子项目的集成边界分别见 [AI 绘图说明](image-studio/README.md)与[无限画布接入说明](infinite-canvas/README.aivoza.md)。安装依赖、修改代码前应阅读相应目录的 `AGENTS.md`。

## 测试与发布

在仓库根目录执行：

```bash
# 后端常规测试与静态检查
make test-backend

# 后端单元测试与数据库集成测试
make -C backend test-unit
make -C backend test-integration

# 主前端静态检查、类型检查及关键回归
make test-frontend

# 主前端完整测试集
pnpm --dir frontend test:run

# 定制行为契约检查
make check-aivoza-contract
```

数据库集成测试需要可用的测试依赖环境；不得将生产数据库作为测试目标。主前端检查不涵盖全部创作子项目，发布时还需分别执行其规定的测试与构建流程。

发布至少应完成：

1. 核对变更范围、迁移记录、兼容性和回滚方案。
2. 完成相关单元测试、集成测试、静态检查与依赖安全扫描。
3. 在干净提交上通过严格契约检查及 GitHub 工作流。
4. 部署固定 digest 至测试环境，完成登录、权限、计费及受影响业务的端到端验证。
5. 保存验收证据，再按发布流程更新正式环境。

模拟测试、编译成功与真实支付、上游计费或 QQ 收件验收不是等价结果。未执行的验证项必须单独记录，不能据此声明全部业务已验收。

## 项目结构

```text
backend/          Go 服务、API 网关、业务逻辑与数据库迁移
frontend/         Vue 用户端与管理后台
image-studio/     AI 绘图子项目
infinite-canvas/  无限画布子项目及本站接入
shared/           跨前端共享资源
deploy/           部署配置、环境模板与运维脚本
docs/             功能设计、维护契约、变更和验收记录
tools/            开发辅助、检查与维护工具
.github/          CI、安全检查与镜像发布配置
```

## 文档索引

| 文档 | 内容 |
| --- | --- |
| [部署文档](deploy/README.md) | 部署文件说明与环境操作流程 |
| [边缘安全配置](deploy/EDGE_SECURITY.md) | 反向代理、可信代理与入口防护 |
| [配置示例](deploy/config.example.yaml) | 服务配置字段 |
| [分支契约](docs/AIVOZA_BRANCH_CONTRACT.md) | 必须保留的业务语义与兼容约束 |
| [更新日志](docs/AIVOZA_CHANGELOG.md) | 定制变更及历史决策 |
| [发布检查清单](docs/AIVOZA_RELEASE_CHECKLIST.md) | 发布门禁、备份及回滚要求 |
| [社区支付与渠道保护](docs/COMMUNITY_PAYMENTS_CHANNEL_GUARD.md) | 相关模块的设计及接入说明 |
| [QQ 运营核查](docs/QQBOT_OPERATIONS_INTEGRATION_AUDIT.md) | 接入范围与验证记录 |
| [视频 API 指南](frontend/src/components/help/video-api.zh.md) | 视频任务的 API 调用方式 |
| [无限画布接入说明](infinite-canvas/README.aivoza.md) | 画布与本站的集成边界 |
| [数据库迁移说明](backend/migrations/README.md) | 迁移文件与执行约定 |

历史设计和验收记录可能包含已被后续变更取代的方案。查阅时应结合文档日期、更新日志及当前代码，不将历史示例直接作为生产配置。

## 贡献与维护

日常开发、上游集成和发布使用 `main`。隔离分支仅在明确需要时创建；合并上游前审阅差异，不以整树覆盖替代兼容性集成。

提交变更时应提供问题说明、影响范围、测试结果及必要文档。涉及鉴权、计费、支付、迁移或外部通知的修改，需要验证失败路径、重复请求及既有数据兼容性。不得修改已执行迁移的历史内容或校验和，也不得通过删除有效测试、伪造引用或忽略告警代替修复。

请勿在 Issue、日志、截图或提交中包含 API Key、数据库凭据、机器人密钥及用户敏感信息。仓库操作要求见 [`AGENTS.md`](AGENTS.md)。

## 来源与许可

Aivoza 基于 Sub2API 开发，保留上游及第三方组件的版权与许可声明。项目许可证为 [GNU LGPL v3.0](LICENSE)；子项目、内置引擎及第三方依赖的许可应同时遵守其各自声明。

上游版权声明：Copyright (c) 2026 Wesley Liddick。
