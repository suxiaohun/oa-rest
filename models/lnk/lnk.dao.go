package lnk

import (
	"oa-rest/common"
)

func queryUserLnk(username string) (lnks []*Lnk, err error) {
	if err = common.DB.SQL("select t2.* from user_lnk t1 left join lnk t2 on t1.lnk_id=t2.id where t1.username = ?", username).Find(&lnks); err != nil {
		return
	}

	// 如果为空，则从user的第一个部门默认模板中获取，并写入lnkuser
	if len(lnks) == 0 {
		var orgId int64
		if _, err = common.DB.SQL("select org_id from us_user_organization where user_id = ? limit 1", username).Get(&orgId); err != nil {
			return
		}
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
