#!/usr/bin/env bash
# 创建 PostgreSQL 逻辑备份（custom-format dump），并按天数清理旧备份。
# 用法：BACKUP_DIR=./backups BACKUP_RETENTION_DAYS=14 ./scripts/backup-db.sh
source "$(dirname "${BASH_SOURCE[0]}")/common.sh"

require_cmd docker

BACKUP_DIR="${BACKUP_DIR:-$PROJECT_ROOT/backups}"
BACKUP_RETENTION_DAYS="${BACKUP_RETENTION_DAYS:-14}"
mkdir -p "$BACKUP_DIR"
chmod 700 "$BACKUP_DIR"

STAMP="$(date -u +%Y%m%dT%H%M%SZ)"
DB_NAME="$(docker compose exec -T postgres sh -lc 'printf %s "$POSTGRES_DB"' | tr -d '\r')"
FILE="$BACKUP_DIR/${DB_NAME:-omnidesk}-${STAMP}.dump"
TMP="$FILE.tmp"
trap 'rm -f "$TMP"' EXIT

log "dumping database ${DB_NAME:-omnidesk}"
docker compose exec -T postgres sh -lc 'pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" -Fc' > "$TMP"
test -s "$TMP" || die "backup dump is empty"
mv "$TMP" "$FILE"
chmod 600 "$FILE"
find "$BACKUP_DIR" -maxdepth 1 -type f -name '*.dump' -mtime "+$BACKUP_RETENTION_DAYS" -delete
log "database backup created: $FILE"
