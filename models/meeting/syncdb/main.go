package main

import (
	"github.com/sirupsen/logrus"
	"oa-rest/common"
	"oa-rest/config"
	"oa-rest/models/meeting"
)

func main() {
	config.InitEnv()
	db, err := common.ConnectDb()
	if err != nil {
		logrus.Fatal(err)
	}
	defer db.Close()
	_, err = db.Exec("drop table if exists meeting")
	_, err = db.Exec("drop table if exists meeting_attachment")
	if err != nil {
		logrus.Fatal(err)
	}

	err = db.Sync2(
		new(meeting.Meeting),
		new(meeting.MeetingAttachment),
	)
	if err != nil {
		logrus.Fatal(err)
	}
}
