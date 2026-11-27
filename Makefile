# 统一入口：所有常用操作都通过 make 执行，脚本位于 scripts/。
# 不 include .env：变量由 docker compose 自动读取，避免 Makefile 解析本地环境文件。
.DEFAULT_GOAL := help

.PHONY: help up down logs init-db db-status check test build run backup restore gen

help: ## 显示可用命令
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

up: ## 启动 PostgreSQL / Redis / SeaweedFS
	docker compose up -d postgres redis minio

down: ## 停止所有 Compose 服务（保留数据卷）
	docker compose down

logs: ## 跟踪基础设施日志
	docker compose logs -f postgres redis minio

init-db: ## 初始化数据库（init-db 服务，已初始化则跳过）
	docker compose run --rm init-db

db-status: ## 查看数据库初始化状态
	docker compose exec -T postgres sh -lc 'psql -U "$$POSTGRES_USER" -d "$$POSTGRES_DB" -c "SELECT table_name FROM information_schema.tables WHERE table_schema = '''public''' AND table_name = '''tenants''';"'

check: ## gofmt + go vet + go test + web lint/build
	bash ./scripts/check.sh

test: ## 运行单元测试（与 check.sh 中的 go test 一致）
	go test ./...

build: ## 编译 API 到 bin/omnidesk-api
	mkdir -p bin
	go build -o bin/omnidesk-api ./cmd/api

run: ## 本地运行 API
	go run ./cmd/api

backup: ## 创建数据库备份
	./scripts/backup-db.sh

restore: ## 从备份恢复（需 CONFIRM_RESTORE=YES make restore ARGS=...）
	@echo "Usage: CONFIRM_RESTORE=YES ./scripts/restore-db.sh <backup.dump>"

gen: ## 重新生成 gorm.io/gen 查询层
	go generate ./internal/model
