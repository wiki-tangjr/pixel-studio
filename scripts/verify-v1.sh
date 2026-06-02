#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
WEB_DIR="$ROOT_DIR/web"
SERVER_DIR="$ROOT_DIR/server"
OUTPUT_DIR="${OUTPUT_DIR:-$ROOT_DIR/output}"
ENV_FILE_INPUT="${ENV_FILE:-$ROOT_DIR/.env.preprod.example}"
if [[ "$ENV_FILE_INPUT" != /* ]]; then
  ENV_FILE="$ROOT_DIR/$ENV_FILE_INPUT"
else
  ENV_FILE="$ENV_FILE_INPUT"
fi
export ENV_FILE

API_BASE="${API_BASE:-http://127.0.0.1:8081}"
WEB_BASE="${WEB_BASE:-http://127.0.0.1:3000}"
APP_PORT="${APP_PORT:-8081}"
WEB_PORT="${WEB_PORT:-3000}"
DEV_ADMIN_ACCESS_TOKEN="${DEV_ADMIN_ACCESS_TOKEN:-dev-access-token}"
DEV_USER_ACCESS_TOKEN="${DEV_USER_ACCESS_TOKEN:-dev-user-token}"
VERIFY_FORCE_RESTART="${VERIFY_FORCE_RESTART:-false}"
VERIFY_KEEP_SERVICES="${VERIFY_KEEP_SERVICES:-false}"
VERIFY_RESTART_WEB_AFTER_BUILD="${VERIFY_RESTART_WEB_AFTER_BUILD:-true}"
export NO_PROXY="127.0.0.1,localhost,::1${NO_PROXY:+,$NO_PROXY}"
export no_proxy="$NO_PROXY"

api_pid=""
web_pid=""

cleanup() {
  if [[ "$VERIFY_KEEP_SERVICES" == "true" || "$VERIFY_KEEP_SERVICES" == "1" ]]; then
    return
  fi
  if [[ -n "$api_pid" ]]; then
    kill "$api_pid" >/dev/null 2>&1 || true
  fi
  if [[ -n "$web_pid" ]]; then
    kill "$web_pid" >/dev/null 2>&1 || true
  fi
}
trap cleanup EXIT

log() {
  printf "\n[verify] %s\n" "$1"
}

local_curl() {
  curl --noproxy "*" "$@"
}

write_json_manifest() {
  local file="$1"
  local kind="$2"
  if [[ ! -f "$file" ]]; then
    return 0
  fi
  node -e 'const fs=require("fs"); const path=require("path"); const crypto=require("crypto"); const file=process.argv[1]; const kind=process.argv[2] || "artifact"; const body=fs.readFileSync(file); const manifest={kind,project:"image-site",env_file:process.env.ENV_FILE || ".env.preprod.example",file:path.basename(file),size_bytes:body.length,sha256:crypto.createHash("sha256").update(body).digest("hex"),created_at:new Date().toISOString()}; fs.writeFileSync(`${file}.manifest.json`, `${JSON.stringify(manifest,null,2)}\n`);' "$file" "$kind"
}

wait_for_http() {
  local url="$1"
  local name="$2"
  local attempts="${3:-40}"
  for _ in $(seq 1 "$attempts"); do
    if local_curl -fsS "$url" >/dev/null 2>&1; then
      printf "[ok] %s %s\n" "$name" "$url"
      return 0
    fi
    sleep 1
  done
  printf "[fail] %s %s\n" "$name" "$url" >&2
  return 1
}

expect_status() {
  local expected="$1"
  local url="$2"
  local name="$3"
  shift 3
  local status
  status="$(local_curl -sS -o /tmp/image-site-verify-response.txt -w "%{http_code}" "$@" "$url")"
  if [[ "$status" != "$expected" ]]; then
    printf "[fail] %s expected %s got %s\n" "$name" "$expected" "$status" >&2
    cat /tmp/image-site-verify-response.txt >&2 || true
    return 1
  fi
  printf "[ok] %s %s\n" "$name" "$status"
}

port_is_open() {
  local port="$1"
  lsof -tiTCP:"$port" -sTCP:LISTEN >/dev/null 2>&1
}

stop_port() {
  local port="$1"
  local name="$2"
  local pids
  pids="$(lsof -tiTCP:"$port" -sTCP:LISTEN 2>/dev/null || true)"
  if [[ -n "$pids" ]]; then
    printf "[verify] stop existing %s on port %s\n" "$name" "$port"
    kill $pids >/dev/null 2>&1 || true
    sleep 1
  fi
}

stop_port_if_forced() {
  local port="$1"
  local name="$2"
  if [[ "$VERIFY_FORCE_RESTART" != "true" && "$VERIFY_FORCE_RESTART" != "1" ]]; then
    return
  fi
  stop_port "$port" "$name"
}

start_kept_api() {
  cd "$SERVER_DIR"
  if command -v tmux >/dev/null 2>&1; then
    tmux kill-session -t image-site-api >/dev/null 2>&1 || true
    local dir_q app_env_q app_port_q cors_q auth_q payment_q model_q rate_q
    dir_q="$(printf "%q" "$SERVER_DIR")"
    app_env_q="$(printf "%q" "${APP_ENV:-development}")"
    app_port_q="$(printf "%q" "$APP_PORT")"
    cors_q="$(printf "%q" "${APP_CORS_ALLOWED_ORIGINS:-http://127.0.0.1:3000,http://localhost:3000}")"
    auth_q="$(printf "%q" "${AUTH_LOCAL_DEV_ENABLED:-true}")"
    payment_q="$(printf "%q" "${PAYMENT_SANDBOX_ENABLED:-true}")"
    model_q="$(printf "%q" "${MODEL_SERVICE_ENABLED:-false}")"
    rate_q="$(printf "%q" "${APP_E2E_RATE_LIMIT_BYPASS:-true}")"
    tmux new-session -d -s image-site-api "cd $dir_q && APP_ENV=$app_env_q APP_PORT=$app_port_q APP_CORS_ALLOWED_ORIGINS=$cors_q AUTH_LOCAL_DEV_ENABLED=$auth_q PAYMENT_SANDBOX_ENABLED=$payment_q MODEL_SERVICE_ENABLED=$model_q APP_E2E_RATE_LIMIT_BYPASS=$rate_q go run ./cmd/api > /tmp/image-site-api.log 2>&1"
    return
  fi
  nohup env \
    APP_ENV="${APP_ENV:-development}" \
    APP_PORT="$APP_PORT" \
    APP_CORS_ALLOWED_ORIGINS="${APP_CORS_ALLOWED_ORIGINS:-http://127.0.0.1:3000,http://localhost:3000}" \
    AUTH_LOCAL_DEV_ENABLED="${AUTH_LOCAL_DEV_ENABLED:-true}" \
    PAYMENT_SANDBOX_ENABLED="${PAYMENT_SANDBOX_ENABLED:-true}" \
    MODEL_SERVICE_ENABLED="${MODEL_SERVICE_ENABLED:-false}" \
    APP_E2E_RATE_LIMIT_BYPASS="${APP_E2E_RATE_LIMIT_BYPASS:-true}" \
    go run ./cmd/api > /tmp/image-site-api.log 2>&1 &
  api_pid="$!"
  disown "$api_pid" 2>/dev/null || true
  api_pid=""
}

start_kept_web() {
  cd "$WEB_DIR"
  if command -v tmux >/dev/null 2>&1; then
    tmux kill-session -t image-site-web >/dev/null 2>&1 || true
    local dir_q host_q port_q api_q
    dir_q="$(printf "%q" "$WEB_DIR")"
    host_q="$(printf "%q" "127.0.0.1")"
    port_q="$(printf "%q" "$WEB_PORT")"
    api_q="$(printf "%q" "$API_BASE")"
    tmux new-session -d -s image-site-web "cd $dir_q && HOST=$host_q PORT=$port_q NUXT_PUBLIC_API_BASE=$api_q node .output/server/index.mjs > /tmp/image-site-web.log 2>&1"
    return
  fi
  nohup env \
    HOST=127.0.0.1 \
    PORT="$WEB_PORT" \
    NUXT_PUBLIC_API_BASE="$API_BASE" \
    node .output/server/index.mjs > /tmp/image-site-web.log 2>&1 &
  web_pid="$!"
  disown "$web_pid" 2>/dev/null || true
  web_pid=""
}

log "frontend build"
cd "$WEB_DIR"
pnpm build

log "backend test"
cd "$SERVER_DIR"
go test ./...

log "postgres migration check"
test -f "$SERVER_DIR/migrations/001_app_runtime.sql"
test -f "$SERVER_DIR/migrations/002_v1_business_core.sql"
test -f "$SERVER_DIR/migrations/003_uat_preprod.sql"
test -f "$SERVER_DIR/migrations/004_preprod_state_guards.sql"
rg -n "app_runtime_documents|app_recharge_orders|app_tasks|app_uat_runs" "$SERVER_DIR/migrations" >/dev/null
rg -n "app_recharge_orders_status_check|idx_app_wallet_transactions_ref|idx_app_payment_callbacks_status_created_at" "$SERVER_DIR/migrations/002_v1_business_core.sql" >/dev/null
rg -n "idx_app_payment_callbacks_signature_verified|metadata->>'signature_verified'" "$SERVER_DIR/migrations/003_uat_preprod.sql" >/dev/null
rg -n "app_tasks_status_check|app_payment_callbacks_status_check|app_model_calls_status_check|app_notifications_status_check|app_uat_runs_status_check|idx_app_uat_runs_actor_created_at" "$SERVER_DIR/migrations/004_preprod_state_guards.sql" >/dev/null
rg -n "app_external_service_tests|idx_app_external_service_tests_service_created_at" "$SERVER_DIR/migrations/002_v1_business_core.sql" >/dev/null
rg -n "syncRuntimeProjectionLocked|projectWorksFromTasks" "$SERVER_DIR/internal/app/dev_state_store.go" >/dev/null
rg -n "minio:|minio-init|S3_ENDPOINT|MINIO_ROOT_PASSWORD|minio_data|mc mb -p" "$ROOT_DIR/deploy/docker-compose.preprod.yml" >/dev/null
rg -n "S3_ENDPOINT=http://minio:9000|S3_BUCKET=image-site-sandbox|MINIO_ROOT_PASSWORD|OBJECT_STORAGE_SANDBOX_ENABLED=true" "$ROOT_DIR/.env.preprod.example" >/dev/null
rg -n "mailpit|SMTP_SANDBOX_ENABLED|SMTP_SANDBOX_HOST" "$ROOT_DIR/deploy/docker-compose.preprod.yml" "$ROOT_DIR/.env.preprod.example" >/dev/null
rg -n "sendSMTPSandboxMessage|SMTP 沙箱邮件已投递" "$SERVER_DIR/internal/app/external_services.go" >/dev/null
rg -n "BuildUATAcceptanceBundle|acceptance-bundle" "$SERVER_DIR/internal/app/uat.go" "$SERVER_DIR/internal/app/admin_ops_handlers.go" >/dev/null
rg -n "BuildArtifactVerification|writeLocalArtifactManifest|/artifacts/verification" "$SERVER_DIR/internal/app/artifact_verification.go" "$SERVER_DIR/internal/app/admin_ops_handlers.go" >/dev/null
rg -n "BuildSandboxCredentialMatrix|sandbox-credential-matrix|sandbox_credential_matrix" "$SERVER_DIR/internal/app/external_services.go" "$SERVER_DIR/internal/app/uat.go" "$SERVER_DIR/internal/app/artifact_verification.go" >/dev/null
rg -n "BuildSandboxCredentialHandoff|sandbox-handoff|sandbox_credential_handoff" "$SERVER_DIR/internal/app/external_services.go" "$SERVER_DIR/internal/app/uat.go" "$SERVER_DIR/internal/app/artifact_verification.go" >/dev/null
rg -n "sandbox-handoff|sandbox-handoff-check|image-site-sandbox-handoff-check-v1|不输出密钥值" "$ROOT_DIR/deploy/preprod.sh" >/dev/null
test -f "$ROOT_DIR/docs/23-真实沙箱参数安全录入清单.md"
rg -n "支付沙箱|模型沙箱|对象存储沙箱|SMTP 沙箱|短信沙箱|错误追踪|统计分析|预生产服务器|不要把真实密钥发到聊天里" "$ROOT_DIR/docs/23-真实沙箱参数安全录入清单.md" >/dev/null
rg -n "uat-bundle|uat-smoke|acceptance-bundle|preprod-uat-smoke" "$ROOT_DIR/deploy/preprod.sh" >/dev/null
rg -n "web workspace page|admin external services page|external services requirements|storage sandbox write-delete result|admin artifact verification" "$ROOT_DIR/deploy/preprod.sh" >/dev/null
rg -n "uat bundle operator handoff|acceptance_artifact_count|operator_handoff" "$ROOT_DIR/deploy/preprod.sh" >/dev/null
rg -n "verify-artifacts|preprod-artifact-check|manifest sha256 matches|uat bundle required files" "$ROOT_DIR/deploy/preprod.sh" >/dev/null
rg -n "server', 'data', 'backups" "$ROOT_DIR/deploy/preprod.sh" >/dev/null
rg -n "preprod doctor report exists|doctor_reports|ARTIFACT_CHECK_REQUIRE_DOCTOR" "$ROOT_DIR/deploy/preprod.sh" "$SERVER_DIR/internal/app/artifact_verification.go" >/dev/null
rg -n "preprod migration report exists|migration_reports|ARTIFACT_CHECK_REQUIRE_MIGRATION|ARTIFACT_CHECK_REQUIRE_LIVE_MIGRATION|static-sql" "$ROOT_DIR/deploy/preprod.sh" "$SERVER_DIR/internal/app/artifact_verification.go" >/dev/null
rg -n "preprod restore drill report exists|restore_drill_reports|ARTIFACT_CHECK_REQUIRE_RESTORE_DRILL|RestoreDrillReports" "$ROOT_DIR/deploy/preprod.sh" "$SERVER_DIR/internal/app/artifact_verification.go" "$SERVER_DIR/internal/app/uat.go" >/dev/null
rg -n "ci local report exists|ci_reports|ARTIFACT_CHECK_REQUIRE_CI|CIReports|ci-local-report" "$ROOT_DIR/deploy/preprod.sh" "$SERVER_DIR/internal/app/artifact_verification.go" "$SERVER_DIR/internal/app/uat.go" "$ROOT_DIR/scripts/ci-local.sh" >/dev/null
rg -n "ensure-public-assets.mjs|Nuxt public assets verified" "$ROOT_DIR/web/package.json" "$ROOT_DIR/web/scripts/ensure-public-assets.mjs" >/dev/null
rg -n "migrate-check|migrate-check-static|preprod_migration_check|preprod_migration_static_check|preprod-migration-check|app_recharge_orders_status_check|idx_app_uat_runs_status_created_at" "$ROOT_DIR/deploy/preprod.sh" >/dev/null
rg -n "app_tasks_status_check|app_payment_callbacks_status_check|app_model_calls_status_check|app_notifications_status_check|restore-drill|restore-drill-backup|RESTORE_DRILL_CONFIRM|runtime snapshot manifest sha256" "$ROOT_DIR/deploy/preprod.sh" >/dev/null
rg -n "run_preprod_migrations|creating safety backup before migration|MIGRATE_SKIP_PRE_BACKUP" "$ROOT_DIR/deploy/preprod.sh" >/dev/null
rg -n "idx_app_payment_callbacks_signature_verified" "$ROOT_DIR/deploy/preprod.sh" "$ROOT_DIR/scripts/preprod-doctor.sh" >/dev/null
rg -n "WEB_PUBLIC_BASE_URL=http://127.0.0.1:3000" "$ROOT_DIR/.env.preprod.example" "$ROOT_DIR/.env.example" >/dev/null
rg -n "APP_ARTIFACT_DIR|APP_ARTIFACT_BACKUP_DIR" "$ROOT_DIR/.env.preprod.example" "$ROOT_DIR/.env.example" "$ROOT_DIR/deploy/docker-compose.preprod.yml" >/dev/null
rg -n "校验归档|归档校验" "$ROOT_DIR/web/app/pages/admin/backups.vue" >/dev/null

log "start api if needed"
stop_port_if_forced "$APP_PORT" "api"
if local_curl -fsS "$API_BASE/api/health" >/dev/null 2>&1; then
  printf "[ok] api already running at %s\n" "$API_BASE"
elif port_is_open "$APP_PORT"; then
  printf "[fail] port %s is occupied but %s is not healthy\n" "$APP_PORT" "$API_BASE" >&2
  exit 1
else
  cd "$SERVER_DIR"
  if [[ "$VERIFY_KEEP_SERVICES" == "true" || "$VERIFY_KEEP_SERVICES" == "1" ]]; then
    start_kept_api
	else
	  APP_ENV="${APP_ENV:-development}" \
	  APP_PORT="$APP_PORT" \
	  APP_CORS_ALLOWED_ORIGINS="${APP_CORS_ALLOWED_ORIGINS:-http://127.0.0.1:3000,http://localhost:3000}" \
	  AUTH_LOCAL_DEV_ENABLED="${AUTH_LOCAL_DEV_ENABLED:-true}" \
	  PAYMENT_SANDBOX_ENABLED="${PAYMENT_SANDBOX_ENABLED:-true}" \
	  MODEL_SERVICE_ENABLED="${MODEL_SERVICE_ENABLED:-false}" \
	  APP_E2E_RATE_LIMIT_BYPASS="${APP_E2E_RATE_LIMIT_BYPASS:-true}" \
	  go run ./cmd/api > /tmp/image-site-api.log 2>&1 &
	  api_pid="$!"
	fi
	wait_for_http "$API_BASE/api/health" "api health"
fi

log "start production web preview if needed"
if [[ "$VERIFY_RESTART_WEB_AFTER_BUILD" == "true" || "$VERIFY_RESTART_WEB_AFTER_BUILD" == "1" ]]; then
  stop_port "$WEB_PORT" "web after frontend build"
else
  stop_port_if_forced "$WEB_PORT" "web"
fi
if local_curl -fsS "$WEB_BASE/" >/dev/null 2>&1; then
  printf "[ok] web already running at %s\n" "$WEB_BASE"
elif port_is_open "$WEB_PORT"; then
  printf "[fail] port %s is occupied but %s is not healthy\n" "$WEB_PORT" "$WEB_BASE" >&2
  exit 1
else
  cd "$WEB_DIR"
  if [[ "$VERIFY_KEEP_SERVICES" == "true" || "$VERIFY_KEEP_SERVICES" == "1" ]]; then
    start_kept_web
	else
	  HOST=127.0.0.1 \
	  PORT="$WEB_PORT" \
	  NUXT_PUBLIC_API_BASE="$API_BASE" \
	  node .output/server/index.mjs > /tmp/image-site-web.log 2>&1 &
	  web_pid="$!"
	fi
	wait_for_http "$WEB_BASE/" "web home"
fi

log "api checks"
expect_status 200 "$API_BASE/api/health" "api health"
expect_status 200 "$API_BASE/api/public/config" "public config"
expect_status 200 "$API_BASE/api/payment/plans" "payment plans"
expect_status 200 "$API_BASE/api/me/profile" "user profile" -H "Authorization: Bearer $DEV_USER_ACCESS_TOKEN"
expect_status 200 "$API_BASE/api/agent/overview" "agent overview" -H "Authorization: Bearer $DEV_USER_ACCESS_TOKEN"
expect_status 200 "$API_BASE/api/admin/dashboard" "admin dashboard" -H "Authorization: Bearer $DEV_ADMIN_ACCESS_TOKEN"
expect_status 200 "$API_BASE/api/admin/backups" "admin backups" -H "Authorization: Bearer $DEV_ADMIN_ACCESS_TOKEN"
expect_status 200 "$API_BASE/api/admin/backups" "admin backup create" -H "Authorization: Bearer $DEV_ADMIN_ACCESS_TOKEN" -H "Content-Type: application/json" -d '{}'
node -e 'let s=require("fs").readFileSync("/tmp/image-site-verify-response.txt","utf8"); let j=JSON.parse(s); if (!j.data?.file_name || !j.data?.checksum_sha256 || !j.data?.storage_driver) { console.error(s); process.exit(1) }'
backup_file="$(node -e 'let s=require("fs").readFileSync("/tmp/image-site-verify-response.txt","utf8"); let j=JSON.parse(s); process.stdout.write(j.data.file_name);')"
RESTORE_DRILL_CONFIRM=YES ENV_FILE="$ENV_FILE" bash "$ROOT_DIR/deploy/preprod.sh" restore-drill-backup "$ROOT_DIR/server/data/backups/$backup_file" >/tmp/image-site-restore-drill-backup.txt
node -e 'const fs=require("fs"); const lines=fs.readFileSync("/tmp/image-site-restore-drill-backup.txt","utf8").trim().split(/\n/); const report=lines.find((line)=>line.endsWith(".json") && !line.endsWith(".manifest.json")); if (!report) { console.error(lines.join("\n")); process.exit(1) } const j=JSON.parse(fs.readFileSync(report,"utf8")); if (j.pass !== true || j.mode !== "runtime-snapshot" || !j.summary || j.summary.failures !== 0 || !j.checks?.some((item)=>item.name==="runtime snapshot manifest sha256" && item.ok)) { console.error(fs.readFileSync(report,"utf8")); process.exit(1) }'
printf "[ok] local backup restore drill archived\n"
write_json_manifest "$OUTPUT_DIR/uat-acceptance-bundle-latest.json" "uat-acceptance-bundle"
expect_status 200 "$API_BASE/api/admin/artifacts/verification" "admin artifact verification" -H "Authorization: Bearer $DEV_ADMIN_ACCESS_TOKEN"
node -e 'const fs=require("fs"); const s=fs.readFileSync("/tmp/image-site-verify-response.txt","utf8"); const j=JSON.parse(s); const data=j.data; if (!data || data.pass !== true || !data.summary || data.summary.backup_manifests < 1 || data.summary.restore_drill_reports < 1 || typeof data.summary.doctor_reports !== "number" || typeof data.summary.migration_reports !== "number" || !Array.isArray(data.checks) || !data.checks.some((item)=>String(item.name).includes("current uat bundle operator handoff")) || !data.checks.some((item)=>String(item.name).includes("latest preprod restore drill pass") && item.ok) || !Array.isArray(data.safeguards) || !data.safeguards.some((item)=>String(item).includes("不连接外部支付"))) { console.error(s); process.exit(1) }'
node -e 'const fs=require("fs"); const s=fs.readFileSync("/tmp/image-site-verify-response.txt","utf8"); const j=JSON.parse(s); const data=j.data; if (typeof data?.summary?.ci_reports !== "number") { console.error(s); process.exit(1) }'
expect_status 200 "$API_BASE/api/admin/config-center" "admin config center" -H "Authorization: Bearer $DEV_ADMIN_ACCESS_TOKEN"
expect_status 200 "$API_BASE/api/admin/onboarding" "admin onboarding" -H "Authorization: Bearer $DEV_ADMIN_ACCESS_TOKEN"
expect_status 200 "$API_BASE/api/admin/launch-readiness" "admin launch readiness" -H "Authorization: Bearer $DEV_ADMIN_ACCESS_TOKEN"
expect_status 200 "$API_BASE/api/admin/persistence-health" "admin persistence health" -H "Authorization: Bearer $DEV_ADMIN_ACCESS_TOKEN"
node -e 'let s=require("fs").readFileSync("/tmp/image-site-verify-response.txt","utf8"); let j=JSON.parse(s); if (!j.data?.state_store_driver || !Array.isArray(j.data?.items) || !Array.isArray(j.data?.tables)) { console.error(s); process.exit(1) }'
node -e 'let s=require("fs").readFileSync("/tmp/image-site-verify-response.txt","utf8"); let j=JSON.parse(s); let items=j.data?.items||[]; if (!items.some((item)=>item.key==="payment_callback_signature" && Array.isArray(item.table_names) && item.table_names.includes("app_payment_callbacks"))) { console.error(s); process.exit(1) }'
expect_status 200 "$API_BASE/api/admin/launch-readiness/preflight" "admin launch preflight payment" -H "Authorization: Bearer $DEV_ADMIN_ACCESS_TOKEN" -H "Content-Type: application/json" -d '{"module":"支付服务"}'
expect_status 200 "$API_BASE/api/admin/external-services" "admin external services" -H "Authorization: Bearer $DEV_ADMIN_ACCESS_TOKEN"
node -e 'const fs=require("fs"); const s=fs.readFileSync("/tmp/image-site-verify-response.txt","utf8"); const j=JSON.parse(s); const services=j.data?.services||[]; const payment=services.find((item)=>item.key==="payment"); const storage=services.find((item)=>item.key==="storage"); const matrix=j.data?.sandbox_credential_matrix||[]; const handoff=j.data?.sandbox_credential_handoff||{}; const handoffItems=handoff.items||[]; const keys=matrix.map((item)=>item.key); const fields=matrix.flatMap((item)=>item.fields||[]); if (!services.length || !services.every((item)=>Array.isArray(item.requirements) && item.requirements.length > 0) || !payment?.requirements?.some((item)=>item.sensitive) || !storage?.requirements?.some((item)=>item.key==="bucket") || matrix.length < 7 || !["payment","model","storage","smtp","sms","error_tracking","analytics"].every((key)=>keys.includes(key)) || fields.length < 30 || fields.filter((item)=>item.sensitive).length < 8 || fields.filter((item)=>String(item.entry||"").includes("服务器")).length < 6 || fields.filter((item)=>String(item.entry||"").includes("后台")).length < 18 || handoffItems.length < 7 || !Array.isArray(handoff.required_operator_checks) || handoff.required_operator_checks.length < 5 || Number(handoff.services||0) < 7) { console.error(s); process.exit(1) }'
ENV_FILE="$ENV_FILE" ADMIN_TOKEN="$DEV_ADMIN_ACCESS_TOKEN" API_BASE="$API_BASE" bash "$ROOT_DIR/deploy/preprod.sh" sandbox-handoff >/tmp/image-site-sandbox-handoff.txt
node -e 'const fs=require("fs"); const lines=fs.readFileSync("/tmp/image-site-sandbox-handoff.txt","utf8").trim().split(/\n/); const report=lines.find((line)=>line.endsWith(".json") && !line.endsWith(".manifest.json")); if (!report) { console.error(lines.join("\n")); process.exit(1) } const j=JSON.parse(fs.readFileSync(report,"utf8")); const text=JSON.stringify(j); const names=(j.services||[]).map((item)=>item.name); if (j.kind !== "image-site-sandbox-handoff-check-v1" || !names.includes("支付沙箱") || !names.includes("模型沙箱") || !names.includes("对象存储沙箱") || !names.includes("SMTP 沙箱") || !names.includes("短信沙箱") || !names.includes("错误追踪") || !names.includes("统计分析") || !names.includes("预生产服务器") || !Array.isArray(j.server_env_required) || j.server_env_required.length < 6 || !Array.isArray(j.admin_config_required) || j.admin_config_required.length < 6 || !Array.isArray(j.encrypted_required) || j.encrypted_required.length < 3 || !Array.isArray(j.safe_entry_flow) || !j.safe_entry_flow.some((item)=>String(item).includes(".env.preprod")) || !Array.isArray(j.safeguards) || !j.safeguards.includes("不输出密钥值") || /enc:v1:|local-development-config-secret|change-me|replace-with/i.test(text)) { console.error(fs.readFileSync(report,"utf8")); process.exit(1) }'
printf "[ok] sandbox handoff checklist exported\n"
expect_status 200 "$API_BASE/api/admin/external-services/test" "admin external payment test" -H "Authorization: Bearer $DEV_ADMIN_ACCESS_TOKEN" -H "Content-Type: application/json" -d '{"service":"payment","action":"connection"}'
expect_status 200 "$API_BASE/api/admin/external-services/test" "admin external model probe" -H "Authorization: Bearer $DEV_ADMIN_ACCESS_TOKEN" -H "Content-Type: application/json" -d '{"service":"model","action":"route_probe"}'
expect_status 200 "$API_BASE/api/admin/external-services/test" "admin external storage check" -H "Authorization: Bearer $DEV_ADMIN_ACCESS_TOKEN" -H "Content-Type: application/json" -d '{"service":"storage","action":"permission_check"}'
node -e 'let s=require("fs").readFileSync("/tmp/image-site-verify-response.txt","utf8"); let j=JSON.parse(s); let m=j.data?.metadata||{}; if (j.data?.status !== "ready" || m.write_test !== true || (m.object_enabled === true && m.deleted !== true) || !m.provider) { console.error(s); process.exit(1) }'
sandbox_payment_payload="$(local_curl -fsS "$API_BASE/api/admin/external-services/payment/sandbox-order" -H "Authorization: Bearer $DEV_ADMIN_ACCESS_TOKEN" -H "Content-Type: application/json" -d '{}' | node -e 'let s="";process.stdin.on("data",d=>s+=d);process.stdin.on("end",()=>{const j=JSON.parse(s);const o=j.data.order;process.stdout.write(JSON.stringify({order_no:o.order_no,provider_id:o.provider_id}));})')"
expect_status 200 "$API_BASE/api/admin/external-services/payment/simulate-callback" "admin external sandbox callback" -H "Authorization: Bearer $DEV_ADMIN_ACCESS_TOKEN" -H "Content-Type: application/json" -d "$sandbox_payment_payload"
node -e 'const fs=require("fs"); const response=JSON.parse(fs.readFileSync("/tmp/image-site-verify-response.txt","utf8")); const data=response.data; if (data?.order?.status !== "paid" || data?.record?.metadata?.signature_verified !== true || data?.record?.metadata?.signature_algorithm !== "HMAC-SHA256" || !data?.record?.metadata?.signature_masked) { console.error(JSON.stringify(response)); process.exit(1) }'
expect_status 200 "$API_BASE/api/admin/external-services/payment/simulate-callback" "admin sandbox callback idempotent" -H "Authorization: Bearer $DEV_ADMIN_ACCESS_TOKEN" -H "Content-Type: application/json" -d "$sandbox_payment_payload"
node -e 'const fs=require("fs"); const response=JSON.parse(fs.readFileSync("/tmp/image-site-verify-response.txt","utf8")); if (response.data?.order?.status !== "paid") { console.error(JSON.stringify(response)); process.exit(1) }'
invalid_payment_payload="$(local_curl -fsS "$API_BASE/api/admin/external-services/payment/sandbox-order" -H "Authorization: Bearer $DEV_ADMIN_ACCESS_TOKEN" -H "Content-Type: application/json" -d '{}' | node -e 'let s="";process.stdin.on("data",d=>s+=d);process.stdin.on("end",()=>{const j=JSON.parse(s);const o=j.data.order;process.stdout.write(JSON.stringify({order_no:o.order_no,provider_id:o.provider_id,amount:o.amount,timestamp:1700000000,nonce:"bad-signature-check",signature:"bad-signature"}));})')"
expect_status 400 "$API_BASE/api/admin/external-services/payment/simulate-callback" "invalid sandbox callback signature blocked" -H "Authorization: Bearer $DEV_ADMIN_ACCESS_TOKEN" -H "Content-Type: application/json" -d "$invalid_payment_payload"
node -e 'const fs=require("fs"); const response=JSON.parse(fs.readFileSync("/tmp/image-site-verify-response.txt","utf8")); const data=response.data; if (data?.order?.status !== "pending" || data?.record?.status !== "blocked" || data?.record?.metadata?.signature_verified !== false) { console.error(JSON.stringify(response)); process.exit(1) }'
closed_payment_payload="$(local_curl -fsS "$API_BASE/api/admin/external-services/payment/sandbox-order" -H "Authorization: Bearer $DEV_ADMIN_ACCESS_TOKEN" -H "Content-Type: application/json" -d '{}' | node -e 'let s="";process.stdin.on("data",d=>s+=d);process.stdin.on("end",()=>{const j=JSON.parse(s);const o=j.data.order;process.stdout.write(JSON.stringify({order_no:o.order_no,provider_id:o.provider_id}));})')"
closed_order_no="$(node -e 'const payload=JSON.parse(process.argv[1]); process.stdout.write(payload.order_no)' "$closed_payment_payload")"
expect_status 200 "$API_BASE/api/admin/orders/$closed_order_no/status" "admin close sandbox order" -H "Authorization: Bearer $DEV_ADMIN_ACCESS_TOKEN" -H "Content-Type: application/json" -X PUT -d '{"status":"closed","reason":"验收关闭待支付订单"}'
expect_status 409 "$API_BASE/api/admin/external-services/payment/simulate-callback" "closed order callback blocked" -H "Authorization: Bearer $DEV_ADMIN_ACCESS_TOKEN" -H "Content-Type: application/json" -d "$closed_payment_payload"
node -e 'const fs=require("fs"); const response=JSON.parse(fs.readFileSync("/tmp/image-site-verify-response.txt","utf8")); if (response.data?.order?.status !== "closed") { console.error(JSON.stringify(response)); process.exit(1) }'
expect_status 200 "$API_BASE/api/admin/external-services/payment/orders" "admin external sandbox orders" -H "Authorization: Bearer $DEV_ADMIN_ACCESS_TOKEN"
expect_status 200 "$API_BASE/api/admin/core-workflow" "admin core workflow" -H "Authorization: Bearer $DEV_ADMIN_ACCESS_TOKEN"
expect_status 200 "$API_BASE/api/admin/core-workflow/sandbox-run" "admin core workflow sandbox run" -H "Authorization: Bearer $DEV_ADMIN_ACCESS_TOKEN" -H "Content-Type: application/json" -d '{"amount":30,"task":{"task_type":"image_generate","prompt":"验收沙箱闭环生成商业海报","generate_count":1,"resolution":"1024x1024"}}'
expect_status 200 "$API_BASE/api/admin/uat" "admin uat panel" -H "Authorization: Bearer $DEV_ADMIN_ACCESS_TOKEN"
expect_status 200 "$API_BASE/api/admin/uat/consistency" "admin uat consistency" -H "Authorization: Bearer $DEV_ADMIN_ACCESS_TOKEN"
expect_status 200 "$API_BASE/api/admin/uat/prepare" "admin uat prepare" -H "Authorization: Bearer $DEV_ADMIN_ACCESS_TOKEN" -H "Content-Type: application/json" -d '{}'
node -e 'let s=require("fs").readFileSync("/tmp/image-site-verify-response.txt","utf8"); let j=JSON.parse(s); if (!j.data?.run?.run_id || typeof j.data?.run?.uat_run_persisted !== "boolean") { console.error(s); process.exit(1) }'
expect_status 200 "$API_BASE/api/admin/uat/report" "admin uat report" -H "Authorization: Bearer $DEV_ADMIN_ACCESS_TOKEN"
mkdir -p "$OUTPUT_DIR"
local_curl -fsS "$API_BASE/api/admin/uat/acceptance-report" -H "Authorization: Bearer $DEV_ADMIN_ACCESS_TOKEN" | tee "$OUTPUT_DIR/uat-acceptance-latest.json" >/dev/null
node -e 'const fs=require("fs"); const path=process.argv[1]; const j=JSON.parse(fs.readFileSync(path,"utf8")); const data=j.data; const services=data?.external_services?.services||[]; const matrix=data?.external_services?.sandbox_credential_matrix||[]; const credentialHandoff=data?.external_services?.sandbox_credential_handoff||{}; const panelHandoff=data?.uat?.sandbox_credential_handoff||{}; const delivery=data?.uat?.delivery_checklist||[]; const handoff=data?.uat?.operator_handoff; const artifact=data?.artifact_verification; if (!data || !Array.isArray(data.blocking) || !Array.isArray(data.warnings) || typeof data.ready !== "boolean" || !data.external_services?.summary || typeof data.external_services.summary.missing_required !== "number" || !services.length || !services.every((item)=>Array.isArray(item.requirements)) || matrix.length < 7 || !matrix.some((item)=>item.key==="payment" && item.sensitive_fields > 0) || !Array.isArray(credentialHandoff.items) || credentialHandoff.items.length < 7 || !Array.isArray(credentialHandoff.required_operator_checks) || credentialHandoff.required_operator_checks.length < 5 || !Array.isArray(panelHandoff.items) || panelHandoff.items.length < 7 || !delivery.length || !delivery.some((item)=>item.key==="backup") || !delivery.some((item)=>item.key==="artifact_verification") || !delivery.some((item)=>item.key==="acceptance_bundle") || !handoff?.next_action || !Array.isArray(handoff.steps) || !handoff.steps.some((item)=>item.key==="sandbox") || !handoff.steps.some((item)=>item.key==="archive") || !artifact?.summary || typeof artifact.summary.doctor_reports !== "number" || typeof artifact.summary.migration_reports !== "number" || typeof artifact.summary.restore_drill_reports !== "number" || !Array.isArray(artifact.checks) || data.uat?.artifact_verification?.kind !== artifact.kind || !Array.isArray(data.uat?.sandbox_credential_matrix) || data.uat.sandbox_credential_matrix.length < 7) { console.error(fs.readFileSync(path,"utf8")); process.exit(1) }' "$OUTPUT_DIR/uat-acceptance-latest.json"
printf "[ok] admin uat acceptance report 200\n"
local_curl -fsS "$API_BASE/api/admin/uat/acceptance-bundle" -H "Authorization: Bearer $DEV_ADMIN_ACCESS_TOKEN" | tee "$OUTPUT_DIR/uat-acceptance-bundle-latest.json" >/dev/null
node -e 'const fs=require("fs"); const path=process.argv[1]; const j=JSON.parse(fs.readFileSync(path,"utf8")); const data=j.data; const files=data?.files||[]; const kinds=files.map((item)=>item.kind); const external=files.find((item)=>item.kind==="external-services"); const credentials=files.find((item)=>item.kind==="sandbox-credential-matrix"); const credentialHandoff=files.find((item)=>item.kind==="sandbox-handoff"); const artifact=files.find((item)=>item.kind==="artifact-verification"); const delivery=files.find((item)=>item.kind==="delivery-checklist"); const handoff=files.find((item)=>item.kind==="operator-handoff"); const runbook=files.find((item)=>item.kind==="operator-runbook"); const evidence=files.find((item)=>item.kind==="evidence-matrix"); const services=external?.content?.services||[]; const credentialItems=credentials?.content||[]; const credentialKeys=credentialItems.map((item)=>item.key); const credentialFields=credentialItems.flatMap((item)=>item.fields||[]); const handoffContent=credentialHandoff?.content||{}; const handoffItems=handoffContent.items||[]; const artifactDelivery=delivery?.content?.find((item)=>item.key==="artifact_verification"); const sections=runbook?.content?.sections||[]; const commands=sections.flatMap((item)=>item.commands||[]).join("\n"); const evidenceItems=evidence?.content||[]; const evidenceKeys=evidenceItems.map((item)=>item.key); const evidenceCommands=evidenceItems.flatMap((item)=>item.commands||[]); const evidenceFiles=evidenceItems.flatMap((item)=>item.evidence_files||[]); const requiredEvidence=["preprod_environment","sandbox_services","core_workflow","backup_restore","uat_handoff"]; const requiredCredentials=["payment","model","storage","smtp","sms","error_tracking","analytics"]; if (!data?.manifest || !Array.isArray(files) || files.length < 13 || data.manifest.artifact_count < 13 || !data.manifest.safeguards?.includes("不真实扣款") || !kinds.includes("external-services") || !kinds.includes("sandbox-credential-matrix") || !kinds.includes("sandbox-handoff") || !kinds.includes("artifact-verification") || !kinds.includes("delivery-checklist") || !kinds.includes("operator-handoff") || !kinds.includes("operator-runbook") || !kinds.includes("evidence-matrix") || !services.every((item)=>Array.isArray(item.requirements)) || credentialItems.length < 7 || !requiredCredentials.every((key)=>credentialKeys.includes(key)) || credentialFields.length < 30 || credentialFields.filter((item)=>item.sensitive).length < 8 || credentialFields.filter((item)=>String(item.entry||"").includes("服务器")).length < 6 || credentialFields.filter((item)=>String(item.entry||"").includes("后台")).length < 18 || !Array.isArray(handoffItems) || handoffItems.length < 7 || !Array.isArray(handoffContent.required_operator_checks) || handoffContent.required_operator_checks.length < 5 || Number(handoffContent.services||0) < 7 || !artifact?.content?.summary || typeof artifact.content.summary.restore_drill_reports !== "number" || !Array.isArray(artifact.content.checks) || !Array.isArray(delivery?.content) || !artifactDelivery || !String(artifactDelivery.evidence || "").includes("恢复演练") || !delivery.content.some((item)=>item.key==="acceptance_bundle") || !handoff?.content?.next_action || !handoff.content.steps?.some((item)=>item.key==="workflow") || !handoff.content.steps?.some((item)=>item.key==="archive") || sections.length < 5 || !commands.includes("preprod.sh migrate-check") || !commands.includes("preprod.sh verify-artifacts") || !commands.includes("restore-drill") || !commands.includes("ci-local.sh") || evidenceItems.length < 5 || !requiredEvidence.every((key)=>evidenceKeys.includes(key)) || evidenceCommands.length < 5 || evidenceFiles.length < 8) { console.error(fs.readFileSync(path,"utf8")); process.exit(1) }' "$OUTPUT_DIR/uat-acceptance-bundle-latest.json"
write_json_manifest "$OUTPUT_DIR/uat-acceptance-bundle-latest.json" "uat-acceptance-bundle"
printf "[ok] admin uat acceptance bundle 200\n"
DOCTOR_REPORT_ALLOW_NO_DOCKER=true ENV_FILE="$ENV_FILE" bash "$ROOT_DIR/deploy/preprod.sh" doctor-report >/tmp/image-site-doctor-report.txt
node -e 'const fs=require("fs"); const lines=fs.readFileSync("/tmp/image-site-doctor-report.txt","utf8").trim().split(/\n/); const report=lines.find((line)=>line.endsWith(".json") && !line.endsWith(".manifest.json")); if (!report) { console.error(lines.join("\n")); process.exit(1) } const j=JSON.parse(fs.readFileSync(report,"utf8")); if (j.pass !== true || !j.summary || typeof j.summary.ok !== "number" || typeof j.summary.warnings !== "number" || typeof j.summary.failures !== "number" || !Array.isArray(j.checks?.ok)) { console.error(fs.readFileSync(report,"utf8")); process.exit(1) }'
printf "[ok] preprod doctor report archived\n"
ENV_FILE="$ENV_FILE" bash "$ROOT_DIR/deploy/preprod.sh" verify-artifacts >/tmp/image-site-artifact-check.txt
node -e 'const fs=require("fs"); const lines=fs.readFileSync("/tmp/image-site-artifact-check.txt","utf8").trim().split(/\n/); const report=lines.find((line)=>line.endsWith(".json") && !line.endsWith(".manifest.json")); if (!report) { console.error(lines.join("\n")); process.exit(1) } const j=JSON.parse(fs.readFileSync(report,"utf8")); if (j.pass !== true || !j.summary || j.summary.backup_manifests < 1 || j.summary.uat_bundles < 1 || typeof j.summary.doctor_reports !== "number" || typeof j.summary.migration_reports !== "number" || typeof j.summary.restore_drill_reports !== "number" || !j.checks?.some((item)=>item.name.includes("latest preprod smoke handoff") || item.name.includes("uat bundle operator handoff")) || !j.checks?.some((item)=>item.name.includes("uat bundle operator runbook")) || !j.checks?.some((item)=>item.name.includes("uat bundle evidence matrix")) || !j.checks?.some((item)=>item.name.includes("uat bundle sandbox credential matrix")) || !j.checks?.some((item)=>item.name.includes("uat bundle sandbox handoff"))) { console.error(fs.readFileSync(report,"utf8")); process.exit(1) }'
printf "[ok] preprod artifact verification passed\n"
ENV_FILE="$ENV_FILE" ADMIN_TOKEN="$DEV_ADMIN_ACCESS_TOKEN" USER_TOKEN="$DEV_USER_ACCESS_TOKEN" API_BASE="$API_BASE" WEB_BASE="$WEB_BASE" bash "$ROOT_DIR/deploy/preprod.sh" uat-smoke >/tmp/image-site-uat-smoke.txt
node -e 'const fs=require("fs"); const lines=fs.readFileSync("/tmp/image-site-uat-smoke.txt","utf8").trim().split(/\n/); const report=lines.find((line)=>line.endsWith(".json") && !line.endsWith(".manifest.json")); if (!report) { console.error(lines.join("\n")); process.exit(1) } const j=JSON.parse(fs.readFileSync(report,"utf8")); const s=j.storage_sandbox||{}; if (j.pass !== true || !s.write_test || (s.object_enabled === true && !s.deleted) || !j.checks?.some((item)=>item.name==="storage sandbox write-delete result" && item.ok)) { console.error(fs.readFileSync(report,"utf8")); process.exit(1) }'
printf "[ok] preprod uat smoke archived\n"
expect_status 200 "$API_BASE/api/admin/artifacts/verification" "admin artifact verification after bundle" -H "Authorization: Bearer $DEV_ADMIN_ACCESS_TOKEN"
node -e 'const fs=require("fs"); const s=fs.readFileSync("/tmp/image-site-verify-response.txt","utf8"); const j=JSON.parse(s); if (j.data?.pass !== true || j.data?.summary?.uat_bundles < 1 || typeof j.data?.summary?.doctor_reports !== "number" || typeof j.data?.summary?.migration_reports !== "number" || typeof j.data?.summary?.restore_drill_reports !== "number" || !j.data?.checks?.some((item)=>String(item.name).includes("uat bundle operator handoff")) || !j.data?.checks?.some((item)=>String(item.name).includes("uat bundle operator runbook")) || !j.data?.checks?.some((item)=>String(item.name).includes("uat bundle evidence matrix")) || !j.data?.checks?.some((item)=>String(item.name).includes("uat bundle sandbox credential matrix")) || !j.data?.checks?.some((item)=>String(item.name).includes("uat bundle sandbox handoff"))) { console.error(s); process.exit(1) }'
expect_status 200 "$API_BASE/api/admin/uat/repair-ledger" "admin uat repair ledger" -H "Authorization: Bearer $DEV_ADMIN_ACCESS_TOKEN" -H "Content-Type: application/json" -d '{}'
expect_status 200 "$API_BASE/api/admin/uat/cleanup" "admin uat cleanup" -H "Authorization: Bearer $DEV_ADMIN_ACCESS_TOKEN" -H "Content-Type: application/json" -d '{}'
expect_status 200 "$API_BASE/api/admin/wallet-transactions" "admin wallet transactions" -H "Authorization: Bearer $DEV_ADMIN_ACCESS_TOKEN"
expect_status 200 "$API_BASE/api/admin/payment-callbacks" "admin payment callbacks" -H "Authorization: Bearer $DEV_ADMIN_ACCESS_TOKEN"
expect_status 200 "$API_BASE/api/admin/model-calls" "admin model calls" -H "Authorization: Bearer $DEV_ADMIN_ACCESS_TOKEN"
expect_status 200 "$API_BASE/api/me/wallet" "user wallet after sandbox workflow" -H "Authorization: Bearer $DEV_USER_ACCESS_TOKEN"
expect_status 200 "$API_BASE/api/me/works" "user works after sandbox workflow" -H "Authorization: Bearer $DEV_USER_ACCESS_TOKEN"
expect_status 200 "$API_BASE/api/wallet/transactions" "user wallet flow after sandbox workflow" -H "Authorization: Bearer $DEV_USER_ACCESS_TOKEN"
expect_status 200 "$API_BASE/api/admin/config-center/draft" "admin config draft save" -H "Authorization: Bearer $DEV_ADMIN_ACCESS_TOKEN" -H "Content-Type: application/json" -d "$(local_curl -fsS "$API_BASE/api/admin/config-center" -H "Authorization: Bearer $DEV_ADMIN_ACCESS_TOKEN" | node -e 'let s="";process.stdin.on("data",d=>s+=d);process.stdin.on("end",()=>{const j=JSON.parse(s);process.stdout.write(JSON.stringify(j.data.config));})')"
expect_status 200 "$API_BASE/api/admin/config-center/publish" "admin config publish" -H "Authorization: Bearer $DEV_ADMIN_ACCESS_TOKEN" -H "Content-Type: application/json" -d '{"summary":"验收发布配置"}'
expect_status 200 "$API_BASE/api/admin/config-center/versions" "admin config versions" -H "Authorization: Bearer $DEV_ADMIN_ACCESS_TOKEN"
expect_status 200 "$API_BASE/api/admin/config-center/audit" "admin config audit" -H "Authorization: Bearer $DEV_ADMIN_ACCESS_TOKEN"
expect_status 200 "$API_BASE/api/admin/config-center/test" "admin config test" -H "Authorization: Bearer $DEV_ADMIN_ACCESS_TOKEN" -H "Content-Type: application/json" -d '{"module":"配置"}'
expect_status 403 "$API_BASE/api/admin/dashboard" "ordinary token blocked from admin" -H "Authorization: Bearer $DEV_USER_ACCESS_TOKEN"
expect_status 403 "$API_BASE/api/admin/backups" "ordinary token blocked backups" -H "Authorization: Bearer $DEV_USER_ACCESS_TOKEN"
expect_status 403 "$API_BASE/api/admin/artifacts/verification" "ordinary token blocked artifact verification" -H "Authorization: Bearer $DEV_USER_ACCESS_TOKEN"
expect_status 403 "$API_BASE/api/admin/config-center" "ordinary token blocked from config center" -H "Authorization: Bearer $DEV_USER_ACCESS_TOKEN"
expect_status 403 "$API_BASE/api/admin/onboarding" "ordinary token blocked onboarding" -H "Authorization: Bearer $DEV_USER_ACCESS_TOKEN"
expect_status 403 "$API_BASE/api/admin/launch-readiness" "ordinary token blocked launch readiness" -H "Authorization: Bearer $DEV_USER_ACCESS_TOKEN"
expect_status 403 "$API_BASE/api/admin/persistence-health" "ordinary token blocked persistence health" -H "Authorization: Bearer $DEV_USER_ACCESS_TOKEN"
expect_status 403 "$API_BASE/api/admin/external-services" "ordinary token blocked external services" -H "Authorization: Bearer $DEV_USER_ACCESS_TOKEN"
expect_status 403 "$API_BASE/api/admin/external-services/test" "ordinary token blocked external test" -H "Authorization: Bearer $DEV_USER_ACCESS_TOKEN" -H "Content-Type: application/json" -d '{"service":"payment"}'
expect_status 403 "$API_BASE/api/admin/core-workflow" "ordinary token blocked core workflow" -H "Authorization: Bearer $DEV_USER_ACCESS_TOKEN"
expect_status 403 "$API_BASE/api/admin/uat" "ordinary token blocked uat" -H "Authorization: Bearer $DEV_USER_ACCESS_TOKEN"
expect_status 403 "$API_BASE/api/admin/uat/acceptance-report" "ordinary token blocked uat acceptance report" -H "Authorization: Bearer $DEV_USER_ACCESS_TOKEN"
expect_status 403 "$API_BASE/api/admin/uat/acceptance-bundle" "ordinary token blocked uat acceptance bundle" -H "Authorization: Bearer $DEV_USER_ACCESS_TOKEN"
expect_status 403 "$API_BASE/api/admin/uat/repair-ledger" "ordinary token blocked uat repair" -H "Authorization: Bearer $DEV_USER_ACCESS_TOKEN" -H "Content-Type: application/json" -d '{}'
expect_status 403 "$API_BASE/api/admin/config-center/versions" "ordinary token blocked config versions" -H "Authorization: Bearer $DEV_USER_ACCESS_TOKEN"
expect_status 401 "$API_BASE/api/admin/dashboard" "invalid token rejected" -H "Authorization: Bearer invalid-token"

log "page checks"
for path in "/" "/login" "/register" "/workspace" "/billing" "/orders" "/works" "/account" "/agent" "/agent/invites" "/admin/onboarding" "/admin/launch-readiness" "/admin/external-services" "/admin/core-workflow" "/admin/uat" "/admin/backups" "/admin/config-center" "/admin/dashboard" "/admin/tasks"; do
  expect_status 200 "$WEB_BASE$path" "page $path"
done

printf "\n[verify] all checks passed\n"
