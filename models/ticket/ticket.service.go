package ticket

import (
	"github.com/gin-gonic/gin"
	"oa-rest/common"
)

// NewTicketRequest 定义了创建新工单的请求结构体
type NewTicketRequest struct {
	CustomerPhone string   `json:"customerPhone"`
	CustomerName  string   `json:"customerName"`
	CustomerTags  []string `json:"customerTags"`
	Title         string   `json:"title"`
	Content       string   `json:"content"`
	Tags          []string `json:"tags"`
	CcId          int64    `json:"ccId"`
	Priority      int32    `json:"priority"`
	Type          string   `json:"type"`
	DueTime       string   `json:"dueTime"`
	AssigneeId    string   `json:"assigneeId"`
	AssigneeName  string   `json:"assigneeName"`
	Id            int64    `json:"id"`
}

// AddTicketNewHandler 前端创建自定义工单
func AddTicketNewHandler(c *gin.Context) {
	var res common.Response
	var prm NewTicketRequest

	if err := c.ShouldBindJSON(&prm); err != nil {
		res.Format(c, err.Error())
		return
	}

	// todo 这里分两步
	// 1.更新customer信息（新增/更新），拿着手机号去查询customer表是否有该客户，如果没有，新增；如果有，修改该记录。

	// 2.创建ticket（新增/更新），
	// -这个接口需要额外的返回值，data里包含工单的id/no
	// 如果id有值，表示工单存在了，更新该工单的字段；如果没有，新增工单
	// 工单编号字段是系统生成的，需要写一个编号生成器（规则：TK开头，追加日期，追加序号（4位）），示例：TK202509050001
	if prm.Id == 0 {
		tk := &Ticket{
			Title:         prm.Title,
			Tags:          prm.Tags,
			Content:       prm.Content,
			CcId:          prm.CcId,
			No:            "TK202509050001", // todo 从编号生成器中获取
			Priority:      prm.Priority,
			Type:          prm.Type,
			DueTime:       prm.DueTime,
			Status:        "pending", // 新建工单默认状态为待处理
			CustomerPhone: prm.CustomerPhone,
			CustomerName:  prm.CustomerName,
			CustomerTags:  prm.CustomerTags,
			Operator:      prm.AssigneeId,
			OperatorName:  prm.AssigneeName,
		}

		err := tk.AddTicketNew()
		if err != nil {
			res.Format(c, err.Error())
			return
		}
	} else {
		// 更新该ticket
		// update ticket set title='xxx' where id=1;
	}

	res.Format(c)
}

// UpdTicketNewRequest 定义了更新工单的请求结构体
type UpdTicketNewRequest struct {
	Id            int64    `json:"id"`            // 工单ID，必填
	Title         string   `json:"title"`         // 工单标题
	Content       string   `json:"content"`       // 工单内容
	Tags          []string `json:"tags"`          // 工单标签
	Priority      int32    `json:"priority"`      // 优先级
	Type          string   `json:"type"`          // 工单类型
	DueTime       string   `json:"dueTime"`       // 截止时间
	AssigneeId    string   `json:"assigneeId"`    // 处理人ID
	AssigneeName  string   `json:"assigneeName"`  // 处理人姓名
	Status        string   `json:"status"`        // 工单状态
	CustomerPhone string   `json:"customerPhone"` // 客户手机号
	CustomerName  string   `json:"customerName"`  // 客户姓名
	CustomerTags  []string `json:"customerTags"`  // 客户标签
}

// UpdTicketNewHandler 前端更新自定义工单
func UpdTicketNewHandler(c *gin.Context) {
	var res common.Response
	var prm UpdTicketNewRequest

	if err := c.ShouldBindJSON(&prm); err != nil {
		res.Format(c, err.Error())
		return
	}

	// 验证工单ID
	if prm.Id == 0 {
		res.Format(c, "工单ID不能为空")
		return
	}

	// 查询工单是否存在
	tk := &Ticket{Id: prm.Id}
	has, err := tk.Get()
	if err != nil {
		res.Format(c, "查询工单失败："+err.Error())
		return
	}
	if !has {
		res.Format(c, "工单不存在")
		return
	}

	// 格式化时间字段，去除重复的时区信息
	tk.DueTime = common.FormatDateTime(tk.DueTime)
	tk.CreateTime = common.FormatDateTime(tk.CreateTime)
	tk.UpdateTime = common.FormatDateTime(tk.UpdateTime)

	// 更新工单字段
	if prm.Title != "" {
		tk.Title = prm.Title
	}
	if prm.Content != "" {
		tk.Content = prm.Content
	}
	if len(prm.Tags) > 0 {
		tk.Tags = prm.Tags
	}
	if prm.Priority != 0 {
		tk.Priority = prm.Priority
	}
	if prm.Type != "" {
		tk.Type = prm.Type
	}
	if prm.DueTime != "" {
		tk.DueTime = prm.DueTime
	}
	if prm.Status != "" {
		tk.Status = prm.Status
	}
	if prm.AssigneeId != "" {
		tk.Operator = prm.AssigneeId
	}
	if prm.AssigneeName != "" {
		tk.OperatorName = prm.AssigneeName
	}
	// 更新客户信息
	if prm.CustomerPhone != "" {
		tk.CustomerPhone = prm.CustomerPhone
	}
	if prm.CustomerName != "" {
		tk.CustomerName = prm.CustomerName
	}
	if len(prm.CustomerTags) > 0 {
		tk.CustomerTags = prm.CustomerTags
	}

	// 更新工单
	err = tk.UpdTicketNew()
	if err != nil {
		res.Format(c, err.Error())
		return
	}

	res.Format(c)
}
