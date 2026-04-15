package alarm_rpc

import "git.utapp.cn/das-go/internal/das-config-server/api"

// HistoryAlarmMridsCondition 查询历史告警消息结构体(告警分析页面专用)
type HistoryAlarmMridsCondition struct {
	// 消息ID
	Code *string `json:"code"`
	// 消息时间
	Time *int64 `json:"time"`
	// 查询的条件数据
	Data *api.StatisticsDetailRealAlarmVO `json:"data"` // 这里引用了StatisticsDetailRealAlarmVO，暂时用interface{}表示
	// 页码,不能为空
	Page *int `json:"page"`
	// 每页条数,不能为空
	PageItem *int `json:"pageItem"`
}
