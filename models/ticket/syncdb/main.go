package main

import (
	log "github.com/sirupsen/logrus"
	"oa-rest/common"
	"oa-rest/config"
	"oa-rest/models/ticket"
	"xorm.io/xorm"
)

func main() {
	config.InitEnv()
	db, err := common.ConnectDb()
	if err != nil {
		println(err)
	}
	defer db.Close()
	_, err = db.Exec("drop table if exists ticket ")
	if err != nil {
		log.Fatal(err)
	}

	err = db.Sync2(
		new(ticket.Ticket),
	)
	if err != nil {
		log.Fatal(err)
	}
	initTickets(db)
}

func initTickets(db *xorm.Engine) {
	_, err := db.Insert(&ticket.Ticket{
		Title:         "咨询公积金",
		Tags:          []string{"社保", "公积金"},
		Content:       "客户询问社保断缴后，怎么补缴？",
		CcId:          2,
		No:            "TK20250903012",
		Priority:      2,
		Type:          "咨询",
		DueTime:       "2025-09-15 18:00:00",
		Status:        "pending",
		CustomerPhone: "13800138000",
		CustomerName:  "测试客户",
		CustomerTags:  []string{"VIP"},
	})
	if err != nil {
		log.Fatal(err)
	}
}
