package equipment

import "git.utapp.cn/das-go/internal/das-config-server/common"

type SwitchEquipmentVO struct {
	Name             string  `json:"name" form:"name"`                         // 名称
	UpperLimitU      float64 `json:"upperLimitU" form:"upperLimitU"`           // 上限电压
	LowLimitU        float64 `json:"lowLimitU" form:"lowLimitU"`               // 上限电压
	RatedVoltage     float64 `json:"ratedVoltage" form:"ratedVoltage"`         // 额定电压
	RatedVoltageUnit string  `json:"ratedVoltageUnit" form:"ratedVoltageUnit"` // 额定电压单位
	RatedCurrent     float64 `json:"ratedCurrent" form:"ratedCurrent"`         // 额定电流
	RatedCurrentUnit string  `json:"ratedCurrentUnit" form:"ratedCurrentUnit"` // 额定电流单位
	FirstMrid        string  `json:"firstMrid" form:"firstMrid"`               // 一次设备的标识
	SecondMrid       string  `json:"secondMrid" form:"secondMrid"`             // 二次设备的标识
	RadioAreaMrid    string  `json:"radioAreaMrid" form:"radioAreaMrid"`       // 所属台区
	StationMrid      string  `json:"stationMrid" form:"stationMrid"`           // 所属变电站
	SecondActive     bool    `json:"secondActive" form:"secondActive"`         // 普通一次设备是否在线
	IsOutputSwitch   bool    `json:"isOutputSwitch" form:"isOutputSwitch"`     // 是否是出线开关
}

type BindSecondEquipmentVO struct {
	Mrid                string                                `json:"mrid" form:"mrid"`                               //设备mrid
	Name                string                                `json:"name" form:"name"`                               //设备名称
	EquipmentType       *int64                                `json:"equipmentType" form:"equipmentType"`             //设备类型
	EquipmentSmalltype  *int64                                `json:"equipmentSmalltype" form:"equipmentSmalltype"`   //设备小类
	SecondEquipmentMrid string                                `json:"secondEquipmentMrid" form:"secondEquipmentMrid"` //所属二次设备
	common.XmlTypeDto   `json:"xmlTypeDto" form:"xmlTypeDto"` // XML类型DTO
}

type TerminalSecondLedgerVO struct {
	EquipmentMrid                string `json:"equipmentMrid" form:"equipmentMrid"`                               //一次设备mrid
	EquipmentName                string `json:"equipmentName" form:"equipmentName"`                               //一次设备名称
	EquipmentType                int64  `json:"equipmentType" form:"equipmentType"`                               //一次设备类型
	EquipmentSmallType           int64  `json:"equipmentSmallType" form:"equipmentSmallType"`                     //一次设备小类
	TerminalEquipmentId          string `json:"terminalEquipmentId" form:"terminalEquipmentId"`                   //终端设备id
	TerminalEquipmentName        string `json:"terminalEquipmentName" form:"terminalEquipmentName"`               //终端设备名称
	SecondEquipmentType          int64  `json:"secondEquipmentType" form:"secondEquipmentType"`                   //二次设备类型
	SecondEquipmentTypeName      string `json:"secondEquipmentTypeName" form:"secondEquipmentTypeName"`           //二次设备类型名称
	SecondEquipmentSmallType     int64  `json:"secondEquipmentSmallType" form:"secondEquipmentSmallType"`         //二次设备小类
	SecondEquipmentSmallTypeName string `json:"secondEquipmentSmallTypeName" form:"secondEquipmentSmallTypeName"` //二次设备小类名称
	Active                       bool   `json:"active" form:"active"`                                             //是否在线
	DebugState                   string `json:"debugState" form:"debugState"`                                     //调试状态
	OperationTime                int64  `json:"operationTime" form:"operationTime"`                               //设备投运时间
	FeederMrid                   string `json:"feederMrid" form:"feederMrid"`                                     //所属馈线
	RadioAreaMrid                string `json:"radioAreaMrid" form:"radioAreaMrid"`                               //所属台区
	StationMrid                  string `json:"stationMrid" form:"stationMrid"`                                   //所属变电站
}
