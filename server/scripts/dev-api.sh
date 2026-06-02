#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT_DIR"

if [[ -f .env ]]; then
  set -a
  # shellcheck disable=SC1091
  source .env
  set +a
fi

if lsof -tiTCP:8081 -sTCP:LISTEN >/dev/null 2>&1; then
  kill "$(lsof -tiTCP:8081 -sTCP:LISTEN)" >/dev/null 2>&1 || true
  sleep 1
fi

APP_PORT="${APP_PORT:-8081}" go run ./cmd/api
