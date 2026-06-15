package api

/**
 * @author yangzhao
 * @time 2026/5/26
 * @desc 遥控命令DTO（对应Java的YkCmdDTO）
 * @version 1.0
 */

// YkCmdDTO 遥控设备命令
type YkCmdDTO struct {
	// 遥控设备id
	ID string `json:"id"`
	// 遥控类型：0-遥控取消,1-遥控选择,2-遥控执行,3-直接控制,14遥控审批
	Type int `json:"type"`
	// 0是控分、1是控合
	Value int `json:"value"`
	// 本次遥控命令唯一标识
	UUID string `json:"uuid"`
	// 遥控所属阶段消息类型
	MsgType string `json:"msgType"`
	// 遥控设备名称
	Name string `json:"name"`
	// 开关开合类枚举值描述
	Desc string `json:"desc"`
	// 是否为当前阶段的结束动作
	StageEnd bool `json:"stageEnd"`
}

// YkCmdPayload 遥控命令下发的JSON payload结构
type YkCmdPayload struct {
	Data []YkCmdPayloadItem `json:"data"`
	// Operator string             `json:"operator"`
	UUID string `json:"uuid"`
}

// YkCmdPayloadItem payload中的单项
type YkCmdPayloadItem struct {
	Mrid  string `json:"mrid"`
	Type  int    `json:"type"`
	Value int    `json:"value"`
}
