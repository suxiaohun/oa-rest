package setting

import (
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"xorm.io/builder"
	"xorm.io/xorm"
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

func (x *SettingOrg) listNew(c *gin.Context) error {
	var err error
	if x.PageNum < 0 {
		x.PageNum = 1
	}
	if x.PageSize < 0 {
		x.PageSize = 10
	}
	offset := (x.PageNum - 1) * x.PageSize

	cond := builder.NewCond()

	whereClause := ""
	args := make([]interface{}, 0)
	_sql := ""
	if cond.IsValid() {
		_sql, args, err = builder.ToSQL(cond)
		if err != nil {
			return fmt.Errorf("%s Cond is invalid: %v", "SettingOrg", err)
		}
		whereClause = " where " + _sql
	}

	_, err = db.SQL("select count(1) from setting_org"+whereClause, args...).Get(&x.Count)
	if err != nil {
		return fmt.Errorf("Count %s failed: %v", "SettingOrg", err)
	}

	pageSql := ""
	if x.PageNum > 0 && x.PageSize > 0 {
		pageSql = " limit ? offset ?"
		args = append(args, x.PageSize, offset)
	}
	err = db.SQL("select t1.user_name,t1.real_name,t1.org_id,t2.name as org_name from setting_org t1 left join us_organization t2 on t1.org_id=t2.id"+whereClause+" order by t1.id desc"+pageSql, args...).Find(&x.List)
	if err != nil {
		return fmt.Errorf("Get all %s failed: %v", "SettingOrg", err)
	}

	return nil
}

func saveSettingOrg(param saveOrgParam) error {
	_, err := db.Transaction(func(session *xorm.Session) (interface{}, error) {
		_, err := session.Exec("truncate table setting_org")
		if err != nil {
			return nil, err
		}

		_, err = session.Insert(param.Orgs)
		if err != nil {
			return nil, err
		}
		return nil, nil
	})
	return err
}
func saveSettingUser(param saveUserParam) error {
	_, err := db.Transaction(func(session *xorm.Session) (interface{}, error) {
		_, err := session.Exec("truncate table setting_user")
		if err != nil {
			return nil, err
		}

		_, err = session.Insert(param.Users)
		if err != nil {
			return nil, err
		}
		return nil, nil
	})
	return err
}
