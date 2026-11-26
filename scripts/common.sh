#!/usr/bin/env bash
# 本地运维脚本共享约定：失败即退出、固定从项目根目录执行、统一日志前缀。
# 注意：init-db.sh 在容器内以单文件挂载方式运行，不能 source 本文件，保持自包含。

set -Eeuo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"
cd "$PROJECT_ROOT"

log() { printf '[omnidesk] %s\n' "$*"; }
die() { printf '[omnidesk] ERROR: %s\n' "$*" >&2; exit 1; }
require_cmd() { command -v "$1" >/dev/null 2>&1 || die "required command not found: $1"; }
