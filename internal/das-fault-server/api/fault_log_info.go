package api

import "git.utapp.cn/das-go/internal/das-fault-server/enums"

/**
 * @description: 故障日志相关 VO（开关动作日志、故障日志信息、传动驱动参数、事件明细）
 */

// FaultLogInfoVO 故障日志信息
type FaultLogInfoVO struct {
	ReportNum           string         `json:"reportNum"`           // 故障编号
	FaultAccorTime      string         `json:"faultAccorTime"`      // 故障发生时间
	LineName            string         `json:"lineName"`            // 线路名称
	FaultAreaDesc       string         `json:"faultAreaDesc"`       // 故障区域描述
	Operator            string         `json:"operator"`            // 操作者
	FaultType           string         `json:"faultType"`           // 故障类型
	ExecMode            string         `json:"execMode"`            // 执行模式
	ProcessStartTime    string         `json:"processStartTime"`    // 处理开始时间
	ProcessEndTime      string         `json:"processEndTime"`      // 处理结束时间
	AffectedPubTransNum int            `json:"affectedPubTransNum"` // 受影响公变数量
	AffectedPriTransNum int            `json:"affectedPriTransNum"` // 受影响专变数量
	OutagePubTransNum   int            `json:"outagePubTransNum"`   // 停电公变数量
	OutagePriTransNum   int            `json:"outagePriTransNum"`   // 停电专变数量
	FaultAccor          []*SwitchLogVO `json:"faultAccor"`          // 故障发生
	FaultIsolation      []*SwitchLogVO `json:"faultIsolation"`      // 故障隔离
	LoadTransaction     []*SwitchLogVO `json:"loadTransaction"`     // 负荷转供
	IndependentPower    []*SwitchLogVO `json:"independentPower"`    // 独立供电
}

// SwitchLogVO 开关动作日志
type SwitchLogVO struct {
	SwitchId      string                  `json:"switchId"`      // 开关ID
	SwitchName    string                  `json:"switchName"`    // 开关名称
	CurrentState  string                  `json:"currentState"`  // 当前状态
	OperatorState string                  `json:"operatorState"` // 操作状态
	ExecuteState  enums.OperateResultEnum `json:"executeState"`  // 执行状态
	ExecuteTime   string                  `json:"executeTime"`   // 执行时间
	SignalType    enums.SignalTypeEnum    `json:"signalType"`    // 信号类型
}

// FaultDriveVO 设备传动驱动参数
type FaultDriveVO struct {
	FaultId  string `form:"faultId" json:"faultId"`   // 故障ID
	DeviceId string `form:"deviceId" json:"deviceId"` // 设备ID
	GraphId  string `form:"graphId" json:"graphId"`   // 图ID
}

// AlarmEventDetail 故障事件明细
type AlarmEventDetail struct {
	AlarmTime string `json:"alarmTime"` // 告警时间
	AlarmDesc string `json:"alarmDesc"` // 告警描述
}
