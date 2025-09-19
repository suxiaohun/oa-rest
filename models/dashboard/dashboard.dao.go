package dashboard

import (
	"oa-rest/common"
	"oa-rest/models/message"
	"oa-rest/models/task"
)

func getMessagesByReceiver(username string) (messages []*message.Message, err error) {
	if err = common.DB.Where("receiver = ? and status=1", username).Desc("priority").Desc("id").Find(&messages); err != nil {
		return
	}
	return
}

// 这里既要有登录用户发起的数据，还应该包含需要他审批的数据（节点流转到他这了）
func getTasksByReceiver(username string) (tasks []*task.Task, err error) {
	if err = common.DB.Where("operator = ? and status=1", username).Desc("id").Find(&tasks); err != nil {
		return
	}
	return
}
