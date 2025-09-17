package main

import (
	log "github.com/sirupsen/logrus"
	"oa-rest/common"
	"oa-rest/config"
	"oa-rest/models/user"
	"strings"
	"xorm.io/xorm"
)

func main() {
	config.InitEnv()
	db, err := common.ConnectDb()
	if err != nil {
		println(err)
	}

	defer db.Close()
	_, err = db.Exec("drop table if exists us_user ")
	if err != nil {
		log.Fatal(err)
	}

	db.Sync2(
		new(user.UsUser),
		new(user.UsRole),
		new(user.UsUserRole),
		new(user.UsMenu),
		new(user.UsRoleMenu),
		new(user.UsUserMenu),
		new(user.UsMenuAction),
		new(user.UsOrganization),
		new(user.UsUserOrganization),
	)

	initDB(db)

}

func initDB(db *xorm.Engine) {
	_, err := db.Insert(
		&user.UsUser{
			UserName: "huizhang",
			RealName: "会长",
			Password: strings.ToUpper(common.EncodeMD5("123456")),
			Status:   1,
			UserRole: 1, // 1=会长
		},
		&user.UsUser{
			UserName: "mishu",
			RealName: "秘书",
			Password: strings.ToUpper(common.EncodeMD5("123456")),
			Status:   1,
			UserRole: 2, // 2=秘书
		},
		&user.UsUser{
			UserName: "yuangong",
			RealName: "员工",
			Password: strings.ToUpper(common.EncodeMD5("123456")),
			Status:   1,
			UserRole: 3, // 3=部门员工
		},
	)
	if err != nil {
		log.Fatal(err)
		return
	}
}
