package logic

import (
	"github.com/gin-gonic/gin"
)

// 返回 http.Handler 接口，这样 main 函数不需要改动太多
func NewRouter(h *HTTPHandler) *gin.Engine {
	// 生产环境模式
	// gin.SetMode(gin.ReleaseMode)

	r := gin.Default() // 自带 Logger 和 Recovery 中间件

	// 注册路由
	api := r.Group("/api")
	{
		api.POST("/push", h.HandlePush)
		// 未来可以加 api.POST("/broadcast", ...)
	}

	return r
}
