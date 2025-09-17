package main

import (
	log "github.com/sirupsen/logrus"
	"oa-rest/common"
	"oa-rest/config"
	"oa-rest/models/cc"
	"xorm.io/xorm"
)

func main() {
	config.InitEnv()
	db, err := common.ConnectDb()
	if err != nil {
		println(err)
	}
	defer db.Close()
	_, err = db.Exec("drop table if exists call_record ")
	if err != nil {
		log.Fatal(err)
	}

	err = db.Sync2(
		new(cc.CallRecord),
	)
	if err != nil {
		log.Fatal(err)
	}
	//initCallRecords(db)
}

func initCallRecords(db *xorm.Engine) {
	_, err := db.Insert(&cc.CallRecord{
		Uid:           common.NewUUID(),
		FromNumber:    "15910311825",
		ToNumber:      "400-6666666",
		CallDirection: "In",
		StartTime:     "2025-08-29 13:43:15",
		EndTime:       "2025-08-29 13:45:44",
		Duration:      "2min29s",
		Content:       "我想咨询下公积金提取的问题",
		Keywords:      []string{"公积金", "社保"},
		Summary:       []string{"提取公积金可以通过支付宝、微信等方式进行，常见的提取原因包括购房、租房、离职等。\n提取方式\n线上提取：用户可以通过支付宝、微信公众号或公积金APP等方式进行提取。选择提取原因后，提交相关材料，审核通过后资金会直接到账。 \n2\n线下提取：部分城市支持在公积金管理中心的柜台进行提取，需携带相关材料。\n\n\n2 Sources\n常见提取原因及所需材料\n购房提取：\n条件：购房后一年内，公积金连续缴存满3个月。\n材料：购房合同、房产证、首付款发票、身份证、银行卡。\n额度：可提取金额不超过房款总额，首套房可提取账户余额的90%。 \n2\n\n\n2 Sources\n租房提取：\n条件：本地无自有住房，公积金连续缴存满3个月。\n材料：身份证、租房合同或备案证明。\n额度：一般为月缴存额的50%-80%（如上海最高3000元/月）。 \n2\n\n\n2 Sources\n离职提取：\n条件：与单位解除劳动关系，账户封存满6个月未再就业。\n材料：离职证明（部分城市可免交）。 \n2\n\n\n2 Sources\n其他原因：如重大疾病、退休等，具体政策需结合不同城市的规定。 \n2\n\n\n2 Sources\n操作步骤\n登录公积金管理系统：通过官方网站或APP登录，选择提取事项，录入提取信息。\n提交申请：根据系统提示上传所需材料，等待审核。\n资金到账：审核通过后，资金会自动转入指定账户。 \n2\n\n通过以上步骤，您可以顺利提取公积金，建议在提取前了解当地的具体政策和要求，以确保顺利完成提取。\n\n\n2 Sources\n"},
		Emotion:       "angry",
		EmotionScore:  0.68,
		Agent:         "admin",
		AgentName:     "超级管理员",
		TotalCount:    2,
	})
	if err != nil {
		log.Fatal(err)
	}
}
