## 推送服务架构设计说明

### 1. 设计目标

- **在线推送**：面向 DAU 100 万、峰值在线连接 20 万的场景，提供毫秒级延迟的在线消息推送能力。
- **离线触达**：用户离线时，将消息暂存在离线存储，用户回到「应用内消息中心」时可以拉取。
- **易扩展 / 易演进**：支持从单机演进到多实例、多机房，保证架构在早期简单、后期可扩。
- **工程可维护性**：分层清晰、依赖关系单向，方便后续团队协作与重构。

---

### 2. 整体架构

```text
┌─────────────┐
│   Client    │  App / Web (WebSocket)
└──────┬──────┘
       │
       ▼
┌──────────────────────────────┐
│        Gateway Service       │   (接入层，长连接管理)
│  - :8080 WebSocket           │
│  - :9090 gRPC                │
└──────┬───────────────────────┘
       │ gRPC
       ▼
┌──────────────────────────────┐
│        Logic Service         │   (业务层，推送编排)
│  - :8888 HTTP API (/api/push)│
└──────┬───────────────────────┘
       │
       ├──► Redis     (会话路由：user -> gateway)
       └──► MySQL/MongoDB (离线消息存储)
```

- **Gateway Service**
  - 与客户端保持 WebSocket 长连接。
  - 管理连接生命周期、心跳、异常剔除。
  - 接收 Logic 的 gRPC 调用，将消息下发到在线终端。
- **Logic Service**
  - 对外提供 HTTP API（给运营后台 / 业务系统调用）。
  - 负责鉴权、路由选择、调用 Gateway 推送。
  - 当用户离线时，将消息写入离线存储。

当前代码中：
- `cmd/gateway/main.go`：Gateway 进程入口。
- `cmd/logic/main.go`：Logic 进程入口。
- `internal/gateway/*`：接入层实现。
- `internal/logic/*`：业务层实现。
- `internal/infra/*`：基础设施抽象/实现（如 Mock gRPC Client）。

---

### 3. 分层设计

#### 3.1 接入层（Gateway）

**核心职责：**
- 管理长连接（WebSocket）。
- 维护用户多设备连接关系。
- 提供 gRPC 接口给 Logic 执行“在线推送”。

**关键组件：**

- `Client`（`internal/gateway/client.go`）
  - 封装单个 WebSocket 连接及其读写循环：
    - `ReadPump()`：负责接收客户端消息、处理心跳（Pong）。
    - `WritePump()`：负责向客户端下发消息、定时发送 Ping。
  - 内置防御性设计：
    - 使用 `send chan []byte` 作为发送缓冲，避免业务 goroutine 阻塞。
    - 使用 `sync.RWMutex + isClosed` 防止多次关闭 channel 触发 panic。

- `ConnectionManager`（`internal/gateway/conn_manager.go`）
  - 使用 **Bucket 分片 + FNV 哈希** 将用户连接分散到不同桶，降低锁竞争。
  - 支持：
    - `Add(Client)`：注册连接（支持多设备）。
    - `Remove(Client)`：移除连接，清理无用 map。
    - `PushAll(userID, payload)`：对同一用户所有在线设备推送。
    - `Count()`：返回全局在线连接数（用于监控）。

- `HTTPHandler`（`internal/gateway/handler.go`）
  - 暴露 `/ws` 接口：
    - 验证 `uid`（用户）与 `did`（设备）。
    - 升级为 WebSocket。
    - 创建 `Client` 并注册到 `ConnectionManager`。
    - 启动 `ReadPump` / `WritePump` 两个 goroutine。

- `RPCServer`（`internal/gateway/rpc_server.go`）
  - 对应 `api/protocol` 中的 gRPC 定义。
  - 接收来自 Logic 的推送请求，调用 `ConnectionManager.PushAll` 执行在线推送。
  - 当前处于 Mock / 雏形阶段，后续会接入真正的 gRPC。

#### 3.2 业务层（Logic）

**核心职责：**
- 为上游业务/运营侧提供统一的推送 API。
- 封装完整业务流程：鉴权 → 路由 → 在线推送（调用 Gateway）→ 离线存储。

**关键组件：**

- `GatewayClient` 接口 + `PushService`（`internal/logic/server.go`）
  - `GatewayClient`：抽象网关客户端依赖，隐藏 gRPC 实现细节。
  - `PushService.Push(ctx, userID, msg)`：
    1. [TODO] 鉴权（如校验 Token / 权限）。
    2. [TODO] 从 Redis 查路由：`user -> gatewayAddr`。
    3. 调用 `GatewayClient.PushToGateway` 执行在线推送。
    4. 若失败，将消息写入离线存储（[TODO]）。
  - 当前用 `localhost:9090` 作为默认 Gateway 地址，后续由路由模块接管。

- `HTTPHandler`（`internal/logic/handler.go`）
  - 暴露 `/api/push` HTTP 接口，完成：
    - 参数解析 & 校验。
    - 调用 `PushService.Push`。
    - 返回统一的 HTTP 响应。

- `Router`（`internal/logic/router.go`）
  - 封装 HTTP 路由注册，当前使用 `http.NewServeMux`：
    - 注册 `POST /api/push` → `HTTPHandler.HandlePush`。

