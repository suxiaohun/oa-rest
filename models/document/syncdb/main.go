package main

import (
	log "github.com/sirupsen/logrus"
	"oa-rest/common"
	"oa-rest/config"
	"oa-rest/models/document"
)

func main() {
	config.InitEnv()
	db, err := common.ConnectDb()
	if err != nil {
		println(err)
	}
	defer db.Close()
	_, err = db.Exec("drop table if exists file_info")
	if err != nil {
		log.Fatal(err)
	}

	err = db.Sync2(
		new(document.FileInfo),
	)
	if err != nil {
		log.Fatal(err)
	}
}
