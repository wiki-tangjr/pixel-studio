# 生图网站 V1

生图网站 V1 包含用户端、代理商后台和管理员后台。前端使用 Nuxt 4，后端使用 Go + Gin。本仓库当前支持本地 JSON 开发模式，也提供 Postgres、Docker 和预生产验收脚本。

## 本地启动

启动基础服务：

```bash
docker compose -f deploy/docker-compose.dev.yml up -d
```

启动后端：

```bash
cd server
cp .env.example .env
go mod tidy
bash scripts/dev-api.sh
```

启动前端：

```bash
cd web
cp .env.example .env
pnpm install
pnpm dev
```

访问地址：

- 前端：http://127.0.0.1:3000
- 后端健康检查：http://127.0.0.1:8081/api/health
- MinIO 控制台：http://127.0.0.1:9001

本地登录：

- 普通用户：任意非管理员邮箱或手机号 + 任意密码
- 管理员：`admin@example.com` + 任意密码，或 `13800000000` + 任意密码

## 生产化配置

环境变量示例：

- 根目录 [.env.example](/Users/tangjr/Desktop/生图网站/.env.example)
- 后端 [server/.env.example](/Users/tangjr/Desktop/生图网站/server/.env.example)
- 前端 [web/.env.example](/Users/tangjr/Desktop/生图网站/web/.env.example)

关键开关：

- `APP_ENV=development|staging|production`
- `APP_STORAGE_DRIVER=json|postgres`
- `APP_CORS_ALLOWED_ORIGINS`
- `JWT_SECRET`
- `APP_CONFIG_ENCRYPTION_KEY`
- `AUTH_LOCAL_DEV_ENABLED`
- `PAYMENT_SANDBOX_ENABLED`
- `MODEL_SERVICE_ENABLED`
- `APP_UPLOAD_DIR`、`APP_BACKUP_DIR`、`APP_RUNTIME_STATE_FILE`

生产环境必须使用强 `JWT_SECRET` 和 `APP_CONFIG_ENCRYPTION_KEY`、关闭本地模拟登录、关闭支付沙箱、使用 Postgres，并设置明确 CORS 域名。

## 后台配置中心

管理员登录后访问 `/admin/config-center`。这里可以配置站点信息、登录方式、生图模型、支付渠道、充值套餐、代理规则、存储参数、风控规则、通知和外部服务。支付密钥、模型密钥、SMTP 密码、短信密钥、对象存储密钥、错误追踪 DSN 和统计 Token 会后端加密保存，前端只显示脱敏值，修改会写入系统日志。

配置中心支持“保存草稿、发布配置、版本历史、一键回滚、导出快照、配置审计”。发布后的配置会立即影响前台首页、登录/注册接口、充值套餐和支付渠道、生图规格和张数、上传大小和类型、代理申请开关、敏感词/IP/频率风控。生产模式下配置版本、草稿、发布记录和审计日志使用 Postgres 表；本地开发仍可使用 JSON 生命周期文件。

小白运营入口：

- `/admin/onboarding`：初始化向导，按站点、登录、套餐、支付、模型、代理、存储、风控和管理员安全逐项检查。
- `/admin/launch-readiness`：上线体检，展示必修/建议/已就绪项，并显示数据持久化体检；可执行支付、模型、对象存储预检。预检只检查配置和沙箱状态，不真实扣款、不调用真实生产模型。
- `/admin/external-services`：外部服务联调，支持支付测试、沙箱下单、模拟回调、模型路由探测、对象存储测试写入/删除、SMTP/短信占位测试、错误追踪和统计配置检查。每个服务都有“接入清单”和“沙箱参数”，会标出缺少字段、填写入口、服务器变量和敏感密钥状态；所有结果写入审计日志，敏感字段不返回前端。
- `/admin/uat`：UAT 验收面板，一键创建测试订单、测试任务和测试作品，检查订单/积分/任务/模型/存储/通知/审计一致性，展示交付清单、交接指南、操作手册、证据矩阵、沙箱参数和待提供参数，支持修复可补齐账务流水、导出 TXT 报告、导出机器可读 JSON 验收报告、下载完整验收包和二次确认清理测试数据。验收包会包含交付清单、交接指南、操作手册、证据矩阵、沙箱参数矩阵、真实沙箱待提供清单、外部服务诊断快照和接入清单，方便确认支付、模型、存储、通知和监控的最近联调结果。

