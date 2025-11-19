package nova

import (
	"github.com/gin-gonic/gin"
	"oa-rest/ai"
	"oa-rest/common"
)

type param struct {
	UserPrompt string `json:"userPrompt" binding:"required"`
}

// AI助手问答
func qaHandler(c *gin.Context) {
	var req param
	var res common.Response
	if err := c.ShouldBindJSON(&req); err != nil {
		res.Format(c, "参数绑定失败！")
		return
	}
	if req.UserPrompt == "" {
		res.Format(c, "userPrompt不能为空！")
		return
	}

	qa, err := ai.QA(req.UserPrompt, "")
	if err != nil {
		res.Format(c, err.Error())
		return
	}
	res.Data = qa

	res.Format(c)
}

type docParam struct {
	TemplateId int64
	UserPrompt string
}

// 公文生成
func genDocHandler(c *gin.Context) {
	var req docParam
	var res common.Response
	if err := c.ShouldBindJSON(&req); err != nil {
		res.Format(c, "参数绑定失败！")
		return
	}
	if req.UserPrompt == "" {
		res.Format(c, "userPrompt不能为空！")
		return
	}

	systemPrompt, ok := docMapPrompts[req.TemplateId]
	if !ok {
		res.Format(c, "不支持的公文类型！")
		return
	}

	qa, err := ai.QA(req.UserPrompt, systemPrompt)
	if err != nil {
		res.Format(c, err.Error())
		return
	}
	res.Data = qa

	res.Format(c)
}

// todo 知识库问答
// todo 单页问答（索引）

func RegisterRoutes(router *gin.RouterGroup) {
	group := router.Group("/ai")

	group.POST("/qa", qaHandler)
	group.POST("/genDoc", genDocHandler)
}
