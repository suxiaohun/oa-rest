// Package mock 此模块用于模拟cti流程
package mock

import (
	"fmt"
	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
	"net/http"
	"oa-rest/common"
	"oa-rest/config"
	"oa-rest/cti"
	"oa-rest/models/cc"
	"oa-rest/ws"
	"time"
)

type reqParam struct {
	Timer1  int64  `json:"timer1"`
	Timer2  int64  `json:"timer2"`
	Timer3  int64  `json:"timer3"`
	FileUrl string `json:"fileUrl"`
	Number  string `json:"number"`
	AgentID string `json:"-"`
	CallID  string `json:"-"`
}

// CtiHandler 前端调用后，1s振铃、3s接听、1min挂断
func CtiHandler(c *gin.Context) {
	var req reqParam
	var res common.Response

	if err := c.ShouldBindJSON(&req); err != nil {
		res.Format(c, err.Error())
		return
	}

	agentID := c.GetString("agentID")
	if agentID == "" {
		// 通常来说，中间件已经确保了 username 存在
		res.Format(c, "无法获取agentID")
		return
	}
	req.AgentID = agentID
	callId := common.NewUUID()
	req.CallID = callId

	// 1.ringing
	go mockRinging(req)
	// 2.answer
	go mockAnswer(req)
	// 3.ws push todo 后边需要换成流式读取，使用实时录音流
	go transcribeAudioInChunks(req.FileUrl, callId, agentID)
	// 4.hangup
	go mockHangup(req)

	c.JSON(http.StatusOK, gin.H{"message": "已经开始模拟正常通话"})
}

func mockRinging(req reqParam) {
	time.Sleep(time.Duration(req.Timer1) * time.Second)
	msg1 := `{
    "type": "ringing",
    "data": {
        "phone_num": ` + req.Number + `,
        "phone_addr": "北京",
        "customer_name": "成龙",
        "total_count": "6",
        "last_call_time": "2025-06-29 12:00:00",
        "callId": "` + req.CallID + `"
    }
}`
	err := ws.SendToAgent(req.AgentID, msg1)
	if err != nil {
		log.Error(err)
		return
	}
	// 振铃完就要生成通话记录

	_record := &cc.CallRecord{
		Uid:           req.CallID,
		FromNumber:    req.Number,
		ToNumber:      "400-6666-8888",
		CallDirection: "In",
		Agent:         req.AgentID,
		AgentName:     "张三",
	}
	_ = _record.AutoGenerate()
}

func mockAnswer(req reqParam) {
	time.Sleep(time.Duration(req.Timer2) * time.Second)
	msg2 := `{
    "type": "calling",
    "data": {
        "phone_num": ` + req.Number + `,
        "phone_addr": "北京",
        "customer_name": "成龙",
        "total_count": "6",
        "last_call_time": "2025-06-29 12:00:00",
        "callId": "` + req.CallID + `",
        "remarks": [
            "武打明星",
            "没耐心"
        ]
    }
}`
	err := ws.SendToAgent(req.AgentID, msg2)
	if err != nil {
		log.Error(err)
		return
	}
	record := &cc.CallRecord{Uid: req.CallID}
	record.StartTime = time.Now().Format("2006-01-02 15:04:05")
	_ = record.Update("calling")
}

func mockHangup(req reqParam) {
	time.Sleep(time.Duration(req.Timer3) * time.Second)
	msg3 := `{
    "type": "hangup"
}`
	err := ws.SendToAgent(req.AgentID, msg3)
	if err != nil {
		log.Error(err)
		return
	}
	layout := "2006-01-02 15:04:05"
	// 挂断后，要更新通话记录的结束时间、时长
	record := &cc.CallRecord{Uid: req.CallID}
	record.EndTime = time.Now().Format("2006-01-02 15:04:05")
	record.Duration, _ = common.GetDuration(record.StartTime, record.EndTime, layout)
	_ = record.Update("hangup")
}

