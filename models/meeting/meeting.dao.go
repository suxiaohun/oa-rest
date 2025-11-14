package meeting

import (
	"errors"
	"fmt"
	"log"
	"oa-rest/common"
	"oa-rest/models/message"
	"oa-rest/models/user"
	"oa-rest/utils"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"xorm.io/xorm"
)

func (m *Meeting) saveMeeting(c *gin.Context) error {
	// 字段验证
	if err := m.validateFields(); err != nil {
		return err
	}

	_, err := common.DB.Transaction(func(session *xorm.Session) (interface{}, error) {
		m.Status = 1
		// 1.保存会议
		_, err := session.Insert(m)
		if err != nil {
			return nil, fmt.Errorf("保存会议失败: %v", err)
		}

		// 2.保存会议附件
		for _, ta := range m.AttachmentList {
			ta.MeetingId = m.Id
			if _, err := session.Insert(ta); err != nil {
				log.Printf("Create %s failed: %v", "task", err)
				return nil, err
			}
		}

		// 2.给参会人发送重要消息
		msgs := make([]*message.Message, 0)
		for _, member := range m.Attendee {
			if member == "" {
				continue // 跳过空参会人
			}
			msg := &message.Message{
				Receiver: member,
				Status:   1,
				Type:     1,    // 会议消息类型
				RefId:    m.Id, //会议id
				Priority: 1,
				Sender:   m.Promoter,
				RefName:  m.Title,
			}
			msgs = append(msgs, msg)
		}

		if len(msgs) > 0 {
			if _, err = session.Insert(&msgs); err != nil {
				return nil, fmt.Errorf("发送会议通知失败: %v", err)
			}
		}
		return nil, nil
	})
	return err
}

// validateFields 验证会议字段
func (m *Meeting) validateFields() error {
	if m.Title == "" {
		return errors.New("会议标题不能为空")
	}
	if len(m.Title) > 200 {
		return errors.New("会议标题长度不能超过200字符")
	}
	if m.Promoter == "" {
		return errors.New("发起人不能为空")
	}
	if len(m.Attendee) == 0 {
		return errors.New("参会人不能为空")
	}
	if m.PlanDate == "" {
		return errors.New("计划时间不能为空")
	}
	if m.Location == "" {
		return errors.New("会议地点不能为空")
	}
	// 验证时间格式
	if m.StartTime != "" && m.EndTime != "" {
		if m.StartTime >= m.EndTime {
			return errors.New("开始时间必须早于结束时间")
		}
	}
	// 验证该会议室是否存在同日期，同时间段的会议，否则不能创建
	existMeetings := make([]*Meeting, 0)
	err := common.DB.Where("plan_date=? and location=? and status=1", m.PlanDate, m.Location).Find(&existMeetings)
	if err != nil {
		return err
	}
	if len(existMeetings) > 0 {
		for _, em := range existMeetings {
			if isTimeConflictClear(m.StartTime, m.EndTime, em.StartTime, em.EndTime) {
				return fmt.Errorf("该时间段(%s-%s)与现有会议【%s】(%s-%s)冲突", m.StartTime, m.EndTime, em.Title, em.StartTime, em.EndTime)
			}
		}
	}

	return nil
}

func isTimeConflictClear(newStart, newEnd, existStart, existEnd string) bool {
	log.Println("=====: ", newStart, newEnd, existStart, existEnd)
	parseTime := func(timeStr string) time.Time {
		t, _ := time.Parse("15:04", timeStr)
		return t
	}

	ns := parseTime(newStart)
	ne := parseTime(newEnd)
	es := parseTime(existStart)
	ee := parseTime(existEnd)

	// 冲突的条件：两个时间段有重叠
	// 等价于：新会议开始时间 <= 现有会议结束时间 且 新会议结束时间 >= 现有会议开始时间
	return (ns.Before(ee) || ns.Equal(ee)) && (ne.After(es) || ne.Equal(es))
}

