package message

import (
	"github.com/gin-gonic/gin"
	"oa-rest/common"
)

func listFileHandler(c *gin.Context) {
	var res common.Response
	obj := new(Message)
	err := c.ShouldBind(obj)
	if err != nil {
		res.Format(c, err.Error())
		return
	}
	err = obj.listFile(c)
	if err != nil {
		res.Format(c, err.Error())
		return
	}

	res.Data = obj
	res.Format(c)
}

func RegisterRoutes(group *gin.RouterGroup) {

	group.GET("/message/listFile", listFileHandler)

}