// transcribeAudioInChunks 协程函数
func transcribeAudioInChunks(audioURL, callID, agentID string) {
	log.Println("Starting chunked audio transcription...")

	audioData, err := common.MinioClient.DownloadFileBytes(audioURL)
	if err != nil {
		log.Errorf("下载文件[%s]失败: %v", audioURL, err)
		return
	}

	fileSize := len(audioData)
	log.Infof("Audio file downloaded, size: %d bytes\n", fileSize)

	// 2. 循环处理
	const interval = 10 // 设定10s一次
	processedUpTo := 0  // 已经处理到的文件位置
	// 设定一个基准比特率
	const bitrate = 192 // 单位：kbps
	// 计算每秒的字节数
	const bytesPerSecond = bitrate * 1024 / 8
	const chunkSize = bytesPerSecond * interval

	for {
		// 结束循环条件：如果所有数据都已处理
		if processedUpTo >= fileSize {
			log.Warning("All audio data processed. Exiting goroutine.")
			break
		}
		time.Sleep(interval * time.Second) // 每隔 10 秒执行一次

		log.Warn(time.Now().Format("2006-01-02 15:04:05"))
		// 确定当前块的结束位置
		endIndex := processedUpTo + chunkSize
		if endIndex > fileSize {
			endIndex = fileSize
		}

		// 截取文件片段
		//chunk := audioData[processedUpTo:endIndex]
		// 目前先用这个方式，每次都从0开始，直到读取完整文件
		chunk := audioData[:endIndex]

		log.Printf("Processing audio chunk from %d to %d bytes (length: %d)\n", processedUpTo, endIndex, len(chunk))
		processedUpTo = endIndex

		// 3. 上传文件片段到 S3
		chunkURL, err := common.MinioClient.UploadBytesFromMemory(callID+".mp3", chunk, "audio/mpeg")
		if err != nil {
			log.Errorf("Failed to upload audio chunk: %v\n", err)
			continue
		}
		log.Printf("Audio chunk uploaded, URL: %s\n", chunkURL)

		// 4.1 调用远程服务两次，一次是获取关键词和结果
		responseSearch, err := cti.FetchDataByFileUrl[cti.SearchResponse](":30003/query", chunkURL)

		if err != nil {
			log.Errorf("Failed to call remote service: %v\n", err)
			responseSearch = fakeSearch
		}
		_ = ws.SendToAgent(agentID, responseSearch)
		log.Printf("Remote search service response: %s\n", responseSearch)
		// 4.2 调用远程服务两次，一次是情绪结果
		responseEmo, err := cti.FetchDataByFileUrl[cti.EmoResponse](":30008/analyze", chunkURL)
		if err != nil {
			log.Errorf("Failed to call remote service: %v\n", err)
			responseEmo = fakeEmo
		}
		_ = ws.SendToAgent(agentID, responseEmo)
		log.Printf("Remote emo service response: %s\n", responseEmo)

		// 5.需要将结果通过ws推送给对应客服

	}
}

type summaryParam struct {
	CallID string `json:"callID"`
}

// SummarizeHandler 这是AI智能总结的调用接口
func SummarizeHandler(c *gin.Context) {
	var req summaryParam
	var res common.Response
	if err := c.ShouldBindJSON(&req); err != nil {
		res.Format(c, err.Error())
		return
	}
	fileUrl := fmt.Sprintf("http://%s/%s/%s.mp3", config.MinioEndpoint, config.MinioBucket, req.CallID)

	response, err := cti.FetchDataByFileUrl[cti.SummarizeResponse](":30008/analyze", fileUrl)
	if err != nil {
		log.Errorf("Failed to call remote service: %v\n", err)
		response = fakeSummary
	}
	res.Data = map[string]interface{}{
		"content": response,
		"tags":    []string{"policy_consult", "social_insurance"},
	}
	res.Format(c)
}
