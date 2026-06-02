#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ENV_FILE="${ENV_FILE:-$ROOT_DIR/.env.preprod}"
COMPOSE_FILE="${COMPOSE_FILE:-$ROOT_DIR/deploy/docker-compose.preprod.yml}"
PROJECT_NAME="${PROJECT_NAME:-image-site}"

usage() {
  cat <<'USAGE'
Usage:
  deploy/preprod.sh init-env|up|down|restart|ps|logs|pull|build|config|migrate|migrate-check|migrate-check-static|backup-db|backup-files|backup-all|restore-db <dump.sql.gz>|restore-drill <dump.sql.gz>|restore-drill-backup <backup.json>|uat-bundle|uat-smoke|sandbox-handoff|verify-artifacts|doctor-report|doctor|doctor-static

Environment:
  ENV_FILE=/path/to/.env.preprod
  ENV_TEMPLATE=/path/to/.env.preprod.example
  INIT_ENV_OVERWRITE=YES   # optional, required to replace an existing env file
  PROJECT_NAME=image-site
  ADMIN_TOKEN=...           # required for uat-bundle/uat-smoke unless DEV_ADMIN_ACCESS_TOKEN is usable
  USER_TOKEN=...            # optional for uat-smoke permission boundary check
  API_BASE=http://host:port # optional override for uat-bundle/uat-smoke
  WEB_BASE=http://host:port # optional override for uat-smoke
  MIGRATE_SKIP_PRE_BACKUP=1 # optional, not recommended, skip safety backup before migrate
  RESTORE_CONFIRM=YES      # required for restore-db
  RESTORE_SKIP_PRE_BACKUP=1 # optional, not recommended
  RESTORE_DRILL_CONFIRM=YES # required for restore-drill/restore-drill-backup; validates backup readability without writing database
  ARTIFACT_CHECK_REQUIRE_BACKUP=true # optional, fail when no backup manifests exist
  ARTIFACT_CHECK_REQUIRE_DOCTOR=true # optional, fail when no doctor report exists
  ARTIFACT_CHECK_REQUIRE_MIGRATION=true # optional, fail when no migration check report exists
  ARTIFACT_CHECK_REQUIRE_LIVE_MIGRATION=true # optional, fail when latest migration report is static-only
  ARTIFACT_CHECK_REQUIRE_RESTORE_DRILL=true # optional, fail when no restore drill report exists
  ARTIFACT_CHECK_REQUIRE_SMOKE=true  # optional, fail when no preprod smoke report exists
  ARTIFACT_CHECK_REQUIRE_CI=true     # optional, fail when no local CI report exists
  DOCTOR_REPORT_ALLOW_NO_DOCKER=true # optional, write static doctor report without Docker

Notes:
  sandbox-handoff exports a sanitized real sandbox parameter checklist. It only writes field names,
  locations and safety notes; it never writes secret values.
USAGE
}

compose() {
  if command -v docker >/dev/null 2>&1 && docker compose version >/dev/null 2>&1; then
    docker compose --project-name "$PROJECT_NAME" --env-file "$ENV_FILE" -f "$COMPOSE_FILE" "$@"
    return
  fi
  if command -v docker-compose >/dev/null 2>&1; then
    docker-compose --project-name "$PROJECT_NAME" --env-file "$ENV_FILE" -f "$COMPOSE_FILE" "$@"
    return
  fi
  echo "Docker Compose is required." >&2
  exit 1
}

require_env() {
  if [[ ! -f "$ENV_FILE" ]]; then
    echo "Missing env file: $ENV_FILE" >&2
    echo "Create it with: ENV_FILE=$ENV_FILE bash deploy/preprod.sh init-env" >&2
    exit 1
  fi
}

backup_dir() {
  mkdir -p "$ROOT_DIR/backups"
  printf "%s" "$ROOT_DIR/backups"
}

timestamp() {
  date +%Y%m%d-%H%M%S
}

sha_file() {
  if command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "$1" | awk '{print $1}'
    return
  fi
  sha256sum "$1" | awk '{print $1}'
}

random_hex() {
  local bytes="$1"
  if command -v openssl >/dev/null 2>&1; then
    openssl rand -hex "$bytes"
    return
  fi
  if command -v node >/dev/null 2>&1; then
    node -e "process.stdout.write(require('crypto').randomBytes(Number(process.argv[1])).toString('hex'))" "$bytes"
    return
  fi
  echo "openssl or node is required to generate secure secrets." >&2
  exit 1
}

init_env_file() {
  local template="${ENV_TEMPLATE:-$ROOT_DIR/.env.preprod.example}"
  if [[ ! -f "$template" ]]; then
    echo "Missing env template: $template" >&2
    exit 1
  fi
  if [[ -f "$ENV_FILE" && "${INIT_ENV_OVERWRITE:-}" != "YES" ]]; then
    echo "Env file already exists: $ENV_FILE" >&2
    echo "Re-run with INIT_ENV_OVERWRITE=YES only if you want to replace it." >&2
    exit 1
  fi

  local jwt_secret config_key db_password minio_password tmp
  jwt_secret="$(random_hex 48)"
  config_key="$(random_hex 48)"
  db_password="$(random_hex 32)"
  minio_password="$(random_hex 32)"
  tmp="$(mktemp)"
  mkdir -p "$(dirname "$ENV_FILE")"

  while IFS= read -r line || [[ -n "$line" ]]; do
    case "$line" in
      JWT_SECRET=*) printf "JWT_SECRET=%s\n" "$jwt_secret" ;;
      APP_CONFIG_ENCRYPTION_KEY=*) printf "APP_CONFIG_ENCRYPTION_KEY=%s\n" "$config_key" ;;
      DB_PASSWORD=*) printf "DB_PASSWORD=%s\n" "$db_password" ;;
      MINIO_ROOT_PASSWORD=*) printf "MINIO_ROOT_PASSWORD=%s\n" "$minio_password" ;;
      S3_SECRET_KEY=*) printf "S3_SECRET_KEY=%s\n" "$minio_password" ;;
      *) printf "%s\n" "$line" ;;
    esac
  done < "$template" > "$tmp"

  mv "$tmp" "$ENV_FILE"
  chmod 600 "$ENV_FILE"
  echo "created $ENV_FILE"
  echo "next: edit domains, then run ENV_FILE=$ENV_FILE bash deploy/preprod.sh doctor-static"
}

write_manifest() {
  local file="$1"
  local kind="$2"
  local size checksum
  size="$(wc -c < "$file" | tr -d " ")"
  checksum="$(sha_file "$file")"
  cat > "$file.manifest.json" <<EOF
{
  "kind": "$kind",
  "project": "$PROJECT_NAME",
  "env_file": "$ENV_FILE",
  "file": "$(basename "$file")",
  "size_bytes": $size,
  "sha256": "$checksum",
  "created_at": "$(date -u +%Y-%m-%dT%H:%M:%SZ)"
}
EOF
  echo "$file.manifest.json"
}

backup_database() {
  local output
  output="$(backup_dir)/postgres-$(timestamp).sql.gz"
  compose exec -T postgres sh -lc 'pg_dump -U "$POSTGRES_USER" "$POSTGRES_DB"' | gzip > "$output"
  write_manifest "$output" "postgres-dump" >/dev/null
  echo "$output"
}

backup_files() {
  local output
  output="$(backup_dir)/files-$(timestamp).tar.gz"
  compose run --rm --no-deps api sh -lc 'tar -czf - /app/data /app/uploads /app/generated 2>/dev/null' > "$output"
  write_manifest "$output" "runtime-files" >/dev/null
  echo "$output"
}

