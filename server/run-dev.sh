#!/usr/bin/env bash
# 本地开发启动（PostgreSQL 模式）
# 说明：后端只读真实环境变量、不读 .env，故在此显式注入；并确保本地 PG 已启动。
set -e

PGBASE="/Applications/Postgres.app/Contents/Versions"
PGVER="$(ls "$PGBASE" | grep -E '^[0-9]+$' | sort -n | tail -1)"
PGBIN="$PGBASE/$PGVER/bin"
PGDATA="$HOME/pgdata-imagesite"

# 若本地 PG 未运行则启动
if ! "$PGBIN/pg_ctl" -D "$PGDATA" status >/dev/null 2>&1; then
  "$PGBIN/pg_ctl" -D "$PGDATA" -l "$PGDATA/server.log" -o "-p 5432" -w start
fi

export APP_ENV=development
export APP_STORAGE_DRIVER=postgres
export DB_HOST=127.0.0.1
export DB_PORT=5432
export DB_NAME=image_site
export DB_USER=image_site
export DB_PASSWORD=image_site_dev
export DB_SSLMODE=disable

cd "$(dirname "$0")"
exec go run ./cmd/api
