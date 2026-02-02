package gateway

import (
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// 生产环境注意：必须做严格的 Origin 校验
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// HTTPHandler 专门用于处理 HTTP 请求的对象
type HTTPHandler struct {
	CM *ConnectionManager
}

// NewHTTPHandler 构造函数
func NewHTTPHandler(cm *ConnectionManager) *HTTPHandler {
	return &HTTPHandler{CM: cm}
}

// ServeWs 处理 Websocket 握手请求
func (h *HTTPHandler) ServeWs(w http.ResponseWriter, r *http.Request) {
	// 1. 参数校验
	userID := r.URL.Query().Get("uid")
	deviceID := r.URL.Query().Get("did")

	if userID == "" || deviceID == "" {
		http.Error(w, "Missing uid or did", http.StatusBadRequest)
		return
	}

	// 2. 升级协议
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("[Gateway] Upgrade failed: %v", err)
		return
	}

	// 3. 封装 Client
	client := NewClient(userID, deviceID, conn, h.CM)

	// 4. 注册
	h.CM.Add(client)

	log.Printf("[Gateway] New Connection: User=%s Device=%s", userID, deviceID)

	// 5. 启动 Pump 协程，接管连接生命周期
	go client.WritePump()
	go client.ReadPump()
}
