#!/usr/bin/env bash
# 提交前自检：格式、静态检查、单测。
# 用法：./scripts/check.sh
source "$(dirname "${BASH_SOURCE[0]}")/common.sh"

require_cmd go

log "checking gofmt"
UNFORMATTED="$(gofmt -l cmd internal scripts)"
[[ -z "$UNFORMATTED" ]] || die "unformatted files:\n$UNFORMATTED"

log "running go vet"
go vet ./...

log "running go test"
go test ./...

log "all checks passed"
