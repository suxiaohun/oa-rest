package main

import (
	"oa-rest/common"
	"oa-rest/config"
	"oa-rest/models/task"

	log "github.com/sirupsen/logrus"
)

func main() {
	config.InitEnv()
	db, err := common.ConnectDb()
	if err != nil {
		println(err)
	}
	defer db.Close()
	_, err = db.Exec("drop table if exists task")
	_, err = db.Exec("drop table if exists task_node")
	_, err = db.Exec("drop table if exists task_node_item")
	_, err = db.Exec("drop table if exists task_attachments")
	_, err = db.Exec("drop table if exists task_template")
	_, err = db.Exec("drop table if exists task_template_node")
	_, err = db.Exec("drop table if exists task_template_node_item")
	if err != nil {
		log.Fatal(err)
	}

	err = db.Sync2(
		new(task.Task),
		new(task.TaskNode),
		new(task.TaskNodeItem),
		new(task.TaskTemplate),
		new(task.TaskTemplateNode),
		new(task.TaskTemplateNodeItem),
		new(task.TaskAttachments),
	)
	if err != nil {
		log.Fatal(err)
	}
}