仍必须保留在服务器环境变量中的底层配置：

- `APP_ENV`、`APP_PORT`
- `JWT_SECRET`
- `APP_CONFIG_ENCRYPTION_KEY`
- `APP_STORAGE_DRIVER`
- `DATABASE_URL` 或 `DB_*`
- 生产环境强制安全开关

## Docker 预生产

先准备环境变量：

```bash
ENV_FILE=.env.preprod bash deploy/preprod.sh init-env
```

脚本会生成强随机 `JWT_SECRET`、`APP_CONFIG_ENCRYPTION_KEY`、`DB_PASSWORD`、`MINIO_ROOT_PASSWORD` 和 `S3_SECRET_KEY`，并把文件权限设为 `600`。如果文件已存在，脚本会拒绝覆盖，需要显式设置 `INIT_ENV_OVERWRITE=YES`。

然后编辑 `.env.preprod` 中的域名和 API 地址后启动：

```bash
docker compose --env-file .env.preprod -f deploy/docker-compose.preprod.yml up -d --build
```

部署前预检：

```bash
ENV_FILE=.env.preprod bash deploy/preprod.sh doctor
```

`doctor` 会检查真实 `.env.preprod` 的文件权限、强密钥、数据库密码、MinIO/S3 沙箱密钥、CORS、沙箱开关、Postgres 迁移、Compose、备份/恢复命令，并自动演练一次 `init-env`。如果域名仍是 `localhost`，会作为提醒项提示，方便先跑本地预检再上服务器。需要交付留档时运行：

```bash
ENV_FILE=.env.preprod bash deploy/preprod.sh doctor-report
```

该命令会把预生产体检结果写入 `output/preprod-doctor-report-*.json` 并生成 `.manifest.json`，后台归档校验和 UAT 面板会统计这份体检报告。

如果当前电脑没有 Docker，只做静态预检：

```bash
ENV_FILE=.env.preprod.example DOCTOR_ALLOW_NO_DOCKER=true bash scripts/preprod-doctor.sh
```

服务启动后检查数据库迁移是否齐全：

```bash
ENV_FILE=.env.preprod bash deploy/preprod.sh migrate-check
```

该命令连接预生产 Postgres，只检查表、索引、约束和关键字段，不写业务数据。报告会写入 `output/preprod-migration-check-*.json`，并生成 `.manifest.json`，方便随 UAT 验收包一起归档。没有 Docker/Postgres 的开发机可以先运行 `bash deploy/preprod.sh migrate-check-static` 生成静态 SQL 体检报告；它只证明迁移文件覆盖完整，服务器 UAT 前仍要运行 live `migrate-check`。

已有数据库需要补执行迁移时运行 `ENV_FILE=.env.preprod bash deploy/preprod.sh migrate`。脚本会先创建数据库安全备份并打印 `restore-db` 恢复命令；只有明确设置 `MIGRATE_SKIP_PRE_BACKUP=1` 才会跳过备份，不建议 UAT 使用。

预生产 compose 会启动：

- `web`: Nuxt 生产构建，默认 `3000`
- `api`: Go API，默认 `8081`
- `postgres`: 数据持久化
- `redis`: 预留缓存/队列
- `mailpit`: 邮件沙箱，SMTP `1025`、收件箱 `8025`
- `minio`: S3 兼容对象存储沙箱，默认 API `9000`、控制台 `9001`
- `minio-init`: 自动创建 `image-site-sandbox` 测试桶

## 数据持久化

本地默认 `APP_STORAGE_DRIVER=json`，状态写入 `server/data/*.json`，适合开发和视觉验收。

