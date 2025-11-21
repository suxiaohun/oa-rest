package lnk

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"oa-rest/common"
	"xorm.io/builder"
	"xorm.io/xorm"
)

func queryUserLnk(username string) (lnks []*Lnk, err error) {
	if err = common.DB.SQL("select t2.* from user_lnk t1 left join lnk t2 on t1.lnk_id=t2.id where t1.username = ? order by t1.id asc", username).Find(&lnks); err != nil {
		return
	}

	var orgId int64
	if _, err = common.DB.SQL("select org_id from us_user_organization where user_id = ? limit 1", username).Get(&orgId); err != nil {
		return
	}
	// 如果为空，则从user的第一个部门默认模板中获取，并写入lnkuser
	if len(lnks) == 0 {
		if orgId == 0 {
			return
		} else {
			if err = common.DB.SQL("select t2.* from org_lnk t1 left join lnk t2 on t1.lnk_id=t2.id where t1.org_id = ?", orgId).Find(&lnks); err != nil {
				return
			}

			userLnks := make([]*UserLnk, 0)
			for _, lnk := range lnks {
				userLnks = append(userLnks, &UserLnk{Username: username, LnkId: lnk.Id})
			}

			if _, err = common.DB.Insert(&userLnks); err != nil {
				return
			}
		}
	}

	return
}

// 更新用户快捷操作排序
func updateUserLnkOrder(username string, lnkIds []int64) error {

	_, err := common.DB.Transaction(func(session *xorm.Session) (interface{}, error) {
		// 删除原有排序
		if _, err := session.Exec("DELETE FROM user_lnk WHERE username = ? and lnk_id !=4", username); err != nil {
			return err, nil
		}

		// 按新顺序插入
		newLnks := make([]*UserLnk, 0)
		for _, lnkId := range lnkIds {
			userLnk := &UserLnk{
				Username: username,
				LnkId:    lnkId,
			}
			newLnks = append(newLnks, userLnk)
		}
		if _, err := session.Insert(newLnks); err != nil {
			return err, nil
		}
		return nil, nil
	})
	return err
}

func (x *Lnk) listNew(c *gin.Context) error {
	var err error
	if x.PageNum < 0 {
		x.PageNum = 1
	}
	if x.PageSize < 0 {
		x.PageSize = 10
	}
	offset := (x.PageNum - 1) * x.PageSize

	cond := builder.NewCond()
	if x.OrgId != 0 {
		cond = cond.And(builder.Eq{"t1.org_id": x.OrgId})
	}
	whereClause := ""
	args := make([]interface{}, 0)
	_sql := ""
	if cond.IsValid() {
		_sql, args, err = builder.ToSQL(cond)
		if err != nil {
			return fmt.Errorf("%s Cond is invalid: %v", "Lnk", err)
		}
		whereClause = " where " + _sql
	}

	pageSql := ""
	if x.PageNum > 0 && x.PageSize > 0 {
		_, err = db.SQL("select count(1) from org_lnk t1 left join lnk t2 on t1.lnk_id = t2.id"+whereClause, args...).Get(&x.Count)
		if err != nil {
			return fmt.Errorf("Count %s failed: %v", "Lnk", err)
		}

		pageSql = " limit ? offset ?"
		args = append(args, x.PageSize, offset)
	}
	err = db.SQL("select t2.* from org_lnk t1 left join lnk t2 on t1.lnk_id = t2.id"+whereClause+" order by t2.id desc"+pageSql, args...).Find(&x.List)
	if err != nil {
		return fmt.Errorf("Get all %s failed: %v", "Lnk", err)
	}

	return nil
}
