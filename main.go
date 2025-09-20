package main

import (
	"fmt"
	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
	"oa-rest/common"
	"oa-rest/config"
	"oa-rest/middleware"
	"oa-rest/models/dashboard"
	"oa-rest/models/docqa"
	"oa-rest/models/lnk"
	"oa-rest/models/local"
	"oa-rest/models/meeting"
	"oa-rest/models/message"
	"oa-rest/models/minio"
	"oa-rest/models/sharefile"
	"oa-rest/models/task"
	"oa-rest/models/user"
	"oa-rest/ws"
	"os"
	"time"
)

func main() {
	// 现在所有时间操作都使用设置的时区
	fmt.Println("当前时间:", time.Now())
	fmt.Println("本地时区:", time.Local)
	initTimeZone()
	config.InitEnv()
	db, err := common.ConnectDb()
	if err != nil {
		panic("初始化iot数据库失败：" + err.Error())
	}
	common.InitAIClient()
	common.InitMinioClient()

	// 启动websocket服务
	go ws.Start()

	r := gin.New()
	r.Use(middleware.RequestId())
	r.Use(middleware.OpLog())
	r.Use(middleware.Cors()) // 跨域请求
	r.Use(gin.Recovery())

	apiV1 := r.Group("/api")
	// 不需要鉴权的写在这里

	// MinIO文件管理服务（公开接口，不需要JWT）
	minioService := minio.NewMinioService()
	minioService.RegisterRoutes(apiV1)

	if config.JwtEnabled {
		log.Println(11111)
		apiV1.Use(middleware.JWT()) // token 验证
	}
	// 需要鉴权的写在这里
	//ccImp := cc.NewCc(db)
	//ccImp.InitApi(apiV1)

	userImp := user.NewUser(db)
	userImp.InitApi(apiV1)

	// task
	taskTemplateDao := task.NewTaskTemplateDAO(db)
	taskTemplateService := task.NewTaskTemplateService(taskTemplateDao)
	taskTemplateService.RegisterRoutes(apiV1)

	// message
	messageDao := message.NewMessageDAO(db)
	messageService := message.NewMessageService(messageDao)
	messageService.RegisterRoutes(apiV1)
	// 注册机器人文档相关路由
	messageService.RegisterRobotDocsRoutes(apiV1)

	log.Println("============1================")
	//cti.QuerySearch()
	//cti.Audio2textByUrl()
	//testMinio()
	log.Println("============2================")

	// 本地查询服务
	apiV1.POST("/local/query", local.LocalQueryHandler)
	apiV1.POST("/local/queryForm", local.LocalQueryFormHandler)

	// 文档问答服务
	apiV1.POST("/docqa/selectAndAsk", docqa.SelectAndAskHandler)
	apiV1.POST("/docqa/ask", docqa.AskHandler)
	apiV1.POST("/docqa/selectAndAskForm", docqa.SelectAndAskFormHandler)
	apiV1.POST("/docqa/askForm", docqa.AskFormHandler)

	// 任务路由注册
	task.RegisterRoutes(apiV1)
	dashboard.RegisterRoutes(apiV1)
	meeting.RegisterRoutes(apiV1)
	lnk.RegisterRoutes(apiV1)
	user.RegisterRoutes(apiV1)

	apiV1.POST("/share/file", sharefile.ShareFileHandler)

	err = r.Run(":8080")
	if err != nil {
		panic("gin启动失败：" + err.Error())
	}
}

// 初始化时区配置
func initTimeZone() {
	// 从环境变量获取时区，默认为上海
	tz := os.Getenv("TZ")
	if tz == "" {
		tz = "Asia/Shanghai"
	}

	loc, err := time.LoadLocation(tz)
	if err != nil {
		fmt.Printf("警告: 无法加载时区 %s, 使用 UTC+8\n", tz)
		loc = time.FixedZone("CST", 8*60*60)
	}

	time.Local = loc
	fmt.Printf("时区设置为: %s\n", tz)
}
