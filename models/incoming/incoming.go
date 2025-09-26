package incoming

import (
	"time"
)

// IncomingDocument 收文管理实体
type IncomingDocument struct {
	ID             int64     `json:"id" xorm:"pk autoincr notnull"`
	DocumentID     string    `json:"document_id" xorm:"varchar(255) notnull unique"`
	Title          string    `json:"title" xorm:"varchar(500)"`
	DocumentNumber string    `json:"document_number" xorm:"varchar(255)"`
	Organization   string    `json:"organization" xorm:"varchar(500)"`
	Date           string    `json:"date" xorm:"varchar(50)"`
	FileName       string    `json:"file_name" xorm:"varchar(255) notnull"`
	FileURL        string    `json:"file_url" xorm:"text notnull"`
	FileType       string    `json:"file_type" xorm:"varchar(100)"`
	FileSize       int64     `json:"file_size" xorm:"bigint"`
	UploadTime     string    `json:"upload_time" xorm:"varchar(50)"`
	Status         string    `json:"status" xorm:"varchar(50) notnull default 'pending'"`
	ParsedContent  string    `json:"parsed_content" xorm:"text"`
	ErrorMessage   string    `json:"error_message" xorm:"text"`
	Receiver       string    `json:"receiver" xorm:"varchar(255)"`
	Department     string    `json:"department" xorm:"varchar(255)"`
	Priority       string    `json:"priority" xorm:"varchar(50) default 'medium'"`
	Category       string    `json:"category" xorm:"varchar(255)"`
	Remarks        string    `json:"remarks" xorm:"text"`
	CreatedAt      time.Time `json:"created_at" xorm:"timestamp created"`
	UpdatedAt      time.Time `json:"updated_at" xorm:"timestamp updated"`
	CreatedBy      int64     `json:"created_by" xorm:"bigint"`
	UpdatedBy      int64     `json:"updated_by" xorm:"bigint"`
}

// IncomingProcess 收文处理记录实体
type IncomingProcess struct {
	ID            int64     `json:"id" xorm:"pk autoincr notnull"`
	DocumentID    int64     `json:"document_id" xorm:"notnull"`
	Processor     string    `json:"processor" xorm:"varchar(64) notnull"`
	ProcessorName string    `json:"processor_name" xorm:"varchar(64)"`
	Action        int32     `json:"action" xorm:"int notnull"`
	Comment       string    `json:"comment" xorm:"text"`
	Recipient     string    `json:"recipient" xorm:"varchar(255)"`
	ProcessTime   time.Time `json:"process_time" xorm:"datetime notnull created"`
}

// 收文状态常量
const (
	StatusPending   = 1 // 未处理
	StatusProcessed = 2 // 已处理
	StatusArchived  = 3 // 已归档
)

// 处理操作类型常量
const (
	ActionReceive   = 1 // 接收
	ActionForward   = 2 // 转发
	ActionComment   = 3 // 批注
	ActionArchive   = 4 // 归档
	ActionReject    = 5 // 退回
)

// UploadRequest 上传请求
type UploadRequest struct {
	File        []byte `json:"-" form:"-"`
	FileName    string `json:"file_name" form:"file_name"`
	Uploader    string `json:"uploader" form:"uploader"`
	Remarks     string `json:"remarks" form:"remarks"`
	DocumentNumber string `json:"document_number" form:"document_number"`
	Organization   string `json:"organization" form:"organization"`
	DocumentDate   string `json:"document_date" form:"document_date"`
}

// UploadResponse 上传响应
type UploadResponse struct {
	Success      bool   `json:"success"`
	Message      string `json:"message"`
	DocumentInfo *DocumentInfo `json:"document_info"`
}

// DocumentInfo 文档信息
type DocumentInfo struct {
	Title          string `json:"title"`
	DocumentNumber string `json:"document_number"`
	Organization   string `json:"organization"`
	Date           string `json:"date"`
	FileName       string `json:"file_name"`
	UploadTime     string `json:"upload_time"`
	Receiver       string `json:"receiver"`
	Department     string `json:"department"`
	Priority       string `json:"priority"`
	Category       string `json:"category"`
}

// ProcessRequest 处理请求
type ProcessRequest struct {
	DocumentID int64  `json:"document_id" form:"document_id" binding:"required"`
	Action     int32  `json:"action" form:"action" binding:"required"`
	Comment    string `json:"comment" form:"comment"`
	Recipient  string `json:"recipient" form:"recipient"`
	Processor  string `json:"processor" form:"processor" binding:"required"`
}

// ProcessResponse 处理响应
type ProcessResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// ListRequest 列表请求
type ListRequest struct {
	Page       int    `json:"page" form:"page"`
	PageSize   int    `json:"page_size" form:"page_size"`
	Status     string `json:"status" form:"status"`
	Uploader   string `json:"uploader" form:"uploader"`
	Processor  string `json:"processor" form:"processor"`
	StartDate  string `json:"start_date" form:"start_date"`
	EndDate    string `json:"end_date" form:"end_date"`
	Keyword    string `json:"keyword" form:"keyword"`
}

// ListResponse 列表响应
type ListResponse struct {
	Success  bool                `json:"success"`
	Message  string              `json:"message"`
	Data     []*IncomingDocument `json:"data"`
	Total    int64               `json:"total"`
	Page     int                 `json:"page"`
	PageSize int                 `json:"page_size"`
}

// DetailResponse 详情响应
type DetailResponse struct {
	Success     bool                `json:"success"`
	Message     string              `json:"message"`
	Document    *IncomingDocument   `json:"document"`
	ProcessList []*IncomingProcess  `json:"process_list"`
}