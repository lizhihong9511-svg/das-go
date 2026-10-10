package api

// BlackStartStateMessage 黑启动状态消息
// 用于黑启动服务通知自平衡服务启动/停止调控
type BlackStartStateMessage struct {
	Code          string `json:"code"`                  // 消息类型: BLACK_START_STATE
	MicrogridMrid string `json:"microgridMrid"`         // 微网ID
	Action        string `json:"action"`                // 动作:BlackStartOffGrid(离网)/BlackStartOnGrid(并网)
	Step          string `json:"step"`                  // 当前步骤: START(开始)/END(结束)
	Timestamp     int64  `json:"timestamp"`             // 消息时间戳(毫秒)
	Source        string `json:"source"`                // 消息来源: BLACK_START_SERVICE
	ProcessMrid   string `json:"processMrid,omitempty"` // ProcessMrid 所属整体流程ID（黑启动流程的 Mrid）。
}

// 步骤常量
const (
	StepStart   = "START"
	StepFinish  = "FINISH"
	StepFailure = "FAILURE"
)

// MessageSourceBlackStart 消息来源常量
const (
	MessageSourceBlackStart = "BLACK_START_SERVICE"
)
