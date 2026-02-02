package logic

import (
	"net/http"
)

// HTTPHandler 专门处理 HTTP 请求
type HTTPHandler struct {
	svc *PushService // 持有业务逻辑服务的引用
}

func NewHTTPHandler(svc *PushService) *HTTPHandler {
	return &HTTPHandler{svc: svc}
}

// HandlePush 处理 /api/push 请求
func (h *HTTPHandler) HandlePush(w http.ResponseWriter, r *http.Request) {
	// 1. 解析参数 (Transport Layer)
	// 在真实项目中，这里可能会用 json.Decode 或者 binding 库
	uid := r.URL.Query().Get("uid")
	msg := r.URL.Query().Get("msg")

	if uid == "" || msg == "" {
		http.Error(w, "missing uid or msg", http.StatusBadRequest)
		return
	}

	// 2. 调用业务逻辑 (Service Layer)
	err := h.svc.Push(r.Context(), uid, msg)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// 3. 返回响应
	w.Write([]byte("Push request accepted"))
}
