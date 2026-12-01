# Pixel Studio | AI 图片创作平台

Pixel Studio 是一个面向 AI 图片创作场景的全栈 Web 应用，包含用户端、代理商工作台与管理员后台。项目采用 Nuxt 4 和 Go 构建，覆盖生成任务、模型配置、订单与积分、站点运营和预生产验收流程。

## 功能概览

- **图片生成工作流**：管理生成任务、作品与媒体资源，并支持任务状态查询和重试。
- **多角色工作台**：提供用户、代理商和管理员使用的业务界面。
- **运营配置中心**：集中管理站点、模型、套餐、支付、代理规则、存储及风控配置。
- **任务与权限边界**：任务查询和操作按当前用户归属校验，并通过回归测试覆盖越权访问。
- **沙箱联调**：提供支付回调、模型路由、对象存储、邮件等测试流程；默认配置用于本地或沙箱环境。
- **交付与验收工具**：包含预生产检查、数据库迁移检查、UAT、备份恢复演练和自动化验收脚本。

## 技术栈

| 层级 | 技术 |
| --- | --- |
| Web | Nuxt 4、Vue、TypeScript |
| API | Go、Gin |
| 数据 | 本地 JSON 开发存储、PostgreSQL |
| 基础设施 | Docker Compose、Redis、MinIO |
| 验证 | Go tests、前端构建、API 与 Playwright smoke checks |

## 项目结构

```text
.
├── web/          # Nuxt 前端
├── server/       # Go API、业务逻辑、迁移与测试
├── deploy/       # Docker Compose 与预生产运维脚本
├── scripts/      # 本地开发、CI 与验收脚本
├── docs/         # 架构、部署、运维及交付文档
└── sql/          # 数据库设计草案
```

## 本地开发

### 环境要求

- Go（版本要求见 `server/go.mod`）
- Node.js 与 pnpm
- Docker Compose（用于本地 Postgres、Redis 与 MinIO）

### 启动基础服务

```bash
docker compose -f deploy/docker-compose.dev.yml up -d
```

### 启动 API

```bash
cd server
cp .env.example .env
go mod tidy
bash scripts/dev-api.sh
```

### 启动 Web

```bash
cd web
cp .env.example .env
pnpm install
pnpm dev
```

默认本地地址：Web `http://127.0.0.1:3000`，API 健康检查 `http://127.0.0.1:8081/api/health`。本地和沙箱配置不应复用于生产环境。

## 配置与环境

配置示例位于根目录、`server/` 和 `web/` 下的 `.env.example` 文件。生产或预生产环境需要设置强随机 `JWT_SECRET` 与 `APP_CONFIG_ENCRYPTION_KEY`、明确 CORS 域名、使用 PostgreSQL，并关闭本地模拟登录和支付沙箱。真实支付、模型、短信、邮件及对象存储凭证应通过环境变量或后台密钥配置提供，不要提交到 Git。

## 验证

运行基础项目验收：

```bash
bash scripts/verify-v1.sh
```

运行本地 CI 流程：

```bash
bash scripts/ci-local.sh
```

在没有 Docker 的开发环境中，可按脚本说明使用 `SKIP_DOCKER=true` 跳过 Docker 检查。预生产运行方式和验收报告说明见 `deploy/` 与 `docs/`。

## AI 辅助开发

项目采用 AI 协作开发，并通过自动化测试、构建检查与验收脚本验证关键功能。提交历史记录了从需求拆解、实现到回归验证的迭代过程。

## 许可

当前分支未包含独立的 `LICENSE` 文件。公开仓库不等于授予代码再分发或商用许可；如需开放使用，请先确认代码、字体、图片及其他资源的权利并补充明确许可。
