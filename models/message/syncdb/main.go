package main

import (
	"oa-rest/common"
	"oa-rest/config"
	"oa-rest/models/message"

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
	_, err = db.Exec("drop table if exists message ")
	if err != nil {
		log.Fatal(err)
	}

	err = db.Sync2(
		new(message.Message),
	)
	if err != nil {
		log.Fatal(err)
	}
	initDB(db)
}

func initDB(db *xorm.Engine) {
	_, err := db.Insert(&message.Message{
		Content:  "您有一个新的文件分享:项目报告.docx",
		FileName: "项目报告.docx",
		FileUrl:  "https://example.com/项目报告.docx",
		Receiver: "zhangsan",
		Status:   0,
		Type:     1,
		RefId:    "word1",
		Priority: "中",
	}, &message.Message{
		Content:  "您有一个新的文件分享:项目报告.docx",
		FileName: "请假申请.txt",
		Receiver: "wangwu",
		Status:   0,
		Type:     1,
		RefId:    "text2",
		Priority: "低",
	})
	if err != nil {
		log.Fatal(err)
	}
}
