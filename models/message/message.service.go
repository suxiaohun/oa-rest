package message

import (
	"sort"

	"oa-rest/common"

	"github.com/gin-gonic/gin"
)

// MessageMergeService 重要消息合并服务
type MessageMergeService struct {
	messageDAO *MessageDAO
}

// ImportantItem 统一响应结构
type ImportantItem struct {
	Type       int    `json:"type"`
	Content    string `json:"content"`
	Priority   string `json:"priority"`
	RefId      string `json:"refId"`
	CreateTime string `json:"createTime"`
}

// NewMessageMergeService 构造函数
func NewMessageMergeService(messageDAO *MessageDAO) *MessageMergeService {
	return &MessageMergeService{messageDAO: messageDAO}
}

// GetImportantList 重要消息合并接口
func (s *MessageMergeService) GetImportantList(c *gin.Context) {
	receiver := c.Query("receiver")
	if receiver == "" {
		c.JSON(400, gin.H{"error": "receiver不能为空"})
		return
	}

	// 使用现有GetAll方法查询全部消息
	all, err := s.messageDAO.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(500, gin.H{"error": "查询消息失败"})
		return
	}

	// 手动过滤指定接收者+高/中优先级
	var filtered []*Message
	for _, msg := range all {
		if msg.Receiver == receiver && (msg.Priority == "高" || msg.Priority == "中") {
			filtered = append(filtered, msg)
		}
	}

	// 转换为统一格式
	var result []ImportantItem
	for _, msg := range filtered {
		// 第61行改成
		result = append(result, ImportantItem{
			Type:       1,
			Content:    msg.Content,
			Priority:   msg.Priority,
			RefId:      msg.RefId,
			CreateTime: common.GetNowTime(), // 当前时间字符串
		})
	}

	// 按优先级和时间排序
	sort.Slice(result, func(i, j int) bool {
		if result[i].Priority != result[j].Priority {
			return result[i].Priority == "高"
		}
		return result[i].CreateTime > result[j].CreateTime
	})

	c.JSON(200, gin.H{"data": result})
}