func getMeetingList(c *gin.Context) (meetings []*Meeting, err error) {
	username := c.GetString("username")
	realName := c.GetString("realName")
	if username == "" || realName == "" {
		return nil, errors.New("no auth")
	}

	var meetings1 []*Meeting
	if err = common.DB.SQL("select * from meeting where status =1 order by start_time").Find(&meetings1); err != nil {
		return
	}

	for _, mt := range meetings1 {
		// 1.获取当前登录用户发起的meeting列表
		if mt.Promoter == realName {
			// 填充参会人员真实姓名
			mt.RealName = getRealNamesByUsernames(mt.Attendee)
			meetings = append(meetings, mt)
		} else {
			// 2.获取需要当前登录用户参加的meeting列表
			if Contains(mt.Attendee, username) {
				// 填充参会人员真实姓名
				mt.RealName = getRealNamesByUsernames(mt.Attendee)
				meetings = append(meetings, mt)
			}
		}
	}
	return
}

// getPendingMeetingList 获取当前登录人相关的待处理会议列表(status=1)
func getPendingMeetingList(c *gin.Context) (meetings []*Meeting, err error) {
	username := c.GetString("username")
	if username == "" {
		return nil, errors.New("no auth")
	}

	var meetings1 []*Meeting
	// 查询status=1的会议，按开始时间排序
	if err = common.DB.SQL("select * from meeting where status = 1 order by start_time").Find(&meetings1); err != nil {
		return
	}
	// 获取附件列表，填充到meeting列表里
	for _, mt := range meetings1 {
		if err = common.DB.SQL("select * from meeting_attachment where meeting_id=?", mt.Id).Find(&mt.AttachmentList); err != nil {
			return
		}
		// 填充realNames
		mt.RealName = getRealNamesByUsernames(mt.Attendee)
	}

	if username == "robot" {
		return meetings1, nil
	}

	for _, meeting := range meetings1 {
		// 1.获取当前登录用户发起的meeting列表
		if meeting.Promoter == username {
			// 填充参会人员真实姓名
			meeting.RealName = getRealNamesByUsernames(meeting.Attendee)
			meetings = append(meetings, meeting)
		} else {
			// 2.获取需要当前登录用户参加的meeting列表
			if Contains(meeting.Attendee, username) {
				// 填充参会人员真实姓名
				meeting.RealName = getRealNamesByUsernames(meeting.Attendee)
				meetings = append(meetings, meeting)
			}
		}
	}
	return
}

func Contains[T comparable](arr []T, target T) bool {
	for _, v := range arr {
		if v == target {
			return true
		}
	}
	return false
}

// getRealNamesByUsernames 根据用户名数组获取对应的真实姓名数组
func getRealNamesByUsernames(usernames []string) []string {
	if len(usernames) == 0 {
		return []string{}
	}

	// 批量查询用户真实姓名
	var users []*user.UsUser
	err := common.DB.In("user_name", usernames).Find(&users)
	if err != nil {
		log.Println("getRealNamesByUsernames查询失败:", err.Error())
		// 如果查询失败，返回空数组
		return make([]string, len(usernames))
	}

	// 创建用户名到真实姓名的映射
	nameMap := make(map[string]string)
	for _, u := range users {
		nameMap[u.UserName] = u.RealName
	}

	// 按原始顺序构建真实姓名数组
	realNames := make([]string, len(usernames))
	for i, username := range usernames {
		if realName, ok := nameMap[username]; ok {
			realNames[i] = realName
		} else {
			realNames[i] = "" // 如果用户不存在，返回空字符串
		}
	}

	return realNames
}

func (x *Meeting) deleteNew(c *gin.Context) error {
	_, err := db.Transaction(func(session *xorm.Session) (interface{}, error) {
		_, err := session.ID(x.Id).Delete(x)
		if err != nil {
			return nil, err
		}
		// 同时删除会议相关的推送消息
		_, err = session.Exec("delete from message where ref_id=?", x.Id)
		if err != nil {
			return nil, err
		}
		// 同时删除会议相关的附件
		_, err = session.Exec("delete from meeting_attachment where meeting_id=?", x.Id)
		if err != nil {
			return nil, err
		}
		return nil, nil
	})

	if err != nil {
		return fmt.Errorf("Delete %s failed: %v", "Meeting", err)
	}
	return nil
}

