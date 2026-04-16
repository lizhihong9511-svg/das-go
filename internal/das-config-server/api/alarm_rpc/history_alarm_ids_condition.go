package alarm_rpc

// HistoryAlarmIdsCondition 查询历史告警消息结构体(告警分析页面专用)
type HistoryAlarmIdsCondition struct {
	// 消息ID
	Code *string `json:"code"`
	// 消息时间
	Time *int64 `json:"time"`
	// 查询的条件数据
	Data map[string]interface{} `json:"data"`
	// 页码,不能为空
	Page *int `json:"page"`
	// 每页条数,不能为空
	PageItem *int `json:"pageItem"`
}
