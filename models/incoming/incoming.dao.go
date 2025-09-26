package incoming

import (
	"fmt"

	"oa-rest/common"
	"github.com/google/uuid"
)

// IncomingDocumentDAO 收文管理DAO
type IncomingDocumentDAO struct{}

// NewIncomingDocumentDAO 创建收文管理DAO
func NewIncomingDocumentDAO() *IncomingDocumentDAO {
	return &IncomingDocumentDAO{}
}

// Create 创建收文记录
func (dao *IncomingDocumentDAO) Create(doc *IncomingDocument) error {
	db, err := common.ConnectDb()
	if err != nil {
		return fmt.Errorf("数据库连接失败: %w", err)
	}

	_, err = db.Insert(doc)
	if err != nil {
		return fmt.Errorf("创建收文记录失败: %w", err)
	}

	return nil
}

// GetByID 根据ID获取收文记录
func (dao *IncomingDocumentDAO) GetByID(id int64) (*IncomingDocument, error) {
	db, err := common.ConnectDb()
	if err != nil {
		return nil, fmt.Errorf("数据库连接失败: %w", err)
	}

	doc := &IncomingDocument{}
	has, err := db.ID(id).Get(doc)
	if err != nil {
		return nil, fmt.Errorf("查询收文记录失败: %w", err)
	}
	if !has {
		return nil, fmt.Errorf("收文记录不存在")
	}

	return doc, nil
}

// GetByDocumentID 根据文档ID获取收文记录
func (dao *IncomingDocumentDAO) GetByDocumentID(documentID string) (*IncomingDocument, error) {
	db, err := common.ConnectDb()
	if err != nil {
		return nil, fmt.Errorf("数据库连接失败: %w", err)
	}

	doc := &IncomingDocument{}
	has, err := db.Where("document_id = ?", documentID).Get(doc)
	if err != nil {
		return nil, fmt.Errorf("查询收文记录失败: %w", err)
	}
	if !has {
		return nil, fmt.Errorf("收文记录不存在")
	}

	return doc, nil
}

// Update 更新收文记录
func (dao *IncomingDocumentDAO) Update(doc *IncomingDocument) error {
	db, err := common.ConnectDb()
	if err != nil {
		return fmt.Errorf("数据库连接失败: %w", err)
	}

	_, err = db.ID(doc.ID).Update(doc)
	if err != nil {
		return fmt.Errorf("更新收文记录失败: %w", err)
	}

	return nil
}

// UpdateStatus 更新收文状态
func (dao *IncomingDocumentDAO) UpdateStatus(id int64, status string, processor string) error {
	db, err := common.ConnectDb()
	if err != nil {
		return fmt.Errorf("数据库连接失败: %w", err)
	}

	doc := &IncomingDocument{
		Status:    status,
	}
	_, err = db.ID(id).Cols("status", "updated_at").Update(doc)
	if err != nil {
		return fmt.Errorf("更新收文状态失败: %w", err)
	}

	return nil
}

// List 获取收文列表
func (dao *IncomingDocumentDAO) List(req *ListRequest) ([]*IncomingDocument, int64, error) {
	db, err := common.ConnectDb()
	if err != nil {
		return nil, 0, fmt.Errorf("数据库连接失败: %w", err)
	}

	// 构建查询条件
	session := db.NewSession()
	defer session.Close()

	if req.Status != "" {
		session = session.Where("status = ?", req.Status)
	}
	if req.Uploader != "" {
		session = session.Where("uploader = ?", req.Uploader)
	}
	if req.Processor != "" {
		session = session.Where("processor = ?", req.Processor)
	}
	if req.StartDate != "" {
		session = session.Where("upload_time >= ?", req.StartDate)
	}
	if req.EndDate != "" {
		session = session.Where("upload_time <= ?", req.EndDate+" 23:59:59")
	}
	if req.Keyword != "" {
		session = session.Where("title LIKE ? OR document_number LIKE ? OR organization LIKE ?", 
			"%"+req.Keyword+"%", "%"+req.Keyword+"%", "%"+req.Keyword+"%")
	}

	// 获取总数
	total, err := session.Count(&IncomingDocument{})
	if err != nil {
		return nil, 0, fmt.Errorf("统计收文数量失败: %w", err)
	}

	// 分页查询
	var docs []*IncomingDocument
	err = session.OrderBy("upload_time DESC").
		Limit(req.PageSize, (req.Page-1)*req.PageSize).
		Find(&docs)
	if err != nil {
		return nil, 0, fmt.Errorf("查询收文列表失败: %w", err)
	}

	return docs, total, nil
}

// Delete 删除收文记录
func (dao *IncomingDocumentDAO) Delete(id int64) error {
	db, err := common.ConnectDb()
	if err != nil {
		return fmt.Errorf("数据库连接失败: %w", err)
	}

	_, err = db.ID(id).Delete(&IncomingDocument{})
	if err != nil {
		return fmt.Errorf("删除收文记录失败: %w", err)
	}

	return nil
}

// GenerateDocumentID 生成文档唯一ID
func GenerateDocumentID() string {
	return "doc_" + uuid.New().String()
}

// IncomingProcessDAO 收文处理记录DAO
type IncomingProcessDAO struct{}

// NewIncomingProcessDAO 创建收文处理记录DAO
func NewIncomingProcessDAO() *IncomingProcessDAO {
	return &IncomingProcessDAO{}
}

// Create 创建处理记录
func (dao *IncomingProcessDAO) Create(process *IncomingProcess) error {
	db, err := common.ConnectDb()
	if err != nil {
		return fmt.Errorf("数据库连接失败: %w", err)
	}

	_, err = db.Insert(process)
	if err != nil {
		return fmt.Errorf("创建处理记录失败: %w", err)
	}

	return nil
}

// GetByDocumentID 获取文档的处理记录
func (dao *IncomingProcessDAO) GetByDocumentID(documentID int64) ([]*IncomingProcess, error) {
	db, err := common.ConnectDb()
	if err != nil {
		return nil, fmt.Errorf("数据库连接失败: %w", err)
	}

	var processes []*IncomingProcess
	err = db.Where("document_id = ?", documentID).OrderBy("process_time ASC").Find(&processes)
	if err != nil {
		return nil, fmt.Errorf("查询处理记录失败: %w", err)
	}

	return processes, nil
}

// GetLatestProcess 获取最新的处理记录
func (dao *IncomingProcessDAO) GetLatestProcess(documentID int64) (*IncomingProcess, error) {
	db, err := common.ConnectDb()
	if err != nil {
		return nil, fmt.Errorf("数据库连接失败: %w", err)
	}

	process := &IncomingProcess{}
	has, err := db.Where("document_id = ?", documentID).OrderBy("process_time DESC").Get(process)
	if err != nil {
		return nil, fmt.Errorf("查询最新处理记录失败: %w", err)
	}
	if !has {
		return nil, fmt.Errorf("处理记录不存在")
	}

	return process, nil
}