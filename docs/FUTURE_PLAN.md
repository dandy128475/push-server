## 🚀 Push-service 实施规划（Project Roadmap）

- **总周期**：4 Weeks  
- **目标**：从零到一完成高并发推送服务 MVP（支持 20W+ 在线连接，具备在线推送与离线存储能力）  

---
### 🗓️ Week 1 · 地基与核心链路（Foundation & Connectivity）

**阶段目标**：  
搭建工程骨架，打通 `Client <-> Gateway` 的长连接链路，确立通信协议。

#### 🔨 核心任务

- **协议定义（Day 1-2）**
  - 完成 `api/protocol/*.proto` 定义（**鉴权包 / 心跳包 / 推送包 / ACK 包**）。
  - 实现 Protobuf 编译脚本与 Go 结构体 / gRPC 代码生成。

- **接入层 Gateway 开发（Day 3–4）**
  - 实现基于 **Gorilla WebSocket** 的 Gateway Server。
  - 核心攻坚：实现 `ConnectionManager`（**Bucket 分片锁、多端支持**）—— 已在笔试代码中有第一版验证。
  - 实现心跳检测机制（`ReadPump` / `WritePump`），保证长连接健康状态可监控。

- **鉴权模块（Day 5）**
  - 实现基础的 **JWT** 解析与验证逻辑。
  - 在 WebSocket 握手阶段拦截未授权连接，拒绝非法接入。

#### 🏆 里程碑（Milestone 1）

- 服务可正常启动，客户端（wscat / 浏览器）可成功建立 WebSocket 长连接并保持心跳。  
- 单机压测可稳定承载 **≈ 1 万** 长连接，无崩溃、无明显内存泄漏。

---

### 🗓️ Week 2 · 分布式与在线推送（Distribution & Online Push）

**阶段目标**：  
引入 Logic 层与 Redis，实现 **跨节点的精准在线推送**。

#### 📌 核心任务

- **状态管理（Day 1–2）**
  - 引入 **Redis Cluster/Redis** 作为会话与路由中心。
  - 实现 Session Manager：
    - 用户上线：写入 `session:{userID}` → `{gatewayAddr, deviceId, lastSeen}`。
    - 用户下线：删除或过期对应 Session 数据。

- **Logic 逻辑层开发（Day 3）**
  - 搭建 HTTP API 框架（`handler` + `router`）。
  - 暴露对外推送接口：`/api/push` 等。
  - 集成 gRPC Client，实现 **Logic → Gateway** 的 RPC 调用闭环。

- **路由与发现（Day 4）**
  - 设计路由流程：  
    `HTTP 请求 → 查 Redis 获取 Gateway IP → 通过 gRPC 连接对应 Gateway → 下发消息`
  - 预留多机房 / 多实例扩展点（例如按机房、按权重做路由策略）。

- **端到端联调（Day 5）**
  - 启动多个 Gateway 实例：模拟 Client 连到 Gateway A / B。
  - 从 Logic 发起 HTTP 推送，确认消息总能落到“客户端实际连接”的 Gateway。

#### 🏆 里程碑（Milestone 2）

- 全链路打通：通过 Postman / curl 调用 HTTP 接口，真实客户端可以**在线收到推送**。  
- 分布式验证：启动至少 **2 个 Gateway 节点**，无论用户连到哪一台，都能正常收消息（路由正确）。

---

### 🗓️ Week 3 · 离线触达与可靠性（Offline & Reliability）

**阶段目标**：  
补齐“用户不在线”场景，引入 ACK 机制，做到“**尽最大努力投递 + 可追踪**”。

#### 📦 核心任务

- **离线存储设计（Day 1）**
  - 搭建 **MongoDB（或 MySQL）**。
  - 设计 Inbox 表 / 集合结构，例如：
    - `UserID`、`MsgID`、`Payload`、`Status`、`CreateTime`、`UpdateTime` 等字段。

- **离线兜底逻辑（Day 2–3）**
  - 改造 Logic 推送流程：
    - 当 RPC 调用失败，或者 Redis 查无 Session（用户不在线）时：
      - 将消息写入离线 Inbox（MongoDB / MySQL）。
  - 设计简单的“**重试 / 幂等策略**”，避免重复插入离线消息。

- **拉取同步接口（Day 4）**
  - 实现 `/api/sync` 接口（HTTP 或通过 WebSocket 信令）：
    - 客户端在重连 / 打开“消息中心”时调用；
    - 支持分页 / 游标拉取未读消息。

- **QoS 1 机制（Day 5）**
  - 在应用层引入 ACK：
    - 服务端下发消息 → 等待客户端 ACK；
    - 超时未 ACK → 标记为待重试或转为离线消息；
    - 为每条消息维护简要投递状态。

#### 🏆 里程碑（Milestone 3）

- 离线场景就绪：  
  断开 WebSocket 后发送的消息，用户重新连接或进入消息中心时可以被**同步回来**。  
- 数据可靠性：  
  重启所有服务后，历史离线消息仍可被正常查询与投递。

---

### 🗓️ Week 4 · 高并发优化与任务队列（Scale & Optimization）

**阶段目标**：  
通过队列与限流实现“**削峰填谷**”，补齐监控与压测，达到可上生产的最小闭环。

#### ⚙️ 核心任务

- **异步推送 Job（Day 1–2）**
  - 引入 **Kafka** 作为消息队列。
  - 新增 `cmd/job` 服务：
    - 消费 Kafka Topic 中的推送任务；
    - 调用 Logic / Gateway 执行实际下发。
  - 改造现有 HTTP 推送接口：
    - 接口只负责写入 Kafka，快速返回，提高写入吞吐和抗瞬时流量能力。

- **自我保护机制（Day 3）**
  - 在 Gateway 层实现 **限流（Rate Limit）**，防止握手风暴 / 恶意连接攻击。
  - 实现 **平滑重启（Graceful Shutdown）**：
    - 拒绝新连接；
    - 等待在途请求处理完毕后再退出。

- **可观测性建设（Day 4）**
  - 集成 **Prometheus Exporter**。
  - 输出关键指标（示例）：
    - `online_users`（在线用户数）
    - `msg_throughput`（单位时间推送量）
    - `push_latency`（端到端延迟）
    - `goroutine_count`（运行时协程数）

- **最终压测与验收（Day 5）**
  - 使用 `go-stress-testing` 或 JMeter，模拟 **20W 并发长连接 + 群发推送** 场景。
  - 产出性能压测报告与容量评估结论。

#### 🏆 最终里程碑（Final Milestone）

- **生产就绪**：具备基本的抗突发流量能力（Kafka 缓冲 + 限流 / 自我保护）。  
- **可监控可观测**：有 Grafana 大盘实时展示系统健康度与关键业务指标。  
- **交付完整**：Git 仓库包含：
  - 完整业务代码；
  - `Dockerfile`、`docker-compose`；
  - 部署 / 运维 / 压测说明文档。