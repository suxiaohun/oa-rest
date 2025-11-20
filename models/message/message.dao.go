package message

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"xorm.io/builder"
)

func (x *Message) listFile(c *gin.Context) error {
	var err error
	if x.PageNum < 0 {
		x.PageNum = 1
	}
	if x.PageSize < 0 {
		x.PageSize = 10
	}
	offset := (x.PageNum - 1) * x.PageSize

	cond := builder.NewCond()
	if x.Receiver != "" {
		cond = cond.And(builder.Eq{"receiver": x.Receiver})
	}

	if x.RefName != "" {
		cond = cond.And(builder.Like{"ref_name", x.RefName})
	}

	if x.CreateTime != "" {
		cond = cond.And(builder.Like{"create_time", x.CreateTime})
	}

	cond = cond.And(builder.Eq{"type": 2})

	if x.Sender != "" {
		cond = cond.And(builder.Eq{"sender": x.Sender})
	}
	whereClause := ""
	args := make([]interface{}, 0)
	_sql := ""
	if cond.IsValid() {
		_sql, args, err = builder.ToSQL(cond)
		if err != nil {
			return fmt.Errorf("%s Cond is invalid: %v", "Message", err)
		}
		whereClause = " where " + _sql
	}

	_, err = db.SQL("select count(1) from message"+whereClause, args...).Get(&x.Count)
	if err != nil {
		return fmt.Errorf("Count %s failed: %v", "Message", err)
	}

	pageSql := ""
	if x.PageNum > 0 && x.PageSize > 0 {
		pageSql = " limit ? offset ?"
		args = append(args, x.PageSize, offset)
	}
	err = db.SQL("select * from message"+whereClause+" order by id desc"+pageSql, args...).Find(&x.List)
	if err != nil {
		return fmt.Errorf("Get all %s failed: %v", "Message", err)
	}

	return nil
}