load_env_value() {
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

download_uat_bundle() {
  local api_base token output status
  api_base="${API_BASE:-$(load_env_value APP_PUBLIC_BASE_URL)}"
  token="${ADMIN_TOKEN:-$(load_env_value DEV_ADMIN_ACCESS_TOKEN)}"
  if [[ -z "$api_base" ]]; then
    echo "API_BASE or APP_PUBLIC_BASE_URL is required." >&2
    exit 1
  fi
  if [[ -z "$token" ]]; then
    echo "ADMIN_TOKEN is required for uat-bundle." >&2
    exit 1
  fi
  mkdir -p "$ROOT_DIR/output"
  output="$ROOT_DIR/output/uat-acceptance-bundle-$(timestamp).json"
  status="$(curl --noproxy "*" -sS -o "$output" -w "%{http_code}" \
    -H "Authorization: Bearer $token" \
    "$api_base/api/admin/uat/acceptance-bundle")"
  if [[ "$status" != "200" ]]; then
    cat "$output" >&2 || true
    echo "uat-bundle expected HTTP 200, got $status" >&2
    exit 1
  fi
  write_manifest "$output" "uat-acceptance-bundle" >/dev/null
  echo "$output"
  echo "$output.manifest.json"
}

http_status() {
  local url="$1"
  shift
  curl --noproxy "*" -sS -o /tmp/image-site-preprod-smoke-response.txt -w "%{http_code}" "$@" "$url"
}

preprod_uat_smoke() {
  local api_base web_base admin_token user_token output checks_json status body ready verdict
  local storage_test_status storage_test_summary storage_test_result
  local bundle_summary artifact_count handoff_status handoff_next_action handoff_steps_json
  local handoff_check_status artifact_check_status
  api_base="${API_BASE:-$(load_env_value APP_PUBLIC_BASE_URL)}"
  web_base="${WEB_BASE:-$(load_env_value WEB_PUBLIC_BASE_URL)}"
  admin_token="${ADMIN_TOKEN:-$(load_env_value DEV_ADMIN_ACCESS_TOKEN)}"
  user_token="${USER_TOKEN:-$(load_env_value DEV_USER_ACCESS_TOKEN)}"
  if [[ -z "$api_base" ]]; then
    echo "API_BASE or APP_PUBLIC_BASE_URL is required." >&2
    exit 1
  fi
  if [[ -z "$web_base" ]]; then
    web_base="http://127.0.0.1:$(load_env_value WEB_PORT)"
  fi
  if [[ "$web_base" == "http://127.0.0.1:" || "$web_base" == "https://127.0.0.1:" ]]; then
    web_base=""
  fi
  if [[ -z "$web_base" ]]; then
    echo "WEB_BASE or WEB_PUBLIC_BASE_URL is required for uat-smoke." >&2
    exit 1
  fi
  if [[ -z "$admin_token" ]]; then
    echo "ADMIN_TOKEN is required for uat-smoke." >&2
    exit 1
  fi
  mkdir -p "$ROOT_DIR/output"
  output="$ROOT_DIR/output/preprod-uat-smoke-$(timestamp).json"
  checks_json="[]"
  append_check() {
    local name="$1"
    local expected="$2"
    local actual="$3"
    local ok="false"
    if [[ "$expected" == "$actual" ]]; then
      ok="true"
    fi
    checks_json="$(CHECKS_JSON="$checks_json" NAME="$name" EXPECTED="$expected" ACTUAL="$actual" OK="$ok" node <<'NODE'
const checks = JSON.parse(process.env.CHECKS_JSON);
checks.push({
  name: process.env.NAME,
  expected_status: Number(process.env.EXPECTED),
  actual_status: Number(process.env.ACTUAL),
  ok: process.env.OK === 'true'
});
process.stdout.write(JSON.stringify(checks));
NODE
)"
    if [[ "$ok" == "true" ]]; then
      echo "[ok] $name $actual"
    else
      echo "[fail] $name expected $expected got $actual" >&2
    fi
  }

  status="$(http_status "$api_base/api/health")"
  append_check "api health" "200" "$status"
  status="$(http_status "$web_base/")"
  append_check "web home" "200" "$status"
  status="$(http_status "$web_base/login")"
  append_check "web login page" "200" "$status"
  status="$(http_status "$web_base/register")"
  append_check "web register page" "200" "$status"
  status="$(http_status "$web_base/workspace")"
  append_check "web workspace page" "200" "$status"
  status="$(http_status "$web_base/billing")"
  append_check "web billing page" "200" "$status"
  status="$(http_status "$web_base/admin/uat")"
  append_check "admin uat page" "200" "$status"
  status="$(http_status "$web_base/admin/external-services")"
  append_check "admin external services page" "200" "$status"
  status="$(http_status "$web_base/admin/launch-readiness")"
  append_check "admin launch readiness page" "200" "$status"
  status="$(http_status "$api_base/api/admin/launch-readiness" -H "Authorization: Bearer $admin_token")"
  append_check "admin launch readiness" "200" "$status"
  status="$(http_status "$api_base/api/admin/persistence-health" -H "Authorization: Bearer $admin_token")"
  append_check "admin persistence health" "200" "$status"
  status="$(http_status "$api_base/api/admin/external-services" -H "Authorization: Bearer $admin_token")"
  body="$(cat /tmp/image-site-preprod-smoke-response.txt 2>/dev/null || true)"
  append_check "admin external services" "200" "$status"
  external_requirements_status="500"
  if [[ "$status" == "200" ]]; then
    external_requirements_status="$(BODY="$body" node <<'NODE'
try {
  const response = JSON.parse(process.env.BODY || '{}');
  const services = response.data?.services || [];
  const ok = services.length > 0 && services.every((item) => Array.isArray(item.requirements) && item.requirements.length > 0);
  process.stdout.write(ok ? '200' : '500');
} catch (error) {
  process.stdout.write('500');
}
NODE
)"
  fi
  append_check "external services requirements" "200" "$external_requirements_status"
  status="$(http_status "$api_base/api/admin/external-services/test" -H "Authorization: Bearer $admin_token" -H "Content-Type: application/json" -d '{"service":"storage","action":"permission_check"}')"
  body="$(cat /tmp/image-site-preprod-smoke-response.txt 2>/dev/null || true)"
  append_check "storage sandbox write-delete api" "200" "$status"
  storage_test_status="500"
  storage_test_result="{}"
  if [[ "$status" == "200" ]]; then
    printf "%s" "$body" >/tmp/image-site-storage-test-response.json
    storage_test_summary="$(RESPONSE_FILE=/tmp/image-site-storage-test-response.json node <<'NODE'
const fs = require('fs');
try {
  const response = JSON.parse(fs.readFileSync(process.env.RESPONSE_FILE, 'utf8') || '{}');
  const data = response.data || {};
  const metadata = data.metadata || {};
  const ok = data.status === 'ready' && metadata.write_test === true && (metadata.deleted === true || metadata.provider === 'local');
  process.stdout.write(JSON.stringify({
    status: ok ? 200 : 500,
    result: {
      service: data.service || 'storage',
      mode: data.mode || '',
      message: data.message || '',
      provider: metadata.provider || '',
      bucket: metadata.bucket || '',
      object_enabled: metadata.object_enabled === true,
      write_test: metadata.write_test === true,
      deleted: metadata.deleted === true,
      test_key: metadata.test_key || metadata.test_file || ''
    }
  }));
} catch (error) {
  process.stdout.write(JSON.stringify({ status: 500, result: {} }));
}
NODE
)"
    storage_test_status="$(SUMMARY="$storage_test_summary" node -e 'const s=JSON.parse(process.env.SUMMARY); process.stdout.write(String(s.status || 500));')"
    storage_test_result="$(SUMMARY="$storage_test_summary" node -e 'const s=JSON.parse(process.env.SUMMARY); process.stdout.write(JSON.stringify(s.result || {}));')"
  fi
  append_check "storage sandbox write-delete result" "200" "$storage_test_status"
  status="$(http_status "$api_base/api/admin/core-workflow" -H "Authorization: Bearer $admin_token")"
  append_check "admin core workflow" "200" "$status"
  status="$(http_status "$api_base/api/admin/artifacts/verification" -H "Authorization: Bearer $admin_token")"
  append_check "admin artifact verification" "200" "$status"
  status="$(http_status "$api_base/api/admin/uat/acceptance-bundle" -H "Authorization: Bearer $admin_token")"
  body="$(cat /tmp/image-site-preprod-smoke-response.txt 2>/dev/null || true)"
  append_check "admin uat acceptance bundle" "200" "$status"
  ready="false"
  verdict=""
  artifact_count="0"
  handoff_status=""
  handoff_next_action=""
  handoff_steps_json="[]"
  handoff_check_status="500"
  artifact_check_status="500"
  if [[ "$status" == "200" ]]; then
    printf "%s" "$body" >/tmp/image-site-uat-bundle-response.json
    bundle_summary="$(RESPONSE_FILE=/tmp/image-site-uat-bundle-response.json node <<'NODE'
const fs = require('fs');
try {
  const response = JSON.parse(fs.readFileSync(process.env.RESPONSE_FILE, 'utf8') || '{}');
  const data = response.data || {};
  const files = Array.isArray(data.files) ? data.files : [];
  const handoffFile = files.find((item) => item && item.kind === 'operator-handoff');
  const handoff = handoffFile?.content || data.uat?.operator_handoff || {};
  const steps = Array.isArray(handoff.steps) ? handoff.steps : [];
  const requiredSteps = ['environment', 'sandbox', 'workflow', 'archive'];
  const hasRequiredSteps = requiredSteps.every((key) => steps.some((step) => step?.key === key));
  const handoffOk = Boolean(handoffFile && handoff.next_action && hasRequiredSteps);
  const artifactCount = Number(data.manifest?.artifact_count || files.length || 0);
  process.stdout.write(JSON.stringify({
    ready: Boolean(data.ready),
    verdict: data.verdict || '',
    artifact_count: artifactCount,
    artifact_check_status: artifactCount >= 8 ? 200 : 500,
    handoff_status: handoff.status || '',
    handoff_next_action: handoff.next_action || '',
    handoff_steps: steps
      .map((step) => ({
        key: step?.key || '',
        status: step?.status || '',
        action: step?.action || ''
      }))
      .filter((step) => step.key),
    handoff_check_status: handoffOk ? 200 : 500
  }));
} catch (error) {
  process.stdout.write(JSON.stringify({
    ready: false,
    verdict: '',
    artifact_count: 0,
    artifact_check_status: 500,
    handoff_status: '',
    handoff_next_action: '',
    handoff_steps: [],
    handoff_check_status: 500
  }));
}
NODE
)"
    ready="$(SUMMARY="$bundle_summary" node -e 'const s=JSON.parse(process.env.SUMMARY); process.stdout.write(String(!!s.ready));')"
    verdict="$(SUMMARY="$bundle_summary" node -e 'const s=JSON.parse(process.env.SUMMARY); process.stdout.write(s.verdict || "");')"
    artifact_count="$(SUMMARY="$bundle_summary" node -e 'const s=JSON.parse(process.env.SUMMARY); process.stdout.write(String(s.artifact_count || 0));')"
    artifact_check_status="$(SUMMARY="$bundle_summary" node -e 'const s=JSON.parse(process.env.SUMMARY); process.stdout.write(String(s.artifact_check_status || 500));')"
    handoff_status="$(SUMMARY="$bundle_summary" node -e 'const s=JSON.parse(process.env.SUMMARY); process.stdout.write(s.handoff_status || "");')"
    handoff_next_action="$(SUMMARY="$bundle_summary" node -e 'const s=JSON.parse(process.env.SUMMARY); process.stdout.write(s.handoff_next_action || "");')"
    handoff_steps_json="$(SUMMARY="$bundle_summary" node -e 'const s=JSON.parse(process.env.SUMMARY); process.stdout.write(JSON.stringify(s.handoff_steps || []));')"
    handoff_check_status="$(SUMMARY="$bundle_summary" node -e 'const s=JSON.parse(process.env.SUMMARY); process.stdout.write(String(s.handoff_check_status || 500));')"
    printf "%s" "$body" > "$ROOT_DIR/output/uat-acceptance-bundle-latest.json"
    write_manifest "$ROOT_DIR/output/uat-acceptance-bundle-latest.json" "uat-acceptance-bundle" >/dev/null
  fi
  append_check "uat bundle artifact count" "200" "$artifact_check_status"
  append_check "uat bundle operator handoff" "200" "$handoff_check_status"
  if [[ -n "$user_token" ]]; then
    status="$(http_status "$api_base/api/admin/uat/acceptance-bundle" -H "Authorization: Bearer $user_token")"
    append_check "ordinary token blocked uat bundle" "403" "$status"
  fi

  CHECKS_JSON="$checks_json" READY="$ready" VERDICT="$verdict" ARTIFACT_COUNT="$artifact_count" HANDOFF_STATUS="$handoff_status" HANDOFF_NEXT_ACTION="$handoff_next_action" HANDOFF_STEPS_JSON="$handoff_steps_json" STORAGE_TEST_RESULT="$storage_test_result" API_BASE_VALUE="$api_base" WEB_BASE_VALUE="$web_base" node <<'NODE' > "$output"
