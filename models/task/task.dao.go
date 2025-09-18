package task

import (
	"fmt"
	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
	"oa-rest/common"
	"oa-rest/models/message"
	"xorm.io/xorm"
)

func (t *Task) Save(c *gin.Context) error {
	record := &Task{
		Title:        t.Title,
		Content:      t.Content,
		Type:         t.Type,
		SubType:      t.SubType,
		Status:       1,
		Level:        t.Level,
		EndTime:      t.EndTime,
		Operator:     c.GetString("operator"),
		OperatorName: c.GetString("operatorName"),
	}

	_, err := common.DB.Insert(record)
	if err != nil {
		log.Printf("Create %s failed: %v", "task", err)
	}
	return err
}

func (t *Task) SaveNode() error {
	// 从参数里拆分出node信息和node item信息，保存到数据库
	_, err := common.DB.Transaction(func(session *xorm.Session) (interface{}, error) {
		pid := int64(0)
		nodeStatus := int64(1)
		for i, node := range t.NodeList {
			if i == 0 {
				nodeStatus = 2
			}
			tempNode := &TaskNode{
				TaskId: t.Id,
				Name:   node.Name,
				Status: nodeStatus,
				Pid:    pid,
			}
			_, err := session.Insert(tempNode)
			if err != nil {
				log.Printf("Create %s failed: %v", "task", err)
				return nil, err
			}
			pid = tempNode.Id
			items := make([]*TaskNodeItem, 0)
			for _, item := range node.ItemList {
				tempItem := &TaskNodeItem{
					NodeId:   tempNode.Id,
					Username: item.Username,
					RealName: item.RealName,
				}
				items = append(items, tempItem)
			}
			_, err = session.Insert(items)
			if err != nil {
				log.Printf("Create %s failed: %v", "task", err)
				return nil, err
			}
		}
		return nil, nil
	})
	if err != nil {
		log.Printf("事务执行失败: %v", err)
	}

	return err
}

// 批准
func (p *approveParam) saveFlag1() error {
	_, err := common.DB.Transaction(func(session *xorm.Session) (interface{}, error) {
		// 1.保存item的信息（reason+approveTime）
		_, err := session.Exec("update task_node_item set reason = ?, approveTime=? where id = ?", p.Item.Reason, p.Item.ApproveTime, p.Item.Id)
		if err != nil {
			return nil, err
		}

		// 2.该node结束,更新该节点的endTime，
		_, err = session.Exec("update task_node set status = 3, end_time=? where id = ?", p.Item.ApproveTime, p.NodeId)
		if err != nil {
			return nil, err
		}

		var count int64

		get, err := session.SQL("select count(1) from task_node where pid=?", p.NodeId).Get(&count)
		if err != nil {
			return nil, err
		}
		if get {
			// 3.1.找到下一节点，就修改下一节点的状态
			_, err = session.Exec("update task_node set status = 2 where pid = ?", p.NodeId)
			if err != nil {
				return nil, err
			}
		} else {
			// 3.2.找不到下一节点，就表示当前节点就是最后一个节点，流程结束，自动归档。
			_, err = session.Exec("update task set status = 2 where id = ?", p.TaskId)
			if err != nil {
				return nil, err
			}
			var tk Task
			if _, err = session.SQL("select * from task where id = ?", p.TaskId).Get(&tk); err != nil {
				return nil, err
			}

			// 3.3.流程正常结束，给发起人发送重要通知
			msg := message.Message{
				Content:  fmt.Sprintf("您发起的流程【%s】已审批完成，自动归档。", tk.Title),
				Receiver: tk.Operator,
				Status:   1,
				Type:     1,
				RefId:    p.TaskId,
				Priority: 1,
			}
			if _, err = session.Insert(&msg); err != nil {
				return nil, err
			}
		}

		return nil, nil
	})
	return err
}

// 驳回
func (p *approveParam) saveFlag2() error {
	_, err := common.DB.Transaction(func(session *xorm.Session) (interface{}, error) {
		var tk Task
		if _, err := session.SQL("select * from task where id = ?", p.TaskId).Get(&tk); err != nil {
			return nil, err
		}
		// 1.保存item的信息（reason+approveTime）
		if _, err := session.Exec("update task_node_item set reason = ?, approveTime=? where id = ?", p.Item.Reason, p.Item.ApproveTime, p.Item.Id); err != nil {
			return nil, err
		}

		var pid int64
		isClose := false
		if _, err := session.SQL("select pid from task_node where id=?", p.NodeId).Get(&pid); err != nil {
			return nil, err
		}

		if pid == 0 { // 2.1.如果是第一级节点，流程直接结束
			isClose = true
		} else { // 2.2.如果不是，根据subFlag
			if p.SubFlag == 1 { //还原本节点状态，回退上级节点状态
				if _, err := session.Exec("update task_node set status = 1, end_time=? where id = ?", p.Item.ApproveTime, p.NodeId); err != nil {
					return nil, err
				}
				if _, err := session.Exec("update task_node set status = 2 where pid = ?", pid); err != nil {
					return nil, err
				}
				// 流程未结束，但被驳回
				msg := message.Message{
					Content:  fmt.Sprintf("您发起的流程【%s】已被驳回！", tk.Title),
					Receiver: tk.Operator,
					Status:   1,
					Type:     1,
					RefId:    p.TaskId,
					Priority: 2,
				}
				if _, err := session.Insert(&msg); err != nil {
					return nil, err
				}
			} else { // 流程结束
				isClose = true
			}
		}
		if isClose {
			// 3.2.流程结束，自动归档。
			if _, err := session.Exec("update task set status = 3 where id = ?", p.TaskId); err != nil {
				return nil, err
			}
			// 3.3.流程异常结束，给发起人发送重要通知
			msg := message.Message{
				Content:  fmt.Sprintf("您发起的流程【%s】已被驳回！流程自动结束。", tk.Title),
				Receiver: tk.Operator,
				Status:   1,
				Type:     1,
				RefId:    p.TaskId,
				Priority: 2,
			}
			if _, err := session.Insert(&msg); err != nil {
				return nil, err
			}

		}
		return nil, nil
	})
	return err
}

// 批注
func (p *approveParam) saveFlag3() error {
	_, err := common.DB.Transaction(func(session *xorm.Session) (interface{}, error) {
		_, err := session.Exec("update task_node_item set remark=? where id=?", p.Item.Remark, p.Item.Id)
		if err != nil {
			log.Printf("remark update remark failed: %v", err)
			return nil, err
		}
		return nil, nil
	})
	if err != nil {
		log.Printf("session failed: %v", err)
	}
	return err
}
