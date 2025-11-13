package dashboard

import (
	"oa-rest/common"
	"oa-rest/models/message"
	"oa-rest/models/task"
)

func getMessagesByReceiver(username string) (messages []*message.Message, err error) {
	if err = common.DB.Where("receiver = ? and status=1", username).Desc("id").Find(&messages); err != nil {
		return
	}
	return
}
func getMessagesByReceiverCount(username string) (count int64, err error) {
	if _, err = common.DB.SQL("select count(1) from message where receiver = ? and status=1", username).Get(&count); err != nil {
		return
	}
	return
}

// 这里既要有登录用户发起的数据，还应该包含需要他审批的数据（节点流转到他这了）
func getTasksByReceiver(username string) (tasks []*task.Task, err error) {
	// 1.需要当前登录用户审批的tasks
	var tasks1 []*task.Task
	if err = common.DB.SQL("select * from task where id in (select t1.task_id  from task_node_item t1 left join task_node t2 on t1.node_id= t2.id  where t1.username = ? and t1.status = 1 and t2.status=2) and operator !=? ORDER BY CASE WHEN end_time IS NULL OR end_time = '' THEN 9999999999 ELSE ABS(EXTRACT(EPOCH FROM (end_time::timestamp - CURRENT_TIMESTAMP))) END ASC", username, username).Find(&tasks1); err != nil {
		return
	}

	// 2.当前用户发起的tasks
	var tasks2 []*task.Task
	if err = common.DB.Where("operator = ? and status=1", username).Desc("id").Find(&tasks2); err != nil {
		return
	}
	tasks = append(tasks, tasks1...)
	tasks = append(tasks, tasks2...)

	nodeMap := make(map[int64][]*task.TaskNode)
	itemMap := make(map[int64][]*task.TaskNodeItem)
	taskIds := make([]int64, 0)
	for _, tt := range tasks {
		taskIds = append(taskIds, tt.Id)
		nodeMap[tt.Id] = make([]*task.TaskNode, 0)
	}

	// todo 不能走sql，查询次数太多，在程序里进行遍历
	nodeList := make([]*task.TaskNode, 0)

	itemList := make([]*task.TaskNodeItem, 0)
	if err = common.DB.In("task_id", taskIds).Asc("id").Find(&nodeList); err != nil {
		return nil, err
	}
	if err = common.DB.In("task_id", taskIds).Find(&itemList); err != nil {
		return nil, err
	}

	for _, n := range nodeList {
		nodeMap[n.TaskId] = append(nodeMap[n.TaskId], n)
		itemMap[n.Id] = make([]*task.TaskNodeItem, 0)
	}
	for _, i := range itemList {
		itemMap[i.NodeId] = append(itemMap[i.NodeId], i)
	}

	for _, n := range nodeList {
		n.ItemList = itemMap[n.Id]
	}

	for _, t := range tasks {
		t.NodeList = nodeMap[t.Id]
	}
	return
}

func getTasksByReceiverCount(username string) (count int64, err error) {
	// 1.需要当前登录用户审批的tasks
	var count1 int64
	if _, err = common.DB.SQL("select count(1) from task where id in (select t1.task_id  from task_node_item t1 left join task_node t2 on t1.node_id= t2.id  where t1.username = ? and t1.status = 1 and t2.status=2) and operator !=?", username, username).Get(&count1); err != nil {
		return
	}

	// 2.当前用户发起的tasks
	var count2 int64
	if _, err = common.DB.SQL("select count(1) from task where operator = ? and status=1", username).Get(&count2); err != nil {
		return
	}

	return count1 + count2, nil
}
