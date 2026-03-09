package api

// ControlAssess 控制评价信息
type ControlAssess struct {
	// 台区id
	ID string `json:"id"`

	// 台区名称
	Name string `json:"name"`

	// 日控制次数
	Counts int64 `json:"counts"`

	// 准确响应率
	ResponseRate float32 `json:"responseRate"`

	// 响应延迟时间
	DelayTime int64 `json:"delayTime"`

	// 控制精度
	Accuracy float32 `json:"accuracy"`

	// 投入率
	InvestRate float32 `json:"investRate"`

	// 在线率
	OnlineRate float32 `json:"onlineRate"`
}
