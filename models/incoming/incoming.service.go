package incoming

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"time"

	"oa-rest/common"
	"github.com/sirupsen/logrus"
)

// IncomingService 收文管理服务
type IncomingService struct {
	documentDAO *IncomingDocumentDAO
	processDAO  *IncomingProcessDAO
	aiClient    *common.Client
}

// NewIncomingService 创建收文管理服务
func NewIncomingService() *IncomingService {
	return &IncomingService{
		documentDAO: NewIncomingDocumentDAO(),
		processDAO:  NewIncomingProcessDAO(),
		aiClient:    common.AIHttpClient,
	}
}

// UploadDocument 上传收文文档，直接返回AI服务输出结果
func (s *IncomingService) UploadDocument(fileData []byte, fileName string, uploader string, remarks string) (*UploadResponse, error) {
	logrus.Infof("开始处理文件上传: %s, 上传人: %s", fileName, uploader)

	// 直接调用AI服务解析文档
	docInfo, err := s.parseDocument(fileData, fileName)
	if err != nil {
		logrus.Errorf("文档解析失败: %v", err)
		return nil, fmt.Errorf("文档解析失败: %w", err)
	}

	logrus.Infof("文档解析成功: %s", fileName)

	return &UploadResponse{
		Success:      true,
		Message:      "文档解析成功",
		DocumentInfo: docInfo,
	}, nil
}

// parseDocument 调用AI服务解析文档
func (s *IncomingService) parseDocument(fileData []byte, fileName string) (*DocumentInfo, error) {
	// 创建multipart表单数据
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	// 添加文件字段
	part, err := writer.CreateFormFile("file", fileName)
	if err != nil {
		return nil, fmt.Errorf("创建表单文件失败: %w", err)
	}

	_, err = io.Copy(part, bytes.NewReader(fileData))
	if err != nil {
		return nil, fmt.Errorf("写入文件数据失败: %w", err)
	}

	err = writer.Close()
	if err != nil {
		return nil, fmt.Errorf("关闭表单writer失败: %w", err)
	}

	// 创建HTTP请求
	url := fmt.Sprintf("%s:30063/upload", s.aiClient.BaseURL)
	req, err := http.NewRequest("POST", url, body)
	if err != nil {
		return nil, fmt.Errorf("创建HTTP请求失败: %w", err)
	}

	// 设置请求头
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Accept", "application/json")

	// 发送请求
	client := &http.Client{
		Timeout: 120 * time.Second, // 2分钟超时
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("发送解析请求失败: %w", err)
	}
	defer resp.Body.Close()

	// 检查响应状态码
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("文档解析服务返回错误状态码: %d, 响应: %s", resp.StatusCode, string(body))
	}

	// 解析响应
	var result struct {
		Success      bool         `json:"success"`
		Message      string       `json:"message"`
		DocumentID   string       `json:"document_id"`
		DocumentInfo DocumentInfo `json:"document_info"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if !result.Success {
		return nil, fmt.Errorf("文档解析失败: %s", result.Message)
	}

	return &result.DocumentInfo, nil
}

// ProcessDocument 处理收文
func (s *IncomingService) ProcessDocument(req *ProcessRequest) (*ProcessResponse, error) {
	logrus.Infof("开始处理收文: %d, 处理人: %s, 操作: %d", req.DocumentID, req.Processor, req.Action)

	// 1. 获取收文记录
	doc, err := s.documentDAO.GetByID(req.DocumentID)
	if err != nil {
		return nil, fmt.Errorf("获取收文记录失败: %w", err)
	}

	// 2. 创建处理记录
	process := &IncomingProcess{
		DocumentID: req.DocumentID,
		Processor:  req.Processor,
		ProcessorName: req.Processor,
		Action:     req.Action,
		Comment:    req.Comment,
		Recipient:  req.Recipient,
	}

	err = s.processDAO.Create(process)
	if err != nil {
		logrus.Errorf("创建处理记录失败: %v", err)
		return nil, fmt.Errorf("创建处理记录失败: %w", err)
	}

	// 3. 更新收文状态
	var newStatus string
	switch req.Action {
	case ActionArchive:
		newStatus = "archived"
	case ActionReceive, ActionComment:
		newStatus = "processed"
	default:
		newStatus = doc.Status // 保持原状态
	}

	if newStatus != doc.Status {
		err = s.documentDAO.UpdateStatus(req.DocumentID, newStatus, req.Processor)
		if err != nil {
			logrus.Errorf("更新收文状态失败: %v", err)
			return nil, fmt.Errorf("更新收文状态失败: %w", err)
		}
	}

	logrus.Infof("收文处理完成: %d, 新状态: %s", req.DocumentID, newStatus)

	return &ProcessResponse{
		Success: true,
		Message: "处理成功",
	}, nil
}

// GetDocumentList 获取收文列表
func (s *IncomingService) GetDocumentList(req *ListRequest) (*ListResponse, error) {
	logrus.Infof("获取收文列表: 页码=%d, 每页=%d, 状态=%s", req.Page, req.PageSize, req.Status)

	// 设置默认值
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 || req.PageSize > 100 {
		req.PageSize = 10
	}

	docs, total, err := s.documentDAO.List(req)
	if err != nil {
		return nil, fmt.Errorf("查询收文列表失败: %w", err)
	}

	return &ListResponse{
		Success:  true,
		Message:  "查询成功",
		Data:     docs,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, nil
}

// GetDocumentDetail 获取收文详情
func (s *IncomingService) GetDocumentDetail(id int64) (*DetailResponse, error) {
	logrus.Infof("获取收文详情: %d", id)

	// 1. 获取收文记录
	doc, err := s.documentDAO.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("获取收文记录失败: %w", err)
	}

	// 2. 获取处理记录
	processes, err := s.processDAO.GetByDocumentID(id)
	if err != nil {
		logrus.Warnf("获取处理记录失败: %v", err)
		// 不中断主流程
		processes = []*IncomingProcess{}
	}

	return &DetailResponse{
		Success:     true,
		Message:     "查询成功",
		Document:    doc,
		ProcessList: processes,
	}, nil
}

// getContentType 根据文件扩展名获取Content-Type
func getContentType(fileName string) string {
	ext := filepath.Ext(fileName)
	switch ext {
	case ".pdf":
		return "application/pdf"
	case ".doc":
		return "application/msword"
	case ".docx":
		return "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	case ".xls":
		return "application/vnd.ms-excel"
	case ".xlsx":
		return "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	case ".ppt":
		return "application/vnd.ms-powerpoint"
	case ".pptx":
		return "application/vnd.openxmlformats-officedocument.presentationml.presentation"
	case ".txt":
		return "text/plain"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	default:
		return "application/octet-stream"
	}
}