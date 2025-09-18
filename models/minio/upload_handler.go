package minio

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"oa-rest/common"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

// UploadResponse 上传响应
type UploadResponse struct {
	URL      string `json:"url"`
	FileName string `json:"fileName"`
	FileSize int64  `json:"fileSize"`
	Bucket   string `json:"bucket"`
}

// UploadDocumentHandler 上传文档到指定bucket
func UploadDocumentHandler(c *gin.Context) {
	bucketName := c.Param("bucketName")

	// 验证bucket名称
	if !isValidBucket(bucketName) {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "不支持的bucket名称",
			"data":    nil,
		})
		return
	}

	// 获取上传的文件
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "获取上传文件失败: " + err.Error(),
			"data":    nil,
		})
		return
	}
	defer file.Close()

	// 读取文件内容
	buffer := make([]byte, header.Size)
	_, err = file.Read(buffer)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "读取文件内容失败: " + err.Error(),
			"data":    nil,
		})
		return
	}

	// 生成文件名（使用原文件名或自定义文件名）
	customFileName := c.PostForm("fileName")
	fileName := customFileName
	if fileName == "" {
		fileName = header.Filename
	}

	// 可以指定路径前缀
	prefix := c.PostForm("prefix")
	if prefix != "" {
		// 确保prefix以/结尾
		if !strings.HasSuffix(prefix, "/") {
			prefix += "/"
		}
		fileName = prefix + fileName
	}

	// 根据文件扩展名确定Content-Type
	contentType := getContentTypeFromFileName(header.Filename)

	var url string
	var uploadErr error

	// 根据bucket类型上传文件
	switch bucketName {
	case "test":
		url, uploadErr = common.MinioClient.UploadBytesFromMemory(fileName, buffer, contentType)
	case "documents":
		url, uploadErr = common.UploadDocument(fileName, buffer, contentType)
	case "meeting":
		// 如果是音频文件，使用专门的音频上传方法
		if isAudioFile(header.Filename) {
			// 对于音频文件，需要先保存到临时文件再上传
			uploadErr = uploadAudioToMeeting(fileName, buffer, contentType)
		} else {
			url, uploadErr = common.UploadMeeting(fileName, buffer, contentType)
		}
	}

	if uploadErr != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "文件上传失败: " + uploadErr.Error(),
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "文件上传成功",
		"data": UploadResponse{
			URL:      url,
			FileName: fileName,
			FileSize: header.Size,
			Bucket:   bucketName,
		},
	})
}

// UploadAndParseDocumentHandler 上传文档并调用AI服务进行解析
func UploadAndParseDocumentHandler(c *gin.Context) {
	bucketName := c.Param("bucketName")

	// 验证bucket名称
	if bucketName != "documents" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "文档解析接口只支持 'documents' bucket",
			"data":    nil,
		})
		return
	}

	// 获取上传的文件
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "获取上传文件失败: " + err.Error(),
			"data":    nil,
		})
		return
	}
	defer file.Close()

	// 读取文件内容
	buffer := make([]byte, header.Size)
	_, err = file.Read(buffer)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "读取文件内容失败: " + err.Error(),
			"data":    nil,
		})
		return
	}

	// 生成文件名（使用原文件名或自定义文件名）
	customFileName := c.PostForm("fileName")
	fileName := customFileName
	if fileName == "" {
		fileName = header.Filename
	}

	// 可以指定路径前缀
	prefix := c.PostForm("prefix")
	if prefix != "" {
		// 确保prefix以/结尾
		if !strings.HasSuffix(prefix, "/") {
			prefix += "/"
		}
		fileName = prefix + fileName
	}

	// 根据文件扩展名确定Content-Type
	contentType := getContentTypeFromFileName(header.Filename)

	// 上传文件到MinIO
	url, uploadErr := common.UploadDocument(fileName, buffer, contentType)
	if uploadErr != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "文件上传失败: " + uploadErr.Error(),
			"data":    nil,
		})
		return
	}

	// 调用AI服务进行文档解析
	aiClient := common.DocQAHttpClient
	if aiClient == nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "AI服务客户端未初始化",
			"data":    nil,
		})
		return
	}

	// 准备请求数据
	formData := map[string]string{
		"bucket":   bucketName,
		"fileName": fileName,
		"fileUrl":  url,
	}

	// 创建一个包含文件的buffer
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	// 添加文件
	part, err := writer.CreateFormFile("file", header.Filename)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "创建表单文件失败: " + err.Error(),
			"data":    nil,
		})
		return
	}
	_, err = io.Copy(part, bytes.NewReader(buffer))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "复制文件数据失败: " + err.Error(),
			"data":    nil,
		})
		return
	}

	// 添加其他表单字段
	for key, value := range formData {
		writer.WriteField(key, value)
	}

	writer.Close()

	// 发送请求到AI服务
	aiUrl := fmt.Sprintf("%s/documents/upload", aiClient.BaseURL)
	req, err := http.NewRequest("POST", aiUrl, body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "创建AI服务请求失败: " + err.Error(),
			"data":    nil,
		})
		return
	}

	// 设置请求头
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := aiClient.Client.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "调用AI服务失败: " + err.Error(),
			"data":    nil,
		})
		return
	}
	defer resp.Body.Close()

	// 读取并解析AI服务响应
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "读取AI服务响应失败: " + err.Error(),
			"data":    nil,
		})
		return
	}

	// 解析AI服务响应
	var aiResponse map[string]interface{}
	if err := json.Unmarshal(respBody, &aiResponse); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "解析AI服务响应失败: " + err.Error(),
			"data":    nil,
		})
		return
	}

	// 返回成功响应
	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "文件上传并解析成功",
		"data": UploadResponse{
			URL:      url,
			FileName: fileName,
			FileSize: header.Size,
			Bucket:   bucketName,
		},
		"ai_response": aiResponse,
	})
}

