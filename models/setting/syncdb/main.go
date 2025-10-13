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
	if err != nil {
		logrus.Fatal(err)
	}

	err = db.Sync2(new(setting.SettingUser))
	if err != nil {
		logrus.Fatal(err)
	}
	initUser(db)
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
