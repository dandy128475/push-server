package infra

import (
	"context"
	"log"
)

// MockGatewayClient 模拟 gRPC 客户端
type MockGatewayClient struct{}

// 确保实现了 logic 层定义的接口
func (m *MockGatewayClient) PushToGateway(ctx context.Context, addr string, uid string, payload []byte) error {
	log.Printf("[Mock-RPC] Dialing %s | Push to %s: %s", addr, uid, string(payload))
	return nil
}
