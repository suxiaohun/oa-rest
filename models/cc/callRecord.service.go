package cc

import (
	"github.com/gin-gonic/gin"
	"oa-rest/common"
)

// GetHistoryRecordsHandler 根据手机号获取历史通话记录
func GetHistoryRecordsHandler(c *gin.Context) {
	var res common.Response
	var prm CallRecord

	// 检查参数是否存在
	if num, ok := c.GetQuery("fromNumber"); ok && num != "" {
		prm.FromNumber = num
		results, err := prm.GetHistoryRecords()
		if err != nil {
			res.Format(c, err.Error())
			return
		}
		res.Data = results
		res.Format(c)
	} else {
		res.Format(c, "参数【fromNumber】不存在！")
		return
	}
}

// todo 获取通话记录new
// 返回通话记录本身字段，还要包含关联字段（工单编号）
// proto要追加字段：s3录音的地址（url+uid+.mp3） http://xxxx:xxxx/bucket/uid.mp3
// 返回工单编号（关联查询，自定义sql）
// select t1.*,t2.no from cc_records t1 left join ticket t2 on t1.id=t2.cc_id
