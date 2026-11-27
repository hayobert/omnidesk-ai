#!/usr/bin/env bash
# 提交前自检：格式、静态检查、单测、前端 lint/build。
# 用法：./scripts/check.sh
source "$(dirname "${BASH_SOURCE[0]}")/common.sh"

require_cmd go
require_cmd npm
require_cmd node

log "checking gofmt"
UNFORMATTED="$(gofmt -l cmd internal scripts)"
[[ -z "$UNFORMATTED" ]] || die "unformatted files:\n$UNFORMATTED"

log "running go vet"
go vet ./...

log "running go test"
go test ./...

[[ -f web/package.json ]] || die "web/package.json not found"

log "preparing web dependencies"
if [[ ! -d web/node_modules ]]; then
  npm --prefix web ci
fi

# lint 脚本是可选的；缺失时跳过，存在时失败必须让检查失败。
if node -e 'const s = require("./web/package.json").scripts || {}; process.exit(s.lint ? 0 : 1)'; then
  log "running web lint"
  npm --prefix web run lint
else
  log "web lint script not found; skipping"
fi

log "running web build"
npm --prefix web run build

log "all checks passed"
