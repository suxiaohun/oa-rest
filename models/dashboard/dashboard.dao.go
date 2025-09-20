package dashboard

import (
	log "github.com/sirupsen/logrus"
	"oa-rest/common"
	"oa-rest/models/message"
	"oa-rest/models/task"
	"time"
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

	for _, t := range tasks {
		// 查询模板节点列表
		if err := common.DB.Where("task_id = ?", t.Id).Asc("id").Find(&t.NodeList); err != nil {
			return nil, err
		}
		formatTime, err := time.Parse(time.DateTime, t.CreateTime[:19])
		log.Error(err, t.CreateTime[:20])
		t.CreateTime = formatTime.Format("01-02 15:04")

		log.Warn(len(t.NodeList), t.NodeList)

		// 查询每个节点的审批人
		for _, node := range t.NodeList {
			if err := common.DB.Where("node_id = ?", node.Id).Find(&node.ItemList); err != nil {
				return nil, err
			}
		}
	}

	return
}
