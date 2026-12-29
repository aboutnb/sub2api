# Aivoza

**自托管的多模型 API 网关与运营平台**

Aivoza 基于 [Sub2API](https://github.com/Wei-Shaw/sub2api) 开发。管理员在一处接入上游账号、分配模型权限并管理用量。开发者使用站点签发的 API 密钥调用模型，无需持有上游凭据。用户也可以直接在浏览器中使用 AI 绘图和无限画布。

[部署新实例](#部署新实例) · [首次调用](#首次调用) · [接口速查](#接口速查) · [本地开发](#本地开发) · [维护与升级](#维护与升级)

## 功能概览

| 模块 | 能力 |
| --- | --- |
| 模型接入 | OpenAI 兼容接口、Anthropic Messages、Gemini 原生接口，支持模型映射、同步与流式响应 |
| 路由与调度 | 分组授权、智能路由、账号优先级、并发限制、会话保持与故障切换 |
| 模型广场 | 按模型、平台、分组和倍率筛选，查看模型能力、计费单位与适用时段 |
| 用量与结算 | 余额与订阅额度、请求明细、缓存命中、首字延迟、输出速率和用量趋势 |
| 充值与订单 | 在线充值、充值赠金、订单查询与对账 |
| 创作工具 | AI 绘图、批量生图、无限画布，以及面向 API 客户端的视频任务 |
| 站点运营 | 签到、充值抽奖、兑换码、邀请返利、公告、工单及 QQ 群运营 |
| 运维与防护 | 渠道状态、账号性能监测、IP 审计、请求级低流保护与 Mihomo 代理管理 |

## 部署新实例

以下步骤适用于**全新安装**。标准 Compose 会启动 Aivoza、PostgreSQL、Redis 和 Mihomo，数据保存在 Docker 命名卷中。已有实例请参阅[维护与升级](#维护与升级)；已有开发数据库请参阅[本地开发](#本地开发)。

### 1. 准备配置

安装 Docker 和 Docker Compose V2。在仓库根目录执行：

```bash
cd deploy
cp -n .env.example .env
chmod 600 .env
```

编辑 `.env`，不要直接使用模板中的占位值。下列配置以同一台主机上的反向代理为例：

| 配置项 | 设置说明 |
| --- | --- |
| `SUB2API_IMAGE` | 仅使用已通过 CI 和安全检查的 GitHub 构建镜像：`ghcr.io/aboutnb/aivoza-sub2api@sha256:<摘要>`。必须将模板占位符替换为实际的 64 位小写十六进制摘要 |
| `BIND_HOST`、`SERVER_PORT` | 分别设为 `127.0.0.1`、`8080`，通过本机访问或由反向代理转发 |
| `POSTGRES_PASSWORD`、`REDIS_PASSWORD` | 为两个服务分别设置独立密码 |
| `ADMIN_EMAIL`、`ADMIN_PASSWORD` | 用于首次初始化管理员；修改这些值不会重置已有账号 |
| `JWT_SECRET`、`TOTP_ENCRYPTION_KEY` | 分别运行一次 `openssl rand -hex 32`，将两次结果填入对应字段并妥善备份 |

完整配置见[环境变量模板](deploy/.env.example)和[服务配置示例](deploy/config.example.yaml)。不要提交 `.env`、私钥或其他真实凭据。

### 2. 启动并检查服务

在 `deploy/` 目录执行。脚本只检查镜像引用和 Compose 配置，不验证远端构建结果。校验失败时先修正配置，不要继续启动。

```bash
bash docker-deploy.sh --check &&
  docker compose --env-file .env -f docker-compose.yml pull &&
  docker compose --env-file .env -f docker-compose.yml up -d --wait
docker compose --env-file .env -f docker-compose.yml ps
curl -fsS http://127.0.0.1:8080/health
```

标准 Compose 已启用自动初始化。健康检查成功后，在部署主机打开 [管理界面](http://127.0.0.1:8080)，使用初始化时设置的管理员账号登录。公网访问前请配置 HTTPS 和[反向代理](deploy/EDGE_SECURITY.md)。

如果服务未就绪，先检查 `docker compose -f docker-compose.yml ps` 中各容器的状态，再查看对应服务日志。不要为了重新初始化而删除数据卷。

## 首次调用

下面以支持 Chat Completions 的 OpenAI 兼容分组为例。已有站点密钥的开发者可以直接从查询模型开始。

1. **创建分组**：在「分组管理」创建分组，设置可用模型和访问权限。
2. **接入上游**：在「账号管理」添加上游账号，绑定到该分组并测试目标模型。需要模型映射时，在「渠道管理」核对对外模型名。
3. **签发密钥**：确认调用用户有该分组的权限及可用余额或订阅额度。在用户端「API 密钥」创建密钥并选择该分组。

将站点密钥放入当前终端的 `AIVOZA_API_KEY` 环境变量。以下示例使用本机地址；远程调用请替换为站点的 HTTPS 根地址，末尾不带 `/v1`。

```bash
export AIVOZA_URL=http://127.0.0.1:8080
curl -fsS "$AIVOZA_URL/v1/models" \
  -H "Authorization: Bearer ${AIVOZA_API_KEY:?请先设置站点密钥}"
```

从返回的 `data` 列表中选择支持对话的模型，将下方 `MODEL_ID` 替换为其 `id`。这一步会向上游发出实际请求，可能产生费用。

```bash
curl -fsS "$AIVOZA_URL/v1/chat/completions" \
  -H "Authorization: Bearer $AIVOZA_API_KEY" \
  -H 'Content-Type: application/json' \
  -d '{"model":"MODEL_ID","messages":[{"role":"user","content":"请只回复 OK"}],"stream":false}'
```

收到回复后，在「使用记录」核对模型、分组和用量。若能列出模型但无法调用，请检查账号是否可调度、当前分组是否支持该端点，以及用户额度是否可用。

## 接口速查

| 用途 | 请求路径 |
| --- | --- |
| 查询模型 | `GET /v1/models` |
| OpenAI 对话与响应 | `POST /v1/chat/completions`、`POST /v1/responses` |
| Anthropic 消息与计数 | `POST /v1/messages`、`POST /v1/messages/count_tokens` |
| Gemini 内容生成 | `POST /v1beta/models/{model}:generateContent` |
| 文本向量 | `POST /v1/embeddings` |
| 图片生成与编辑 | `POST /v1/images/generations`、`POST /v1/images/edits` |
| 视频任务 | `POST /v1/videos`、`POST /api/v3/contents/generations/tasks` |

接口可用性取决于分组、上游账号和模型能力。使用 OpenAI 兼容 SDK 时，通常将 Base URL 设为 `https://你的站点域名/v1`。视频任务的创建、查询和下载方式见 [Seedance 与 MiniMax-H3 指南](frontend/src/components/help/video-api.zh.md)。完整路由见[网关注册代码](backend/internal/server/routes/gateway.go)。

## 可选功能

- **在线充值**：管理员可按需启用支付方式。充值是否到账以订单状态和入账记录为准。
- **创作工作台**：AI 绘图与无限画布按用户授权分组加载模型，内部密钥由服务端管理。画布项目、素材和历史保存在当前浏览器，清理站点数据或更换设备前请先导出。
- **QQ 群运营**：配置机器人、事件回调与群组授权后，可接入站内签到和抽奖。公告和模型变更仅在选择推送时发送。

## 本地开发

后端使用 Go，版本以 [go.mod](backend/go.mod) 为准。主站使用 Vue、TypeScript 和 Vite，开发工具链与 [CI](.github/workflows/backend-ci.yml) 保持一致：Node.js 24、pnpm 9.15.9。以下命令均从仓库根目录开始。

**终端一：启动后端。** 确认开发用 PostgreSQL 和 Redis 的端口可从宿主机访问。标准 Compose 默认不向宿主机发布这两个端口。

- **已有环境**：直接使用原开发数据目录，不要重复初始化。
- **全新环境**：准备一个可写的空目录，将 `DATA_DIR` 设为该目录的绝对路径，运行 `go -C backend run ./cmd/server -setup`。按提示完成配置后，再用同一目录启动服务。

将下方路径替换为包含 `config.yaml` 的数据目录：

```bash
export DATA_DIR=/absolute/path/to/dev-data
export CONFIG_FILE="$DATA_DIR/config.yaml"
if test -r "$CONFIG_FILE"; then
  go -C backend run ./cmd/server
else
  printf '无法读取配置：%s\n' "$CONFIG_FILE" >&2
fi
```

如果已有数据库却出现安装向导，请先停止初始化，检查 `DATA_DIR` 和配置路径。启动程序通过数据目录中的 `config.yaml` 或 `.installed` 判断是否已安装，单独指定 `CONFIG_FILE` 不会改变这一步。

**终端二：启动主站。**

```bash
pnpm --dir frontend install --frozen-lockfile
pnpm --dir frontend dev
```

打开 [主站开发地址](http://localhost:3000)。`VITE_DEV_PORT` 控制前端端口，`VITE_DEV_PROXY_TARGET` 指向后端，默认为 `http://localhost:8080`。健康检查直接请求后端的 `/health`。

### 创作工作台（可选）

主站不会自动启动工作台。按需为每个工作台另开终端，启动后从主站登录访问，不要直接打开子项目端口。

**[AI 绘图](image-studio/INTEGRATION.md)** 使用 npm，主站将 `/image-studio-app/` 转发到端口 `5174`。

```bash
npm --prefix image-studio ci --ignore-scripts
npm --prefix image-studio run dev -- --host 127.0.0.1 --port 5174 --strictPort
```

**[无限画布](infinite-canvas/README.aivoza.md)** 使用端口 `5175`，避免与主站的 `3000` 冲突。通过 `npx` 调用画布所需的 pnpm 12.6.0，无需替换主站的 pnpm。

```bash
cd infinite-canvas
npx pnpm@12.6.0 install --frozen-lockfile --filter @infinite-canvas/web...
npx pnpm@12.6.0 --filter @infinite-canvas/web exec vite --host 127.0.0.1 --port 5175 --strictPort
```

构建时先构建主站，再构建两个工作台，避免主站清空共享输出目录。

### 常用检查

| 命令 | 范围 |
| --- | --- |
| `make -C backend test-unit` | 后端单元测试 |
| `make -C backend test-integration` | 后端集成测试，需准备 Docker 等测试依赖 |
| `make test-frontend` | 主站静态检查、类型检查与关键回归 |
| `pnpm --dir frontend test:run` | 主站完整测试集 |
| `make check-aivoza-contract` | 本站行为、提交台账与迁移契约 |

## 维护与升级

升级前备份 PostgreSQL、Redis 持久化数据、应用数据、Mihomo 状态、环境配置及加密密钥。使用与目标提交对应的固定镜像摘要，先验证迁移兼容性，再切换流量。保留上一版可回滚的应用和配置；回退应用镜像不会撤销数据库迁移。

不要改写已执行的迁移文件或校验和。详见[部署说明](deploy/README.md)、[迁移约定](backend/migrations/README.md)和[文档索引](docs/README.md)。

## 来源与许可

Aivoza 基于 Sub2API 开发，采用 [GNU LGPL v3.0](LICENSE)。上游版权声明：Copyright (c) 2026 Wesley Liddick。

子项目及第三方组件保留各自的许可证和版权声明，详见[第三方声明](THIRD_PARTY_NOTICES.md)及各子项目目录。
