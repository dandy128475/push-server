.PHONY: help build run-gateway run-logic test clean gen-proto docker-build

# 默认目标
help:
	@echo "Push Service - 可用命令："
	@echo "  make build          - 构建所有服务"
	@echo "  make run-gateway    - 运行 Gateway 服务"
	@echo "  make run-logic      - 运行 Logic 服务"
	@echo "  make test           - 运行测试"
	@echo "  make gen-proto      - 生成 gRPC 代码"
	@echo "  make clean          - 清理构建产物"
	@echo "  make docker-build   - 构建 Docker 镜像"

# 构建
build:
	@echo "构建 Gateway 服务..."
	@go build -o bin/gateway ./cmd/gateway
	@echo "构建 Logic 服务..."
	@go build -o bin/logic ./cmd/logic
	@echo "构建完成！"

# 运行 Gateway
run-gateway:
	@echo "启动 Gateway 服务..."
	@go run ./cmd/gateway/main.go

# 运行 Logic
run-logic:
	@echo "启动 Logic 服务..."
	@go run ./cmd/logic/main.go

# 生成 proto 代码
gen-proto:
	@echo "生成 gRPC 代码..."
	@if ! command -v protoc > /dev/null; then \
		echo "错误: 未安装 protoc，请先安装 Protocol Buffers 编译器"; \
		exit 1; \
	fi
	@if ! command -v protoc-gen-go > /dev/null; then \
		echo "安装 protoc-gen-go..."
		@go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
		@go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	fi
	@protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		api/protocol/gateway.proto
	@echo "gRPC 代码生成完成！"

# 运行测试
test:
	@echo "运行单元测试..."
	@go test -v ./...

# 清理
clean:
	@echo "清理构建产物..."
	@rm -rf bin/
	@rm -rf api/protocol/*.pb.go
	@echo "清理完成！"

# Docker 构建
docker-build:
	@echo "构建 Docker 镜像..."
	@docker build -t push-gateway:latest -f Dockerfile.gateway .
	@docker build -t push-logic:latest -f Dockerfile.logic .
	@echo "Docker 镜像构建完成！"

