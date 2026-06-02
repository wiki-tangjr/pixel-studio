#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ENV_FILE="${ENV_FILE:-$ROOT_DIR/.env.preprod.example}"
COMPOSE_FILE="${COMPOSE_FILE:-$ROOT_DIR/deploy/docker-compose.preprod.yml}"
DOCTOR_ALLOW_NO_DOCKER="${DOCTOR_ALLOW_NO_DOCKER:-false}"

failures=0
warnings=0

log() {
  printf "\n[preprod-doctor] %s\n" "$1"
}

ok() {
  printf "[ok] %s\n" "$1"
}

warn() {
  warnings=$((warnings + 1))
  printf "[warn] %s\n" "$1"
}

fail() {
  failures=$((failures + 1))
  printf "[fail] %s\n" "$1" >&2
}

env_value() {
  local key="$1"
  if [[ ! -f "$ENV_FILE" ]]; then
    return
  fi
  local line
  line="$(grep -E "^${key}=" "$ENV_FILE" | tail -n 1 || true)"
  if [[ -z "$line" ]]; then
    return
  fi
  printf "%s" "${line#*=}" | sed -e 's/^"//' -e 's/"$//' -e "s/^'//" -e "s/'$//"
}

require_file() {
  local file="$1"
  if [[ -f "$ROOT_DIR/$file" ]]; then
    ok "$file exists"
  else
    fail "$file is missing"
  fi
}

require_command() {
  local command_name="$1"
  if command -v "$command_name" >/dev/null 2>&1; then
    ok "$command_name is available"
  else
    fail "$command_name is not available"
  fi
}

check_env_value() {
  local key="$1"
  local expected="$2"
  local message="$3"
  local actual
  actual="$(env_value "$key")"
  if [[ "$actual" == "$expected" ]]; then
    ok "$message"
  else
    fail "$message (expected $key=$expected, got ${actual:-<empty>})"
  fi
}

file_mode() {
  local file="$1"
  if stat -f "%Lp" "$file" >/dev/null 2>&1; then
    stat -f "%Lp" "$file"
    return
  fi
  stat -c "%a" "$file"
}

check_env_file_permissions() {
  if [[ "$is_template_env" == true || ! -f "$ENV_FILE" ]]; then
    return
  fi
  local mode
  mode="$(file_mode "$ENV_FILE")"
  case "$mode" in
    600|400)
      ok "real preprod env file permissions are private ($mode)"
      ;;
    *)
      fail "real preprod env file must be chmod 600 or 400 (got $mode)"
      ;;
  esac
}

