package main

import (
	"log"
	"net/http"

	"push-service/internal/infra"
	"push-service/internal/logic"
)

func main() {
	// 1. 初始化基础设施 (Infrastructure)
	// 这里用 Mock，未来换成真实的 gRPC Client 只需要改这一行
	rpcClient := &infra.MockGatewayClient{}

	// 2. 初始化业务层 (Service Layer)
	// 注入 Client 依赖
	svc := logic.NewPushService(rpcClient)

	// 3. 初始化接入层 (Transport Layer)
	// 注入 Service 依赖
	handler := logic.NewHTTPHandler(svc)

	// 4. 初始化路由 (Router)
	// 注入 Handler
	r := logic.NewRouter(handler)

	// 5. 启动服务
	log.Println(">> [Logic] Business API listening on :8888...")
	// 这里直接传 r (Router)，而不是 nil
	if err := http.ListenAndServe(":8888", r); err != nil {
		log.Fatal(err)
	}
}
