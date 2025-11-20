package main

import (
	log "github.com/sirupsen/logrus"
	"oa-rest/common"
	"oa-rest/config"
)

func main() {
	config.InitEnv()
	common.InitMinioClient()
	// 删除所有已经存在的bucket
	//ctx := context.Background()
	//bucketList, err := common.MinioClient.Client.ListBuckets(ctx)
	//if err != nil {
	//	log.Fatal(err)
	//	return
	//}
	//for _, info := range bucketList {
	//	err := common.MinioClient.DeleteBucket(info.Name)
	//	if err != nil {
	//		log.Fatal(err)
	//		return
	//	}
	//}

	buckets := []string{
		//"meeting",     // 会议区
		//"sharefile",   // 共享区
		//"documents",   // 文档区
		//"culture",     // 文化园地
		//"incoming",    // 收文区（公文及附件）
		//"send",        // 发文区（发文及附件）
		//"process",     // 流程区（流程的附件）
		//"signature",   // 电子签章区
		//"history",     // 历史文档区
		"supervision", // 督办附件区
	}

	for _, bucket := range buckets {
		err := common.CreateBucket(bucket, true)
		if err != nil {
			log.Fatal(err)
			return
		}
		log.Infof("Create bucket: %s", bucket)
	}
}