- `infra.MockGatewayClient`（`internal/infra/mock_gateway.go`）
  - 实现 `GatewayClient` 接口，但只打印日志，不做真实网络调用。
  - 用于当前阶段的“单机联调”和测试，后续会被真正的 gRPC Client 替换。

---

### 4. 请求与消息流转

#### 4.1 在线推送流程（正常路径）

1. **客户端建立长连接**
   - Client 调用：`ws://gateway-host:8080/ws?uid={userID}&did={deviceID}`。
   - Gateway 验证参数，升级为 WebSocket，创建 `Client` 并注册到 `ConnectionManager`。
   - Gateway 启动 `ReadPump` / `WritePump`，通过 Ping/Pong 保持心跳。

2. **业务侧发起推送**
   - 后台/业务服务 HTTP 调用 Logic：`POST /api/push?uid={userID}&msg={content}`。

3. **Logic 处理推送**
   - `HTTPHandler.HandlePush` 解析参数。
   - 调用 `PushService.Push(ctx, userID, msg)`：
     - [未来] 鉴权。
     - [未来] 经 Redis 查到用户所在 Gateway 地址。
     - 通过 `GatewayClient.PushToGateway` 调用 Gateway 的 gRPC。

4. **Gateway 下发消息**
   - gRPC 服务端（`RPCServer.Push`）收到请求后调用：
     - `ConnectionManager.PushAll(userID, payload)`。
   - `PushAll` 找到该用户所有设备的 `Client`，调用 `Client.Send`：
     - `WritePump` 从 `send` channel 读取消息，写入 WebSocket。

5. **客户端收到推送**
   - 客户端 SDK 解析私有协议（`api/protocol/packet.go` 中定义的字段），触发 UI 展示。

#### 4.2 离线消息流程（失败回退）

当用户不在线或推送失败时：

1. `ConnectionManager.PushAll` 返回 `ErrUserOffline` 或其他错误。
2. Logic 层在 `PushService.Push` 中捕获错误：
   - 将消息写入离线存储（MySQL/MongoDB）。
   - 后续由「消息中心」页面通过 HTTP API 拉取：
     - 如：`GET /api/messages?uid={userID}&page=1&size=20`。

当前代码中已经在关键位置预留了 `[TODO]` 注释，说明未来会在这些节点接入数据库逻辑。

---

### 5. 扩展与高并发策略

#### 5.1 高并发连接管理

- **Bucket 分片**：
  - 通过 FNV 哈希 + 位运算，将用户分布到多个 `Bucket`，每个 Bucket 有自己的 `RWMutex`。
  - 降低全局锁竞争，提高并发性能。

- **快照发送策略（Snapshot）**：
  - 在 `PushAll` 中：
    - 先加读锁，拷贝当前用户的所有 `Client` 指针到本地切片。
    - 立刻释放锁，再逐个发送，避免长时间持有锁导致阻塞。

- **非阻塞发送 + 背压控制**：
  - `Client.Send` 使用非阻塞写 `send chan`。
  - 如果缓冲区已满，则直接关闭连接，避免被少数“坏客户端”拖垮整个 Gateway。

- **原子计数器监控**：
  - 使用 `atomic.AddInt64` 维护实时在线连接数（`ConnectionManager.Count()`），为后续监控打基础。

#### 5.2 可扩展性与服务发现（规划）

- **会话路由**（必做）：
  - 使用 Redis 维护 `session:{userID}:{deviceID} -> {gatewayAddr, lastSeen}`。
  - Gateway 在用户上线/下线时更新会话信息。
  - Logic 在推送前查询会话路由确定目标 Gateway。

- **服务注册发现**（可选 / 与运行环境相关）：
  - 在 K8s 场景下可以直接依赖 Service + DNS，不强制上独立注册中心。
  - 在裸机/VM 场景下，可以用 Consul/Nacos/etcd 来维护 Gateway 实例列表。

---

### 6. 当前实现与 Roadmap 对应关系

**当前已实现：**
- 分层架构（Gateway / Logic / Infra）。
- WebSocket 长连接管理（心跳、互踢、多端支持）。
- ConnectionManager 分片与并发安全。
- Logic 对外 HTTP 推送 API（Mock gRPC 调用）。
- 基础测试：`TestConnectionManager_Concurrency` 用于验证无死锁、无泄漏。

**预留但未实现（在代码中用 TODO 标明）：**
- 用户鉴权（Auth）。
- 会话路由查询（Redis）。
- 离线消息存储与拉取（MySQL/MongoDB）。
- 真正的 gRPC 客户端与服务端实现。

这些尚未完成的部分，在代码结构和 README / 文档中都已经明确标出，可作为后续 4 周迭代的主线任务。

---

### 7. 设计小结

- 通过 **分层 + 接口抽象 + 分片并发控制**，当前项目已经具备一个通用推送服务的“工程级骨架”。
- 早期可以在单机 / 少实例上快速落地验证；后续可以平滑演进到多实例 + 会话路由 + 离线消息的完整体系。
- 大部分关键扩展点（鉴权、路由、离线存储、服务发现）都已在代码中预留位置和接口，符合“脚手架阶段”的设计目标。