const checks = JSON.parse(process.env.CHECKS_JSON);
const failed = checks.filter((item) => !item.ok);
let handoffSteps = [];
try {
  handoffSteps = JSON.parse(process.env.HANDOFF_STEPS_JSON || '[]');
} catch (error) {
  handoffSteps = [];
}
let storageSandbox = {};
try {
  storageSandbox = JSON.parse(process.env.STORAGE_TEST_RESULT || '{}');
} catch (error) {
  storageSandbox = {};
}
const report = {
  kind: 'image-site-preprod-uat-smoke-v1',
  api_base: process.env.API_BASE_VALUE,
  web_base: process.env.WEB_BASE_VALUE,
  pass: failed.length === 0,
  acceptance_ready: process.env.READY === 'true',
  acceptance_verdict: process.env.VERDICT || '',
  acceptance_artifact_count: Number(process.env.ARTIFACT_COUNT || 0),
  operator_handoff: {
    status: process.env.HANDOFF_STATUS || '',
    next_action: process.env.HANDOFF_NEXT_ACTION || '',
    steps: handoffSteps
  },
  storage_sandbox: storageSandbox,
  checks,
  failed,
  safeguards: [
    '不真实扣款',
    '不调用生产模型',
    '不发送商业短信',
    '只验证预生产健康、页面、管理员 UAT API、存储沙箱写删和权限边界'
  ],
  generated_at: new Date().toISOString()
};
process.stdout.write(JSON.stringify(report, null, 2));
NODE
  write_manifest "$output" "preprod-uat-smoke" >/dev/null
  echo "$output"
  echo "$output.manifest.json"
  if node -e 'const fs=require("fs"); const r=JSON.parse(fs.readFileSync(process.argv[1],"utf8")); process.exit(r.pass ? 0 : 1)' "$output"; then
    return 0
  fi
  exit 1
}

export_sandbox_handoff() {
  local api_base token output status body
  api_base="${API_BASE:-$(load_env_value APP_PUBLIC_BASE_URL)}"
  token="${ADMIN_TOKEN:-$(load_env_value DEV_ADMIN_ACCESS_TOKEN)}"
  if [[ -z "$api_base" ]]; then
    echo "API_BASE or APP_PUBLIC_BASE_URL is required." >&2
    exit 1
  fi
  if [[ -z "$token" ]]; then
    echo "ADMIN_TOKEN is required for sandbox-handoff." >&2
    exit 1
  fi
  mkdir -p "$ROOT_DIR/output"
  output="$ROOT_DIR/output/sandbox-handoff-check-$(timestamp).json"
  status="$(curl --noproxy "*" -sS -o /tmp/image-site-sandbox-handoff-response.txt -w "%{http_code}" \
    -H "Authorization: Bearer $token" \
    "$api_base/api/admin/external-services")"
  if [[ "$status" != "200" ]]; then
    cat /tmp/image-site-sandbox-handoff-response.txt >&2 || true
    echo "sandbox-handoff expected HTTP 200, got $status" >&2
    exit 1
  fi
  body="$(cat /tmp/image-site-sandbox-handoff-response.txt)"
  BODY="$body" API_BASE_VALUE="$api_base" node <<'NODE' > "$output"
const response = JSON.parse(process.env.BODY || '{}');
const data = response.data || {};
const matrix = Array.isArray(data.sandbox_credential_matrix) ? data.sandbox_credential_matrix : [];
const handoff = data.sandbox_credential_handoff || {};

function fieldSummary(field) {
  return {
    key: field.key || '',
    label: field.label || '',
    entry: field.entry || '',
    source: field.source || '',
    required: Boolean(field.required),
    sensitive: Boolean(field.sensitive),
    hint: field.hint || ''
  };
}

function missingFields(item, required) {
  return (Array.isArray(item.fields) ? item.fields : [])
    .filter((field) => Boolean(field.required) === required && !field.configured)
    .map(fieldSummary);
}

const services = matrix.map((item) => {
  const requiredMissing = missingFields(item, true);
  const optionalMissing = missingFields(item, false);
  return {
    key: item.key || '',
    name: item.name || '',
    category: item.category || '',
    status: item.status || '',
    required_missing: Number(item.required_missing || requiredMissing.length || 0),
    optional_missing: optionalMissing.length,
    sensitive_fields: Number(item.sensitive_fields || 0),
    server_env_fields: Number(item.server_env_fields || 0),
    admin_config_fields: Number(item.admin_config_fields || 0),
    required_server_env: requiredMissing.filter((field) => field.entry.includes('服务器')),
    required_admin_config: requiredMissing.filter((field) => field.entry.includes('后台')),
    required_sensitive: requiredMissing.filter((field) => field.sensitive),
    required_missing_fields: requiredMissing,
    optional_missing_fields: optionalMissing,
    next_action: item.next_action || '',
    config_page: item.config_page || '/admin/config-center',
    test_page: item.test_page || '/admin/external-services',
    local_fallback: item.local_fallback || ''
  };
});

services.push({
  key: 'preprod_server',
  name: '预生产服务器',
  category: '部署',
  status: 'manual',
  required_missing: 0,
  optional_missing: 0,
  sensitive_fields: 4,
  server_env_fields: 10,
  admin_config_fields: 1,
  required_server_env: [
    { key: 'APP_PUBLIC_BASE_URL', label: 'API 地址', entry: '.env.preprod', source: '预生产服务器', required: true, sensitive: false, hint: '替换 localhost' },
    { key: 'WEB_PUBLIC_BASE_URL', label: 'Web 地址', entry: '.env.preprod', source: '预生产服务器', required: true, sensitive: false, hint: '替换 localhost' },
    { key: 'APP_CORS_ALLOWED_ORIGINS', label: 'CORS 白名单', entry: '.env.preprod', source: '预生产服务器', required: true, sensitive: false, hint: '只允许明确域名' },
    { key: 'APP_STORAGE_DRIVER', label: '数据存储', entry: '.env.preprod', source: '预生产服务器', required: true, sensitive: false, hint: '预生产必须为 postgres' },
    { key: 'POSTGRES_DSN / DB_*', label: 'Postgres 连接', entry: '.env.preprod', source: '预生产服务器', required: true, sensitive: true, hint: '不要写进后台或文档' },
    { key: 'JWT_SECRET', label: 'JWT 密钥', entry: '.env.preprod', source: '预生产服务器', required: true, sensitive: true, hint: '强随机，不进后台' },
    { key: 'APP_CONFIG_ENCRYPTION_KEY', label: '配置加密密钥', entry: '.env.preprod', source: '预生产服务器', required: true, sensitive: true, hint: '用于后台配置加密' },
    { key: 'APP_ARTIFACT_DIR', label: '验收归档目录', entry: '.env.preprod', source: '预生产服务器', required: true, sensitive: false, hint: '保存 UAT 证据' },
    { key: 'APP_ARTIFACT_BACKUP_DIR', label: '备份归档目录', entry: '.env.preprod', source: '预生产服务器', required: true, sensitive: false, hint: '保存备份证据' },
    { key: 'AUTH_LOCAL_DEV_ENABLED', label: '本地登录开关', entry: '.env.preprod', source: '预生产服务器', required: true, sensitive: false, hint: '正式 UAT 前应关闭默认模拟登录' }
  ],
  required_admin_config: [
    { key: 'cors_allowed_origins', label: '后台 CORS 域名', entry: '后台配置中心', source: '安全配置', required: true, sensitive: false, hint: '与服务器域名保持一致' }
  ],
  required_sensitive: [
    { key: 'POSTGRES_DSN / DB_*', label: 'Postgres 连接', entry: '.env.preprod', source: '预生产服务器', required: true, sensitive: true, hint: '不要写进后台或文档' },
    { key: 'JWT_SECRET', label: 'JWT 密钥', entry: '.env.preprod', source: '预生产服务器', required: true, sensitive: true, hint: '强随机，不进后台' },
    { key: 'APP_CONFIG_ENCRYPTION_KEY', label: '配置加密密钥', entry: '.env.preprod', source: '预生产服务器', required: true, sensitive: true, hint: '用于后台配置加密' }
  ],
  required_missing_fields: [],
  optional_missing_fields: [],
  next_action: '服务器信息准备好后先跑 doctor，再跑 UAT smoke。',
  config_page: '.env.preprod',
  test_page: 'deploy/preprod.sh doctor',
  local_fallback: '没有真实服务器时，可继续用本机 localhost 完成等价演练。'
});

const report = {
  kind: 'image-site-sandbox-handoff-check-v1',
  api_base: process.env.API_BASE_VALUE,
  ready: Boolean(handoff.ready),
  status: handoff.status || '',
  missing_required: Number(handoff.missing_required || 0),
  missing_optional: Number(handoff.missing_optional || 0),
  sensitive_fields: Number(handoff.sensitive_fields || 0),
  server_env_fields: Number(handoff.server_env_fields || 0),
  admin_config_fields: Number(handoff.admin_config_fields || 0),
  services,
  server_env_required: services.flatMap((service) => service.required_server_env.map((field) => ({ service: service.name, ...field }))),
  admin_config_required: services.flatMap((service) => service.required_admin_config.map((field) => ({ service: service.name, ...field }))),
  encrypted_required: services.flatMap((service) => service.required_sensitive.map((field) => ({ service: service.name, ...field }))),
  safe_entry_flow: [
    '不要把真实密钥发在聊天里，也不要写进代码或仓库文档。',
    '服务器变量只写入 .env.preprod，并保持 chmod 600。',
    '后台业务密钥在 /admin/config-center 填写，保存后由后端加密。',
    '前端只显示脱敏值；重新填写表示覆盖，留空表示清空。',
    '保存草稿后发布配置，再到 /admin/external-services 测试连接。',
    '所有配置、测试连接、发布和回滚动作会写入审计日志。',
    '真实支付、生产模型和商业短信保持关闭，除非单独确认。'
  ],
  safeguards: [
    '不输出密钥值',
    '不调用真实支付',
    '不调用生产模型',
    '不发送商业短信',
    '只导出字段、入口和安全流程'
  ],
  generated_at: new Date().toISOString()
};
process.stdout.write(JSON.stringify(report, null, 2));
NODE
  write_manifest "$output" "sandbox-handoff-check" >/dev/null
  echo "$output"
  echo "$output.manifest.json"
}

