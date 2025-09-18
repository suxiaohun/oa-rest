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

func getTasksByReceiver(username string) (tasks []*task.Task, err error) {
	if err = common.DB.Where("operator = ? and status=1", username).Desc("id").Find(&tasks); err != nil {
		return
	}
	return
}