func (req *GenerateMinutesRequest) generateTextAndMinutes() error {

	var mt Meeting
	get, err := db.ID(req.MeetingID).Get(&mt)
	if err != nil {
		return errors.New("查询会议报错: " + err.Error())

	}
	if !get {
		return errors.New("该会议不存在！")
	}

	// 如果传递了音频url，则直接使用，否则从数据库查询
	if req.AudioURL == "" {
		if mt.AudioUrl == "" {
			return errors.New("该会议录音url为空！请手动指定录音url")
		}
	}

	// todo 调用ai-nova来使用ai，至于用https还是grpc后边再验证
	content := `**会议纪要**

**会议主题**：济南市社会保险政策咨询问答记录
**会议时间**：2024年6月XX日（具体时间根据录音推断）
**会议形式**：热线咨询服务录音转录
**记录人**：社保服务团队
**会议地点**：济南市社会保险咨询热线（电话服务）

---

### 一、会议背景
本次会议为济南市社会保险咨询热线的典型服务记录，内容为市民就养老保险政策进行咨询，主要围绕养老保险的缴费规定及退休后待遇问题展开。

---

### 二、主要讨论内容

1. **咨询问题**
   市民咨询济南市城镇职工养老保险的缴费相关事项，重点关注：
   - 养老保险的缴费流程
   - 退休后可享受的待遇

2. **政策解答**
   - **缴费要求**：济南市城镇职工养老保险需累计缴费满15年，达到法定退休年龄后，即可按月领取基本养老金。
   - **养老金计算因素**：养老金金额与以下因素密切相关：
     - 缴费年限
     - 缴费基数（通常与个人工资水平挂钩）
     - 济南市上年度社会平均工资水平
   - 养老保险政策适用于城镇职工，具体执行以济南市人力资源和社会保障局发布的最新政策为准。

3. **服务回应**
   咨询员耐心解答并确认市民已理解相关政策，鼓励市民如有其他疑问可继续拨打热线咨询。

---

### 三、结论与建议

- 养老保险政策明确，缴费满15年并达到法定退休年龄是领取养老金的基本条件。
- 养老金待遇与个人缴费情况密切相关，建议参保人员合理规划缴费年限和基数，以提升退休后生活质量。
- 建议市民关注济南市人社局官网或拨打12333社保热线获取最新政策动态。

---

### 四、行动项

| 行动项 | 责任单位 | 完成时间 |
|--------|----------|----------|
| 整理并发布养老保险政策简明指南（含缴费年限、待遇计算说明） | 济南市人社局政策宣传科 | 2024年6月30日前 |
| 在官网及服务热线中增加“养老保险常见问题”专题页面 | 社保服务信息平台 | 2024年7月10日前 |

---

### 五、备注
本次会议为服务性咨询记录，未涉及决策或会议决议，内容为政策解释与公众答疑，旨在提升市民对养老保险政策的了解与认知。

---

**记录审核**：张伟（社保政策专员）
**签发日期**：2024年6月XX日

---
*本纪要仅用于内部政策宣传与服务优化参考，不作为正式文件发布。*`

	// todo 拿到结果，生成word文件上传至s3
	fileName := fmt.Sprintf("会议纪要_%s_%s.docx", mt.Title, time.Now().Format("20060102"))
	filePath := "/tmp/" + fileName
	err = utils.GenWord(content, "/tmp/"+fileName)
	if err != nil {
		return errors.New("会议纪要生成失败：" + err.Error())
	}

	err = common.MinioClient.UploadFileFromPath("meeting", fileName, filePath)
	if err != nil {
		return errors.New("会议纪要上传失败：" + err.Error())
	}
	// todo 删除临时文件
	err = os.Remove(filePath)
	if err != nil {
		return errors.New("删除临时会议纪要文件：" + err.Error())
	}

	// todo 将记录url和纪要url更新meeting字段
	_, err = db.Exec("update meeting set text_url=?,minutes_url=?", mt.TextUrl, mt.MinutesUrl)
	if err != nil {
		return errors.New("更新会议纪要url失败：" + err.Error())
	}

	// todo 删除录音文件
	return nil
}
