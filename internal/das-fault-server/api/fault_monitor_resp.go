package api

/**
 * @author wangshuo1
 * @time 2026/5/21 11:38
 * @desc 故障自愈监视DTO
 * @version 1.0
 */

import (
	"git.utapp.cn/das-go/internal/das-fault-server/enums"
)

// FaultMonitorRespDTO 送检自愈监视RespDTO
type FaultMonitorRespDTO struct {
	// 当前故障概述
	FaultOverview string `json:"faultOverview"`
	// 当前故障阶段
	FaultStage []string `json:"faultStage"`
	// 故障发生
	FaultOccur *FaultMonitorItemDTO `json:"faultOccur"`
	// 区间判定
	FaultJudge *FaultMonitorItemDTO `json:"faultJudge"`
	// 故障隔离
	Isolation *FaultMonitorItemDTO `json:"isolation"`
	// 负荷转供
	LoadShift *FaultMonitorItemDTO `json:"loadShift"`
	// 故障恢复
	FaultRecovery *FaultMonitorItemDTO `json:"faultRecovery"`
	// 独立供电
	IndependentPowerSupplyList *FaultMonitorItemDTO `json:"independentPowerSupplyList"`
}

// FaultMonitorItemDTO 子项
type FaultMonitorItemDTO struct {
	// 时间
	Time string `json:"time"`
	// 描述
	Desc string `json:"desc"`
	// 设备ID
	ID string `json:"id"`
	// 目标状态
	Status int `json:"status"`
	// 执行状态
	OperateResult enums.OperateResultEnum `json:"operateResult"`
	// 子节点
	Children []*FaultMonitorItemDTO `json:"children"`
}
