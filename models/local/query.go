package local

// LocalQueryRequest 本地查询请求
type LocalQueryRequest struct {
	Query             string `json:"query" form:"query"`
	Mode              string `json:"mode" form:"mode"`
	ResponseType      string `json:"response_type" form:"response_type"`
	IncludeReferences bool   `json:"include_references" form:"include_references"`
}

// Keywords 关键词信息
type Keywords struct {
	HighLevelKeywords []string `json:"high_level_keywords"`
	LowLevelKeywords  []string `json:"low_level_keywords"`
}

// LocalQueryResponse 本地查询响应
type LocalQueryResponse struct {
	Response   string   `json:"response"`
	Keywords   Keywords `json:"keywords"`
	References string   `json:"references"`
}