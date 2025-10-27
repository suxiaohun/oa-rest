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

type saveOrgParam struct {
	Orgs []SettingOrg `json:"orgs"`
}

func saveSettingOrgHandler(c *gin.Context) {
	var res common.Response
	var param saveOrgParam
	if err := c.ShouldBind(&param); err != nil {
		res.Format(c, err.Error())
		return
	}
	if len(param.Orgs) == 0 {
		res.Format(c, "orgs is empty")
		return
	}
	err := saveSettingOrg(param)
	if err != nil {
		res.Format(c, err.Error())
		return
	}
	res.Format(c)
}

type saveUserParam struct {
	Users []SettingUser `json:"users"`
}

func saveSettingUserHandler(c *gin.Context) {
	var res common.Response
	var param saveUserParam
	if err := c.ShouldBind(&param); err != nil {
		res.Format(c, err.Error())
		return
	}
	if len(param.Users) == 0 {
		res.Format(c, "users is empty")
		return
	}
	err := saveSettingUser(param)
	if err != nil {
		res.Format(c, err.Error())
		return
	}
	res.Format(c)
}

func RegisterRoutes(group *gin.RouterGroup) {
	group.POST("/setting/saveSettingOrg", saveSettingOrgHandler)
	group.POST("/setting/saveSettingUser", saveSettingUserHandler)

}
