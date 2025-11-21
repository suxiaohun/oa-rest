package task

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
	"oa-rest/common"
	"oa-rest/models/message"
	"oa-rest/models/setting"
	"oa-rest/models/user"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"xorm.io/builder"
	"xorm.io/xorm"
)

func (x *Task) SavTask(c *gin.Context) error {
	_, err := common.DB.Transaction(func(session *xorm.Session) (interface{}, error) {
		userName := c.GetString("username")
		realName := c.GetString("realName")

		x.rebuildColumn()

		x.Status = 1
		x.Operator = userName
		x.OperatorName = realName

		if _, err := session.Insert(x); err != nil {
			log.Printf("Create %s failed: %v", "task", err)
			return nil, err
		}
		for _, ta := range x.AttachmentList {
			ta.TaskId = x.Id
			if _, err := session.Insert(ta); err != nil {
				log.Printf("Create %s failed: %v", "task", err)
				return nil, err
			}
		}

		// 从参数里拆分出node信息和node item信息，保存到数据库
		// 添加第一个node，也就是申请人
		firstNodeTime := time.Now().Format("2006-01-02 15:04:05")
		firstNode := &TaskNode{
			TaskId:  x.Id,
			Name:    "申请人",
			Status:  2,
			Pid:     0,
			EndTime: firstNodeTime,
			ItemList: []*TaskNodeItem{{
				Username:    userName,
				RealName:    realName,
				Status:      2,
				TaskId:      x.Id,
				ApproveTime: firstNodeTime,
			}},
		}

		x.NodeList = append([]*TaskNode{firstNode}, x.NodeList...)

		pid := int64(0)
		for i, node := range x.NodeList {
			tempNode := &TaskNode{
				TaskId: x.Id,
				Name:   node.Name,
				Status: getNodeStatus(x.SubType, i),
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
					NodeId:      tempNode.Id,
					Username:    item.Username,
					RealName:    item.RealName,
					Status:      getItemStatus(item.Status),
					TaskId:      x.Id,
					ApproveTime: item.ApproveTime,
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

var typeMap = map[int64]string{
	1:  "收文",
	2:  "发文",
	3:  "提案",
	4:  "请假",
	5:  "出差",
	6:  "办公用品（申请）",
	7:  "差旅费报销单",
	8:  "公用支出决算",
	9:  "公用支出预算",
	10: "会议预算",
	11: "用印",
	12: "培训预算",
	13: "信息发布",
	14: "支部委员会会议议题提报单",
}

func (x *Task) rebuildColumn() {
	if x.Type == 1 || x.Type == 2 {
		return
	}

	// 提案类，重新组合title todo 后边根据需要从formData里组合
	var data map[string]interface{}
	err := json.Unmarshal([]byte(x.FormData), &data)
	if err != nil {
		log.Errorf("rebuildColumn json.Unmarshal err: %v", err)
		return
	}

	typeName := typeMap[x.Type]

	if x.Type == 3 {
		x.Title = fmt.Sprintf("%s: %s", typeName, data["proposalTitle"])
	} else if x.Type == 4 {
		x.Title = fmt.Sprintf("%s: %s %.0f天", typeName, data["leaveType"], data["days"])
	} else if x.Type == 5 {
		x.Title = fmt.Sprintf("%s: %s %.0f天", typeName, data["reason"], data["days"])
	} else if x.Type == 6 {
		x.Title = fmt.Sprintf("%s: %s", typeName, data["matters"])
	} else if x.Type == 7 {
		x.Title = fmt.Sprintf("%s: %s %.0f元", typeName, data["category"], data["amount"])
	} else if x.Type == 8 {
		x.Title = fmt.Sprintf("%s: %s %s %.0f元", typeName, data["department"], data["category"], data["finalAmount"])
	} else if x.Type == 9 {
		x.Title = fmt.Sprintf("%s: %s %s %.0f元", typeName, data["department"], data["category"], data["budgetAmount"])
	} else if x.Type == 10 {
		x.Title = fmt.Sprintf("%s: %s %s %.0f元", typeName, data["department"], data["venue"], data["conferenceBudget"])
	} else if x.Type == 11 {
		x.Title = fmt.Sprintf("%s: %s %s %s", typeName, data["department"], data["usingReason"], data["surah"])
	} else if x.Type == 12 {
		x.Title = fmt.Sprintf("%s: %s %s %.0f元", typeName, data["department"], data["trainingContent"], data["conferenceBudget"])
	} else if x.Type == 13 {
		x.Title = fmt.Sprintf("%s: %s %s %s", typeName, data["department"], data["InformationReleaseCategory"], data["informationSummary"])
	} else if x.Type == 14 {
		x.Title = fmt.Sprintf("%s: %s %s", typeName, data["department"], data["submitDiscussion"])
	} else {
		x.Title = typeName
		if x.Title == "" {
			x.Title = "N/A"
		}
	}
}

// 批准
func (p *approveParam) saveFlag1() error {
	_, err := common.DB.Transaction(func(session *xorm.Session) (interface{}, error) {
		currentTime := time.Now().Format("2006-01-02 15:04:05")
		// 1.保存item的信息（reason+approveTime）
		_, err := session.Exec("update task_node_item set reason = ?, approve_time=?,status=2 where id = ?", p.Item.Reason, currentTime, p.Item.Id)
		if err != nil {
			return nil, err
		}

		var tk Task
		if _, err = session.SQL("select * from task where id = ?", p.TaskId).Get(&tk); err != nil {
			return nil, err
		}

		// 1.1 判断是不是领导层，如果是且批阅意见不是简单的“已阅”，就推送给综合部
		var isLeader int64
		_, err = session.SQL("select count(1) from us_user_organization where user_id=? and org_id < 4", p.Item.Username).Get(&isLeader)
		if err != nil {
			return nil, err
		}
		if isLeader > 0 && isMeaningfulOpinion(p.Item.Reason) {
			// 获取综合部的人员列表
			zonghebuNames := make([]string, 0)
			err = session.SQL("select t2.user_name from us_user_organization t1 left join us_user t2 on t1.user_id = t2.user_name where t1.org_id = 4").Find(&zonghebuNames)
			if err != nil {
				return nil, err
			}
			msgs := make([]*message.Message, 0)
			for _, name := range zonghebuNames {
				msg := &message.Message{
					RefId:    tk.Id,
					RefName:  tk.Title,
					RefUrl:   getTaskRefUrl(tk.Type, tk.Id),
					Receiver: name,
					Status:   1,
					Type:     14,
					Sender:   p.Item.RealName,
					RefType:  tk.Type,
				}
				msgs = append(msgs, msg)
			}
			_, err := session.Insert(msgs)
			if err != nil {
				return nil, err
			}
		}

		// 2.1.获取该节点是否还有其他未完成的item，没有，则该节点结束；有，就忽略。
		var count int64
		gotoNext := false
		if _, err = session.SQL("select count(1) from task_node_item where node_id = ? and status=1", p.NodeId).Get(&count); err != nil {
			return nil, err
		}
		if count == 0 {
			// 2.2.没有，则该node结束
			if _, err = session.Exec("update task_node set status = 3, end_time=? where id = ?", currentTime, p.NodeId); err != nil {
				return nil, err
			}
			gotoNext = true
			log.Warn("=========gotonext---1111")
		}

		if gotoNext {
			// 3.还需要判定是否存在下一节点，然后判断流程结束还是流转到下一节点
			nextNodeId := 0
			_, err = session.SQL("select id from task_node where pid=?", p.NodeId).Get(&nextNodeId)
			if err != nil {
				return nil, err
			}

			if nextNodeId > 0 {
				log.Warn("======111===get===")
				// 3.1.找到下一节点，就修改下一节点的状态
				_, err = session.Exec("update task_node set status = 2 where pid = ?", p.NodeId)
				if err != nil {
					return nil, err
				}
				// 3.1.1.同时清空item下的所有审批状态（就是二次审批）
				_, err = session.Exec("update task_node_item set status = 1,reason='',approve_time='' where node_id = ?", nextNodeId)
				if err != nil {
					return nil, err
				}
			} else {
				log.Warn("=====222====no get===")
				// 需要判定该task是否有未确认的督办
				ts := make([]*TaskSupervision, 0)
				err = session.SQL("select * from task_supervision where task_id = ? and status != 3", p.TaskId).Find(&ts)
				if err != nil {
					return nil, err
				}
				log.Warn(len(ts))
				if len(ts) > 0 {
					// 给未回复的人发送消息，提醒他赶紧回复
					// 给未确认的人发送消息，提醒他赶紧确认
					for _, t := range ts {
						msgType := 9
						if t.Status == 2 {
							msgType = 10
						}
						msg := message.Message{
							RefId:    p.TaskId,
							RefUrl:   getTaskRefUrl(tk.Type, tk.Id),
							RefName:  tk.Title,
							Receiver: tk.Operator,
							Status:   1,
							Type:     int32(msgType),
							Priority: 1,
							Sender:   "系统",
						}
						if _, err = session.Insert(&msg); err != nil {
							return nil, err
						}
					}
					_, err = session.Exec("update task set status = 4 where id = ?", p.TaskId)
					if err != nil {
						return nil, err
					}
				} else {
					// 3.2.找不到下一节点，就表示当前节点就是最后一个节点，流程结束，自动归档。
					_, err = session.Exec("update task set status = 2 where id = ?", p.TaskId)
					if err != nil {
						return nil, err
					}

					// 发文需要给制文推送消息
					if tk.Type == 1 {
						zhiwenName := ""
						get, err := session.SQL("select user_name from setting_user where type=1").Get(&zhiwenName)
						if !get || err != nil || zhiwenName == "" {
							return nil, errors.New(fmt.Sprintf("请先设置制文人员：%s", err.Error()))
						}

						msgs := []*message.Message{
							{
								Receiver: zhiwenName, // 需要给制文人推送消息
								Status:   1,
								Type:     8,
								RefId:    p.TaskId,
								RefName:  tk.Title,
								Priority: 1,
								Sender:   "系统",
							},
						}

						if _, err = session.Insert(&msgs); err != nil {
							return nil, err
						}
					} else if tk.Type == 14 {
						// 还要给综合管理部的特殊人员发送消息
						specName := ""
						get, err := session.SQL("select user_name from setting_user where type=5").Get(&specName)
						if !get || err != nil || specName == "" {
							return nil, errors.New(fmt.Sprintf("请先设置会长意见执行人员：%s", err.Error()))
						}

						msgs := []*message.Message{
							{
								Receiver: specName,
								Status:   1,
								Type:     13,
								RefId:    p.TaskId,
								RefName:  tk.Title,
								Priority: 1,
								Sender:   "系统",
							},
						}

						if _, err = session.Insert(&msgs); err != nil {
							return nil, err
						}

					}

					msgs := []*message.Message{
						{
							Receiver: tk.Operator,
							Status:   1,
							Type:     3,
							RefId:    p.TaskId,
							RefUrl:   getTaskRefUrl(tk.Type, tk.Id),
							RefType:  tk.Type,
							RefName:  tk.Title, // 3.3.流程正常结束，给发起人发送重要通知
							Priority: 1,
							Sender:   "系统",
						},
					}

					if _, err = session.Insert(&msgs); err != nil {
						return nil, err
					}
				}
			}
		}

		return nil, nil
	})
	return err
}

var (
	redundantRegex = regexp.MustCompile(`^(已阅|阅|已读|收到|好|行|可)[。，,\.\s]*$`)
)

// 改名为 isMeaningfulOpinion 更清晰
func isMeaningfulOpinion(opinion string) bool {
	trimmed := strings.TrimSpace(opinion)

	if len([]rune(trimmed)) > 3 {
		return true // 长度>3，是有意义的意见
	}

	return !redundantRegex.MatchString(trimmed) // 长度<=3时，如果不是冗余模式就是有意义的
}

func getTaskRefUrl(taskType, taskId int64) string {
	if taskType == 1 {
		return fmt.Sprintf("/approval/detail/%d", taskId)
	} else if taskType == 2 {
		return fmt.Sprintf("/approval/detail-incoming/%d", taskId)
	} else {
		return fmt.Sprintf("/approval/detail-process/%d", taskId)
	}
}

// 驳回
// todo 无层级的暂不支持驳回
func (p *approveParam) saveFlag2() error {
	_, err := common.DB.Transaction(func(session *xorm.Session) (interface{}, error) {
		currentTime := time.Now().Format("2006-01-02 15:04:05")
		var tk Task
		if _, err := session.SQL("select * from task where id = ?", p.TaskId).Get(&tk); err != nil {
			return nil, err
		}
		// 1.保存item的信息（reason+approveTime）
		// todo 目前先直接覆盖，后期看是否支持（驳回-再批这种全流程都记录的）
		if _, err := session.Exec("update task_node_item set reason = ?, approve_time=?,status=3 where id = ?", p.Item.Reason, currentTime, p.Item.Id); err != nil {
			return nil, err
		}

		var pid int64
		isClose := false
		if _, err := session.SQL("select pid from task_node where id=?", p.NodeId).Get(&pid); err != nil {
			return nil, err
		}

		if pid == 0 { // 2.1.如果是第一级节点，流程直接结束 todo 新需求，需要回退，然后申请人需要修改后，重新提交
			// todo 1.回退本级
			// todo 2.将task设置一个状态，表示需要重新修改

			isClose = true
		} else {
			// 2.2.如果不是，根据subFlag
			if p.SubFlag == 1 {
				//还原本节点状态，回退上级节点状态
				if _, err := session.Exec("update task_node set status = 1, end_time=? where id = ?", currentTime, p.NodeId); err != nil {
					return nil, err
				}
				if _, err := session.Exec("update task_node set status = 2 where id = ?", pid); err != nil {
					return nil, err
				}
				//上级节点的item都要重置
				if _, err := session.Exec("update task_node_item set status = 1,reason='',comment='',approve_time='' where node_id= ?", pid); err != nil {
					return nil, err
				}

				// 流程未结束，但被驳回
				msg := message.Message{
					RefName:  tk.Title,
					RefId:    p.TaskId,
					RefUrl:   getTaskRefUrl(tk.Type, tk.Id),
					RefType:  tk.Type,
					Receiver: tk.Operator,
					Status:   1,
					Type:     4,
					Priority: 2,
					Sender:   p.Item.Name,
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
				RefName:  tk.Title,
				RefId:    p.TaskId,
				RefUrl:   getTaskRefUrl(tk.Type, tk.Id),
				RefType:  tk.Type,
				Receiver: tk.Operator,
				Status:   1,
				Type:     4,
				Priority: 2,
				Sender:   "系统",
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
func (p *approveParam) saveFlag3(c *gin.Context) error {
	_, err := common.DB.Transaction(func(session *xorm.Session) (interface{}, error) {
		userName := c.GetString("username")
		if userName == "" {
			return nil, errors.New("no auth")
		}
		var currenUser user.UsUser

		get, err := session.SQL("select * from us_user where user_name = ? limit 1", userName).Get(&currenUser)
		if !get || err != nil {
			return nil, err
		}

		var tkComment TaskComment
		get, err = session.SQL("select * from task_comment where task_id = ? and user_name = ? limit 1", p.TaskId, currenUser.UserName).Get(&tkComment)
		if err != nil {
			return nil, err
		}

		if get { // 2.1.有记录更新
			tkComment.Comment = p.Item.Comment
			tkComment.SignatureUrl = currenUser.SignUrl
			_, err = session.ID(tkComment.Id).Cols("comment", "signature_url").Update(&tkComment)
			if err != nil {
				return nil, err
			}
		} else { // 2.2.没有记录则新建
			tkComment.TaskId = p.TaskId
			tkComment.Comment = p.Item.Comment
			tkComment.UserName = userName
			tkComment.RealName = currenUser.RealName
			tkComment.SignatureUrl = currenUser.SignUrl

			_, err = session.Insert(&tkComment)
			if err != nil {
				return nil, err
			}
		}
		return nil, nil
	})
	if err != nil {
		log.Printf("session failed: %v", err)
	}
	return err
}

func getNodeStatus(subType int64, index int) int64 {
	// 无层级，都是2（激活）
	if subType == 2 {
		return 2
	}
	// 有层级，第1个node是3 ,第2个node是2
	if subType == 1 {
		if index == 0 {
			return 3
		}
		if index == 1 {
			return 2
		}
	}
	return 1
}

func getItemStatus(status int64) int64 {
	if status == 0 {
		return 1
	}
	return status
}

func getTaskTemplateNodeList(templateId int64) ([]*TaskTemplateNode, error) {
	// 查询模板节点列表
	var nodes []*TaskTemplateNode
	if err := common.DB.Where("template_id = ?", templateId).Asc("id").Find(&nodes); err != nil {
		return nil, err
	}

	log.Warn(len(nodes), nodes)

	// 查询每个节点的审批人
	for _, node := range nodes {
		if err := common.DB.Where("node_id = ?", node.Id).Find(&node.ItemList); err != nil {
			return nil, err
		}
	}
	log.Warn(len(nodes), nodes)
	return nodes, nil
}

func fromMeSupervisionList(c *gin.Context) (list []*TaskSupervision, err error) {
	username := c.GetString("username")
	if username == "" {
		return nil, errors.New("no auth")
	}
	err = common.DB.SQL("select * from task_supervision where from_no = ?", username).Find(&list)
	return
}
func toMeSupervisionList(c *gin.Context) (list []*TaskSupervision, err error) {
	username := c.GetString("username")
	if username == "" {
		return nil, errors.New("no auth")
	}
	err = common.DB.SQL("select * from task_supervision where to_no = ?", username).Find(&list)
	return
}
func (t *TaskItem) getTaskIncomingList(c *gin.Context) (err error) {
	err = common.DB.SQL("select t1.*,t2.status as status,t2.end_time as end_time from task_item t1 left join task t2 on t1.pid = t2.id").Find(&t.List)
	return
}

func resetNode(t resetParam) (err error) {
	_, err = common.DB.Transaction(func(session *xorm.Session) (interface{}, error) {
		// 1.删除当前节点之后的所有item和节点信息
		_, err = session.Exec("delete from task_node_item where node_id in (select id from task_node where task_id=? and pid >= ?)", t.TaskId, t.CurrentNodeId)
		if err != nil {
			return nil, err
		}

		_, err = session.Exec("delete from task_node where task_id=? and pid >= ?", t.TaskId, t.CurrentNodeId)
		if err != nil {
			return nil, err
		}

		pid := t.CurrentNodeId
		for _, node := range t.NodeList {
			// 2.按照新的node list重新保存
			tempNode := &TaskNode{
				TaskId: t.TaskId,
				Name:   node.Name,
				Status: 1,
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
					Status:   1,
					TaskId:   t.TaskId,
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

type taskInfoForPrint struct {
	Title               string   `json:"title"`               // 标题
	UrgentLevel         string   `json:"urgentLevel"`         // 缓急
	ClassificationLevel string   `json:"classificationLevel"` // 密级
	Creator             string   `json:"creator"`             // 拟稿人
	CreatorOrg          string   `json:"creatorOrg"`          // 主办部门
	CreatorOrgDirector  string   `json:"creatorOrgDirector"`  // 主办部门负责人（主任）
	CreatorOrgPhone     string   `json:"creatorOrgPhone"`     // 部门电话
	OtherOrgDirectors   []string `json:"otherOrgDirectors"`   // 部门会签
	DSG                 string   `json:"dsg"`                 // 分管副秘书长
	SG                  string   `json:"sg"`                  // 秘书长
	VP                  string   `json:"vp"`                  // 专职副会长
}

type taskInfoForPrint2 struct {
	Number              string `json:"number"`              // 编号：0771号
	ClassificationLevel string `json:"classificationLevel"` // 密级
	FileTitle           string `json:"fileTitle"`           // 来文标题
	FileDate            string `json:"fileDate"`            // 来文日期
	FileDept            string `json:"fileDept"`            // 来文单位
	FileNumber          string `json:"fileNumber"`          // 来文编号/文号

	DirRemark remarkInfo   `json:"dirRemark"` // 拟办意见（综合管理部意见）
	VPRemark  remarkInfo   `json:"vpRemark"`  // 专职副会长意见
	SGRemark  remarkInfo   `json:"sgRemark"`  // 秘书长意见
	DSGRemark []remarkInfo `json:"dsgRemark"` // 分管副秘书长意见，可能有多个
	Result    []remarkInfo `json:"result"`    // 承办部门结果，可能有多个
}

type remarkInfo struct {
	Username    string `json:"username"`
	Reason      string `json:"remark"`
	ApproveTime string `json:"approveTime"`
}

type orgInfo struct {
	OrgId    int64
	OrgName  string
	OrgPhone string
}

func getTaskInfoForPrint(id int64) (interface{}, error) {
	t := &Task{
		NodeList: make([]*TaskNode, 0),
	}

	if _, err := common.DB.Where("id = ?", id).Get(t); err != nil {
		return nil, err
	}
	if t.Type == 1 {
		return t.getTaskInfoForPrint1()
	} else if t.Type == 2 {
		return t.getTaskInfoForPrint2()
	} else if t.Type == 11 {
		return t.getTaskInfoForPrint11()
	} else {
		return nil, errors.New("不支持的审批单类型")
	}
}
func (t *Task) getTaskInfoForPrint1() (*taskInfoForPrint, error) {
	var res taskInfoForPrint
	// 默认缓急和密级
	res.UrgentLevel = "平急"
	res.ClassificationLevel = "普通"

	res.Title = t.Title
	res.Creator = t.OperatorName
	// 每个人都有自己的电话
	var userPhone string
	_, err := common.DB.SQL("select phone from us_user where user_name=?", t.Operator).Get(&userPhone)
	if err != nil {
		return nil, err
	}
	res.CreatorOrgPhone = userPhone

	// 查询创建人所在部门信息，如果有多个部门，取最小的那个
	var oInfo orgInfo
	_, err = common.DB.SQL("select t2.id as org_id, t2.name as org_name from us_user_organization t1 left join us_organization t2 on t1.org_id = t2.id where  t1.user_id = ? order by t2.id desc limit 1", t.Operator).Get(&oInfo)
	if err != nil {
		return nil, err
	}
	res.CreatorOrg = oInfo.OrgName

	// 查询node信息，然后进行拆分
	if err := common.DB.Where("task_id = ?", t.Id).Asc("id").Find(&t.NodeList); err != nil {
		return nil, err
	}

	ris := make([]*roleInfo, 0)
	// 先获取领导层
	err = common.DB.SQL("select t2.user_name,t2.real_name,t1.org_id from us_user_organization t1 left join us_user t2 on t1.user_id = t2.user_name where t1.org_id<4").Find(&ris)
	if err != nil {
		return nil, err
	}
	for _, info := range ris {
		if info.OrgId == 1 {
			res.VP = info.UserName
		} else if info.OrgId == 2 {
			res.SG = info.UserName
		} else if info.OrgId == 3 {
			res.DSG = info.UserName
		}
	}

	// 查询该部门的部门主任name
	_, err = common.DB.SQL("select user_name from setting_org where org_id=? limit 1", oInfo.OrgId).Get(&res.CreatorOrgDirector)
	if err != nil {
		return nil, err
	}

	roleMap := make(map[string]int64)
	for _, ri := range ris {
		roleMap[ri.UserName] = ri.OrgId
	}

	if len(t.NodeList) > 2 {
		// 查询部门会签列表，第二级node表示部门主任+平行部门，从中去除部门主任，剩下的就是部门会签
		node2 := t.NodeList[1]
		err = common.DB.SQL("select username from task_node_item where node_id = ? and username != ?", node2.Id, res.CreatorOrgDirector).Find(&res.OtherOrgDirectors)
		if err != nil {
			return nil, err
		}
	}

	return &res, nil
}

type roleInfo struct {
	UserName string
	RealName string
	OrgId    int64
}

func (t *Task) getTaskInfoForPrint2() (*taskInfoForPrint2, error) {
	var res taskInfoForPrint2
	res.ClassificationLevel = "普通"

	var tItem TaskItem
	_, err := common.DB.SQL("select * from task_item where pid=?", t.Id).Get(&tItem)
	if err != nil {
		return nil, err
	}

	res.Number = fmt.Sprintf("%d号", tItem.Number)
	res.FileTitle = tItem.FileTitle
	tt, err := time.Parse("2006-01-02", tItem.FileDate)
	if err != nil {
		return nil, err
	}

	res.FileDate = tt.Format("2006年1月2日")
	res.FileDept = tItem.FileDept
	res.FileNumber = tItem.FileNumber

	// 查询node信息，然后进行拆分
	if err := common.DB.Where("task_id = ?", t.Id).Asc("id").Find(&t.NodeList); err != nil {
		return nil, err
	}

	// 遍历一次nodeList（拿到所有的item信息），获取这些特殊人员做成map，通过item的username进行判定是否关联上
	ris := make([]*roleInfo, 0)
	// 先获取领导层
	err = common.DB.SQL("select t2.user_name,t2.real_name,t1.org_id from us_user_organization t1 left join us_user t2 on t1.user_id = t2.user_name where t1.org_id<4").Find(&ris)
	if err != nil {
		return nil, err
	}

	var zonghebuRi roleInfo
	// 获取综合部主任
	_, err = common.DB.SQL("select user_name,real_name,org_id from setting_org where org_id=4").Get(&zonghebuRi)
	if err != nil {
		return nil, err
	}
	ris = append(ris, &zonghebuRi)

	roleMap := make(map[string]int64)
	for _, ri := range ris {
		roleMap[ri.UserName] = ri.OrgId
	}

	remarkInfoArr := make([]remarkInfo, 0)
	for i, node := range t.NodeList {
		if i == 0 {
			continue
		}
		err = common.DB.SQL("select * from task_node_item where node_id = ? and status=2", node.Id).Find(&remarkInfoArr)
		if err != nil {
			return nil, err
		}
	}

	for _, info := range remarkInfoArr {
		if v, ok := roleMap[info.Username]; ok {
			if v == 1 {
				res.VPRemark = info //获取副会长的意见
			} else if v == 2 {
				res.SGRemark = info
			} else if v == 3 {
				res.DSGRemark = append(res.DSGRemark, info)
			} else if v == 4 {
				res.DirRemark = info
			} else {
				res.Result = append(res.Result, info)
			}
		}
	}

	return &res, nil
}

type taskInfoForPrint11 struct {
	Department  string  `json:"department"`  // 部门
	Date        string  `json:"date"`        // 时间
	UsingReason string  `json:"usingReason"` // 用印事由
	Surah       string  `json:"surah"`       // 章名
	Copies      float64 `json:"copies"`      // 份数
	Applier     string  `json:"applier"`     // 经办人
	Dir         string  `json:"dir"`         // 部门负责人
	ZHGLB       string  `json:"zhglb"`       // 综合管理部核签
	DSG         string  `json:"dsg"`         // 分管领导审批
	Remark      string  `json:"remark"`      // 备注
}

func (t *Task) getTaskInfoForPrint11() (*taskInfoForPrint11, error) {
	var res taskInfoForPrint11

	_, err := db.ID(t.Id).Get(t)
	if err != nil {
		return nil, err
	}
	// 从动态表单里解析出需要的信息
	data := make(map[string]interface{})
	err = json.Unmarshal([]byte(t.FormData), &data)
	if err != nil {
		return nil, err
	}
	res.Department = data["department"].(string)
	res.Date = data["time"].(string)
	res.UsingReason = data["usingReason"].(string)
	res.Surah = data["surah"].(string)
	res.Copies = data["copies"].(float64)
	res.Remark = data["remark"].(string)

	// 发起人
	res.Applier = t.Operator
	// 获取发起人的部门id
	var orgId int64
	_, err = common.DB.SQL("select org_id from us_user_organization where user_id=? limit 1", t.Operator).Get(&orgId)
	if err != nil {
		return nil, err
	}
	// 获取发起人的部门主任
	_, err = common.DB.SQL("select user_name from setting_org where org_id=?", orgId).Get(&res.Dir)
	if err != nil {
		return nil, err
	}
	// 获取综合部的部门主任
	_, err = common.DB.SQL("select user_name from setting_org where org_id=4").Get(&res.ZHGLB)
	if err != nil {
		return nil, err
	}
	// 获取分管领导，遍历item，领导层匹配上就视为领导

	// 获取node id列表，去除第一个node
	if err = common.DB.Where("task_id = ?", t.Id).Asc("id").Find(&t.NodeList); err != nil {
		return nil, err
	}
	nodeIds := make([]int64, 0)
	for i, node := range t.NodeList {
		if i == 0 {
			continue
		}
		nodeIds = append(nodeIds, node.Id)
	}

	itemList := make([]*TaskNodeItem, 0)
	// 查询所有item信息
	if err = common.DB.In("node_id", nodeIds).Asc("id").Find(&itemList); err != nil {
		return nil, err
	}

	// 先获取领导层
	ris := make([]*roleInfo, 0)
	err = common.DB.SQL("select t2.user_name,t2.real_name,t1.org_id from us_user_organization t1 left join us_user t2 on t1.user_id = t2.user_name where t1.org_id<4").Find(&ris)
	if err != nil {
		return nil, err
	}
	roleMap := make(map[string]int64)
	for _, ri := range ris {
		roleMap[ri.UserName] = ri.OrgId
	}

	for _, item := range itemList {
		if _, ok := roleMap[item.Username]; ok {
			res.DSG = item.Username
			break
		}
	}

	return &res, nil
}

func getTaskNodeList(id int64) (*Task, error) {
	t := &Task{
		NodeList:    make([]*TaskNode, 0),
		CommentList: make([]*TaskComment, 0),
		Item:        new(TaskItem),
	}

	if _, err := common.DB.Where("id = ?", id).Get(t); err != nil {
		return nil, err
	}
	// 查询item信息（给收文用）
	if _, err := common.DB.SQL("select * from task_item where pid = ?", id).Get(t.Item); err != nil {
		return nil, err
	}

	// 查询节点列表
	if err := common.DB.Where("task_id = ?", id).Asc("id").Find(&t.NodeList); err != nil {
		return nil, err
	}

	// 查询附件列表
	if err := common.DB.Where("task_id = ?", id).Asc("type").Find(&t.AttachmentList); err != nil {
		return nil, err
	}

	// 查询每个节点的审批人
	for _, node := range t.NodeList {
		node.ItemList = make([]*TaskNodeItem, 0)
		if err := common.DB.Where("node_id = ?", node.Id).Find(&node.ItemList); err != nil {
			return nil, err
		}
	}
	return t, nil
}

func getTaskAttachmentList(taskId int64) (list []*TaskAttachment, err error) {
	err = common.DB.Where("task_id = ?", taskId).Asc("id").Find(&list)
	return
}

func (x *Task) savTaskForIncoming(c *gin.Context) error {
	_, err := common.DB.Transaction(func(session *xorm.Session) (interface{}, error) {
		userName := c.GetString("username")
		realName := c.GetString("realName")

		x.Status = 1
		x.Type = 2
		x.Operator = userName
		x.OperatorName = realName

		// 1.保存task
		if _, err := session.Insert(x); err != nil {
			log.Printf("Create %s failed: %v", "task", err)
			return nil, err
		}
		// 2.保存taskItem
		x.Item.Pid = x.Id

		number := int64(0)
		_, err := session.SQL("SELECT max(number) + 1 AS number FROM task_item").Get(&number)
		if err != nil {
			return nil, err
		}
		if number == 0 {
			number = 1
		}
		x.Item.Number = number

		fileUrl := ""
		for _, attachment := range x.AttachmentList {
			if attachment.Type == 1 {
				fileUrl = attachment.FileUrl
				break
			}
		}
		x.Item.FileUrl = fileUrl

		if _, err := session.Insert(x.Item); err != nil {
			log.Printf("Create %s failed: %v", "task", err)
			return nil, err
		}

		// new 更新下task的title，方便标识
		newTitle := fmt.Sprintf("收文第%d号 %s", number, x.Item.FileTitle)
		_, err = session.Exec("update task set title = ? where id = ?", newTitle, x.Id)
		if err != nil {
			return nil, err
		}

		for _, ta := range x.AttachmentList {
			ta.TaskId = x.Id
			if _, err := session.Insert(ta); err != nil {
				log.Printf("Create %s failed: %v", "task", err)
				return nil, err
			}
		}

		// 4.从参数里拆分出node信息和node item信息，保存到数据库
		// 添加第一个node，也就是申请人
		firstNodeTime := time.Now().Format("2006-01-02 15:04:05")
		firstNode := &TaskNode{
			TaskId:  x.Id,
			Name:    "申请人",
			Status:  2,
			Pid:     0,
			EndTime: firstNodeTime,
			ItemList: []*TaskNodeItem{{
				Username:    userName,
				RealName:    realName,
				Status:      2,
				TaskId:      x.Id,
				ApproveTime: firstNodeTime,
			}},
		}

		x.NodeList = append([]*TaskNode{firstNode}, x.NodeList...)

		pid := int64(0)
		for i, node := range x.NodeList {
			tempNode := &TaskNode{
				TaskId:  x.Id,
				Name:    node.Name,
				Status:  getNodeStatus(x.SubType, i),
				Pid:     pid,
				EndTime: node.EndTime,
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
					NodeId:      tempNode.Id,
					Username:    item.Username,
					RealName:    item.RealName,
					Status:      getItemStatus(item.Status),
					TaskId:      x.Id,
					ApproveTime: item.ApproveTime,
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

func (x *Task) docList(c *gin.Context) error {
	// todo 支持检索
	// todo 支持分页

	// 获取task列表
	err := common.DB.Where("type = 1").Find(&x.List)
	if err != nil {
		return err
	}

	// 批量获取关联的TaskItem
	taskIDs := make([]int64, len(x.List))
	for i, task := range x.List {
		taskIDs[i] = task.Id
	}
	var items []*TaskItem
	err = common.DB.Select("*").In("pid", taskIDs).Find(&items)
	if err != nil {
		return err
	}

	itemMap := make(map[int64]*TaskItem)
	for _, item := range items {
		itemMap[item.Pid] = item
	}
	for _, task := range x.List {
		if item, exists := itemMap[task.Id]; exists {
			task.Item = item
		}
	}
	log.Warn(itemMap)

	return nil
}

func (t *TaskSealRecord) applySeal(c *gin.Context) error {
	username := c.GetString("username")
	realName := c.GetString("realName")

	_, err := common.DB.Transaction(func(session *xorm.Session) (interface{}, error) {
		// 获取印章管理人员信息
		var sealUser setting.SettingUser
		get, err := session.Where("type = 4").Limit(1).Get(&sealUser)
		if err != nil {
			return nil, err
		}
		if !get {
			return nil, errors.New("请先设置管理印章的人员")
		}

		seal := &TaskSealRecord{
			TaskId:       t.TaskId,
			ApplyNo:      username,
			ApplyName:    realName,
			ApplyTime:    time.Now().Format("2006-01-02 15:04:05"),
			RefTitle:     t.RefTitle,
			RefFileUrl:   t.RefFileUrl,
			OperatorNo:   sealUser.UserName,
			OperatorName: sealUser.RealName,
			SealType:     t.SealType,
		}

		_, err = session.Insert(seal)
		if err != nil {
			return nil, err
		}

		// 同时给其推送控制台消息
		msg := &message.Message{
			RefId:    t.TaskId,
			RefName:  t.RefTitle,
			Receiver: sealUser.UserName,
			Status:   1,
			Type:     11,
			Priority: 1,
			Sender:   "系统",
		}
		_, err = session.Insert(msg)
		if err != nil {
			return nil, err
		}

		return nil, nil
	})

	return err
}
func (obj *TaskItem) listNew(c *gin.Context) error {
	var err error
	if obj.PageNum < 0 {
		obj.PageNum = 1
	}
	if obj.PageSize < 0 {
		obj.PageSize = 10
	}
	offset := (obj.PageNum - 1) * obj.PageSize

	cond := builder.NewCond()
	if obj.FileTitle != "" {
		cond = cond.And(builder.Like{"t1.file_title", obj.FileTitle})
	}
	if obj.FileNumber != "" {
		cond = cond.And(builder.Like{"t1.file_number", obj.FileNumber})
	}
	if obj.FileDept != "" {
		cond = cond.And(builder.Like{"t1.file_dept", obj.FileDept})
	}
	if obj.FileDate != "" {
		cond = cond.And(builder.Eq{"t1.file_date": obj.FileDate})
	}
	if obj.Status != 0 {
		cond = cond.And(builder.Eq{"t2.status": obj.Status})
	}
	whereClause := ""
	args := make([]interface{}, 0)
	_sql := ""
	if cond.IsValid() {
		_sql, args, err = builder.ToSQL(cond)
		if err != nil {
			return fmt.Errorf("%s Cond is invalid: %v", "TaskItem", err)
		}
		whereClause = " where " + _sql
	}

	_, err = db.SQL("select count(1) from task_item t1 left join task t2 on t1.pid = t2.id"+whereClause, args...).Get(&obj.Count)
	if err != nil {
		return fmt.Errorf("Count %s failed: %v", "TaskItem", err)
	}

	pageSql := ""
	if obj.PageNum > 0 && obj.PageSize > 0 {
		pageSql = " limit ? offset ?"
		args = append(args, obj.PageSize, offset)
	}
	err = db.SQL("select t1.*,t2.status as status,t2.end_time as end_time from task_item t1 left join task t2 on t1.pid = t2.id"+whereClause+" order by t1.id desc"+pageSql, args...).Find(&obj.List)
	if err != nil {
		return fmt.Errorf("Get all %s failed: %v", "TaskItem", err)
	}

	return nil
}

func (x *Task) listSend(c *gin.Context) error {
	var err error
	if x.PageNum < 0 {
		x.PageNum = 1
	}
	if x.PageSize < 0 {
		x.PageSize = 10
	}
	offset := (x.PageNum - 1) * x.PageSize

	cond := builder.NewCond()
	if x.Title != "" {
		cond = cond.And(builder.Like{"title", x.Title})
	}
	if x.Type != 0 {
		cond = cond.And(builder.Eq{"type": x.Type})
	}
	if x.Status != 0 {
		cond = cond.And(builder.Eq{"status": x.Status})
	}
	if x.FileNumber != "" {
		cond = cond.And(builder.Like{"file_number", x.FileNumber})
	}
	if x.Operator != "" {
		cond = cond.And(builder.Eq{"operator": x.Operator})
	}
	whereClause := " where type=1 "
	args := make([]interface{}, 0)
	_sql := ""
	if cond.IsValid() {
		_sql, args, err = builder.ToSQL(cond)
		if err != nil {
			return fmt.Errorf("%s Cond is invalid: %v", "Task", err)
		}
		whereClause += " and " + _sql
	}

	_, err = db.SQL("select count(1) from task"+whereClause, args...).Get(&x.Count)
	if err != nil {
		return fmt.Errorf("Count %s failed: %v", "Task", err)
	}

	pageSql := ""
	if x.PageNum > 0 && x.PageSize > 0 {
		pageSql = " limit ? offset ?"
		args = append(args, x.PageSize, offset)
	}
	err = db.SQL("select * from task"+whereClause+" order by id desc"+pageSql, args...).Find(&x.List)
	if err != nil {
		return fmt.Errorf("Get all %s failed: %v", "Task", err)
	}

	return nil
}
func (x *Task) listProcess(c *gin.Context) error {
	var err error
	if x.PageNum < 0 {
		x.PageNum = 1
	}
	if x.PageSize < 0 {
		x.PageSize = 10
	}
	offset := (x.PageNum - 1) * x.PageSize

	cond := builder.NewCond()
	if x.Title != "" {
		cond = cond.And(builder.Like{"title", x.Title})
	}
	if x.Type != 0 {
		cond = cond.And(builder.Eq{"type": x.Type})
	}
	if x.Status != 0 {
		cond = cond.And(builder.Eq{"status": x.Status})
	}
	if x.FileNumber != "" {
		cond = cond.And(builder.Like{"file_number", x.FileNumber})
	}
	if x.Operator != "" {
		cond = cond.And(builder.Eq{"operator": x.Operator})
	}
	whereClause := " where type>2 "
	args := make([]interface{}, 0)
	_sql := ""
	if cond.IsValid() {
		_sql, args, err = builder.ToSQL(cond)
		if err != nil {
			return fmt.Errorf("%s Cond is invalid: %v", "Task", err)
		}
		whereClause += " and " + _sql
	}

	_, err = db.SQL("select count(1) from task"+whereClause, args...).Get(&x.Count)
	if err != nil {
		return fmt.Errorf("Count %s failed: %v", "Task", err)
	}

	pageSql := ""
	if x.PageNum > 0 && x.PageSize > 0 {
		pageSql = " limit ? offset ?"
		args = append(args, x.PageSize, offset)
	}
	err = db.SQL("select * from task"+whereClause+" order by id desc"+pageSql, args...).Find(&x.List)
	if err != nil {
		return fmt.Errorf("Get all %s failed: %v", "Task", err)
	}

	return nil
}

func (x *Task) listMine(c *gin.Context) error {
	var err error
	if x.PageNum < 0 {
		x.PageNum = 1
	}
	if x.PageSize < 0 {
		x.PageSize = 10
	}
	offset := (x.PageNum - 1) * x.PageSize

	cond := builder.NewCond()
	if x.Title != "" {
		cond = cond.And(builder.Like{"t1.title", x.Title})
	}
	if x.Type != 0 {
		cond = cond.And(builder.Eq{"t1.type": x.Type})
	}
	if x.Status != 0 {
		cond = cond.And(builder.Eq{"t1.status": x.Status})
	}

	cond = cond.And(builder.Or(
		builder.Eq{"t1.operator": x.Operator},
		builder.Eq{"t2.username": x.Operator},
	))

	whereClause := " where 1=1 "
	args := make([]interface{}, 0)
	_sql := ""
	if cond.IsValid() {
		_sql, args, err = builder.ToSQL(cond)
		if err != nil {
			return fmt.Errorf("%s Cond is invalid: %v", "Task", err)
		}
		whereClause += " and " + _sql
	}

	_, err = db.SQL("select count(DISTINCT t1.id) from task t1 left join task_node_item t2 on t1.id = t2.task_id"+whereClause, args...).Get(&x.Count)
	if err != nil {
		return fmt.Errorf("Count %s failed: %v", "Task", err)
	}

	pageSql := ""
	if x.PageNum > 0 && x.PageSize > 0 {
		pageSql = " limit ? offset ?"
		args = append(args, x.PageSize, offset)
	}
	err = db.SQL("select distinct t1.* from task t1 left join task_node_item t2 on t1.id = t2.task_id"+whereClause+" order by t1.id desc"+pageSql, args...).Find(&x.List)
	if err != nil {
		return fmt.Errorf("Get all %s failed: %v", "Task", err)
	}

	return nil
}

func (x *TaskSupervision) addNew(c *gin.Context) error {
	_, err := db.Transaction(func(session *xorm.Session) (interface{}, error) {
		// 获取task信息来填充冗余字段
		if x.TaskId != 0 {
			var tk Task
			_, err := db.ID(x.TaskId).Get(&tk)
			if err != nil {
				return nil, err
			}
			x.TaskTitle = tk.Title
			x.TaskUrl = getTaskRefUrl(tk.Type, tk.Id)
		}

		_, err := session.Insert(x)
		if err != nil {
			return nil, fmt.Errorf("Create %s failed: %v", "TaskSupervision", err)
		}
		// 同时要给人推送控制台消息
		msg := message.Message{
			RefName:  x.Request,
			Receiver: x.ToNo,
			Status:   1,
			Type:     5,
			RefId:    x.Id,
			Priority: 1,
			Sender:   x.FromName,
		}
		if _, err = session.Insert(&msg); err != nil {
			return nil, err
		}
		return nil, nil
	})

	return err
}

func (x *TaskSupervision) updateNew(c *gin.Context) error {
	_, err := db.Transaction(func(session *xorm.Session) (interface{}, error) {
		_, err := session.ID(x.Id).Update(x)
		if err != nil {
			return nil, fmt.Errorf("Update %s failed: %v", "TaskSupervision", err)
		}

		var newTs TaskSupervision
		_, err = common.DB.ID(x.Id).Get(&newTs)

		var msg message.Message
		if x.Status == 2 {
			// 回复督办会传递附件
			for _, attachment := range x.AttachmentList {
				if attachment.Id == 0 {
					attachment.TaskSupervisionId = x.Id
					_, err = session.Insert(attachment)
					if err != nil {
						return nil, err
					}
				}
			}

			// 同时要给人推送控制台消息
			msg = message.Message{
				RefName:  newTs.Request,
				Receiver: newTs.FromNo,
				Status:   1,
				Type:     6,
				RefId:    newTs.Id,
				Priority: 1,
				Sender:   newTs.ToName,
			}
		} else if x.Status == 3 {
			// 同时要给人推送控制台消息
			msg = message.Message{
				RefName:  newTs.Response,
				Receiver: newTs.ToNo,
				Status:   1,
				Type:     7,
				RefId:    newTs.Id,
				Priority: 1,
				Sender:   newTs.FromName,
			}

			if newTs.TaskId != 0 {
				var tempTask Task
				get, err := session.Where("id = ?", newTs.TaskId).Get(&tempTask)
				if err != nil {
					return nil, err
				}
				if get && tempTask.Status == 4 {
					tsCount := 0
					_, err = session.SQL("select count(1) from task_supervision where task_id = ? and status != 3 ", newTs.TaskId).Get(&tsCount)
					if err != nil {
						return nil, err
					}
					log.Error(tsCount)
					if tsCount == 0 {
						_, err = session.Exec("update task set status = 2 where id = ?", newTs.TaskId)
						if err != nil {
							return nil, err
						}
						if tempTask.Type == 1 {
							zhiwenName := ""
							get, err = session.SQL("select user_name from setting_user where type=1").Get(&zhiwenName)
							if !get || err != nil || zhiwenName == "" {
								return nil, errors.New(fmt.Sprintf("请先设置制文人员：%s", err.Error()))
							}
							msgs := []*message.Message{
								{
									Receiver: zhiwenName, // 需要给制文人推送消息
									Status:   1,
									Type:     8,
									RefId:    tempTask.Id,
									RefName:  tempTask.Title,
									Priority: 1,
									Sender:   "系统",
								},
							}

							if _, err = session.Insert(&msgs); err != nil {
								return nil, err
							}
						}
						// 给发起人发送消息
						msgs := []*message.Message{
							{
								Receiver: tempTask.Operator, // 需要给制文人推送消息
								Status:   1,
								Type:     3,
								RefId:    tempTask.Id,
								RefUrl:   getTaskRefUrl(tempTask.Type, tempTask.Id),
								RefName:  tempTask.Title,
								Priority: 1,
								Sender:   "系统",
							},
						}

						if _, err = session.Insert(&msgs); err != nil {
							return nil, err
						}
					}
				}
			}

			_, err = session.Exec("update task_supervision set status = 3 where id = ?", newTs.Id)
			if err != nil {
				return nil, err
			}

		} else if x.Status == 4 {
			// 驳回要通知督办接收人
			msg = message.Message{
				RefName:  newTs.Response,
				Receiver: newTs.ToNo,
				Status:   1,
				Type:     16,
				RefId:    newTs.Id,
				Priority: 1,
				Sender:   newTs.FromName,
			}
		}

		if _, err = session.Insert(&msg); err != nil {
			return nil, err
		}

		return nil, nil
	})

	return err
}

func (x *TaskSupervisionAttachment) deleteNew(c *gin.Context) error {
	_, err := common.DB.Transaction(func(session *xorm.Session) (interface{}, error) {
		_, err := db.ID(x.Id).Delete(x)
		if err != nil {
			return nil, fmt.Errorf("Delete %s failed: %v", "TaskSupervisionAttachment", err)
		}

		// 还要删除minio中的文件
		err = common.MinioClient.DeleteObjectByName("supervision", filepath.Base(x.FileUrl))
		if err != nil {
			return nil, err
		}

		return nil, nil
	})
	return err
}

func (x *TaskSupervision) getNew(c *gin.Context) error {
	has, err := db.ID(x.Id).Get(x)
	if err != nil {
		return fmt.Errorf("Get %s by ID failed: %v", "TaskSupervision", err)
	}
	if !has {
		return fmt.Errorf("%s not found", "TaskSupervision")
	}
	// 返回附件列表
	err = db.SQL("select * from task_supervision_attachment where task_supervision_id = ?", x.Id).Find(&x.AttachmentList)
	if err != nil {
		return err
	}

	return nil
}

func (x *TaskSupervision) listNew(c *gin.Context) error {
	var err error
	if x.PageNum < 0 {
		x.PageNum = 1
	}
	if x.PageSize < 0 {
		x.PageSize = 10
	}
	offset := (x.PageNum - 1) * x.PageSize

	cond := builder.NewCond()
	// 过期判定是确认时间大于督办的截止时间
	if x.Expired != 0 {
		cond = cond.And(builder.Expr("end_time != '' and update_time > end_time"))
	}
	if x.TaskId != 0 {
		cond = cond.And(builder.Eq{"task_id": x.TaskId})
	}
	if x.TaskTitle != "" {
		cond = cond.And(builder.Like{"task_title", x.TaskTitle})
	}
	if x.CreateTime1 != "" {
		cond = cond.And(builder.Gt{"create_time": x.CreateTime1})
	}
	if x.CreateTime2 != "" {
		cond = cond.And(builder.Lt{"create_time": x.CreateTime2})
	}
	if x.FromNo != "" {
		cond = cond.And(builder.Eq{"from_no": x.FromNo})
	}
	if x.ToNo != "" {
		cond = cond.And(builder.Eq{"to_no": x.ToNo})
	}
	if x.Status != 0 {
		cond = cond.And(builder.Eq{"status": x.Status})
	}
	whereClause := ""
	args := make([]interface{}, 0)
	_sql := ""
	if cond.IsValid() {
		_sql, args, err = builder.ToSQL(cond)
		if err != nil {
			return fmt.Errorf("%s Cond is invalid: %v", "TaskSupervision", err)
		}
		whereClause = " where " + _sql
	}

	_, err = db.SQL("select count(1) from task_supervision"+whereClause, args...).Get(&x.Count)
	if err != nil {
		return fmt.Errorf("Count %s failed: %v", "TaskSupervision", err)
	}

	pageSql := ""
	if x.PageNum > 0 && x.PageSize > 0 {
		pageSql = " limit ? offset ?"
		args = append(args, x.PageSize, offset)
	}
	err = db.SQL("select * from task_supervision"+whereClause+" order by id desc"+pageSql, args...).Find(&x.List)
	if err != nil {
		return fmt.Errorf("Get all %s failed: %v", "TaskSupervision", err)
	}

	return nil
}

func (x *transParam) transDoc(c *gin.Context) error {
	realName := c.GetString("realName")
	if realName == "" {
		return errors.New("params error")
	}
	msgs := make([]*message.Message, 0)
	for _, param := range x.Users {
		temp := &message.Message{
			RefId:    x.ItemId,
			RefName:  x.FileTitle,
			RefUrl:   x.FileUrl,
			Receiver: param.UserName,
			Status:   1,
			Type:     12,
			Sender:   realName,
		}
		msgs = append(msgs, temp)
	}
	_, err := db.Insert(msgs)
	if err != nil {
		return err
	}

	return nil
}
