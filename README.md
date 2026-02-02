# Push Service - 高并发通用推送服务

## 📋 项目简介

这是一个从零搭建的通用 APP 消息推送服务（Push Service），主要用于服务端向客户端的高效触达。

### 核心特性

- ✅ **在线推送**：毫秒级低延迟实时推送
- ✅ **离线存储**：用户离线时消息暂存，上线后通过消息中心拉取
- ✅ **高并发支持**：分片桶设计，支持 20万+ 并发连接
- ✅ **多设备支持**：同一用户多设备同时在线
- ✅ **分布式架构**：Gateway（接入层）与 Logic（业务层）分离

### 技术栈

- **语言**：Go 1.25+
- **协议**：WebSocket（客户端连接）、gRPC（内部通信）
- **存储**：Redis（会话路由）、MySQL/MongoDB（离线消息）
- **框架**：gorilla/websocket

## 🏗️ 项目结构

```
push-server/
├── cmd/                    # 服务入口
│   ├── gateway/           # Gateway 服务（接入层）
│   └── logic/             # Logic 服务（业务层）
├── internal/              # 内部模块（不对外暴露）
│   ├── gateway/          # Gateway 核心逻辑
│   │   ├── client.go      # WebSocket 客户端封装
│   │   ├── conn_manager.go # 连接管理器（分片桶）
│   │   ├── handler.go     # HTTP/WebSocket 处理器
│   │   └── rpc_server.go  # gRPC 服务端
│   └── logic/            # Logic 核心逻辑
│       └── server.go     # 推送业务服务
├── api/                   # API 定义
│   └── protocol/         # gRPC proto 文件
├── configs/              # 配置文件
├── scripts/              # 脚本文件
├── docs/                 # 文档
└── go.mod                # Go 模块定义
```

## 🚀 快速开始

### 前置要求

- Go 1.25+
- Redis（用于会话路由）
- MySQL/MongoDB（用于离线消息存储，可选）

### 本地开发

#### 1. 启动 Gateway 服务

```bash
cd cmd/gateway
go run main.go
```

Gateway 服务将监听：
- WebSocket: `ws://localhost:8080/`
- gRPC: `localhost:9090`

#### 2. 启动 Logic 服务

```bash
cd cmd/logic
go run main.go
```

Logic 服务将监听：
- HTTP API: `http://localhost:8888/`

#### 3. 测试推送

```bash
# 方式1: 通过 Logic API 推送
curl "http://localhost:8888/api/push?uid=user1&msg=Hello_World"

# 方式2: 使用 WebSocket 客户端连接（需要客户端工具）
```

### Docker 部署

```bash
# 构建镜像
docker build -t push-gateway -f Dockerfile.gateway .
docker build -t push-logic -f Dockerfile.logic .

# 使用 docker-compose 启动
docker-compose up -d
```

## 📖 架构设计

### 系统架构

```
┌─────────────┐
│   Client    │ (WebSocket)
└──────┬──────┘
       │
       ▼
┌─────────────────┐
│  Gateway Service│ (接入层，管理连接)
│  :8080 (WS)     │
│  :9090 (gRPC)   │
└──────┬──────────┘
       │ gRPC
       ▼
┌─────────────────┐
│  Logic Service  │ (业务层，处理推送逻辑)
│  :8888 (HTTP)   │
└──────┬──────────┘
       │
       ├──► Redis (会话路由)
       └──► MySQL/Mangodb (离线消息)
```

### 核心设计

1. **分片桶（Bucket）**：减少锁竞争，提升并发性能
2. **心跳机制**：Ping/Pong 保持连接活跃
3. **非阻塞发送**：防止客户端卡死导致服务端阻塞
4. **多设备支持**：UserID -> DeviceID 映射

详细设计文档请参考：[docs/DESIGN.md](docs/DESIGN.md)

## 🔧 配置说明

配置文件位于 `configs/` 目录，支持环境变量覆盖。

主要配置项：
- Gateway 端口（WebSocket、gRPC）
- Logic 端口（HTTP API）
- Redis 连接信息
- 数据库连接信息
- 心跳超时时间

## 📝 API 文档

### Gateway WebSocket

**连接地址**：`ws://gateway-host:8080/ws`

**参数**：
- `uid`: 用户ID（必填）
- `did`: 设备ID（必填）

**消息格式**：JSON

### Logic HTTP API

**推送消息**：
```
POST /api/push
参数：
  - uid: 用户ID
  - msg: 消息内容
```

**拉取离线消息**：
```
GET /api/messages?uid=xxx&page=1&size=20
```

## 🧪 测试

```bash
# 运行单元测试
make test

# 运行集成测试
make test-integration
```

## 📊 监控（待实现）

- Prometheus metrics: `http://localhost:9090/metrics`
- 健康检查: `http://localhost:8080/health`

## 📚 文档

- [架构设计文档](docs/DESIGN.md) 
- [AI 协作记录](docs/AI_COLLABORATION.md) 
- [开发计划文档](docs/FUTURE_PLAN)



## 🤝 贡献

欢迎提交 Issue 和 Pull Request！

## 📄 License

MIT License

