package api

import (
	"time"

	"git.utapp.cn/das-go/internal/das-fault-server/enums"
	graphapi "git.utapp.cn/das-go/internal/das-graph-server/api"
)

/**
 * @author wangshuo1
 * @time 2026/5/29 14:49
 * @desc
 * @version 1.0
 */

// SwitchVO 遥控开关信息
type SwitchVO struct {
	SwitchDTO     *graphapi.SwitchDTO   `json:"switchDTO"`     // 开关信息
	ControlResult bool                  `json:"controlResult"` // 开关遥控结果
	IssueControl  bool                  `json:"issueControl"`  // 开关遥控后状态
	CtrlTime      time.Time             `json:"ctrlTime"`      // 开关遥控时间
	ProcessType   enums.ProcessTypeEnum `json:"processType"`   // 故障阶段
	FaultID       string                `json:"faultId"`       // 故障id
	FeederID      string                `json:"feederId"`      // 馈线id
}