verify_handoff_artifacts() {
  local output pass
  mkdir -p "$ROOT_DIR/output"
  output="$ROOT_DIR/output/preprod-artifact-check-$(timestamp).json"
  ARTIFACT_ROOT="$ROOT_DIR" \
  REQUIRE_BACKUP="${ARTIFACT_CHECK_REQUIRE_BACKUP:-false}" \
  REQUIRE_DOCTOR="${ARTIFACT_CHECK_REQUIRE_DOCTOR:-false}" \
  REQUIRE_MIGRATION="${ARTIFACT_CHECK_REQUIRE_MIGRATION:-false}" \
  REQUIRE_LIVE_MIGRATION="${ARTIFACT_CHECK_REQUIRE_LIVE_MIGRATION:-false}" \
  REQUIRE_RESTORE_DRILL="${ARTIFACT_CHECK_REQUIRE_RESTORE_DRILL:-false}" \
  REQUIRE_SMOKE="${ARTIFACT_CHECK_REQUIRE_SMOKE:-false}" \
  REQUIRE_CI="${ARTIFACT_CHECK_REQUIRE_CI:-false}" \
  node <<'NODE' > "$output"
const fs = require('fs');
const path = require('path');
const crypto = require('crypto');

const root = process.env.ARTIFACT_ROOT;
const requireBackup = ['1', 'true', 'yes', 'on'].includes(String(process.env.REQUIRE_BACKUP || '').toLowerCase());
const requireDoctor = ['1', 'true', 'yes', 'on'].includes(String(process.env.REQUIRE_DOCTOR || '').toLowerCase());
const requireMigration = ['1', 'true', 'yes', 'on'].includes(String(process.env.REQUIRE_MIGRATION || '').toLowerCase());
const requireLiveMigration = ['1', 'true', 'yes', 'on'].includes(String(process.env.REQUIRE_LIVE_MIGRATION || '').toLowerCase());
const requireRestoreDrill = ['1', 'true', 'yes', 'on'].includes(String(process.env.REQUIRE_RESTORE_DRILL || '').toLowerCase());
const requireSmoke = ['1', 'true', 'yes', 'on'].includes(String(process.env.REQUIRE_SMOKE || '').toLowerCase());
const requireCI = ['1', 'true', 'yes', 'on'].includes(String(process.env.REQUIRE_CI || '').toLowerCase());
const checks = [];

function add(name, ok, detail = {}) {
  checks.push({ name, ok: Boolean(ok), ...detail });
}

function warning(name, detail = {}) {
  checks.push({ name, ok: true, warning: true, ...detail });
}

function listFiles(dir) {
  if (!fs.existsSync(dir)) return [];
  const result = [];
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const full = path.join(dir, entry.name);
    if (entry.isDirectory()) {
      result.push(...listFiles(full));
    } else {
      result.push(full);
    }
  }
  return result;
}

function readJSON(file) {
  return JSON.parse(fs.readFileSync(file, 'utf8'));
}

function sha256(file) {
  return crypto.createHash('sha256').update(fs.readFileSync(file)).digest('hex');
}

const artifactDirs = [
  path.join(root, 'output'),
  path.join(root, 'backups'),
  path.join(root, 'server', 'data', 'backups')
];
const allFiles = artifactDirs.flatMap(listFiles);
const manifestFiles = allFiles.filter((file) => file.endsWith('.manifest.json')).sort();
const manifestKinds = new Set();
let backupManifestCount = 0;

if (manifestFiles.length === 0) {
  add('artifact manifests exist', false, { message: '没有找到 .manifest.json，先导出验收包或创建备份。' });
}

for (const manifestFile of manifestFiles) {
  const relManifest = path.relative(root, manifestFile);
  try {
    const manifest = readJSON(manifestFile);
    const targetFile = path.join(path.dirname(manifestFile), manifest.file || '');
    const relTarget = path.relative(root, targetFile);
    const exists = Boolean(manifest.file) && fs.existsSync(targetFile);
    add(`manifest target exists: ${relManifest}`, exists, { file: relTarget });
    if (!exists) continue;
    const actualSize = fs.statSync(targetFile).size;
    const actualSha = sha256(targetFile);
    const sizeOk = Number(manifest.size_bytes) === actualSize;
    const shaOk = manifest.sha256 === actualSha;
    add(`manifest size matches: ${relManifest}`, sizeOk, { expected_size: Number(manifest.size_bytes), actual_size: actualSize });
    add(`manifest sha256 matches: ${relManifest}`, shaOk, { expected_sha256: manifest.sha256 || '', actual_sha256: actualSha });
    add(`manifest kind present: ${relManifest}`, Boolean(manifest.kind), { kind: manifest.kind || '' });
    if (manifest.kind) manifestKinds.add(manifest.kind);
    if (manifest.kind === 'postgres-dump' || manifest.kind === 'runtime-files' || manifest.kind === 'runtime-snapshot') backupManifestCount += 1;
  } catch (error) {
    add(`manifest readable: ${relManifest}`, false, { message: error.message });
  }
}

if (backupManifestCount > 0) {
  add('backup manifests exist', true, { count: backupManifestCount });
} else if (requireBackup) {
  add('backup manifests exist', false, { message: '交付前需要至少一份数据库或文件备份 manifest。' });
} else {
  warning('backup manifests exist', { message: '未找到备份 manifest；正式 UAT 前建议先运行 backup-all。' });
}

const bundleFiles = allFiles
  .filter((file) => path.basename(file).startsWith('uat-acceptance-bundle') && file.endsWith('.json') && !file.endsWith('.manifest.json'))
  .sort();
if (bundleFiles.length === 0) {
  add('uat acceptance bundle exists', false, { message: '没有找到 UAT 验收包 JSON。' });
}

