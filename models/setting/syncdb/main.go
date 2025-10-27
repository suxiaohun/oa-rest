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
	_, err = db.Exec("drop table if exists setting_org")
	if err != nil {
		logrus.Fatal(err)
	}

	err = db.Sync2(
		new(setting.SettingUser),
		new(setting.SettingComment),
		new(setting.SettingOrg),
	)
	if err != nil {
		logrus.Fatal(err)
	}
	initUser(db)
	initOrgDir(db)
	//initComment(db)
}

func initUser(db *xorm.Engine) {
	users := []*setting.SettingUser{
		{UserName: "007", RealName: "孙鹏然", Type: 1, TypeName: "制文"},
		{UserName: "007", RealName: "孙鹏然", Type: 2, TypeName: "发文"},
		{UserName: "007", RealName: "孙鹏然", Type: 3, TypeName: "收文"},
		{UserName: "008", RealName: "李叶子(oa管理员）", Type: 4, TypeName: "印章管理人"},
	}
	_, err := db.Insert(users)
	if err != nil {
		log.Fatal(err)
	}
}
func initOrgDir(db *xorm.Engine) {
	users := []*setting.SettingOrg{
		{UserName: "005", RealName: "董晓燕", OrgId: 4},
		{UserName: "010", RealName: "孙士磊（部门主任）", OrgId: 5},
		{UserName: "012", RealName: "相  彬 （部门主任）", OrgId: 6},
		{UserName: "016", RealName: "徐晓辉（部门主任）", OrgId: 7},
		{UserName: "020", RealName: "袁庆霞（部门主任）", OrgId: 8},
		{UserName: "023", RealName: "朱睿（部门主任）", OrgId: 9},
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