测试/预生产建议切到 `APP_STORAGE_DRIVER=postgres`。当前 Postgres 已覆盖会话、消息和任务运行表，初始化脚本位于 [server/migrations/001_app_runtime.sql](/Users/tangjr/Desktop/生图网站/server/migrations/001_app_runtime.sql)。业务投影表位于 [server/migrations/002_v1_business_core.sql](/Users/tangjr/Desktop/生图网站/server/migrations/002_v1_business_core.sql)，UAT/预生产增强迁移位于 [server/migrations/003_uat_preprod.sql](/Users/tangjr/Desktop/生图网站/server/migrations/003_uat_preprod.sql)，状态机保护约束位于 [server/migrations/004_preprod_state_guards.sql](/Users/tangjr/Desktop/生图网站/server/migrations/004_preprod_state_guards.sql)。完整业务表草案在 [sql/001_schema_draft.sql](/Users/tangjr/Desktop/生图网站/sql/001_schema_draft.sql)。

`APP_ENV=staging/preprod/production` 这类 release 环境会在后端启动时强制要求 `APP_STORAGE_DRIVER=postgres`，防止预生产误把订单、任务、积分和 UAT 数据写入本地 JSON。

在 Postgres 模式下，配置中心写入 `app_site_config_active`、`app_site_config_drafts`、`app_site_config_versions`、`app_site_config_audit_logs`。任务写入 `app_tasks`，UAT 演练归档写入 `app_uat_runs`，用户、钱包、订单、代理、密钥、作品衍生、角色和日志会保留在 `app_runtime_documents` JSONB 文档，同时同步投影到 `app_users`、`app_wallets`、`app_recharge_orders`、`app_wallet_transactions`、`app_payment_callbacks`、`app_external_service_tests`、`app_model_calls`、`app_notifications`、`app_operation_logs` 等规范化表，方便 UAT 对账、导出和后续拆正式仓储。支付回调表带有 `signature_verified` JSONB 索引，后台持久化体检会直接展示验签证据是否已形成。

部署服务器上可以用 `ENV_FILE=.env.preprod bash deploy/preprod.sh migrate-check` 留存 live 迁移体检报告。它会验证核心表、UAT 表、订单/任务/回调/模型/通知/UAT 状态约束、任务/回调/外部服务/UAT 索引和关键 JSONB 字段。开发机无 Postgres 时可先跑 `bash deploy/preprod.sh migrate-check-static`，但正式归档可用 `ARTIFACT_CHECK_REQUIRE_LIVE_MIGRATION=true` 强制要求 live 报告。

恢复演练不需要真的写数据库，可先校验备份包可读性：

```bash
RESTORE_DRILL_CONFIRM=YES ENV_FILE=.env.preprod bash deploy/preprod.sh restore-drill backups/postgres-YYYYmmdd-HHMMSS.sql.gz
```

如果是后台 `/admin/backups` 创建的运行快照，也可以做只读演练：

```bash
RESTORE_DRILL_CONFIRM=YES ENV_FILE=.env.preprod bash deploy/preprod.sh restore-drill-backup server/data/backups/backup-YYYYmmdd-HHMMSS.json
```

两种演练都会写入 `output/preprod-restore-drill-*.json`，同时生成 `.manifest.json`，并进入后台归档校验和 UAT 面板统计。真正数据库恢复仍使用 `RESTORE_CONFIRM=YES ... restore-db`。

## 自动化验收

运行：

```bash
bash scripts/verify-v1.sh
```

如果本机已经跑着旧服务，需要强制用当前代码重启并在脚本结束后保留服务：

```bash
VERIFY_FORCE_RESTART=true VERIFY_KEEP_SERVICES=true bash scripts/verify-v1.sh
```

脚本会检查：

