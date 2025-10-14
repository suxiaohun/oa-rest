package setting

import (
	"github.com/gin-gonic/gin"
	"oa-rest/common"
)

func getCommentListHandler(c *gin.Context) {
	var res common.Response
	list, err := getCommentList(c)
	if err != nil {
		res.Format(c, err.Error())
		return
	}
	res.Data = list
	res.Format(c)
}

func RegisterRoutes(group *gin.RouterGroup) {
	group.GET("/setting/getCommentList", getCommentListHandler)

}
