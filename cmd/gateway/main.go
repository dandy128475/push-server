package main

import (
	"log"
	"net"
	"net/http"

	"push-service/internal/gateway"
	// "push/api/protocol"
	// "google.golang.org/grpc"
)

func main() {
	// 1. 初始化核心组件 (Infrastructure)
	// 创建连接管理器
	connMgr := gateway.NewConnectionManager(1024)

	// 创建 HTTP 处理器，并把 connMgr 注入进去
	wsHandler := gateway.NewHTTPHandler(connMgr)

	// 2. 启动 RPC 服务 (Internal Communication)
	go func() {
		_, err := net.Listen("tcp", ":9090")
		if err != nil {
			log.Fatalf("failed to listen: %v", err)
		}
		// s := grpc.NewServer()
		// protocol.RegisterGatewayServiceServer(s, &gateway.RPCServer{ConnMgr: connMgr})
		log.Println(">> [Gateway] RPC Server listening on :9090...")
		// s.Serve(lis)
	}()

	// 3. 启动 HTTP/WebSocket 服务 (Public Access)
	http.HandleFunc("/ws", wsHandler.ServeWs)

	log.Println(">> [Gateway] WebSocket Server listening on :8080...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
