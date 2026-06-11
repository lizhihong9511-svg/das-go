package api

import (
	"time"
)

/**
 * @author wangshuo1
 * @time 2026/6/10 16:18
 * @desc
 * @version 1.0
 */

// LoadStatisticsVO 负荷信息统计VO
type LoadStatisticsVO struct {
	// 记录ID
	ID string `json:"id"`
	// 设备ID
	Mrid string `json:"mrid"`
	// 设备名称。区段名称为首设备名称_下游区段
	Name string `json:"name"`
	// 馈线ID
	FeederMrid string `json:"feederMrid"`
	// 馈线名称
	FeederName string `json:"feederName"`
	// 负荷值(A)
	Value float32 `json:"value"`
	// 设备类型
	EquipmentType int `json:"equipmentType"`
	// 设备类型名称
	EquipmentTypeName string `json:"equipmentTypeName"`
	// 所属子区域ID
	SubregionMrid string `json:"subregionMrid"`
	// 负荷时间
	Time time.Time `json:"time"`
	// 额定电流
	RatedCurrent float32 `json:"ratedCurrent"`
}