for (const bundleFile of bundleFiles) {
  const rel = path.relative(root, bundleFile);
  try {
    const bundle = readJSON(bundleFile);
    const data = bundle.data || bundle;
    const files = Array.isArray(data.files) ? data.files : [];
    const kinds = files.map((item) => item.kind);
    const requiredKinds = ['acceptance-report', 'human-report', 'launch-readiness', 'persistence-health', 'external-services', 'sandbox-credential-matrix', 'sandbox-handoff', 'artifact-verification', 'delivery-checklist', 'operator-handoff', 'operator-runbook', 'evidence-matrix', 'uat-panel'];
    const missingKinds = requiredKinds.filter((kind) => !kinds.includes(kind));
    const bundleCheck = (name, ok, extra = {}) => {
      if (ok || files.length === 0) {
        add(name, ok, extra);
        return;
      }
      warning(name, { ...extra, message: extra.message || '历史验收包使用旧结构；当前实时验收包会作为硬校验。' });
    };
    const handoff = files.find((item) => item.kind === 'operator-handoff')?.content || data.uat?.operator_handoff || {};
    const steps = Array.isArray(handoff.steps) ? handoff.steps : [];
    const requiredSteps = ['environment', 'sandbox', 'workflow', 'archive'];
    const missingSteps = requiredSteps.filter((key) => !steps.some((step) => step?.key === key));
    const artifactCount = Number(data.manifest?.artifact_count || files.length || 0);
    bundleCheck(`uat bundle artifact count: ${rel}`, artifactCount >= requiredKinds.length, { artifact_count: artifactCount });
    bundleCheck(`uat bundle required files: ${rel}`, missingKinds.length === 0, { missing: missingKinds });
    bundleCheck(`uat bundle operator handoff: ${rel}`, Boolean(handoff.next_action) && missingSteps.length === 0, {
      handoff_status: handoff.status || '',
      next_action: handoff.next_action || '',
      missing_steps: missingSteps
    });
    const runbook = files.find((item) => item.kind === 'operator-runbook')?.content || data.uat?.operator_runbook || {};
    const sections = Array.isArray(runbook.sections) ? runbook.sections : [];
    const sectionKeys = sections.map((section) => section?.key || '');
    const requiredSectionKeys = ['init', 'deploy', 'sandbox', 'backup', 'uat'];
    const missingRunbookSections = requiredSectionKeys.filter((key) => !sectionKeys.includes(key));
    const runbookCommands = sections.flatMap((section) => Array.isArray(section?.commands) ? section.commands : []);
    const commandText = runbookCommands.join('\n');
    const hasRequiredCommands = commandText.includes('preprod.sh migrate-check') && commandText.includes('preprod.sh verify-artifacts') && commandText.includes('restore-drill') && commandText.includes('ci-local.sh');
    bundleCheck(`uat bundle operator runbook: ${rel}`, missingRunbookSections.length === 0 && runbookCommands.length >= 8 && hasRequiredCommands, {
      missing_sections: missingRunbookSections,
      command_count: runbookCommands.length
    });
    const evidenceMatrix = files.find((item) => item.kind === 'evidence-matrix')?.content || data.uat?.evidence_matrix || [];
    const evidenceItems = Array.isArray(evidenceMatrix) ? evidenceMatrix : [];
    const evidenceKeys = evidenceItems.map((item) => item?.key || '');
    const requiredEvidenceKeys = ['preprod_environment', 'sandbox_services', 'core_workflow', 'backup_restore', 'uat_handoff'];
    const missingEvidence = requiredEvidenceKeys.filter((key) => !evidenceKeys.includes(key));
    const evidenceCommandCount = evidenceItems.flatMap((item) => Array.isArray(item?.commands) ? item.commands : []).length;
    const evidenceFileCount = evidenceItems.flatMap((item) => Array.isArray(item?.evidence_files) ? item.evidence_files : []).length;
    bundleCheck(`uat bundle evidence matrix: ${rel}`, evidenceItems.length >= 5 && missingEvidence.length === 0 && evidenceCommandCount >= 5 && evidenceFileCount >= 8, {
      missing: missingEvidence,
      evidence_count: evidenceItems.length,
      command_count: evidenceCommandCount
    });
    const credentialMatrix = files.find((item) => item.kind === 'sandbox-credential-matrix')?.content || data.external_services?.sandbox_credential_matrix || data.uat?.sandbox_credential_matrix || [];
    const credentialItems = Array.isArray(credentialMatrix) ? credentialMatrix : [];
    const credentialKeys = credentialItems.map((item) => item?.key || '');
    const requiredCredentialKeys = ['payment', 'model', 'storage', 'smtp', 'sms', 'error_tracking', 'analytics'];
    const missingCredentials = requiredCredentialKeys.filter((key) => !credentialKeys.includes(key));
    const credentialFields = credentialItems.flatMap((item) => Array.isArray(item?.fields) ? item.fields : []);
    const sensitiveFieldCount = credentialFields.filter((field) => field?.sensitive).length;
    const serverEnvFieldCount = credentialFields.filter((field) => String(field?.entry || '').includes('服务器')).length;
    const adminConfigFieldCount = credentialFields.filter((field) => String(field?.entry || '').includes('后台')).length;
    bundleCheck(`uat bundle sandbox credential matrix: ${rel}`, credentialItems.length >= 7 && missingCredentials.length === 0 && credentialFields.length >= 30 && sensitiveFieldCount >= 8 && serverEnvFieldCount >= 6 && adminConfigFieldCount >= 18, {
      missing: missingCredentials,
      credential_count: credentialItems.length,
      field_count: credentialFields.length,
      sensitive_field_count: sensitiveFieldCount,
      server_env_field_count: serverEnvFieldCount,
      admin_config_field_count: adminConfigFieldCount
    });
    const credentialHandoff = files.find((item) => item.kind === 'sandbox-handoff')?.content || data.external_services?.sandbox_credential_handoff || data.uat?.sandbox_credential_handoff || {};
    const handoffItems = Array.isArray(credentialHandoff.items) ? credentialHandoff.items : [];
    const operatorChecks = Array.isArray(credentialHandoff.required_operator_checks) ? credentialHandoff.required_operator_checks : [];
    bundleCheck(`uat bundle sandbox handoff: ${rel}`, handoffItems.length >= 7 && operatorChecks.length >= 5 && Number(credentialHandoff.services || 0) >= 7 && String(credentialHandoff.status || '') !== '' && Number(credentialHandoff.sensitive_fields || 0) >= 8 && Number(credentialHandoff.server_env_fields || 0) >= 6 && Number(credentialHandoff.admin_config_fields || 0) >= 18, {
      handoff_status: credentialHandoff.status || '',
      missing_required: Number(credentialHandoff.missing_required || 0),
      handoff_count: handoffItems.length
    });
    add(`uat bundle safeguards: ${rel}`, Array.isArray(data.manifest?.safeguards) && data.manifest.safeguards.includes('不真实扣款'), {
      safeguards: data.manifest?.safeguards || []
    });
  } catch (error) {
    add(`uat bundle readable: ${rel}`, false, { message: error.message });
  }
}

const doctorFiles = allFiles
  .filter((file) => path.basename(file).startsWith('preprod-doctor-report') && file.endsWith('.json') && !file.endsWith('.manifest.json'))
  .sort();
if (doctorFiles.length === 0) {
  if (requireDoctor) {
    add('preprod doctor report exists', false, { message: '正式交付前需要跑 doctor-report。' });
  } else {
    warning('preprod doctor report exists', { message: '未找到预生产体检报告；正式 UAT 前建议运行 doctor-report。' });
  }
}

const latestDoctorFile = doctorFiles.at(-1);
for (const doctorFile of doctorFiles.slice(-3)) {
  const rel = path.relative(root, doctorFile);
  try {
    const doctor = readJSON(doctorFile);
    const isLatest = doctorFile === latestDoctorFile;
    if (isLatest) {
      add(`latest preprod doctor pass: ${rel}`, doctor.pass === true, { summary: doctor.summary || {} });
      add(`latest preprod doctor summary: ${rel}`, Boolean(doctor.summary), { summary: doctor.summary || {} });
    } else if (doctor.pass !== true) {
      warning(`legacy preprod doctor pass: ${rel}`, { message: '旧体检报告未通过；最新报告会作为硬校验。' });
    } else {
      add(`legacy preprod doctor pass: ${rel}`, true, { summary: doctor.summary || {} });
    }
  } catch (error) {
    add(`preprod doctor readable: ${rel}`, false, { message: error.message });
  }
}

const migrationFiles = allFiles
  .filter((file) => path.basename(file).startsWith('preprod-migration-check') && file.endsWith('.json') && !file.endsWith('.manifest.json'))
  .sort();
if (migrationFiles.length === 0) {
  if (requireMigration) {
    add('preprod migration report exists', false, { message: '正式交付前需要跑 migrate-check。' });
  } else {
    warning('preprod migration report exists', { message: '未找到 Postgres 迁移体检报告；正式 UAT 前建议运行 migrate-check。' });
  }
}

const latestMigrationFile = migrationFiles.at(-1);
for (const migrationFile of migrationFiles.slice(-3)) {
  const rel = path.relative(root, migrationFile);
  try {
    const migration = readJSON(migrationFile);
    const isLatest = migrationFile === latestMigrationFile;
    if (isLatest) {
      add(`latest preprod migration pass: ${rel}`, migration.pass === true, { summary: migration.summary || {} });
      add(`latest preprod migration summary: ${rel}`, Boolean(migration.summary), { summary: migration.summary || {} });
      if (migration.mode === 'static-sql') {
        if (requireLiveMigration) {
          add(`latest preprod migration live mode: ${rel}`, false, { mode: migration.mode, message: '正式预生产交付要求连接 Postgres 后运行 migrate-check。' });
        } else {
          warning(`latest preprod migration static mode: ${rel}`, { mode: migration.mode, message: '当前是静态 SQL 体检；服务器 UAT 前仍需运行 live migrate-check。' });
        }
      } else {
        add(`latest preprod migration live mode: ${rel}`, true, { mode: migration.mode || 'postgres-live' });
      }
    } else if (migration.pass !== true) {
      warning(`legacy preprod migration pass: ${rel}`, { message: '旧迁移报告未通过；最新报告会作为硬校验。' });
    } else {
      add(`legacy preprod migration pass: ${rel}`, true, { summary: migration.summary || {} });
    }
  } catch (error) {
    add(`preprod migration readable: ${rel}`, false, { message: error.message });
  }
}

const restoreDrillFiles = allFiles
  .filter((file) => path.basename(file).startsWith('preprod-restore-drill') && file.endsWith('.json') && !file.endsWith('.manifest.json'))
  .sort();
if (restoreDrillFiles.length === 0) {
  if (requireRestoreDrill) {
    add('preprod restore drill report exists', false, { message: '正式交付前需要跑 restore-drill。' });
  } else {
    warning('preprod restore drill report exists', { message: '未找到恢复演练报告；正式 UAT 前建议运行 restore-drill。' });
  }
}

const latestRestoreDrillFile = restoreDrillFiles.at(-1);
for (const restoreDrillFile of restoreDrillFiles.slice(-3)) {
  const rel = path.relative(root, restoreDrillFile);
  try {
    const restoreDrill = readJSON(restoreDrillFile);
    const isLatest = restoreDrillFile === latestRestoreDrillFile;
    if (isLatest) {
      add(`latest preprod restore drill pass: ${rel}`, restoreDrill.pass === true, { restore_command: restoreDrill.restore_command || '' });
      add(`latest preprod restore drill command: ${rel}`, Boolean(restoreDrill.restore_command), { restore_command: restoreDrill.restore_command || '' });
    } else if (restoreDrill.pass !== true) {
      warning(`legacy preprod restore drill pass: ${rel}`, { message: '旧恢复演练未通过；最新报告会作为硬校验。' });
    } else {
      add(`legacy preprod restore drill pass: ${rel}`, true, { restore_command: restoreDrill.restore_command || '' });
    }
  } catch (error) {
    add(`preprod restore drill readable: ${rel}`, false, { message: error.message });
  }
}

const smokeFiles = allFiles
  .filter((file) => path.basename(file).startsWith('preprod-uat-smoke') && file.endsWith('.json') && !file.endsWith('.manifest.json'))
  .sort();
if (smokeFiles.length === 0) {
  if (requireSmoke) {
    add('preprod uat smoke report exists', false, { message: '正式交付前需要跑 uat-smoke。' });
  } else {
    warning('preprod uat smoke report exists', { message: '未找到 smoke 报告；正式 UAT 前建议运行 uat-smoke。' });
  }
}

