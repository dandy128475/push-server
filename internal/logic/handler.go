package logic

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type HTTPHandler struct {
	svc *PushService
}

func NewHTTPHandler(svc *PushService) *HTTPHandler {
	return &HTTPHandler{svc: svc}
}

// 定义请求结构体，利用 Gin 的 tag 能力
type PushRequest struct {
	UID string `json:"uid" binding:"required"` // 必填校验
	Msg string `json:"msg" binding:"required"`
}

// HandlePush 改用 gin.Context
func (h *HTTPHandler) HandlePush(c *gin.Context) {
	var req PushRequest

	// 1. 自动解析并校验参数
	// 如果是 GET 请求用 ShouldBindQuery，POST 用 ShouldBindJSON
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 2. 调用业务逻辑
	err := h.svc.Push(c.Request.Context(), req.UID, req.Msg)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 3. 返回 JSON
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
