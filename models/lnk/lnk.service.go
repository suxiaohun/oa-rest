package lnk

import (
	"github.com/gin-gonic/gin"
	"oa-rest/common"
)

func queryUserLnkHandler(c *gin.Context) {
	var res common.Response

	username := c.GetString("username")
	if username == "" {
		res.Format(c, "username is null")
	}

	lnks, err := queryUserLnk(username)
	if err != nil {
		res.Format(c, err.Error())
		return
	}
	res.Data = lnks
	res.Format(c)
}

func RegisterRoutes(group *gin.RouterGroup) {
	group.POST("/lnk/queryUserLnk", queryUserLnkHandler)
}
