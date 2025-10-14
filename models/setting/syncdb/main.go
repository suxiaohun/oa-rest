package main

import (
	"github.com/sirupsen/logrus"
	"log"
	"oa-rest/common"
	"oa-rest/config"
	"oa-rest/models/setting"
	"xorm.io/xorm"
)

func main() {
	config.InitEnv()
	db, err := common.ConnectDb()
	if err != nil {
		logrus.Fatal(err)
	}
	defer db.Close()
	_, err = db.Exec("drop table if exists setting_user")
	_, err = db.Exec("drop table if exists setting_comment")
	if err != nil {
		logrus.Fatal(err)
	}

	err = db.Sync2(
		new(setting.SettingUser),
		new(setting.SettingComment),
	)
	if err != nil {
		logrus.Fatal(err)
	}
	initUser(db)
	initComment(db)
}

func initUser(db *xorm.Engine) {
	users := []*setting.SettingUser{
		{UserName: "007", RealName: "孙鹏然", Type: 1},
		{UserName: "007", RealName: "孙鹏然", Type: 2},
		{UserName: "007", RealName: "孙鹏然", Type: 3},
		{UserName: "008", RealName: "李叶子(oa管理员）", Type: 4},
	}
	_, err := db.Insert(users)
	if err != nil {
		log.Fatal(err)
	}
}

func initComment(db *xorm.Engine) {
	msgs := []*setting.SettingComment{
		{UserName: "003", RealName: "邢业久", Comment: "数据来源不明，请重新核实并标注来源。"},
		{UserName: "003", RealName: "邢业久", Comment: "该部分内容不符合XX规定，需删除/重写。"},
	}
	_, err := db.Insert(msgs)
	if err != nil {
		log.Fatal(err)
	}
}
