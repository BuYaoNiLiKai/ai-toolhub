.PHONY: help build run test clean lint docker-up docker-down db-init

help: ## 显示帮助信息
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

build: ## 编译项目
	go build -o bin/server ./cmd/server
	go build -o bin/admin ./cmd/admin

run: ## 运行 MCP Server (stdio模式)
	go run ./cmd/server

run-http: ## 运行 HTTP 模式
	go run ./cmd/server -transport=streamable-http

run-admin: ## 运行 Admin 管理后台（含 Web UI）
	go run ./cmd/admin

test: ## 运行测试
	go test -v -race -coverprofile=coverage.out ./...

test-cover: test ## 查看测试覆盖率
	go tool cover -html=coverage.out -o coverage.html

lint: ## 代码检查
	golangci-lint run ./...

clean: ## 清理编译产物
	rm -rf bin/ coverage.out coverage.html

docker-up: ## 启动 Docker 服务
	docker compose -f deployments/docker-compose.yml up -d

docker-down: ## 停止 Docker 服务
	docker compose -f deployments/docker-compose.yml down

docker-build: ## 构建 Docker 镜像
	docker compose -f deployments/docker-compose.yml build

db-init: ## 初始化数据库
	psql -h localhost -U toolhub -d ai_toolhub -f deployments/init.sql

db-reset: ## 重置数据库
	psql -h localhost -U postgres -c "DROP DATABASE IF EXISTS ai_toolhub;"
	psql -h localhost -U postgres -c "CREATE DATABASE ai_toolhub OWNER toolhub;"
	psql -h localhost -U toolhub -d ai_toolhub -f deployments/init.sql

mod: ## 更新依赖
	go mod tidy
	go mod verify

dev: ## 开发模式（需要 air 工具）
	air
