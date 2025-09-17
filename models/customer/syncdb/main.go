package main

import (
	"oa-rest/common"
	"oa-rest/config"
	"oa-rest/models/customer"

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
	_, err = db.Exec("drop table if exists customer ")
	if err != nil {
		log.Fatal(err)
	}

	err = db.Sync2(
		new(customer.Customer),
	)
	if err != nil {
		log.Fatal(err)
	}
	initDB(db)
}

func initDB(db *xorm.Engine) {
	_, err := db.Insert(&customer.Customer{
		Name:   "李先生",
		Number: "15910311825",
		Tags:   []string{"易怒", "没耐心"},
	}, &customer.Customer{
		Name:   "王女士",
		Number: "13866666666",
		Tags:   []string{"老人", "听不清"},
	})
	if err != nil {
		log.Fatal(err)
	}
}
