package task

import (
	"errors"
	"github.com/gin-gonic/gin"
	"oa-rest/common"
)

/*
	  发起一个任务，需要做以下逻辑判定：
		1.根据任务类型
		2.
*/
func NewTaskHandler(c *gin.Context) {
	var req Task
	var res common.Response

	if err := c.ShouldBindJSON(&req); err != nil {
		res.Format(c, err.Error())
		return
	}

	var err error
	switch req.Type {
	case 1: // 公文
		err = errors.New("该类型还不支持！")
	case 2: // 请假
		err = errors.New("该类型还不支持！")
	case 3: // 提案
		// 1.保存任务
		err = req.Save(c)
		if err != nil {
			res.Format(c, err.Error())
			return
		}
		// 2.拿到任务id，保存任务流程节点和节点子项
		err = req.SaveNode()
		if err != nil {
			res.Format(c, err.Error())
			return
		}
	default:
		err = errors.New("该类型还不支持！")
	}
	if err != nil {
		res.Format(c, err.Error())
		return
	}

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
	Item    approveNodeItem `json:"items"`
}
type approveNodeItem struct {
	Id          int64  `json:"id"`
	Reason      string `json:"reason"`
	Remark      string `json:"remark"`
	ApproveTime string `json:"approveTime"`
}

func ApproveTaskHandler(c *gin.Context) {
	var req approveParam
	var res common.Response

	if err := c.ShouldBindJSON(&req); err != nil {
		res.Format(c, err.Error())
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

func RegisterRoutes(group *gin.RouterGroup) {
	group.POST("/task/newTask", NewTaskHandler)
	group.POST("/task/approveTask", ApproveTaskHandler)
}
