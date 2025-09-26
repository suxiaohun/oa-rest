package incoming

import (
	"fmt"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// IncomingHandler 收文管理处理器
type IncomingHandler struct {
	service *IncomingService
}

// NewIncomingHandler 创建收文管理处理器
func NewIncomingHandler() *IncomingHandler {
	return &IncomingHandler{
		service: NewIncomingService(),
	}
}

// UploadHandler 处理收文上传
func (h *IncomingHandler) UploadHandler(c *gin.Context) {
	logrus.Info("收到收文上传请求")

	// 获取上传人信息
	uploader := c.PostForm("uploader")
	if uploader == "" {
		uploader = "system" // 默认上传人
	}

	// 获取备注信息
	remarks := c.PostForm("remarks")

	// 获取上传的文件
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		logrus.Errorf("获取上传文件失败: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "请上传文件",
		})
		return
	}
	defer file.Close()

	// 读取文件数据
	fileData, err := io.ReadAll(file)
	if err != nil {
		logrus.Errorf("读取文件数据失败: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "读取文件失败",
		})
		return
	}

	// 检查文件大小（限制100MB）
	if len(fileData) > 100*1024*1024 {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "文件大小不能超过100MB",
		})
		return
	}

	logrus.Infof("开始处理文件上传: %s, 大小: %d bytes, 上传人: %s", header.Filename, len(fileData), uploader)

	// 调用服务层处理上传
	response, err := h.service.UploadDocument(fileData, header.Filename, uploader, remarks)
	if err != nil {
		logrus.Errorf("文档上传失败: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": fmt.Sprintf("文档上传失败: %v", err),
		})
		return
	}

	logrus.Info("文档解析完成")
	c.JSON(http.StatusOK, response)
}

// HealthHandler 健康检查
func (h *IncomingHandler) HealthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "收文管理服务正常运行",
	})
}