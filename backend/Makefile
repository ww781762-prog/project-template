.PHONY: build run test lint swag clean docker-build docker-up docker-down docker-logs ci

# 构建二进制文件
build:
	go build -o bin/app_server ./cmd/app_server

# 运行开发服务器
run:
	go run ./cmd/app_server

# 运行单元测试
test:
	go test -v -coverprofile=coverage.out ./...

# 运行代码质量检查
lint:
	golangci-lint run ./...

# 生成 Swagger 文档
swag:
	swag init -g cmd/app_server/main.go -o docs/swagger

# 清理构建产物
clean:
	rm -rf bin/
	rm -f coverage.out

# 运行 golangci-lint 并自动修复
lint-fix:
	golangci-lint run --fix ./...

# 运行特定包的测试
test-unit:
	go test -v ./internal/biz/...

test-integration:
	go test -v ./internal/data/...

# Docker 镜像构建
docker-build:
	docker build -t app_server:latest .

# Docker Compose 启动（开发环境）
docker-up:
	docker-compose up -d

# Docker Compose 停止
docker-down:
	docker-compose down

# Docker Compose 查看日志
docker-logs:
	docker-compose logs -f app

# 运行所有检查（CI 流程）
ci: lint test build
