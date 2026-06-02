#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SKIP_DOCKER="${SKIP_DOCKER:-false}"
SKIP_E2E="${SKIP_E2E:-false}"
VERIFY_FORCE_RESTART="${VERIFY_FORCE_RESTART:-true}"
VERIFY_KEEP_SERVICES="${VERIFY_KEEP_SERVICES:-true}"
COMPOSE_ENV_FILE="${COMPOSE_ENV_FILE:-.env.preprod.example}"
CI_OUTPUT_DIR="${CI_OUTPUT_DIR:-$ROOT_DIR/output}"
CI_REPORT_FILE="${CI_REPORT_FILE:-$CI_OUTPUT_DIR/ci-local-report-$(date +%Y%m%d-%H%M%S).json}"
CI_REPORT_WRITTEN="false"
steps_json="[]"

mkdir -p "$CI_OUTPUT_DIR"

log() {
  printf "\n[ci-local] %s\n" "$1"
}

fail() {
  printf "[ci-local][fail] %s\n" "$1" >&2
  return 1
}

timestamp_utc() {
  date -u +%Y-%m-%dT%H:%M:%SZ
}

slugify() {
  printf "%s" "$1" | tr '[:upper:]' '[:lower:]' | sed -E 's/[^a-z0-9]+/-/g; s/^-+//; s/-+$//'
}

sha_file() {
  if command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "$1" | awk '{print $1}'
    return
  fi
  sha256sum "$1" | awk '{print $1}'
}

write_manifest() {
  local file="$1"
  local kind="$2"
  local size checksum
  size="$(wc -c < "$file" | tr -d " ")"
  checksum="$(sha_file "$file")"
  FILE="$file" KIND="$kind" PROJECT_NAME="image-site" ENV_FILE="$COMPOSE_ENV_FILE" SIZE_BYTES="$size" SHA256="$checksum" node <<'NODE' > "$file.manifest.json"
const path = require('path');
const manifest = {
  kind: process.env.KIND,
  project: process.env.PROJECT_NAME,
  env_file: process.env.ENV_FILE,
  file: path.basename(process.env.FILE),
  size_bytes: Number(process.env.SIZE_BYTES || 0),
  sha256: process.env.SHA256,
  created_at: new Date().toISOString()
};
process.stdout.write(`${JSON.stringify(manifest, null, 2)}\n`);
NODE
}

add_step() {
  local name="$1"
  local status="$2"
  local skipped="$3"
  local log_file="$4"
  local started_at="$5"
  local ended_at="$6"
  local duration_seconds="$7"
  local message="${8:-}"
  steps_json="$(STEPS_JSON="$steps_json" NAME="$name" STATUS="$status" SKIPPED="$skipped" LOG_FILE="$log_file" STARTED_AT="$started_at" ENDED_AT="$ended_at" DURATION_SECONDS="$duration_seconds" MESSAGE="$message" ROOT_DIR="$ROOT_DIR" node <<'NODE'
const path = require('path');
const steps = JSON.parse(process.env.STEPS_JSON || '[]');
const logFile = process.env.LOG_FILE || '';
const status = Number(process.env.STATUS || 0);
const step = {
  name: process.env.NAME,
  status,
  ok: status === 0,
  skipped: process.env.SKIPPED === 'true',
  started_at: process.env.STARTED_AT,
  ended_at: process.env.ENDED_AT,
  duration_seconds: Number(process.env.DURATION_SECONDS || 0)
};
if (logFile) step.log_file = path.relative(process.env.ROOT_DIR, logFile);
if (process.env.MESSAGE) step.message = process.env.MESSAGE;
steps.push(step);
process.stdout.write(JSON.stringify(steps));
NODE
)"
}

run_step() {
  local name="$1"
  shift
  local started_at ended_at started_epoch ended_epoch duration_seconds status slug log_file
  slug="$(slugify "$name")"
  if [[ -z "$slug" ]]; then
    slug="step"
  fi
  log_file="$CI_OUTPUT_DIR/ci-local-${slug}-$(date +%Y%m%d-%H%M%S).log"
  log "$name"
  started_at="$(timestamp_utc)"
  started_epoch="$(date +%s)"
  status=0
  if "$@" >"$log_file" 2>&1; then
    status=0
  else
    status=$?
  fi
  ended_at="$(timestamp_utc)"
  ended_epoch="$(date +%s)"
  duration_seconds=$((ended_epoch - started_epoch))
  add_step "$name" "$status" "false" "$log_file" "$started_at" "$ended_at" "$duration_seconds"
  if [[ "$status" -ne 0 ]]; then
    printf "[ci-local][fail] %s failed; log: %s\n" "$name" "$log_file" >&2
    tail -n 80 "$log_file" >&2 || true
    return "$status"
  fi
  printf "[ci-local][ok] %s (%ss) log: %s\n" "$name" "$duration_seconds" "$log_file"
}

skip_step() {
  local name="$1"
  local message="$2"
  local now
  now="$(timestamp_utc)"
  log "$name"
  add_step "$name" "0" "true" "" "$now" "$now" "0" "$message"
  printf "[ci-local][skip] %s: %s\n" "$name" "$message"
}

