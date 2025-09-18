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

func RegisterMeetingHandler(group *gin.RouterGroup) {
	group.POST("/meeting/newMeeting", newMeetingHandler)
}
