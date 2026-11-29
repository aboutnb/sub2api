# Aivoza

Aivoza 是基于 Sub2API 持续维护的 AI API 网关与运营管理平台，提供多上游接入、账号调度、额度计费和用户管理。本仓库包含 Aivoza 的定制功能与部署流程，不是上游项目的镜像副本。

## 核心功能

- 多模型 API 接入，统一管理上游账号、分组、渠道和 API Key。
- 账号优先级、并发控制、智能路由和渠道监控。
- 用户余额、订阅、用量统计与费用管理。
- 在线充值、GM/EasyPay 支付、充值赠金和每日签到。
- 图片工作台、站内工单、管理员邮件广播及注册风控。
- Aivoza 定制界面与中英文国际化。

功能边界与兼容约定见 [分支契约](docs/FLOWAI_BRANCH_CONTRACT.md)，变更记录见 [更新日志](docs/FLOWAI_CHANGELOG.md)。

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