- `pnpm build`
- `go test ./...`
- 后端启动或健康检查
- 前端生产预览或页面 HTTP 200
- 关键 API 200
- 初始化向导和上线体检 API 200
- 外部服务联调 API、支付沙箱下单、HMAC 验签模拟回调、无效签名拦截、重复回调幂等和关闭订单回调拦截
- UAT 面板、UAT 一键演练、一致性检查、账务修复、报告导出和测试数据清理 API 200
- 普通用户 token 访问管理员接口必须 403
- 无效 token 访问管理员接口必须 401

上线前本地等价 CI：

```bash
bash scripts/ci-local.sh
```

这会串起前端 build、后端测试、Docker/Compose 检查、自动化验收和 Playwright 冒烟。当前机器没有 Docker 时，可只跑非 Docker 部分：

```bash
SKIP_DOCKER=true bash scripts/ci-local.sh
```

`ci-local.sh` 会先运行 `scripts/preprod-doctor.sh`，检查预生产环境变量、迁移、Compose 服务、备份/恢复脚本和 UAT 必备表。每次运行都会生成 `output/ci-local-report-*.json` 和 `.manifest.json`，记录前端 build、后端测试、Docker/Compose、API 验收和 Playwright 冒烟结果，方便交付留档。

本地自动化为了避免 Playwright 密集请求误触发风控，会在 `development` 环境启动 API 时临时设置 `APP_E2E_RATE_LIMIT_BYPASS=true`。该开关只在本地/测试进程生效；`scripts/preprod-doctor.sh` 会检查预生产环境不能开启，后端在 release 环境也会拒绝启动。

验收脚本会把最新结构化 UAT 报告保存到：

```bash
output/uat-acceptance-latest.json
output/uat-acceptance-bundle-latest.json
```

验收包包含上线体检、UAT 清单、数据持久化体检、外部服务诊断、沙箱参数矩阵、真实沙箱待提供清单、交付清单、交接指南、操作手册、证据矩阵、短版 TXT 报告、阻断项、提醒项、下一步动作和安全保护说明，可作为测试/预生产交付记录归档。操作手册会列出初始化、部署迁移、沙箱联调、备份恢复、回滚和 UAT 验收命令，证据矩阵会把预生产环境、沙箱服务、核心链路、备份恢复和 UAT 交付资料逐项对应到后台页面、API、命令和归档文件；沙箱参数矩阵会列出支付、模型、存储、SMTP、短信、错误追踪和统计分析要准备的字段、填写入口、服务器环境变量和敏感项；待提供清单会把缺失字段分成后台配置和服务器 `.env.preprod`，并说明没有真实密钥时的本地兜底演练方式。

预生产服务启动后，也可以直接从服务器抓取验收包：

```bash
ENV_FILE=.env.preprod ADMIN_TOKEN=<admin-token> bash deploy/preprod.sh uat-bundle
```

真实沙箱密钥到位前，可以先导出一份不含密钥值的待提供清单。它只记录字段名、填写入口、是否必填、是否敏感和安全录入流程：

```bash
ENV_FILE=.env.preprod ADMIN_TOKEN=<admin-token> bash deploy/preprod.sh sandbox-handoff
```

输出位于 `output/sandbox-handoff-check-*.json`。小白管理员准备参数时可以参考 [docs/23-真实沙箱参数安全录入清单.md](/Users/tangjr/Desktop/生图网站/docs/23-真实沙箱参数安全录入清单.md)。真实密钥不要发到聊天里，不要写进代码或仓库文档；服务器级配置只放 `.env.preprod`，业务密钥进后台配置中心并由后端加密保存。

交付给小白管理员 UAT 前，建议在服务器上跑一次预生产 smoke。它会检查 API 健康、首页、登录/注册、工作台、充值页、上线体检、外部服务联调页、管理员体检 API、外部服务接入清单、核心业务面板、归档校验 API、验收包 API，并验证普通用户 token 不能下载验收包：

```bash
ENV_FILE=.env.preprod ADMIN_TOKEN=<admin-token> USER_TOKEN=<user-token> bash deploy/preprod.sh uat-smoke
```

