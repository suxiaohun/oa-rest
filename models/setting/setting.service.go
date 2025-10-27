package setting

import (
	"github.com/gin-gonic/gin"
	"oa-rest/common"
)

func (x *setting) addSettingCommentHandler(c *gin.Context) {
	var res common.Response
	var obj SettingComment
	if err := c.ShouldBindJSON(&obj); err != nil {
		res.Format(c, err.Error())
		return
	}

	if err := obj.addNew(c); err != nil {
		res.Format(c, err.Error())
		return
	}

	res.Format(c)
}

func (x *setting) listSettingCommentHandler(c *gin.Context) {
	var res common.Response
	obj := new(SettingComment)
	err := c.ShouldBind(obj)
	if err != nil {
		res.Format(c, err.Error())
		return
	}
	err = obj.listNew(c)
	if err != nil {
		res.Format(c, err.Error())
		return
	}

	res.Data = obj
	res.Format(c)
}

func (x *setting) listSettingOrgHandler(c *gin.Context) {
	var res common.Response
	obj := new(SettingOrg)
	err := c.ShouldBind(obj)
	if err != nil {
		res.Format(c, err.Error())
		return
	}
	err = obj.listNew(c)
	if err != nil {
		res.Format(c, err.Error())
		return
	}

	res.Data = obj
	res.Format(c)
}
