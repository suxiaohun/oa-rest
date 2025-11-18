package meeting

import (
	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
	"oa-rest/common"
	"strings"
)

func newMeetingHandler(c *gin.Context) {
	var req Meeting
	var res common.Response
	if err := c.ShouldBindJSON(&req); err != nil {
		res.Format(c, err.Error())
		return
	}

	err := req.saveMeeting(c)
	if err != nil {
		res.Format(c, err.Error())
		return
	}
	res.Format(c)
}

func uploadMeetingAttachmentsHandler(c *gin.Context) {
	var req Meeting
	var res common.Response
	if err := c.ShouldBindJSON(&req); err != nil {
		res.Format(c, err.Error())
		return
	}
	if req.Id == 0 {
		res.Format(c, "ID不能为空！")
		return
	}
	if len(req.AttachmentList) == 0 {
		res.Format(c, "附件列表不能为空！")
		return
	}

	err := req.saveMeetingAttachments(c)
	if err != nil {
		res.Format(c, err.Error())
		return
	}
	res.Format(c)
}

func delMeetingAttachmentHandler(c *gin.Context) {
	var req Meeting
	var res common.Response
	if err := c.ShouldBindJSON(&req); err != nil {
		res.Format(c, err.Error())
		return
	}
	if req.Id == 0 {
		res.Format(c, "ID不能为空！")
		return
	}
	if len(req.AttachmentList) == 0 {
		res.Format(c, "附件列表不能为空！")
		return
	}

	err := req.delMeetingAttachment(c)
	if err != nil {
		res.Format(c, err.Error())
		return
	}
	res.Format(c)
}

// 获取当前登录人相关的meeting列表
func meetingListHandler(c *gin.Context) {
	var res common.Response
	meetings, err := getMeetingList(c)
	if err != nil {
		res.Format(c, err.Error())
		return
	}
	res.Data = meetings
	res.Format(c)
}

// 获取当前登录人相关的待处理会议列表(status=1)
func pendingMeetingListHandler(c *gin.Context) {
	var res common.Response
	meetings, err := getPendingMeetingList(c)
	if err != nil {
		res.Format(c, err.Error())
		return
	}
	res.Data = meetings
	res.Format(c)
}

type GenerateMinutesRequest struct {
	MeetingID int64  `json:"meetingId" form:"meetingId"`
	AudioURL  string `json:"audioUrl" form:"audioUrl"`
}

func generateTextAndMinutesHandler(c *gin.Context) {
	var req GenerateMinutesRequest
	var res common.Response

	// 绑定请求数据
	if err := c.ShouldBind(&req); err != nil {
		res.Format(c, "请求参数错误: "+err.Error())
		return
	}
	if req.MeetingID == 0 {
		res.Format(c, "会议ID不能为空")
		return
	}
	err := req.generateTextAndMinutes()
	if err != nil {
		res.Format(c, err.Error())
		return
	}

	// 返回结果
	res.Format(c)
}

func uploadAudioHandler(c *gin.Context) {
	var res common.Response

	meetingId, err := common.GetInt64(c.PostForm("meetingId"))
	if err != nil {
		res.Format(c, "meetingId不能为空")
		return
	}

	// 获取上传的文件
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		res.Format(c, err.Error())
		return
	}
	defer file.Close()

	// 读取文件内容
	buffer := make([]byte, header.Size)
	_, err = file.Read(buffer)
	if err != nil {
		res.Format(c, err.Error())
		return
	}

	// 生成文件名（使用原文件名或自定义文件名）
	customFileName := c.PostForm("fileName")
	fileName := customFileName
	if fileName == "" {
		fileName = header.Filename
	}

	// 可以指定路径前缀
	prefix := c.PostForm("prefix")
	if prefix != "" {
		// 确保prefix以/结尾
		if !strings.HasSuffix(prefix, "/") {
			prefix += "/"
		}
		fileName = prefix + fileName
	}

	// 对于音频文件，需要先保存到临时文件再上传
	_, err = common.UploadMeeting(fileName, buffer, "audio/mpeg")
	if err != nil {
		res.Format(c, err.Error())
		return
	}
	audioUrl := common.GenerateURL("meeting", fileName)

	// 同时还要更新meeting状态，防止重复刷新
	_, err = common.DB.Exec("update meeting set status=2,audio_url=? where id=?", audioUrl, meetingId)
	if err != nil {
		res.Format(c, err.Error())
		return
	}

	// 上传成功后，使用goroutine去生成会议纪要
	req := &GenerateMinutesRequest{
		MeetingID: meetingId,
		AudioURL:  audioUrl,
	}

	go func() {
		err := req.generateTextAndMinutes()
		if err != nil {
			log.Error("生成会议纪要失败：" + err.Error())
		}
	}()

	res.Format(c)
}

func (x *meeting) deleteMeetingHandler(c *gin.Context) {
	var res common.Response
	var obj Meeting
	if err := c.ShouldBindJSON(&obj); err != nil {
		res.Format(c, err.Error())
		return
	}
	if obj.Id == 0 {
		res.Format(c, "ID is required")
		return
	}

	if err := obj.deleteNew(c); err != nil {
		res.Format(c, err.Error())
		return
	}

	res.Format(c)
}

func RegisterRoutes(group *gin.RouterGroup) {
	// 新建会议
	group.POST("/meeting/newMeeting", newMeetingHandler)
	// 我相关的会议
	group.GET("/meeting/list", meetingListHandler)
	// 未开的会议（机器人用）
	group.GET("/meeting/pending", pendingMeetingListHandler)

	// 上传录音
	group.POST("/meeting/uploadAudio", uploadAudioHandler)
	// 生成会议记录和会议纪要
	group.POST("/meeting/generateTextAndMinutes", generateTextAndMinutesHandler)

	// 上传附件（支持多个）
	group.POST("/meeting/uploadMeetingAttachments", uploadMeetingAttachmentsHandler)
	// 删除附件（单个）
	group.POST("/meeting/delMeetingAttachment", delMeetingAttachmentHandler)

}
