package alarm_rpc

// GetPointInhibitionRequest 获取告警抑制请求消息
type GetPointInhibitionRequest struct {
	// 告警抑制请求code
	Code *string `json:"code"`
	// 消息发送时间
	Time *int64 `json:"time"`
	// 请求队列
	Data []*InhibitionData `json:"data"`
}
