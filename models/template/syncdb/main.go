package main

import (
	"oa-rest/common"
	"oa-rest/config"
	"oa-rest/models/template"

	log "github.com/sirupsen/logrus"
	"xorm.io/xorm"
)

func main() {
	config.InitEnv()
	db, err := common.ConnectDb()
	if err != nil {
		println(err)
	}
	defer db.Close()
	_, err = db.Exec("drop table if exists template ")
	if err != nil {
		log.Fatal(err)
	}

	err = db.Sync2(
		new(template.Template),
	)
	if err != nil {
		log.Fatal(err)
	}
	initDB(db)
}

func initDB(db *xorm.Engine) {
	_, err := db.Insert(&template.Template{
		DocType:     "模板1",
		Content:     "这是模板1的内容",
		Description: "这是模板1的描述",
	}, &template.Template{
		DocType:     "模板2",
		Content:     "这是模板2的内容",
		Description: "这是模板2的描述",
	})
	if err != nil {
		log.Fatal(err)
	}
}