write_report() {
  local pass="$1"
  STEPS_JSON="$steps_json" PASS="$pass" ROOT_DIR="$ROOT_DIR" SKIP_DOCKER="$SKIP_DOCKER" SKIP_E2E="$SKIP_E2E" VERIFY_FORCE_RESTART="$VERIFY_FORCE_RESTART" VERIFY_KEEP_SERVICES="$VERIFY_KEEP_SERVICES" COMPOSE_ENV_FILE="$COMPOSE_ENV_FILE" node <<'NODE' > "$CI_REPORT_FILE"
const steps = JSON.parse(process.env.STEPS_JSON || '[]');
const failed = steps.filter((item) => !item.ok && !item.skipped);
const skipped = steps.filter((item) => item.skipped);
const passed = steps.filter((item) => item.ok && !item.skipped);
const requestedPass = process.env.PASS === 'true';
const report = {
  kind: 'image-site-ci-local-report-v1',
  project: 'image-site',
  pass: requestedPass && failed.length === 0,
  mode: {
    skip_docker: process.env.SKIP_DOCKER,
    skip_e2e: process.env.SKIP_E2E,
    verify_force_restart: process.env.VERIFY_FORCE_RESTART,
    verify_keep_services: process.env.VERIFY_KEEP_SERVICES,
    compose_env_file: process.env.COMPOSE_ENV_FILE
  },
  summary: {
    steps: steps.length,
    passed: passed.length,
    skipped: skipped.length,
    failed: failed.length
  },
  steps,
  failed,
  safeguards: [
    '不真实扣款',
    '不调用生产模型',
    '不发送商业短信',
    '管理员权限边界由 verify-v1 和 e2e-smoke 覆盖'
  ],
  generated_at: new Date().toISOString()
};
process.stdout.write(`${JSON.stringify(report, null, 2)}\n`);
NODE
  write_manifest "$CI_REPORT_FILE" "ci-local-report"
  CI_REPORT_WRITTEN="true"
}

on_exit() {
  local status=$?
  if [[ "$CI_REPORT_WRITTEN" != "true" ]]; then
    if [[ "$status" -eq 0 ]]; then
      write_report "true"
    else
      write_report "false"
    fi
  fi
  printf "\n[ci-local] report: %s\n" "$CI_REPORT_FILE"
  printf "[ci-local] manifest: %s.manifest.json\n" "$CI_REPORT_FILE"
}
trap on_exit EXIT

docker_cmd() {
  if command -v docker >/dev/null 2>&1; then
    docker "$@"
    return
  fi
  fail "Docker CLI is not available. Install Docker on the target server, or run with SKIP_DOCKER=true for local non-Docker checks."
}

compose_cmd() {
  if command -v docker >/dev/null 2>&1 && docker compose version >/dev/null 2>&1; then
    docker compose "$@"
    return
  fi
  if command -v docker-compose >/dev/null 2>&1; then
    docker-compose "$@"
    return
  fi
  fail "Docker Compose is not available. Install Docker Compose on the target server, or run with SKIP_DOCKER=true for local non-Docker checks."
}

cd "$ROOT_DIR"
run_step "frontend production build" bash -lc "cd \"$ROOT_DIR/web\" && pnpm build"
run_step "backend tests" bash -lc "cd \"$ROOT_DIR/server\" && go test ./..."

if [[ "$SKIP_DOCKER" == "true" || "$SKIP_DOCKER" == "1" ]]; then
  run_step "preprod doctor" env DOCTOR_ALLOW_NO_DOCKER=true ENV_FILE="$COMPOSE_ENV_FILE" bash "$ROOT_DIR/scripts/preprod-doctor.sh"
else
  run_step "preprod doctor" env ENV_FILE="$COMPOSE_ENV_FILE" bash "$ROOT_DIR/scripts/preprod-doctor.sh"
fi

if [[ "$SKIP_DOCKER" == "true" || "$SKIP_DOCKER" == "1" ]]; then
  skip_step "compose config" "SKIP_DOCKER=$SKIP_DOCKER"
  skip_step "docker builds" "SKIP_DOCKER=$SKIP_DOCKER"
else
  run_step "compose config" compose_cmd --env-file "$COMPOSE_ENV_FILE" -f deploy/docker-compose.preprod.yml config
  run_step "api docker build" docker_cmd build -t image-site-api:ci ./server
  run_step "web docker build" docker_cmd build --build-arg NUXT_PUBLIC_API_BASE="${NUXT_PUBLIC_API_BASE:-http://127.0.0.1:8081}" -t image-site-web:ci ./web
fi

run_step "local validation suite" env VERIFY_FORCE_RESTART="$VERIFY_FORCE_RESTART" VERIFY_KEEP_SERVICES="$VERIFY_KEEP_SERVICES" bash "$ROOT_DIR/scripts/verify-v1.sh"

if [[ "$SKIP_E2E" == "true" || "$SKIP_E2E" == "1" ]]; then
  skip_step "playwright smoke e2e" "SKIP_E2E=$SKIP_E2E"
else
  run_step "playwright smoke e2e" bash "$ROOT_DIR/scripts/e2e-smoke.sh"
fi

write_report "true"
printf "\n[ci-local] all checks passed\n"
