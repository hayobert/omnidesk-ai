#!/usr/bin/env bash
# 从 pg_dump custom-format 备份恢复数据库；必须先停掉 API 与 worker。
# 用法：CONFIRM_RESTORE=YES ./scripts/restore-db.sh <backup.dump>
source "$(dirname "${BASH_SOURCE[0]}")/common.sh"

require_cmd docker

if [[ $# -ne 1 ]]; then
  die "Usage: CONFIRM_RESTORE=YES $0 <backup.dump>"
fi
if [[ "${CONFIRM_RESTORE:-}" != "YES" ]]; then
  die "refusing restore: set CONFIRM_RESTORE=YES after taking a fresh backup"
fi
BACKUP_FILE="$1"
if [[ ! -f "$BACKUP_FILE" || ! -s "$BACKUP_FILE" ]]; then
  die "backup file does not exist or is empty: $BACKUP_FILE"
fi

log "WARNING: this replaces objects in the configured database. Stop the API/workers first."
docker compose exec -T postgres sh -lc 'pg_restore -U "$POSTGRES_USER" -d "$POSTGRES_DB" --clean --if-exists --no-owner --exit-on-error' < "$BACKUP_FILE"
log "database restore completed from: $BACKUP_FILE"
