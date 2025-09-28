package docindex

import (
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"time"

	"oa-rest/common"
	log "github.com/sirupsen/logrus"
)

// DocIndexService 文档索引服务
type DocIndexService struct{}

// NewDocIndexService 创建文档索引服务实例
func NewDocIndexService() *DocIndexService {
	return &DocIndexService{}
}

// UploadAndIndexDocument 上传并索引文档
func (s *DocIndexService) UploadAndIndexDocument(fileHeader *multipart.FileHeader, authToken string) (*UploadDocumentResponse, error) {
	// 保存上传的文件到临时目录
	tempDir := "./temp"
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		log.Errorf("创建临时目录失败: %v", err)
		return nil, fmt.Errorf("创建临时目录失败: %v", err)
	}

	// 生成临时文件路径
	tempFileName := fmt.Sprintf("%d_%s", time.Now().Unix(), fileHeader.Filename)
	tempFilePath := filepath.Join(tempDir, tempFileName)

	// 保存文件
	srcFile, err := fileHeader.Open()
	if err != nil {
		log.Errorf("打开上传文件失败: %v", err)
		return nil, fmt.Errorf("打开上传文件失败: %v", err)
	}
	defer srcFile.Close()

	dstFile, err := os.Create(tempFilePath)
	if err != nil {
		log.Errorf("创建临时文件失败: %v", err)
		return nil, fmt.Errorf("创建临时文件失败: %v", err)
	}
	defer dstFile.Close()

	if _, err := io.Copy(dstFile, srcFile); err != nil {
		log.Errorf("保存文件失败: %v", err)
		return nil, fmt.Errorf("保存文件失败: %v", err)
	}

	// 调用文档索引服务
	response, err := s.indexDocument(tempFilePath, fileHeader.Filename, authToken)
	if err != nil {
		log.Errorf("文档索引失败: %v", err)
		return nil, err
	}

	// 清理临时文件
	os.Remove(tempFilePath)

	return response, nil
}

// indexDocument 调用AI服务索引文档
func (s *DocIndexService) indexDocument(filePath, originalFileName string, authToken string) (*UploadDocumentResponse, error) {
	// 设置认证头
	if authToken != "" {
		common.DocIndexHttpClient.SetHeader("Authorization", "Bearer "+authToken)
	}

	// 构建表单数据
	formData := map[string]string{}
	files := map[string]string{
		"file": filePath,
	}

	var response UploadDocumentResponse
	err := common.DocIndexHttpClient.PostForm("/upload_document", formData, files, &response)
	if err != nil {
		log.Errorf("调用文档索引服务失败: %v", err)
		return nil, fmt.Errorf("调用文档索引服务失败: %v", err)
	}

	return &response, nil
}

// IndexDocumentFromMinIO 从MinIO索引文档
func (s *DocIndexService) IndexDocumentFromMinIO(bucketName, objectName string) (*UploadDocumentResponse, error) {
	// 这里可以实现从MinIO下载文件并索引的逻辑
	// 暂时返回错误，后续可以扩展
	return nil, fmt.Errorf("从MinIO索引文档功能暂未实现")
}