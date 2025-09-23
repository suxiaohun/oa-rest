package task

import (
	"errors"
	"github.com/gin-gonic/gin"
	"oa-rest/common"
	"strconv"
)

/*
	  发起一个任务，需要做以下逻辑判定：
		1.根据任务类型
		2.
*/
func newTaskHandler(c *gin.Context) {
	var req Task
	var res common.Response

	if err := c.ShouldBindJSON(&req); err != nil {
		res.Format(c, err.Error())
		return
	}
	if req.Type == 0 || req.SubType == 0 || req.EndTime == "" || req.Title == "" || req.Content == "" || len(req.NodeList) == 0 {
		res.Format(c, "params error")
		return
	}

	// todo 后续看这里是否需要合并
	var err error
	switch req.Type {
	case 1: // 公文
		err = req.SavTask(c)
	case 2: // 请假
		err = errors.New("该类型还不支持！")
	case 3: // 提案
		err = req.SavTask(c)
	default:
		err = errors.New("该类型还不支持！")
	}
	if err != nil {
		res.Format(c, err.Error())
		return
	}
	res.Data = req.Id

	res.Format(c)
}

/*
	任务的每个节点审核时，都要判定是否是最后一个节点，然后任务结束，归档
	1.根据任务类型，进行不同的操作
	2.根据审批结果，进行不同处理（批准，进入下一级；驳回，返回上一级）
	3.根据批注结果，只更新对应信息
*/

type approveParam struct {
	TaskId  int64           `json:"taskId"`
	NodeId  int64           `json:"nodeId"`
	Flag    int64           `json:"flag"`    // 1.通过；2.驳回；3.批注
	SubFlag int64           `json:"subFlag"` // 驳回时用到，1：返回上级；2:流程结束
	Item    approveNodeItem `json:"item"`
}
type approveNodeItem struct {
	Id     int64  `json:"id"`
	Name   string `json:"name"`
	Reason string `json:"reason"`
	Remark string `json:"remark"`
}

func approveTaskHandler(c *gin.Context) {
	var req approveParam
	var res common.Response

	if err := c.ShouldBindJSON(&req); err != nil {
		res.Format(c, err.Error())
		return
	}
	if req.TaskId == 0 || req.NodeId == 0 || req.Flag == 0 || req.SubFlag == 0 || req.Item.Id == 0 || (req.Item.Reason == "" && req.Item.Remark == "") {
		res.Format(c, "params error")
		return
	}

	var err error
	switch req.Flag {
	case 1: // 通过
		err = req.saveFlag1()
	case 2: // 驳回
		err = req.saveFlag2()
	case 3: // 批注，只更新remark
		err = req.saveFlag3()
	default:
		err = errors.New("不支持的审批类型")
	}
	if err != nil {
		res.Format(c, err.Error())
		return
	}

	res.Format(c)
}

func getTaskTemplateNodeListHandler(c *gin.Context) {
	var res common.Response
	// 根据模板id，返回默认的工作流节点
	// 获取模板ID参数
	templateIdStr := c.Query("templateId")
	if templateIdStr == "" {
		res.Format(c, "templateId参数不能为空")
		return
	}
	templateId, err := strconv.ParseInt(templateIdStr, 10, 64)
	if err != nil {
		res.Format(c, "无效的模板ID")
		return
	}
	result, err := getTaskTemplateNodeList(templateId)
	if err != nil {
		res.Format(c, err.Error())
	}
	res.Data = result
	res.Format(c)
}

func getTaskNodeListHandler(c *gin.Context) {
	var res common.Response
	// 根据taskid，返回默认的工作流节点
	// 获取模板ID参数
	idStr := c.Query("id")
	if idStr == "" {
		res.Format(c, "id参数不能为空")
		return
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		res.Format(c, "无效的模板ID")
		return
	}
	result, err := getTaskNodeList(id)
	if err != nil {
		res.Format(c, err.Error())
	}
	res.Data = result
	res.Format(c)
}

func RegisterRoutes(group *gin.RouterGroup) {
	group.POST("/task/newTask", newTaskHandler)
	group.POST("/task/approveTask", approveTaskHandler)
	group.GET("/task/getTemplateNodes", getTaskTemplateNodeListHandler)
	group.GET("/task/getTaskNodes", getTaskNodeListHandler)
}
