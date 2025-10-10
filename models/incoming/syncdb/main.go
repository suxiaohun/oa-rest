package main

import (
	log "github.com/sirupsen/logrus"
	"oa-rest/common"
	"oa-rest/config"
	"oa-rest/models/incoming"
)

func main() {
	config.InitEnv()
	db, err := common.ConnectDb()
	if err != nil {
		println(err)
	}
	defer db.Close()
	_, err = db.Exec("drop table if exists incoming_document")
	if err != nil {
		log.Fatal(err)
	}

	err = db.Sync2(
		new(incoming.IncomingDocument),
	)
	if err != nil {
		log.Fatal(err)
	}
}
