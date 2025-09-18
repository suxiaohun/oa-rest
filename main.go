package main

import (
	"fmt"
	"oa-rest/common"
	"oa-rest/config"
	"oa-rest/middleware"
	"oa-rest/models/cc"
	"oa-rest/models/customer"
	"oa-rest/models/docqa"
	"oa-rest/models/local"
	"oa-rest/models/message"
	"oa-rest/models/mock"
	"oa-rest/models/template"
	"oa-rest/models/ticket"
	"oa-rest/models/user"
	"oa-rest/ws"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
)

func main() {
	// 现在所有时间操作都使用设置的时区
	fmt.Println("当前时间:", time.Now())
	fmt.Println("本地时区:", time.Local)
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
	// TODO ...
	if config.JwtEnabled {
		log.Println(11111)
		apiV1.Use(middleware.JWT()) // token 验证
	}
	// 需要鉴权的写在这里
	//ccImp := cc.NewCc(db)
	//ccImp.InitApi(apiV1)

	// 通话记录
	callRecordDAO := cc.NewCallRecordDAO(db)
	callRecordService := cc.NewCallRecordService(callRecordDAO)
	callRecordService.RegisterRoutes(apiV1)
	apiV1.GET("/cc/getHistoryRecords", cc.GetHistoryRecordsHandler)

	// customer
	customerDao := customer.NewCustomerDAO(db)
	customerService := customer.NewCustomerService(customerDao)
	customerService.RegisterRoutes(apiV1)

	userImp := user.NewUser(db)
	userImp.InitApi(apiV1)

	// ticket
	ticketDao := ticket.NewTicketDAO(db)
	ticketService := ticket.NewTicketService(ticketDao)
	ticketService.RegisterRoutes(apiV1)

	// template
	templateDao := template.NewTemplateDAO(db)
	templateService := template.NewTemplateService(templateDao)
	templateService.RegisterRoutes(apiV1)

	// message
	messageDao := message.NewMessageDAO(db)
	messageService := message.NewMessageService(messageDao)
	messageService.RegisterRoutes(apiV1)

	// 重要消息合并接口（自定义，非生成）
	messageMergeService := message.NewMessageMergeService(messageDao)
	apiV1.GET("/message/important", messageMergeService.GetImportantList)

	apiV1.POST("/ticket/addTicketNew", ticket.AddTicketNewHandler)
	apiV1.POST("/ticket/updTicketNew", ticket.UpdTicketNewHandler)

	log.Println("============1================")
	//cti.QuerySearch()
	//cti.Audio2textByUrl()
	//testMinio()
	log.Println("============2================")

	// mock
	apiV1.POST("/mock/cti", mock.CtiHandler)
	apiV1.POST("/mock/summarize", mock.SummarizeHandler)

	// 本地查询服务
	apiV1.POST("/local/query", local.LocalQueryHandler)
	apiV1.POST("/local/queryForm", local.LocalQueryFormHandler)

	// 文档问答服务
	apiV1.POST("/docqa/selectAndAsk", docqa.SelectAndAskHandler)
	apiV1.POST("/docqa/ask", docqa.AskHandler)
	apiV1.POST("/docqa/selectAndAskForm", docqa.SelectAndAskFormHandler)
	apiV1.POST("/docqa/askForm", docqa.AskFormHandler)

	err = r.Run()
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
