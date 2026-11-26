#!/usr/bin/env bash
# 数据库初始化：由 compose 的 init-db 服务在容器内执行。
# 只在空库上执行一次；已初始化则直接跳过。容器内只挂载本文件与 migrations/，
# 不能用 source scripts/common.sh，因此这里保持自包含。
set -Eeuo pipefail

: "${POSTGRES_HOST:=postgres}"
: "${POSTGRES_PORT:=5432}"
: "${POSTGRES_USER:=omnidesk}"
: "${POSTGRES_DB:=omnidesk}"
: "${POSTGRES_PASSWORD:?POSTGRES_PASSWORD is required}"
: "${APP_DB_USER:=omnidesk_app}"
: "${APP_DB_PASSWORD:?APP_DB_PASSWORD is required}"

export PGPASSWORD="${POSTGRES_PASSWORD}"

psql_admin() {
  psql --host="${POSTGRES_HOST}" --port="${POSTGRES_PORT}" --username="${POSTGRES_USER}" --dbname="${POSTGRES_DB}" --set=ON_ERROR_STOP=1 "$@"
}

echo "Waiting for PostgreSQL at ${POSTGRES_HOST}:${POSTGRES_PORT}..."
until pg_isready -h "${POSTGRES_HOST}" -p "${POSTGRES_PORT}" -U "${POSTGRES_USER}" -d "${POSTGRES_DB}" >/dev/null 2>&1; do
  sleep 2
done

initialized="$(psql_admin -At --command="SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = 'public' AND table_name = 'tenants')")"
if [[ "${initialized}" == "t" ]]; then
  echo "Schema already initialized; skipping."
  exit 0
fi

echo "Initializing omnidesk schema from /migrations/init.sql..."
# 单事务执行：中途失败整库回滚，下次不会留下半初始化状态。
psql_admin -v app_db_user="${APP_DB_USER}" -v app_db_password="${APP_DB_PASSWORD}" <<'SQL'
BEGIN;
\i /migrations/init.sql
COMMIT;
SQL

echo "Database initialization completed."
