package sharefile

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"io"
	"net/http"
	"oa-rest/common"
	"oa-rest/models/message"
	"path/filepath"
	"strings"
)

func ShareFileHandler(c *gin.Context) {
	// 获取当前用户（发送者）
	username := c.GetString("username")
	realName := c.GetString("realName")
	if realName == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	// 解析multipart form
	err := c.Request.ParseMultipartForm(32 << 20) // 32MB max
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 获取文件
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File is required"})
		return
	}
	defer file.Close()

	// 获取其他参数
	recipientsStr := c.PostForm("recipients")
	description := c.PostForm("description")

	// 解析接收者列表（假设逗号分隔）
	recipients := strings.Split(recipientsStr, ",")
	if len(recipients) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Recipients are required"})
		return
	}

	// 读取文件内容
	data, err := io.ReadAll(file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 生成唯一对象名称
	ext := filepath.Ext(header.Filename)
	objectName := uuid.New().String() + ext

	// 上传到S3 sharefile bucket
	url, err := common.UploadSharefile(objectName, data, header.Header.Get("Content-Type"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Upload failed: " + err.Error()})
		return
	}

	// 获取数据库连接
	db, err := common.ConnectDb()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "DB connection failed: " + err.Error()})
		return
	}

	// 对每个接收者插入记录
	for _, recipient := range recipients {
		// 插入sharefile记录
		sf := &ShareFile{
			SharerId:    username,
			RecipientId: recipient,
			FileUrls:    []string{url},
			Content:     description,
		}
		_, err = db.Insert(sf)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to insert sharefile: " + err.Error()})
			return
		}

		// 插入message通知
		msg := &message.Message{
			Sender:   realName,
			Receiver: recipient,
			Content:  description,
			FileName: header.Filename,
			FileUrl:  url,
			Type:     2, // 2 => 文件分享通知
			Status:   1,
			Priority: 1,
			RefId:    sf.Id,
		}
		_, err = db.Insert(msg)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to insert message: " + err.Error()})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"message": "File shared successfully", "url": url})
}