const latestSmokeFile = smokeFiles.at(-1);
for (const smokeFile of smokeFiles.slice(-3)) {
  const rel = path.relative(root, smokeFile);
  try {
    const smoke = readJSON(smokeFile);
    const isLatest = smokeFile === latestSmokeFile;
    if (isLatest) {
      add(`latest preprod smoke pass: ${rel}`, smoke.pass === true, { acceptance_ready: smoke.acceptance_ready === true });
      add(`latest preprod smoke handoff: ${rel}`, Boolean(smoke.operator_handoff?.next_action), {
        handoff_status: smoke.operator_handoff?.status || '',
        next_action: smoke.operator_handoff?.next_action || ''
      });
    } else if (!smoke.operator_handoff?.next_action) {
      warning(`legacy preprod smoke handoff: ${rel}`, { message: '旧 smoke 报告没有交接指南字段，最新报告会作为硬校验。' });
    } else {
      add(`legacy preprod smoke handoff: ${rel}`, true, {
        handoff_status: smoke.operator_handoff?.status || '',
        next_action: smoke.operator_handoff?.next_action || ''
      });
    }
  } catch (error) {
    add(`preprod smoke readable: ${rel}`, false, { message: error.message });
  }
}

const ciFiles = allFiles
  .filter((file) => path.basename(file).startsWith('ci-local-report') && file.endsWith('.json') && !file.endsWith('.manifest.json'))
  .sort();
if (ciFiles.length === 0) {
  if (requireCI) {
    add('ci local report exists', false, { message: '正式交付前需要跑 scripts/ci-local.sh。' });
  } else {
    warning('ci local report exists', { message: '未找到本地 CI 报告；正式 UAT 前建议运行 scripts/ci-local.sh。' });
  }
}

const latestCIFile = ciFiles.at(-1);
for (const ciFile of ciFiles.slice(-3)) {
  const rel = path.relative(root, ciFile);
  try {
    const ci = readJSON(ciFile);
    const isLatest = ciFile === latestCIFile;
    const stepCount = Number(ci.summary?.steps || 0);
    if (isLatest) {
      add(`latest ci local pass: ${rel}`, ci.pass === true, { summary: ci.summary || {} });
      add(`latest ci local summary: ${rel}`, Boolean(ci.summary) && stepCount > 0, { summary: ci.summary || {} });
      add(`latest ci local steps: ${rel}`, Array.isArray(ci.steps) && ci.steps.length > 0, { step_count: Array.isArray(ci.steps) ? ci.steps.length : 0 });
    } else if (ci.pass !== true) {
      warning(`legacy ci local pass: ${rel}`, { message: '旧 CI 报告未通过；最新报告会作为硬校验。' });
    } else {
      add(`legacy ci local pass: ${rel}`, true, { summary: ci.summary || {} });
    }
  } catch (error) {
    add(`ci local report readable: ${rel}`, false, { message: error.message });
  }
}

const failed = checks.filter((item) => !item.ok);
const warnings = checks.filter((item) => item.warning);
const report = {
  kind: 'image-site-preprod-artifact-check-v1',
  pass: failed.length === 0,
  summary: {
    manifests: manifestFiles.length,
    backup_manifests: backupManifestCount,
    uat_bundles: bundleFiles.length,
    doctor_reports: doctorFiles.length,
    migration_reports: migrationFiles.length,
    restore_drill_reports: restoreDrillFiles.length,
    smoke_reports: smokeFiles.length,
    ci_reports: ciFiles.length,
    warnings: warnings.length,
    failures: failed.length
  },
  manifest_kinds: Array.from(manifestKinds).sort(),
  checks,
  failed,
  warnings,
  safeguards: [
    '只校验本地交付产物和校验和',
    '不连接数据库',
    '不调用支付、模型、对象存储或短信服务',
    '不修改业务数据'
  ],
  generated_at: new Date().toISOString()
};
process.stdout.write(JSON.stringify(report, null, 2));
NODE
  write_manifest "$output" "preprod-artifact-check" >/dev/null
  echo "$output"
  echo "$output.manifest.json"
  pass="$(node -e 'const fs=require("fs"); const j=JSON.parse(fs.readFileSync(process.argv[1],"utf8")); process.stdout.write(String(j.pass === true));' "$output")"
  if [[ "$pass" != "true" ]]; then
    echo "artifact check failed; inspect $output" >&2
    exit 1
  fi
}

preprod_doctor_report() {
  local output log_file status failures warnings pass
  mkdir -p "$ROOT_DIR/output"
  output="$ROOT_DIR/output/preprod-doctor-report-$(timestamp).json"
  log_file="$(mktemp)"
  status=0
  ENV_FILE="$ENV_FILE" COMPOSE_FILE="$COMPOSE_FILE" DOCTOR_ALLOW_NO_DOCKER="${DOCTOR_REPORT_ALLOW_NO_DOCKER:-${DOCTOR_ALLOW_NO_DOCKER:-false}}" bash "$ROOT_DIR/scripts/preprod-doctor.sh" >"$log_file" 2>&1 || status=$?
  failures="$(grep -Eo 'failures=[0-9]+' "$log_file" | tail -n 1 | cut -d= -f2 || true)"
  warnings="$(grep -Eo 'warnings=[0-9]+' "$log_file" | tail -n 1 | cut -d= -f2 || true)"
  failures="${failures:-0}"
  warnings="${warnings:-0}"
  pass="false"
  if [[ "$status" == "0" && "$failures" == "0" ]]; then
    pass="true"
  fi
  STATUS="$status" FAILURES="$failures" WARNINGS="$warnings" PASS="$pass" ENV_FILE_VALUE="$ENV_FILE" PROJECT_NAME_VALUE="$PROJECT_NAME" LOG_FILE="$log_file" node <<'NODE' > "$output"
const fs = require('fs');
const log = fs.readFileSync(process.env.LOG_FILE, 'utf8');
const failed = [...log.matchAll(/^\[fail\]\s+(.+)$/gm)].map((match) => match[1]);
const warn = [...log.matchAll(/^\[warn\]\s+(.+)$/gm)].map((match) => match[1]);
const ok = [...log.matchAll(/^\[ok\]\s+(.+)$/gm)].map((match) => match[1]);
const report = {
  kind: 'image-site-preprod-doctor-report-v1',
  project: process.env.PROJECT_NAME_VALUE,
  env_file: process.env.ENV_FILE_VALUE,
  pass: process.env.PASS === 'true',
  exit_code: Number(process.env.STATUS || 0),
  summary: {
    ok: ok.length,
    warnings: Number(process.env.WARNINGS || warn.length || 0),
    failures: Number(process.env.FAILURES || failed.length || 0)
  },
  checks: {
    ok,
    warnings: warn,
    failures: failed
  },
  safeguards: [
    '只执行预生产配置、迁移、Compose、备份和脚本体检',
    '不真实扣款',
    '不调用生产模型',
    '不发送商业短信'
  ],
  generated_at: new Date().toISOString()
};
process.stdout.write(JSON.stringify(report, null, 2));
NODE
  rm -f "$log_file"
  write_manifest "$output" "preprod-doctor-report" >/dev/null
  echo "$output"
  echo "$output.manifest.json"
  if [[ "$pass" != "true" ]]; then
    echo "doctor report failed; inspect $output" >&2
    exit 1
  fi
}

preprod_migration_check() {
  local output report pass
  mkdir -p "$ROOT_DIR/output"
  output="$ROOT_DIR/output/preprod-migration-check-$(timestamp).json"
  report="$(compose exec -T postgres sh -lc 'psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB" -tA' <<'SQL'
WITH required_tables(name) AS (
  VALUES
    ('app_runtime_documents'),
    ('app_site_config_active'),
    ('app_site_config_drafts'),
    ('app_site_config_versions'),
    ('app_site_config_audit_logs'),
    ('app_conversations'),
    ('app_conversation_messages'),
    ('app_tasks'),
    ('app_users'),
    ('app_wallets'),
    ('app_wallet_transactions'),
    ('app_recharge_orders'),
    ('app_works'),
    ('app_payment_callbacks'),
    ('app_external_service_tests'),
    ('app_model_calls'),
    ('app_notifications'),
    ('app_operation_logs'),
    ('app_uat_runs')
),
table_checks AS (
  SELECT name, to_regclass('public.' || name) IS NOT NULL AS ok
  FROM required_tables
),
	required_indexes(name) AS (
	  VALUES
	    ('idx_app_tasks_status_created_at'),
	    ('idx_app_wallet_transactions_ref'),
	    ('idx_app_payment_callbacks_status_created_at'),
	    ('idx_app_payment_callbacks_signature_verified'),
	    ('idx_app_external_service_tests_service_created_at'),
	    ('idx_app_uat_runs_status_created_at'),
	    ('idx_app_model_calls_status_created_at'),
	    ('idx_app_notifications_status_created_at'),
	    ('idx_app_uat_runs_actor_created_at')
	),
index_checks AS (
  SELECT name, to_regclass('public.' || name) IS NOT NULL AS ok
  FROM required_indexes
),
	required_constraints(name) AS (
	  VALUES
	    ('app_recharge_orders_status_check'),
	    ('app_tasks_status_check'),
	    ('app_wallets_balance_nonnegative_check'),
	    ('app_recharge_orders_amount_positive_check'),
	    ('app_payment_callbacks_status_check'),
	    ('app_payment_callbacks_mode_check'),
	    ('app_external_service_tests_status_check'),
	    ('app_model_calls_status_check'),
	    ('app_model_calls_mode_check'),
	    ('app_notifications_status_check'),
	    ('app_uat_runs_status_check')
	),
constraint_checks AS (
  SELECT name, EXISTS (
    SELECT 1 FROM pg_constraint WHERE conname = required_constraints.name
  ) AS ok
  FROM required_constraints
),
required_columns(table_name, column_name) AS (
  VALUES
    ('app_tasks', 'user_id'),
    ('app_tasks', 'metadata'),
    ('app_tasks', 'status'),
    ('app_recharge_orders', 'metadata'),
    ('app_recharge_orders', 'status'),
    ('app_recharge_orders', 'paid_at'),
    ('app_payment_callbacks', 'metadata'),
    ('app_payment_callbacks', 'verified'),
    ('app_external_service_tests', 'metadata'),
    ('app_external_service_tests', 'actor'),
    ('app_external_service_tests', 'ip'),
    ('app_model_calls', 'task_id'),
    ('app_model_calls', 'metadata'),
    ('app_notifications', 'scene'),
    ('app_notifications', 'metadata'),
    ('app_operation_logs', 'actor'),
    ('app_operation_logs', 'module'),
    ('app_operation_logs', 'ip'),
    ('app_uat_runs', 'run_id'),
    ('app_uat_runs', 'summary'),
    ('app_uat_runs', 'report'),
    ('app_uat_runs', 'cleaned_at')
),
column_checks AS (
  SELECT table_name, column_name, EXISTS (
    SELECT 1
    FROM information_schema.columns
    WHERE table_schema = 'public'
      AND table_name = required_columns.table_name
      AND column_name = required_columns.column_name
  ) AS ok
  FROM required_columns
),
summary AS (
  SELECT
    (SELECT COUNT(*) FROM table_checks WHERE NOT ok) AS missing_tables,
    (SELECT COUNT(*) FROM index_checks WHERE NOT ok) AS missing_indexes,
    (SELECT COUNT(*) FROM constraint_checks WHERE NOT ok) AS missing_constraints,
    (SELECT COUNT(*) FROM column_checks WHERE NOT ok) AS missing_columns
)
SELECT jsonb_pretty(jsonb_build_object(
  'kind', 'image-site-preprod-migration-check-v1',
  'database', current_database(),
  'pass', missing_tables = 0 AND missing_indexes = 0 AND missing_constraints = 0 AND missing_columns = 0,
  'summary', jsonb_build_object(
    'missing_tables', missing_tables,
    'missing_indexes', missing_indexes,
    'missing_constraints', missing_constraints,
    'missing_columns', missing_columns
  ),
  'checks', jsonb_build_object(
    'tables', (SELECT jsonb_agg(jsonb_build_object('name', name, 'ok', ok) ORDER BY name) FROM table_checks),
    'indexes', (SELECT jsonb_agg(jsonb_build_object('name', name, 'ok', ok) ORDER BY name) FROM index_checks),
    'constraints', (SELECT jsonb_agg(jsonb_build_object('name', name, 'ok', ok) ORDER BY name) FROM constraint_checks),
    'columns', (SELECT jsonb_agg(jsonb_build_object('table', table_name, 'column', column_name, 'ok', ok) ORDER BY table_name, column_name) FROM column_checks)
  ),
  'safeguards', jsonb_build_array(
    '只检查 Postgres 结构，不写业务数据',
    '不触发真实支付',
    '不调用生产模型',
    '不上传真实用户文件'
  ),
  'generated_at', to_char(now() AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"')
))
FROM summary;
SQL
)"
  printf "%s\n" "$report" > "$output"
  write_manifest "$output" "preprod-migration-check" >/dev/null
  echo "$output"
  echo "$output.manifest.json"
  pass="$(node -e 'const fs=require("fs"); const j=JSON.parse(fs.readFileSync(process.argv[1],"utf8")); process.stdout.write(String(j.pass === true));' "$output")"
  if [[ "$pass" != "true" ]]; then
    echo "migration check failed; inspect $output" >&2
    exit 1
  fi
}

