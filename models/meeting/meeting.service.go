package meeting

import (
	"github.com/gin-gonic/gin"
	"oa-rest/common"
)

func newMeetingHandler(c *gin.Context) {
	var req Meeting
	var res common.Response
	if err := c.ShouldBindJSON(&req); err != nil {
		res.Format(c, err.Error())
		return
	}

	err := req.saveMeeting(c)
	if err != nil {
		res.Format(c, err.Error())
		return
	}
	res.Format(c)
}

// 获取当前登录人相关的meeting列表
func meetingListHandler(c *gin.Context) {
	var res common.Response
	meetings, err := getMeetingList(c)
	if err != nil {
		res.Format(c, err.Error())
		return
	}
	res.Data = meetings
	res.Format(c)
}

func RegisterRoutes(group *gin.RouterGroup) {
	group.POST("/meeting/newMeeting", newMeetingHandler)
	group.GET("/meeting/list", meetingListHandler)
}
