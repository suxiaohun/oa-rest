package setting

import (
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"xorm.io/builder"
)

func (x *SettingComment) addNew(c *gin.Context) error {
	username := c.GetString("username")
	if username == "" {
		return errors.New("no auth")
	}
	realName := c.GetString("realName")
	if realName == "" {
		return errors.New("no auth")
	}

	x.UserName = username
	x.RealName = realName
	_, err := db.Insert(x)
	if err != nil {
		return fmt.Errorf("Create %s failed: %v", "SettingComment", err)
	}
	return nil
}
func (x *SettingComment) listNew(c *gin.Context) error {
	username := c.GetString("username")
	if username == "" {
		return errors.New("no auth")
	}
	var err error
	if x.PageNum < 0 {
		x.PageNum = 1
	}
	if x.PageSize < 0 {
		x.PageSize = 10
	}
	offset := (x.PageNum - 1) * x.PageSize

	cond := builder.NewCond()
	cond = cond.And(builder.Eq{"user_name": username})
	whereClause := ""
	args := make([]interface{}, 0)
	_sql := ""
	if cond.IsValid() {
		_sql, args, err = builder.ToSQL(cond)
		if err != nil {
			return fmt.Errorf("%s Cond is invalid: %v", "SettingComment", err)
		}
		whereClause = " where " + _sql
	}

	_, err = db.SQL("select count(1) from setting_comment"+whereClause, args...).Get(&x.Count)
	if err != nil {
		return fmt.Errorf("Count %s failed: %v", "SettingComment", err)
	}

	pageSql := ""
	if x.PageNum > 0 && x.PageSize > 0 {
		pageSql = " limit ? offset ?"
		args = append(args, x.PageSize, offset)
	}
	err = db.SQL("select * from setting_comment"+whereClause+" order by id desc"+pageSql, args...).Find(&x.List)
	if err != nil {
		return fmt.Errorf("Get all %s failed: %v", "SettingComment", err)
	}

	return nil
}