preprod_migration_static_check() {
  local output pass
  mkdir -p "$ROOT_DIR/output"
  output="$ROOT_DIR/output/preprod-migration-check-$(timestamp).json"
  MIGRATION_ROOT="$ROOT_DIR/server/migrations" node <<'NODE' > "$output"
const fs = require('fs');
const path = require('path');

const root = process.env.MIGRATION_ROOT;
const files = fs.readdirSync(root)
  .filter((name) => name.endsWith('.sql'))
  .sort()
  .map((name) => ({ name, content: fs.readFileSync(path.join(root, name), 'utf8') }));
const sql = files.map((file) => `\n-- ${file.name}\n${file.content}`).join('\n');

function includesText(text) {
  return sql.includes(text);
}

function checkList(kind, values) {
  return values.map((name) => ({ name, ok: includesText(name) }));
}

const tables = checkList('tables', [
  'app_runtime_documents',
  'app_site_config_active',
  'app_site_config_drafts',
  'app_site_config_versions',
  'app_site_config_audit_logs',
  'app_conversations',
  'app_conversation_messages',
  'app_tasks',
  'app_users',
  'app_wallets',
  'app_wallet_transactions',
  'app_recharge_orders',
  'app_works',
  'app_payment_callbacks',
  'app_external_service_tests',
  'app_model_calls',
  'app_notifications',
  'app_operation_logs',
  'app_uat_runs'
]);
const indexes = checkList('indexes', [
  'idx_app_tasks_status_created_at',
  'idx_app_wallet_transactions_ref',
  'idx_app_payment_callbacks_status_created_at',
  'idx_app_payment_callbacks_signature_verified',
  'idx_app_external_service_tests_service_created_at',
  'idx_app_uat_runs_status_created_at',
  'idx_app_model_calls_status_created_at',
  'idx_app_notifications_status_created_at',
  'idx_app_uat_runs_actor_created_at'
]);
const constraints = checkList('constraints', [
  'app_recharge_orders_status_check',
  'app_tasks_status_check',
  'app_wallets_balance_nonnegative_check',
  'app_recharge_orders_amount_positive_check',
  'app_payment_callbacks_status_check',
  'app_payment_callbacks_mode_check',
  'app_external_service_tests_status_check',
  'app_model_calls_status_check',
  'app_model_calls_mode_check',
  'app_notifications_status_check',
  'app_uat_runs_status_check'
]);
const columns = [
  ['app_tasks', 'user_id'],
  ['app_tasks', 'metadata'],
  ['app_tasks', 'status'],
  ['app_recharge_orders', 'metadata'],
  ['app_recharge_orders', 'status'],
  ['app_recharge_orders', 'paid_at'],
  ['app_payment_callbacks', 'metadata'],
  ['app_payment_callbacks', 'verified'],
  ['app_external_service_tests', 'metadata'],
  ['app_external_service_tests', 'actor'],
  ['app_external_service_tests', 'ip'],
  ['app_model_calls', 'task_id'],
  ['app_model_calls', 'metadata'],
  ['app_notifications', 'scene'],
  ['app_notifications', 'metadata'],
  ['app_operation_logs', 'actor'],
  ['app_operation_logs', 'module'],
  ['app_operation_logs', 'ip'],
  ['app_uat_runs', 'run_id'],
  ['app_uat_runs', 'summary'],
  ['app_uat_runs', 'report'],
  ['app_uat_runs', 'cleaned_at']
].map(([table, column]) => {
  const tableMentioned = includesText(table);
  const columnMentioned = new RegExp(`\\b${column}\\b`, 'i').test(sql);
  return { table, column, ok: tableMentioned && columnMentioned };
});

const missingTables = tables.filter((item) => !item.ok);
const missingIndexes = indexes.filter((item) => !item.ok);
const missingConstraints = constraints.filter((item) => !item.ok);
const missingColumns = columns.filter((item) => !item.ok);
const report = {
  kind: 'image-site-preprod-migration-check-v1',
  mode: 'static-sql',
  database: 'not-connected',
  pass: missingTables.length === 0 && missingIndexes.length === 0 && missingConstraints.length === 0 && missingColumns.length === 0,
  summary: {
    missing_tables: missingTables.length,
    missing_indexes: missingIndexes.length,
    missing_constraints: missingConstraints.length,
    missing_columns: missingColumns.length
  },
  checks: { tables, indexes, constraints, columns },
  migration_files: files.map((file) => file.name),
  safeguards: [
    '只检查迁移 SQL 文本，不连接数据库',
    '不写业务数据',
    '不触发真实支付',
    '不调用生产模型',
    '预生产服务器仍需运行 live migrate-check'
  ],
  generated_at: new Date().toISOString()
};
process.stdout.write(`${JSON.stringify(report, null, 2)}\n`);
NODE
  write_manifest "$output" "preprod-migration-check" >/dev/null
  echo "$output"
  echo "$output.manifest.json"
  pass="$(node -e 'const fs=require("fs"); const j=JSON.parse(fs.readFileSync(process.argv[1],"utf8")); process.stdout.write(String(j.pass === true));' "$output")"
  if [[ "$pass" != "true" ]]; then
    echo "static migration check failed; inspect $output" >&2
    exit 1
  fi
}

run_preprod_migrations() {
  local safety_backup=""
  if [[ "${MIGRATE_SKIP_PRE_BACKUP:-0}" != "1" ]]; then
    echo "[migrate] creating safety backup before migration..." >&2
    safety_backup="$(backup_database)"
    echo "[migrate] safety backup: $safety_backup"
    echo "[migrate] restore command: RESTORE_CONFIRM=YES ENV_FILE=$ENV_FILE bash deploy/preprod.sh restore-db $safety_backup"
  else
    echo "[migrate] safety backup skipped by MIGRATE_SKIP_PRE_BACKUP=1; not recommended for UAT." >&2
  fi

  if ! compose exec -T postgres sh -lc 'for f in /docker-entrypoint-initdb.d/*.sql; do echo "[migrate] $f"; psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB" -f "$f"; done'; then
    echo "[migrate] migration failed." >&2
    if [[ -n "$safety_backup" ]]; then
      echo "[migrate] restore with: RESTORE_CONFIRM=YES ENV_FILE=$ENV_FILE bash deploy/preprod.sh restore-db $safety_backup" >&2
    fi
    exit 1
  fi

  if ! preprod_migration_check; then
    echo "[migrate] migration structure check failed." >&2
    if [[ -n "$safety_backup" ]]; then
      echo "[migrate] restore with: RESTORE_CONFIRM=YES ENV_FILE=$ENV_FILE bash deploy/preprod.sh restore-db $safety_backup" >&2
    fi
    exit 1
  fi
}

