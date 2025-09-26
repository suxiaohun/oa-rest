package incoming

import (
	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册收文管理路由（简化版，只保留上传接口）
func RegisterRoutes(router *gin.RouterGroup) {
	handler := NewIncomingHandler()
	
	incomingGroup := router.Group("/incoming")
	{
		// 文件上传解析接口（唯一接口）
		incomingGroup.POST("/upload", handler.UploadHandler)
		
		// 健康检查
		incomingGroup.GET("/health", handler.HealthHandler)
	}
}