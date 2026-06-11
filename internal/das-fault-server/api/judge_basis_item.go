package api

import "git.utapp.cn/das-go/internal/das-fault-server/enums"

/**
 * @author wangshuo1
 * @time 2026/6/8 16:37
 * @desc
 * @version 1.0
 */

// JudgeBasisItemDTO 故障判断依据项
type JudgeBasisItemDTO struct {
	Time       string               `json:"time"`
	DeviceName string               `json:"deviceName"`
	DeviceId   string               `json:"deviceId"`
	SignalType enums.SignalTypeEnum `json:"signalType"`
}