restore_drill() {
  local dump="$1"
  local output status checksum size
  if [[ -z "$dump" || ! -f "$dump" ]]; then
    echo "restore-drill requires a .sql.gz file" >&2
    exit 1
  fi
  if [[ "${RESTORE_DRILL_CONFIRM:-}" != "YES" ]]; then
    echo "restore-drill validates a dump without writing the database. Re-run with RESTORE_DRILL_CONFIRM=YES." >&2
    exit 1
  fi
  mkdir -p "$ROOT_DIR/output"
  output="$ROOT_DIR/output/preprod-restore-drill-$(timestamp).json"
  status="pass"
  if ! gzip -t "$dump"; then
    status="fail"
  fi
  checksum="$(sha_file "$dump")"
  size="$(wc -c < "$dump" | tr -d " ")"
  STATUS_VALUE="$status" DUMP_VALUE="$dump" SIZE_VALUE="$size" CHECKSUM_VALUE="$checksum" node <<'NODE' > "$output"
const path = require('path');
const pass = process.env.STATUS_VALUE === 'pass';
const report = {
  kind: 'image-site-preprod-restore-drill-v1',
  pass,
  dump_file: path.basename(process.env.DUMP_VALUE || ''),
  size_bytes: Number(process.env.SIZE_VALUE || 0),
  sha256: process.env.CHECKSUM_VALUE || '',
  checks: [
    {
      name: 'database dump gzip readable',
      ok: pass,
      message: pass ? '备份文件可读取，可用于恢复演练。' : '备份文件不可读取，请重新执行 backup-db。'
    }
  ],
  safeguards: [
    '只校验备份文件可读性',
    '不连接数据库',
    '不写入业务数据',
    '不触发真实支付或模型调用'
  ],
  restore_command: `RESTORE_CONFIRM=YES ENV_FILE=${process.env.ENV_FILE || '.env.preprod'} bash deploy/preprod.sh restore-db ${process.env.DUMP_VALUE || '<dump.sql.gz>'}`,
  generated_at: new Date().toISOString()
};
process.stdout.write(JSON.stringify(report, null, 2));
NODE
  write_manifest "$output" "preprod-restore-drill" >/dev/null
  echo "$output"
  echo "$output.manifest.json"
  if [[ "$status" != "pass" ]]; then
    exit 1
  fi
}

restore_drill_backup() {
  local backup="$1"
  local manifest="$backup.manifest.json"
  local output
  if [[ -z "$backup" || ! -f "$backup" ]]; then
    echo "restore-drill-backup requires a local backup .json file" >&2
    exit 1
  fi
  if [[ "${RESTORE_DRILL_CONFIRM:-}" != "YES" ]]; then
    echo "restore-drill-backup validates a JSON backup without writing data. Re-run with RESTORE_DRILL_CONFIRM=YES." >&2
    exit 1
  fi
  mkdir -p "$ROOT_DIR/output"
  output="$ROOT_DIR/output/preprod-restore-drill-$(timestamp).json"
  BACKUP_VALUE="$backup" MANIFEST_VALUE="$manifest" ENV_FILE_VALUE="$ENV_FILE" node <<'NODE' > "$output"
const fs = require('fs');
const path = require('path');
const crypto = require('crypto');

const backupFile = process.env.BACKUP_VALUE || '';
const manifestFile = process.env.MANIFEST_VALUE || '';
const checks = [];

function add(name, ok, message = '', extra = {}) {
  checks.push({ name, ok: Boolean(ok), message, ...extra });
}

function sha256(file) {
  return crypto.createHash('sha256').update(fs.readFileSync(file)).digest('hex');
}

let backupPayload = {};
let backupBytes = Buffer.alloc(0);
let backupReadable = false;
let backupSha = '';
let backupSize = 0;
try {
  backupBytes = fs.readFileSync(backupFile);
  backupSize = backupBytes.length;
  backupSha = crypto.createHash('sha256').update(backupBytes).digest('hex');
  backupPayload = JSON.parse(backupBytes.toString('utf8'));
  backupReadable = true;
  add('runtime snapshot readable', true, '备份 JSON 可读取。');
} catch (error) {
  add('runtime snapshot readable', false, '备份 JSON 不可读取。', { error: error.message });
}

const metadata = backupPayload.metadata || {};
const state = backupPayload.state || {};
const config = backupPayload.config || {};
add('runtime snapshot kind', metadata.kind === 'runtime-snapshot', '备份类型应为 runtime-snapshot。', { kind: metadata.kind || '' });
add('runtime snapshot state exists', Boolean(state && Object.keys(state).length > 0), '备份应包含运行状态。');
add('runtime snapshot config exists', Boolean(config && Object.keys(config).length > 0), '备份应包含站点配置。');
add('runtime snapshot checksum exists', Boolean(backupPayload.payload_checksum_sha256), '备份应包含 payload 校验字段。');

let manifest = {};
let manifestReadable = false;
try {
  manifest = JSON.parse(fs.readFileSync(manifestFile, 'utf8'));
  manifestReadable = true;
  add('runtime snapshot manifest readable', true, '同名 manifest 可读取。');
} catch (error) {
  add('runtime snapshot manifest readable', false, '同名 manifest 不可读取。', { error: error.message });
}

if (manifestReadable) {
  add('runtime snapshot manifest kind', manifest.kind === 'runtime-snapshot', 'manifest 类型应为 runtime-snapshot。', { kind: manifest.kind || '' });
  add('runtime snapshot manifest target', path.basename(backupFile) === manifest.file, 'manifest 应指向当前备份文件。', { manifest_file: manifest.file || '' });
  add('runtime snapshot manifest size', Number(manifest.size_bytes) === backupSize, 'manifest 文件大小应匹配。', { expected_size: Number(manifest.size_bytes || 0), actual_size: backupSize });
  add('runtime snapshot manifest sha256', Boolean(manifest.sha256) && manifest.sha256 === backupSha, 'manifest SHA-256 应匹配。', { expected_sha256: manifest.sha256 || '', actual_sha256: backupSha });
}

const pass = checks.every((item) => item.ok);
const report = {
  kind: 'image-site-preprod-restore-drill-v1',
  mode: 'runtime-snapshot',
  pass,
  backup_file: path.basename(backupFile),
  manifest_file: path.basename(manifestFile),
  size_bytes: backupSize,
  sha256: backupSha,
  summary: {
    checks: checks.length,
    failures: checks.filter((item) => !item.ok).length,
    state_keys: state && typeof state === 'object' ? Object.keys(state).length : 0,
    config_keys: config && typeof config === 'object' ? Object.keys(config).length : 0
  },
  checks,
  safeguards: [
    '只校验本地运行快照和 manifest',
    '不连接数据库',
    '不写入业务数据',
    '不触发真实支付或模型调用'
  ],
  restore_command: `将 ${path.basename(backupFile)} 作为人工恢复材料；正式数据库恢复仍使用 RESTORE_CONFIRM=YES ENV_FILE=${process.env.ENV_FILE_VALUE || '.env.preprod'} bash deploy/preprod.sh restore-db <dump.sql.gz>`,
  generated_at: new Date().toISOString()
};
process.stdout.write(JSON.stringify(report, null, 2));
if (!pass) process.exitCode = 1;
NODE
  write_manifest "$output" "preprod-restore-drill" >/dev/null
  echo "$output"
  echo "$output.manifest.json"
  if node -e 'const fs=require("fs"); const r=JSON.parse(fs.readFileSync(process.argv[1],"utf8")); process.exit(r.pass ? 0 : 1)' "$output"; then
    return 0
  fi
  exit 1
}

cmd="${1:-}"
case "$cmd" in
  init-env)
    init_env_file
    ;;
  up)
    require_env
    compose up -d --build
    ;;
  down)
    require_env
    compose down
    ;;
  restart)
    require_env
    compose restart api web
    ;;
  ps)
    require_env
    compose ps
    ;;
  logs)
    require_env
    compose logs -f --tail="${TAIL:-200}" "${@:2}"
    ;;
  pull)
    require_env
    compose pull
    ;;
  build)
    require_env
    compose build
    ;;
  config)
    require_env
    compose config
    ;;
  migrate)
    require_env
    run_preprod_migrations
    ;;
  migrate-check)
    require_env
    preprod_migration_check
    ;;
  migrate-check-static)
    preprod_migration_static_check
    ;;
  backup-db)
    require_env
    backup_database
    ;;
  backup-files)
    require_env
    backup_files
    ;;
  backup-all)
    require_env
    db_backup="$(backup_database)"
    files_backup="$(backup_files)"
    echo "database=$db_backup"
    echo "files=$files_backup"
    ;;
  uat-bundle)
    require_env
    download_uat_bundle
    ;;
  uat-smoke)
    require_env
    preprod_uat_smoke
    ;;
  sandbox-handoff)
    require_env
    export_sandbox_handoff
    ;;
  verify-artifacts)
    verify_handoff_artifacts
    ;;
  doctor-report)
    require_env
    preprod_doctor_report
    ;;
	  restore-db)
	    require_env
	    dump="${2:-}"
    if [[ -z "$dump" || ! -f "$dump" ]]; then
      echo "restore-db requires a .sql.gz file" >&2
      exit 1
    fi
    if [[ "${RESTORE_CONFIRM:-}" != "YES" ]]; then
      echo "restore-db is destructive. Re-run with RESTORE_CONFIRM=YES." >&2
      exit 1
    fi
    if [[ "${RESTORE_SKIP_PRE_BACKUP:-0}" != "1" ]]; then
      echo "[restore-db] creating safety backup before restore..." >&2
      backup_database >/dev/null
	    fi
	    gzip -dc "$dump" | compose exec -T postgres sh -lc 'psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB"'
	    ;;
	  restore-drill)
	    require_env
	    restore_drill "${2:-}"
	    ;;
  restore-drill-backup)
    restore_drill_backup "${2:-}"
    ;;
  doctor)
    require_env
    ENV_FILE="$ENV_FILE" COMPOSE_FILE="$COMPOSE_FILE" bash "$ROOT_DIR/scripts/preprod-doctor.sh"
    compose ps
    ;;
  doctor-static)
    ENV_FILE="$ENV_FILE" COMPOSE_FILE="$COMPOSE_FILE" DOCTOR_ALLOW_NO_DOCKER=true bash "$ROOT_DIR/scripts/preprod-doctor.sh"
    ;;
  *)
    usage
    exit 1
    ;;
esac
