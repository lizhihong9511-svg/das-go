package api

import "time"

/**
 * @author yangdingming
 * @time 2026/5/22
 * @desc 遥控结果相关DTO
 * @version 1.0
 */

// RemoteControlResultMessage 遥控结果MQTT消息结构
type RemoteControlResultMessage struct {
	Data []RemoteControlResultData `json:"data"`
}

// RemoteControlResultData 遥控结果数据项
type RemoteControlResultData struct {
	UUID     string `json:"uuid"`     // 操作项ID
	DeviceID string `json:"deviceId"` // 设备ID
	FaultID  string `json:"faultId"`  // 故障ID
	Result   int    `json:"result"`   // 结果：1成功，其他失败
	Reason   string `json:"reason"`   // 原因/说明
}

// FaultProcessMessage 故障处理过程消息（推送给前端）
type FaultProcessMessage struct {
	SendTime time.Time               `json:"sendTime"`
	Result   int                     `json:"result"`
	Data     FaultProcessMessageData `json:"data"`
}

// FaultProcessMessageData 故障处理消息数据体
type FaultProcessMessageData struct {
	FaultID      string `json:"faultId"`
	ProcessID    string `json:"processId"`
	DeviceName   string `json:"deviceName"`
	DeviceMrid   string `json:"deviceMrid"`
	ProcessStage string `json:"processStage"`
}

// RemoteControlCommandReqDTO 遥控命令请求DTO
type RemoteControlCommandReqDTO struct {
	Operator     string   `json:"operator"`
	OperationIDs []string `json:"operationIds"`
}

// RemoteControlResultDTO 遥控结果DTO
type RemoteControlResultDTO struct {
	DeviceID           string `json:"deviceId"`
	OperationID        string `json:"operationId"`
	OperateContentEnum string `json:"operateContentEnum"`
}
