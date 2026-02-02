package logic

import "net/http"

// NewRouter 返回一个配置好的路由复用器 (Mux)
func NewRouter(h *HTTPHandler) http.Handler {
	// 使用 Go 1.22+ 的新路由特性 (或者用 http.NewServeMux)
	mux := http.NewServeMux()

	// 注册路由
	mux.HandleFunc("POST /api/push", h.HandlePush) // 限制只能 POST，更规范
	// 兼容旧习惯，也可以不写 POST
	// mux.HandleFunc("/api/push", h.HandlePush)

	return mux
}
