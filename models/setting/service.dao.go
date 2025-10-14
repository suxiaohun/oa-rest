package setting

import (
	"errors"
	"github.com/gin-gonic/gin"
	"oa-rest/common"
)

func getCommentList(c *gin.Context) (list []*SettingComment, err error) {
	username := c.GetString("username")
	if username == "" {
		return nil, errors.New("no auth")
	}
	err = common.DB.SQL("select * from setting_comment where user_name = ?", username).Find(&list)
	return
}