报告会写入 `output/preprod-uat-smoke-*.json`，并生成 `.manifest.json`。报告会记录验收包文件数量、交接指南状态和下一步动作；`pass=true` 代表访问和权限边界通过，`acceptance_ready=false` 时按 `operator_handoff.next_action` 继续处理阻断项。

交付归档前，可校验验收包、预生产体检报告、Postgres 迁移报告、恢复演练报告、smoke 报告、CI 报告和备份 manifest 是否完整：

```bash
ENV_FILE=.env.preprod bash deploy/preprod.sh verify-artifacts
```

该命令只读取 `output/`、`backups/` 和本地后台备份目录 `server/data/backups/`，会校验 manifest、文件大小、SHA-256、验收包十三类文件、预生产体检报告、Postgres 迁移报告、恢复演练报告、交接指南、操作手册、证据矩阵、沙箱参数矩阵、真实沙箱待提供清单、最近 smoke 报告和 `ci-local` 报告，不连接数据库，也不调用外部服务。正式 UAT 前建议先运行 `doctor-report`、`migrate-check`、`backup-all`、`restore-drill` 或 `restore-drill-backup`、`uat-smoke`、`ci-local.sh`，再运行 `verify-artifacts`。

小白管理员也可以在后台 `/admin/backups` 点击“校验归档”。后台会基于当前 UAT 验收包和服务器可读的 `APP_ARTIFACT_DIR`、`APP_ARTIFACT_BACKUP_DIR` 目录展示通过、提醒和失败项，并在 `/admin/uat` 的归档校验卡片中显示体检、迁移、恢复演练、smoke 和 CI 报告数量；接口为 `/api/admin/artifacts/verification`，仅管理员可访问，不会连接外部支付或生产模型。

浏览器冒烟单独运行：

```bash
bash scripts/e2e-smoke.sh
```

预生产运维入口：

```bash
ENV_FILE=.env.preprod bash deploy/preprod.sh up
ENV_FILE=.env.preprod bash deploy/preprod.sh doctor
ENV_FILE=.env.preprod bash deploy/preprod.sh doctor-report
ENV_FILE=.env.preprod bash deploy/preprod.sh migrate-check
ENV_FILE=.env.preprod ADMIN_TOKEN=<admin-token> bash deploy/preprod.sh uat-bundle
ENV_FILE=.env.preprod ADMIN_TOKEN=<admin-token> USER_TOKEN=<user-token> bash deploy/preprod.sh uat-smoke
ENV_FILE=.env.preprod bash deploy/preprod.sh backup-all
ENV_FILE=.env.preprod bash deploy/preprod.sh verify-artifacts
ENV_FILE=.env.preprod bash deploy/preprod.sh logs api
```

更完整的部署、回滚、备份和排障步骤见 [docs/22-上线前运维手册.md](/Users/tangjr/Desktop/生图网站/docs/22-上线前运维手册.md)。

## 当前外部服务状态

默认不调用真实支付、不真实扣款、不调用真实生产模型服务、不发送商业短信。支付沙箱只在 `PAYMENT_SANDBOX_ENABLED=true` 且后台支付沙箱开启时可模拟入账；后台模拟回调会生成并校验 HMAC-SHA256 签名，公开回调入口必须携带有效签名才允许入账。管理员可在 `/admin/external-services` 做沙箱联调和状态诊断；页面会用“接入清单”和“沙箱参数”提示应用 ID、商户号、密钥、Endpoint、Bucket、SMTP、DSN、统计 Token 等是否已补齐，以及这些字段应在后台配置还是服务器环境变量配置。对象存储会写入并删除一个 `image-site-sandbox/` 测试文件，不使用真实用户文件；SMTP 沙箱会把测试邮件投递到 Mailpit 收件箱，不发送到真实用户邮箱。真实支付、真实模型、对象存储、SMTP、短信、错误追踪和统计分析的正式接入，需要先在后台配置密钥并单独确认生产开关。

订单状态机已做保护：沙箱回调只允许待支付订单入账，重复回调保持幂等，已关闭、已退款或异常状态不能被回调强行改为已支付。
