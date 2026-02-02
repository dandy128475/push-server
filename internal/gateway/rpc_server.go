package gateway

import (
	"context"
	"log"
	// 假设这里是生成的 proto 代码包，实际项目中需要 import
	// pb "hercules-push/api/protocol"
)

// RPCServer 实现 GatewayService 接口
type RPCServer struct {
	ConnMgr *ConnectionManager
}

// Mock 这里的请求结构体，模拟 Proto 生成的代码
type PushRequest struct {
	UserID  string
	Payload []byte
}

func (s *RPCServer) Push(ctx context.Context, req *PushRequest) error {
	log.Printf("[Gateway-RPC] Received push request for user: %s", req.UserID)

	// 调用本地连接管理进行下发
	err := s.ConnMgr.PushAll(req.UserID, req.Payload)
	if err != nil {
		log.Printf("[Gateway-RPC] Push failed: %v", err)
		return err
	}
	return nil
}
