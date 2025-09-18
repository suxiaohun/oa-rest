package meeting

import (
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"oa-rest/common"
	"oa-rest/models/message"
	"xorm.io/xorm"
)

func (m *Meeting) saveMeeting(c *gin.Context) error {
	_, err := common.DB.Transaction(func(session *xorm.Session) (interface{}, error) {
		// 1.保存会议
		_, err := session.Insert(m)
		if err != nil {
			return nil, err
		}

		operator := c.GetString("operator")
		if operator == "" {
			return nil, errors.New("username不能为空！")
		}

		// 2.给参会人发送重要消息
		msgs := make([]*message.Message, 0)
		for _, member := range m.Attendee {
			msg := &message.Message{
				Content:  fmt.Sprintf("【%s】邀请您参加会议【%s】", operator, m.Title),
				Receiver: member,
				Status:   1,
				Type:     3,
				RefId:    m.Id, //会议id
				Priority: 1,
			}
			msgs = append(msgs, msg)
		}

		if _, err = session.Insert(&msgs); err != nil {
			return nil, err
		}
		return nil, nil
	})
	return err
}