// BatchUploadDocumentsHandler 批量上传文档
func BatchUploadDocumentsHandler(c *gin.Context) {
	bucketName := c.Param("bucketName")

	// 验证bucket名称
	if !isValidBucket(bucketName) {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "不支持的bucket名称",
			"data":    nil,
		})
		return
	}

	// 获取多个上传的文件
	form, err := c.MultipartForm()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "获取表单数据失败: " + err.Error(),
			"data":    nil,
		})
		return
	}

	files := form.File["files"]
	if len(files) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "没有找到上传的文件",
			"data":    nil,
		})
		return
	}

	var results []UploadResponse
	var failedFiles []string

	for _, fileHeader := range files {
		file, err := fileHeader.Open()
		if err != nil {
			failedFiles = append(failedFiles, fileHeader.Filename+" (打开失败)")
			continue
		}

		buffer := make([]byte, fileHeader.Size)
		_, err = file.Read(buffer)
		file.Close()

		if err != nil {
			failedFiles = append(failedFiles, fileHeader.Filename+" (读取失败)")
			continue
		}

		fileName := fileHeader.Filename
		prefix := c.PostForm("prefix")
		if prefix != "" {
			if !strings.HasSuffix(prefix, "/") {
				prefix += "/"
			}
			fileName = prefix + fileName
		}

		contentType := getContentTypeFromFileName(fileHeader.Filename)

		var url string
		var uploadErr error

		switch bucketName {
		case "test":
			url, uploadErr = common.MinioClient.UploadBytesFromMemory(fileName, buffer, contentType)
		case "documents":
			url, uploadErr = common.UploadDocument(fileName, buffer, contentType)
		case "meeting":
			if isAudioFile(fileHeader.Filename) {
				uploadErr = uploadAudioToMeeting(fileName, buffer, contentType)
			} else {
				url, uploadErr = common.UploadMeeting(fileName, buffer, contentType)
			}
		}

		if uploadErr != nil {
			failedFiles = append(failedFiles, fileHeader.Filename+" (上传失败: "+uploadErr.Error()+")")
		} else {
			results = append(results, UploadResponse{
				URL:      url,
				FileName: fileName,
				FileSize: fileHeader.Size,
				Bucket:   bucketName,
			})
		}
	}

	response := gin.H{
		"code":    200,
		"message": "批量上传完成",
		"data": gin.H{
			"success": results,
			"failed": failedFiles,
		},
	}

	c.JSON(http.StatusOK, response)
}

// 辅助函数
func isValidBucket(bucketName string) bool {
	switch bucketName {
	case "test", "documents", "meeting":
		return true
	default:
		return false
	}
}

func getContentTypeFromFileName(fileName string) string {
	ext := strings.ToLower(filepath.Ext(fileName))
	switch ext {
	case ".pdf":
		return "application/pdf"
	case ".doc", ".docx":
		return "application/msword"
	case ".xls", ".xlsx":
		return "application/vnd.ms-excel"
	case ".ppt", ".pptx":
		return "application/vnd.ms-powerpoint"
	case ".txt":
		return "text/plain"
	case ".md":
		return "text/markdown"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".gif":
		return "image/gif"
	case ".mp3":
		return "audio/mpeg"
	case ".wav":
		return "audio/wav"
	case ".m4a":
		return "audio/mp4"
	case ".mp4":
		return "video/mp4"
	case ".zip":
		return "application/zip"
	default:
		return "application/octet-stream"
	}
}

func isAudioFile(fileName string) bool {
	ext := strings.ToLower(filepath.Ext(fileName))
	switch ext {
	case ".mp3", ".wav", ".m4a", ".ogg", ".flac":
		return true
	default:
		return false
	}
}

func uploadAudioToMeeting(fileName string, buffer []byte, contentType string) error {
	// 由于UploadAudioFile需要文件路径，这里暂时使用UploadMeeting方法
	// 如果需要支持内存中的音频文件上传，可以扩展common包
	_, err := common.UploadMeeting(fileName, buffer, contentType)
	return err
}