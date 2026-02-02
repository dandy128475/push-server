package logic

import (
	"context"
	"log"
)

// GatewayClient 抽象网关客户端接口 (用于解耦 gRPC)
type GatewayClient interface {
	PushToGateway(ctx context.Context, gatewayAddr string, userID string, payload []byte) error
}

type PushService struct {
	gwClient GatewayClient
}

func NewPushService(client GatewayClient) *PushService {
	return &PushService{gwClient: client}
}

// 业务逻辑处理，无状态，负责鉴权、查路由、调 RPC。
// Push 业务层入口：发送消息
func (s *PushService) Push(ctx context.Context, userID string, msg string) error {
	// 1. [TODO] 鉴权 (Check Auth)

	// 2. [TODO] 路由查找 (Discovery)
	// Redis.Get("session:" + userID) -> 返回 gatewayIP
	// 这里 Mock 假定用户就在本地 localhost:9090 的 Gateway 上
	gatewayAddr := "localhost:9090"

	log.Printf("[Logic] Routing user %s to gateway %s", userID, gatewayAddr)

	// 3. RPC 调用 Gateway
	err := s.gwClient.PushToGateway(ctx, gatewayAddr, userID, []byte(msg))
	if err != nil {
		// 4. [TODO] 如果失败，写入离线存储 (Inbox Storage)
		log.Printf("[Logic] Online push failed, saving to offline DB...")
		return nil
	}
	return nil
}