check_env_not_placeholder() {
  local key="$1"
  local min_length="${2:-24}"
  local actual
  actual="$(env_value "$key")"
  if [[ -z "$actual" || "$actual" == *"change-me"* || "$actual" == *"replace-with"* || "$actual" == "minioadmin" || "$actual" == "image_site_dev" ]]; then
    fail "$key must be replaced in real preprod env"
  elif [[ ${#actual} -lt "$min_length" ]]; then
    fail "$key is too short for preprod (minimum $min_length characters)"
  else
    ok "$key is non-placeholder"
  fi
}

check_real_env_url() {
  local key="$1"
  local label="$2"
  local actual
  actual="$(env_value "$key")"
  if [[ -z "$actual" ]]; then
    fail "$key must be set for real preprod env"
  elif [[ "$actual" == *"127.0.0.1"* || "$actual" == *"localhost"* ]]; then
    warn "$label still points to localhost; update it before server UAT"
  else
    ok "$label is not localhost"
  fi
}

check_migration_contains() {
  local file="$1"
  local pattern="$2"
  local message="$3"
  if rg -q "$pattern" "$ROOT_DIR/$file"; then
    ok "$message"
  else
    fail "$message"
  fi
}

compose_available() {
  if command -v docker >/dev/null 2>&1 && docker compose version >/dev/null 2>&1; then
    return 0
  fi
  if command -v docker-compose >/dev/null 2>&1; then
    return 0
  fi
  return 1
}

run_compose() {
  if command -v docker >/dev/null 2>&1 && docker compose version >/dev/null 2>&1; then
    docker compose --env-file "$ENV_FILE" -f "$COMPOSE_FILE" "$@"
    return
  fi
  docker-compose --env-file "$ENV_FILE" -f "$COMPOSE_FILE" "$@"
}

log "required files"
require_file ".env.preprod.example"
require_file "deploy/docker-compose.preprod.yml"
require_file "deploy/preprod.sh"
require_file "server/Dockerfile"
require_file "web/Dockerfile"
require_file "server/migrations/001_app_runtime.sql"
require_file "server/migrations/002_v1_business_core.sql"
require_file "server/migrations/003_uat_preprod.sql"
require_file "server/migrations/004_preprod_state_guards.sql"
require_file "scripts/verify-v1.sh"
require_file "scripts/e2e-smoke.sh"
require_file "web/scripts/ensure-public-assets.mjs"

log "toolchain"
require_command "go"
require_command "node"
require_command "pnpm"
if command -v rg >/dev/null 2>&1; then
  ok "rg is available"
else
  fail "rg is not available"
fi

log "environment file"
if [[ -f "$ENV_FILE" ]]; then
  ok "env file found: $ENV_FILE"
else
  fail "env file missing: $ENV_FILE"
fi

is_template_env=false
case "$ENV_FILE" in
  *.example) is_template_env=true ;;
esac

check_env_value "APP_STORAGE_DRIVER" "postgres" "preprod uses Postgres storage"
check_env_value "WEB_PUBLIC_BASE_URL" "http://127.0.0.1:3000" "preprod web smoke base is defined"
check_env_value "APP_ARTIFACT_DIR" "/app/output" "preprod artifact output directory is mounted"
check_env_value "APP_ARTIFACT_BACKUP_DIR" "/app/data/backups" "preprod artifact backup directory is mounted"
check_env_value "PAYMENT_SANDBOX_ENABLED" "true" "payment stays sandbox in preprod"
check_env_value "MODEL_SERVICE_ENABLED" "false" "production model calls stay disabled"
check_env_value "SUB2API_API_KEY_MODE_ENABLED" "false" "production model key mode stays disabled"
check_env_value "S3_ENDPOINT" "http://minio:9000" "preprod MinIO endpoint is available for storage sandbox"
check_env_value "S3_BUCKET" "image-site-sandbox" "preprod storage sandbox bucket is defined"
check_env_value "OBJECT_STORAGE_PROVIDER" "minio" "preprod object storage provider is MinIO"
check_env_value "OBJECT_STORAGE_SANDBOX_ENABLED" "true" "preprod storage sandbox can be tested from backend"
check_env_value "SMTP_SANDBOX_ENABLED" "true" "preprod SMTP sandbox is enabled"
check_env_value "SMTP_SANDBOX_HOST" "mailpit" "preprod SMTP sandbox points to Mailpit"
check_migration_contains "server/internal/app/runtime_config.go" "APP_STORAGE_DRIVER must be postgres in release environments" "release runtime rejects JSON storage"

e2e_bypass="$(env_value APP_E2E_RATE_LIMIT_BYPASS)"
if [[ "$e2e_bypass" == "true" || "$e2e_bypass" == "1" || "$e2e_bypass" == "yes" || "$e2e_bypass" == "on" ]]; then
  fail "APP_E2E_RATE_LIMIT_BYPASS must stay disabled in preprod"
else
  ok "E2E rate-limit bypass is disabled in preprod"
fi

cors_origins="$(env_value APP_CORS_ALLOWED_ORIGINS)"
if [[ -z "$cors_origins" ]]; then
  fail "APP_CORS_ALLOWED_ORIGINS must be set"
elif [[ "$cors_origins" == *"*"* ]]; then
  fail "APP_CORS_ALLOWED_ORIGINS cannot contain *"
else
  ok "CORS uses explicit origins"
fi

if [[ "$is_template_env" == true ]]; then
  warn "using template env; placeholder secrets are expected here"
else
  check_env_file_permissions
  check_env_not_placeholder "JWT_SECRET" 48
  check_env_not_placeholder "APP_CONFIG_ENCRYPTION_KEY" 48
  check_env_not_placeholder "DB_PASSWORD" 24
  check_env_not_placeholder "MINIO_ROOT_PASSWORD" 24
  check_env_not_placeholder "S3_SECRET_KEY" 24
  check_real_env_url "APP_PUBLIC_BASE_URL" "public API base"
  check_real_env_url "NUXT_PUBLIC_API_BASE" "frontend API base"
  if [[ "$(env_value AUTH_LOCAL_DEV_ENABLED)" == "true" ]]; then
    warn "AUTH_LOCAL_DEV_ENABLED is true; keep only for controlled UAT accounts"
  fi
fi

log "postgres migrations"
check_migration_contains "server/migrations/001_app_runtime.sql" "app_runtime_documents" "runtime JSONB document table exists"
check_migration_contains "server/migrations/001_app_runtime.sql" "app_site_config_active" "config lifecycle active table exists"
check_migration_contains "server/migrations/002_v1_business_core.sql" "app_users" "users table migration exists"
check_migration_contains "server/migrations/002_v1_business_core.sql" "app_wallet_transactions" "wallet ledger migration exists"
check_migration_contains "server/migrations/002_v1_business_core.sql" "idx_app_wallet_transactions_ref" "wallet ledger ref index exists"
check_migration_contains "server/migrations/002_v1_business_core.sql" "app_recharge_orders" "orders migration exists"
check_migration_contains "server/migrations/002_v1_business_core.sql" "app_recharge_orders_status_check" "order status constraint exists"
check_migration_contains "server/migrations/002_v1_business_core.sql" "idx_app_recharge_orders_status_created_at" "order status index exists"
check_migration_contains "server/migrations/002_v1_business_core.sql" "app_payment_callbacks" "payment callbacks migration exists"
check_migration_contains "server/migrations/002_v1_business_core.sql" "idx_app_payment_callbacks_status_created_at" "payment callback status index exists"
check_migration_contains "server/migrations/003_uat_preprod.sql" "idx_app_payment_callbacks_signature_verified" "payment callback signature evidence index exists"
check_migration_contains "server/migrations/002_v1_business_core.sql" "app_external_service_tests" "external service test migration exists"
check_migration_contains "server/migrations/002_v1_business_core.sql" "idx_app_external_service_tests_service_created_at" "external service test index exists"
check_migration_contains "server/migrations/002_v1_business_core.sql" "app_model_calls" "model call log migration exists"
check_migration_contains "server/migrations/002_v1_business_core.sql" "app_notifications" "notification migration exists"
check_migration_contains "server/internal/app/dev_state_store.go" "syncRuntimeProjectionLocked" "runtime state projects business data into Postgres tables"
check_migration_contains "server/migrations/003_uat_preprod.sql" "app_uat_runs" "UAT run table migration exists"
check_migration_contains "server/migrations/003_uat_preprod.sql" "ADD COLUMN IF NOT EXISTS metadata JSONB" "metadata columns are added idempotently"
check_migration_contains "server/migrations/003_uat_preprod.sql" "idx_app_tasks_status_created_at" "task status index exists"
check_migration_contains "server/migrations/003_uat_preprod.sql" "idx_app_uat_runs_status_created_at" "UAT run status index exists"
check_migration_contains "server/migrations/004_preprod_state_guards.sql" "app_tasks_status_check" "task status guard constraint exists"
check_migration_contains "server/migrations/004_preprod_state_guards.sql" "app_payment_callbacks_status_check" "payment callback status guard exists"
check_migration_contains "server/migrations/004_preprod_state_guards.sql" "app_model_calls_status_check" "model call status guard exists"
check_migration_contains "server/migrations/004_preprod_state_guards.sql" "app_notifications_status_check" "notification status guard exists"
check_migration_contains "server/migrations/004_preprod_state_guards.sql" "app_uat_runs_status_check" "UAT run status guard exists"
check_migration_contains "server/migrations/004_preprod_state_guards.sql" "idx_app_model_calls_status_created_at" "model call status index exists"
check_migration_contains "server/migrations/004_preprod_state_guards.sql" "idx_app_notifications_status_created_at" "notification status index exists"
check_migration_contains "server/migrations/004_preprod_state_guards.sql" "idx_app_uat_runs_actor_created_at" "UAT actor audit index exists"
check_migration_contains "server/internal/app/uat.go" "INSERT INTO app_uat_runs" "application persists UAT run archive"
check_migration_contains "server/internal/app/uat.go" "UPDATE app_uat_runs" "application marks cleaned UAT archive"
check_migration_contains "server/internal/app/persistence_health.go" "BuildPersistenceHealth" "persistence health builder exists"
check_migration_contains "server/internal/app/persistence_health.go" "payment_callback_signature" "persistence health shows payment signature evidence"
check_migration_contains "server/internal/app/persistence_health.go" "state_machine_guards" "persistence health shows state machine guards"
check_migration_contains "server/internal/app/admin_ops_handlers.go" "/persistence-health" "admin persistence health API exists"
check_migration_contains "server/internal/app/uat.go" "PersistenceHealthResponse" "UAT acceptance report includes persistence health"
check_migration_contains "web/app/pages/admin/launch-readiness.vue" "数据持久化" "launch readiness UI shows persistence health"

log "compose config"
if compose_available; then
  if run_compose config >/tmp/image-site-preprod-compose.yml; then
    ok "docker compose config is valid"
  else
    fail "docker compose config failed"
  fi
else
  if [[ "$DOCTOR_ALLOW_NO_DOCKER" == "true" || "$DOCTOR_ALLOW_NO_DOCKER" == "1" ]]; then
    warn "Docker Compose is not available; static YAML check will be used"
  else
    fail "Docker Compose is not available"
  fi
fi

if command -v ruby >/dev/null 2>&1; then
  if ruby -ryaml -e '
    file = ARGV.fetch(0)
    data = YAML.load_file(file)
    services = data.fetch("services")
    required = %w[postgres redis mailpit minio minio-init api web]
    missing = required - services.keys
    raise "missing services: #{missing.join(",")}" unless missing.empty?
    api_env = services.fetch("api").fetch("environment")
    raise "api must default to postgres" unless api_env["APP_STORAGE_DRIVER"].to_s.include?("postgres")
    raise "api must receive MinIO endpoint" unless api_env["S3_ENDPOINT"].to_s.include?("minio")
    raise "api must receive object storage sandbox switch" unless api_env["OBJECT_STORAGE_SANDBOX_ENABLED"].to_s.include?("true")
    raise "api must receive SMTP sandbox switch" unless api_env["SMTP_SANDBOX_ENABLED"].to_s.include?("true")
    raise "api must receive artifact output directory" unless api_env["APP_ARTIFACT_DIR"].to_s.include?("/app/output")
    raise "api must receive artifact backup directory" unless api_env["APP_ARTIFACT_BACKUP_DIR"].to_s.include?("/app/data/backups")
    raise "api output artifact mount missing" unless services.fetch("api").fetch("volumes").any? { |v| v.to_s.include?("/app/output") }
    raise "minio init must create sandbox bucket" unless services.fetch("minio-init").fetch("command").to_s.include?("mc mb -p")
    raise "mailpit ports missing" unless services.fetch("mailpit").fetch("ports").any? { |v| v.to_s.include?("8025") }
    raise "postgres migration mount missing" unless services.fetch("postgres").fetch("volumes").any? { |v| v.to_s.include?("server/migrations") }
    raise "minio data volume missing" unless services.fetch("minio").fetch("volumes").any? { |v| v.to_s.include?("minio_data") }
  ' "$COMPOSE_FILE"; then
    ok "compose YAML has required services, Postgres default, MinIO sandbox and migration mount"
  else
    fail "compose YAML static validation failed"
  fi
else
  warn "ruby unavailable; skipped compose YAML static validation"
fi

log "deploy script"
if bash "$ROOT_DIR/deploy/preprod.sh" >/tmp/image-site-preprod-usage.txt 2>&1; then
  fail "deploy/preprod.sh should require a command"
else
  ok "deploy/preprod.sh exposes command usage"
fi
if rg -q "init-env|backup-db|restore-db|backup-files|backup-all|migrate|migrate-check|migrate-check-static|verify-artifacts|doctor-report|doctor" "$ROOT_DIR/deploy/preprod.sh"; then
  ok "deploy script includes migrate, migrate-check, static migration check, backup, restore and doctor commands"
else
  fail "deploy script is missing operations commands"
fi
check_migration_contains "deploy/preprod.sh" "init-env" "deploy script can generate preprod env"
check_migration_contains "deploy/preprod.sh" "chmod 600" "generated preprod env is private"
check_migration_contains "deploy/preprod.sh" "MINIO_ROOT_PASSWORD" "init-env generates MinIO root password"
check_migration_contains "deploy/preprod.sh" "S3_SECRET_KEY" "init-env generates S3 sandbox secret"
check_migration_contains "deploy/preprod.sh" "uat-bundle" "deploy script can download UAT acceptance bundle"
check_migration_contains "deploy/preprod.sh" "uat-smoke" "deploy script can run preprod UAT smoke checks"
check_migration_contains "deploy/preprod.sh" "web workspace page" "UAT smoke checks user workspace page"
check_migration_contains "deploy/preprod.sh" "admin external services page" "UAT smoke checks external services page"
check_migration_contains "deploy/preprod.sh" "external services requirements" "UAT smoke checks external service checklist"
check_migration_contains "deploy/preprod.sh" "storage sandbox write-delete result" "UAT smoke checks storage sandbox write/delete"
check_migration_contains "deploy/preprod.sh" "admin artifact verification" "UAT smoke checks artifact verification API"
check_migration_contains "deploy/preprod.sh" "ordinary token blocked uat bundle" "UAT smoke checks admin permission boundary"
check_migration_contains "deploy/preprod.sh" "uat bundle operator handoff" "UAT smoke validates operator handoff in acceptance bundle"
check_migration_contains "deploy/preprod.sh" "acceptance_artifact_count" "UAT smoke reports acceptance artifact count"
check_migration_contains "deploy/preprod.sh" "operator_handoff" "UAT smoke reports handoff next action"
check_migration_contains "deploy/preprod.sh" "verify-artifacts" "deploy script can verify UAT and backup artifacts"
check_migration_contains "deploy/preprod.sh" "doctor-report" "deploy script can archive preprod doctor report"
check_migration_contains "deploy/preprod.sh" "preprod-doctor-report" "doctor report writes an auditable report"
check_migration_contains "deploy/preprod.sh" "preprod-artifact-check" "artifact verification writes an auditable report"
check_migration_contains "deploy/preprod.sh" "manifest sha256 matches" "artifact verification checks manifest checksums"
check_migration_contains "deploy/preprod.sh" "uat bundle required files" "artifact verification checks UAT bundle contents"
check_migration_contains "deploy/preprod.sh" "uat bundle sandbox handoff" "artifact verification checks sandbox handoff checklist"
check_migration_contains "deploy/preprod.sh" "artifact-verification" "artifact verification requires the artifact-verification bundle file"
check_migration_contains "deploy/preprod.sh" "server', 'data', 'backups" "artifact verification scans local admin backup directory"
check_migration_contains "deploy/preprod.sh" "preprod migration report exists" "artifact verification checks migration report artifact"
check_migration_contains "deploy/preprod.sh" "preprod doctor report exists" "artifact verification checks doctor report artifact"
check_migration_contains "deploy/preprod.sh" "preprod restore drill report exists" "artifact verification checks restore drill report artifact"
check_migration_contains "deploy/preprod.sh" "ci local report exists" "artifact verification checks local CI report artifact"
check_migration_contains "server/internal/app/artifact_verification.go" "DoctorReports" "backend artifact summary includes doctor reports"
check_migration_contains "server/internal/app/artifact_verification.go" "MigrationReports" "backend artifact summary includes migration reports"
check_migration_contains "server/internal/app/artifact_verification.go" "RestoreDrillReports" "backend artifact summary includes restore drill reports"
check_migration_contains "server/internal/app/artifact_verification.go" "CIReports" "backend artifact summary includes CI reports"
check_migration_contains "server/internal/app/artifact_verification.go" "BuildArtifactVerification" "backend can verify artifacts from admin API"
check_migration_contains "server/internal/app/artifact_verification.go" "writeLocalArtifactManifest" "backend writes local backup manifests"
check_migration_contains "server/internal/app/admin_ops_handlers.go" "/artifacts/verification" "admin artifact verification API exists"
check_migration_contains "web/app/pages/admin/backups.vue" "校验归档" "backup center exposes artifact verification button"
check_migration_contains "web/app/pages/admin/backups.vue" "ci_reports" "backup center shows CI report count"
check_migration_contains "scripts/ci-local.sh" "ci-local-report" "local CI writes an auditable report"
check_migration_contains "scripts/ci-local.sh" "write_manifest" "local CI writes a report manifest"
check_migration_contains "web/package.json" "ensure-public-assets.mjs" "frontend build verifies Nuxt public assets"
check_migration_contains "web/scripts/ensure-public-assets.mjs" "Nuxt public assets verified" "frontend asset verifier confirms public output"
check_migration_contains "deploy/preprod.sh" "preprod_migration_check" "deploy script can verify migrated Postgres schema"
check_migration_contains "deploy/preprod.sh" "preprod-migration-check" "migration check writes an auditable report"
check_migration_contains "deploy/preprod.sh" "preprod_migration_static_check" "deploy script can write static migration report without Docker"
check_migration_contains "deploy/preprod.sh" "static-sql" "static migration report is clearly labeled"
check_migration_contains "deploy/preprod.sh" "ARTIFACT_CHECK_REQUIRE_LIVE_MIGRATION" "artifact check can require live Postgres migration report"
check_migration_contains "deploy/preprod.sh" "app_recharge_orders_status_check" "migration check verifies order status constraint"
check_migration_contains "deploy/preprod.sh" "app_tasks_status_check" "migration check verifies task status constraint"
check_migration_contains "deploy/preprod.sh" "app_payment_callbacks_status_check" "migration check verifies payment callback constraint"
check_migration_contains "deploy/preprod.sh" "app_model_calls_status_check" "migration check verifies model call constraint"
check_migration_contains "deploy/preprod.sh" "app_notifications_status_check" "migration check verifies notification constraint"
check_migration_contains "deploy/preprod.sh" "idx_app_uat_runs_status_created_at" "migration check verifies UAT run index"
check_migration_contains "deploy/preprod.sh" "idx_app_uat_runs_actor_created_at" "migration check verifies UAT actor audit index"
check_migration_contains "server/internal/app/uat.go" "BuildUATAcceptanceBundle" "UAT acceptance bundle builder exists"
check_migration_contains "server/internal/app/uat.go" "BuildUATDeliveryChecklist" "UAT delivery checklist builder exists"
check_migration_contains "server/internal/app/uat.go" "\"delivery-checklist\"" "UAT acceptance bundle includes delivery checklist"
check_migration_contains "server/internal/app/uat.go" "BuildUATHandoffGuide" "UAT operator handoff guide builder exists"
check_migration_contains "server/internal/app/uat.go" "\"operator-handoff\"" "UAT acceptance bundle includes operator handoff"
check_migration_contains "server/internal/app/uat.go" "BuildUATOperatorRunbook" "UAT operator runbook builder exists"
check_migration_contains "server/internal/app/uat.go" "\"operator-runbook\"" "UAT acceptance bundle includes operator runbook"
check_migration_contains "server/internal/app/artifact_verification.go" "\"operator-runbook\"" "artifact verification requires operator runbook"
check_migration_contains "server/internal/app/uat.go" "BuildUATEvidenceMatrix" "UAT evidence matrix builder exists"
check_migration_contains "server/internal/app/uat.go" "\"evidence-matrix\"" "UAT acceptance bundle includes evidence matrix"
check_migration_contains "server/internal/app/artifact_verification.go" "\"evidence-matrix\"" "artifact verification requires evidence matrix"
check_migration_contains "server/internal/app/external_services.go" "BuildSandboxCredentialMatrix" "sandbox credential matrix builder exists"
check_migration_contains "server/internal/app/external_services.go" "BuildSandboxCredentialHandoff" "sandbox credential handoff builder exists"
check_migration_contains "server/internal/app/uat.go" "\"sandbox-credential-matrix\"" "UAT acceptance bundle includes sandbox credential matrix"
check_migration_contains "server/internal/app/uat.go" "\"sandbox-handoff\"" "UAT acceptance bundle includes sandbox handoff"
check_migration_contains "server/internal/app/artifact_verification.go" "\"sandbox-credential-matrix\"" "artifact verification requires sandbox credential matrix"
check_migration_contains "server/internal/app/artifact_verification.go" "\"sandbox-handoff\"" "artifact verification requires sandbox handoff"
check_migration_contains "server/internal/app/uat.go" "\"artifact-verification\"" "UAT acceptance bundle includes artifact verification"
check_migration_contains "server/internal/app/uat.go" "BuildExternalServicesSnapshot" "UAT acceptance report includes external service diagnostics"
check_migration_contains "server/internal/app/uat.go" "\"external-services\"" "UAT acceptance bundle includes external service snapshot"
check_migration_contains "server/internal/app/external_services.go" "ExternalServiceRequirement" "external service API exposes setup checklist"
check_migration_contains "server/internal/app/external_services.go" "paymentServiceRequirements" "payment sandbox checklist is defined"
check_migration_contains "server/internal/app/external_services.go" "storageServiceRequirements" "object storage checklist is defined"
check_migration_contains "server/internal/app/external_services.go" "runS3CompatibleStorageSandbox" "object storage sandbox writes and deletes S3-compatible test file"
check_migration_contains "server/internal/app/external_services.go" "storageTestMatchesConfig" "storage readiness is tied to current storage config"
check_migration_contains "server/internal/app/uat.go" "MissingRequired" "UAT acceptance summary counts missing external service requirements"
check_migration_contains "server/internal/app/admin_ops_handlers.go" "/uat/acceptance-bundle" "admin UAT bundle API exists"
check_migration_contains "deploy/docker-compose.preprod.yml" "mailpit" "compose includes Mailpit SMTP sandbox"
check_migration_contains "server/internal/app/external_services.go" "sendSMTPSandboxMessage" "SMTP sandbox sends a Mailpit test message"
check_migration_contains "deploy/preprod.sh" "RESTORE_CONFIRM=YES" "restore requires explicit confirmation"
check_migration_contains "deploy/preprod.sh" "creating safety backup before restore" "restore creates safety backup"
check_migration_contains "deploy/preprod.sh" "restore-drill" "deploy script can validate a restore dump without writing data"
check_migration_contains "deploy/preprod.sh" "restore-drill-backup" "deploy script can validate an admin backup snapshot without writing data"
check_migration_contains "deploy/preprod.sh" "runtime snapshot manifest sha256" "backup restore drill validates manifest checksum"
check_migration_contains "deploy/preprod.sh" "RESTORE_DRILL_CONFIRM=YES" "restore drill requires explicit confirmation"
check_migration_contains "deploy/preprod.sh" "creating safety backup before migration" "migration creates safety backup"
check_migration_contains "deploy/preprod.sh" "MIGRATE_SKIP_PRE_BACKUP" "migration backup skip is explicit"
check_migration_contains "deploy/preprod.sh" ".manifest.json" "backup writes manifest"

tmp_env_dir="$(mktemp -d)"
trap 'rm -rf "$tmp_env_dir"' EXIT
tmp_env_file="$tmp_env_dir/.env.preprod"
if ENV_FILE="$tmp_env_file" ENV_TEMPLATE="$ROOT_DIR/.env.preprod.example" bash "$ROOT_DIR/deploy/preprod.sh" init-env >/tmp/image-site-preprod-init-env.txt 2>&1; then
  ok "init-env generates a preprod env file"
else
  fail "init-env failed to generate a preprod env file"
fi
if [[ -f "$tmp_env_file" ]]; then
  generated_mode="$(file_mode "$tmp_env_file")"
  if [[ "$generated_mode" == "600" ]]; then
    ok "init-env output is chmod 600"
  else
    fail "init-env output must be chmod 600 (got $generated_mode)"
  fi
  generated_jwt="$(grep -E "^JWT_SECRET=" "$tmp_env_file" | tail -n 1 | cut -d= -f2-)"
  generated_key="$(grep -E "^APP_CONFIG_ENCRYPTION_KEY=" "$tmp_env_file" | tail -n 1 | cut -d= -f2-)"
  generated_db="$(grep -E "^DB_PASSWORD=" "$tmp_env_file" | tail -n 1 | cut -d= -f2-)"
  generated_minio="$(grep -E "^MINIO_ROOT_PASSWORD=" "$tmp_env_file" | tail -n 1 | cut -d= -f2-)"
  generated_s3="$(grep -E "^S3_SECRET_KEY=" "$tmp_env_file" | tail -n 1 | cut -d= -f2-)"
  if [[ ${#generated_jwt} -ge 96 && ${#generated_key} -ge 96 && ${#generated_db} -ge 64 && ${#generated_minio} -ge 64 && "$generated_minio" == "$generated_s3" ]]; then
    ok "init-env generates strong default secrets, including MinIO/S3"
  else
    fail "init-env generated secrets are shorter than expected"
  fi
  if ENV_FILE="$tmp_env_file" ENV_TEMPLATE="$ROOT_DIR/.env.preprod.example" bash "$ROOT_DIR/deploy/preprod.sh" init-env >/tmp/image-site-preprod-init-env-overwrite.txt 2>&1; then
    fail "init-env should refuse to overwrite an existing env file"
  else
    ok "init-env refuses accidental overwrite"
  fi
fi

printf "\n[preprod-doctor] warnings=%d failures=%d\n" "$warnings" "$failures"
if [[ "$failures" -gt 0 ]]; then
  exit 1
fi
