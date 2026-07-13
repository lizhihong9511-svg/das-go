package scada_api

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadaset"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayc"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadaycalarm"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayk"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayx"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayxalarm"
)

// ScadaYcTypeDTO 新增和修改遥测量测类型对象
type ScadaYcTypeDTO struct {
	ID               *int64 `json:"id" form:"id"`                             // 唯一标识
	Name             string `json:"name" form:"name"`                         // 类型名称
	Description      string `json:"description" form:"description"`           // 类型说明
	GlossarySwitch   bool   `json:"glossarySwitch" form:"glossarySwitch"`     // 遥测术语配置开关
	Over1High        string `json:"over1High" form:"over1High"`               // 越一级上限
	Over1Low         string `json:"over1Low" form:"over1Low"`                 // 越一级下限
	Over2High        string `json:"over2High" form:"over2High"`               // 越二级上限
	Over2Low         string `json:"over2Low" form:"over2Low"`                 // 越二级下限
	Over3High        string `json:"over3High" form:"over3High"`               // 越三级上限
	Over3Low         string `json:"over3Low" form:"over3Low"`                 // 越三级下限
	OverHighInReason string `json:"overHighInReason" form:"overHighInReason"` // 合理越上限
	OverLowInReason  string `json:"overLowInReason" form:"overLowInReason"`   // 合理越下限
	OverRateOfChange string `json:"overRateOfChange" form:"overRateOfChange"` // 变化率越限
}

// ScadaYcTypePageDTO 遥测量测类型对象
type ScadaYcTypePageDTO struct {
	Page    *int64 `json:"page" form:"page"`
	Rows    *int64 `json:"rows" form:"rows"`
	Keyword string `json:"keyword" form:"keyword"`
}

// ScadaYxTypeDto 遥信量类型对象
type ScadaYxTypeDto struct {
	ID                   *int64             `json:"id" form:"id"`
	Name                 string             `json:"name" form:"name"`
	Description          string             `json:"description" form:"description"`
	GlossarySwitch       bool               `json:"glossarySwitch" form:"glossarySwitch"`
	AlarmGlossaryDtoList []AlarmGlossaryDto `json:"alarmGlossaryDtoList" form:"alarmGlossaryDtoList"`
}

// ScadaYkTypeDto 遥控量类型对象
type ScadaYkTypeDto struct {
	ID             *int64 `json:"id" form:"id"`
	Name           string `json:"name" form:"name"`
	Description    string `json:"description" form:"description"`
	GlossarySwitch bool   `json:"glossarySwitch" form:"glossarySwitch"`
	PointValue1    string `json:"pointValue1" form:"pointValue1"`
	PointValue0    string `json:"pointValue0" form:"pointValue0"`
}

// AlarmGlossaryDto 遥信量术语对象
type AlarmGlossaryDto struct {
	Value int64  `json:"value" form:"value"`
	Term  string `json:"term" form:"term"`
}

type TmpRedisDTO struct {
	Time    int64  `json:"time" form:"time" redis:"time"`
	Version int64  `json:"version" form:"version" redis:"version"`
	Type    string `json:"type" form:"type" redis:"type"`
}

type UpdateRedisDTO struct {
	Time int64  `json:"time" form:"time" redis:"time"`
	Mrid string `json:"mrid" form:"mrid" redis:"mrid"`
	Type string `json:"type" form:"type" redis:"type"`
}

type UpdateRedisVO struct {
	Mrids []*UpdateRedisDTO `json:"mrids" form:"mrids" redis:"mrids"`
}

type BatchUpdateMarkYXDTO struct {
	MarkPrefix         bool `json:"markPrefix" form:"markPrefix"`                 //勾选框--前缀
	MarkStationMrid    bool `json:"markStationMrid" form:"markStationMrid"`       //勾选框--站址
	MarkEquipmentMrid  bool `json:"markEquipmentMrid" form:"markEquipmentMrid"`   //勾选框--设备
	MarkType           bool `json:"markType" form:"markType"`                     //勾选框--类型
	MarkComplementFlag bool `json:"markComplementFlag" form:"markComplementFlag"` //勾选框--补码标志
	MarkControlFlag    bool `json:"markControlFlag" form:"markControlFlag"`       //勾选框--控制标志
	MarkStatisticsFlag bool `json:"markStatisticsFlag" form:"markStatisticsFlag"` //勾选框--统计标志
	MarkManualFlag     bool `json:"markManualFlag" form:"markManualFlag"`         //勾选框--手动标志
	MarkSoeRecordFlag  bool `json:"markSoeRecordFlag" form:"markSoeRecordFlag"`   //勾选框--SOE记录标志
	MarkNormalValue    bool `json:"markNormalValue" form:"markNormalValue"`       //勾选框--正常值标志
}

type BatchUpdateMarkYXAlarmDTO struct {
	MarkAlarmDelay      bool `json:"markAlarmDelay" form:"markAlarmDelay"`           //勾选框--报警延时
	MarkForbitTime      bool `json:"markForbitTime" form:"markForbitTime"`           //勾选框--抑制时长
	MarkJoinFlag        bool `json:"markJoinFlag" form:"markJoinFlag"`               //勾选框--报警关联
	MarkD01to10AlarmCfg bool `json:"markD01to10AlarmCfg" form:"markD01to10AlarmCfg"` //勾选框--D01to10报警配置
}

type BatchUpdateYXDTO struct {
	MridList                  []string                     `json:"mridList" form:"mridList"`
	Yx                        *tscadayx.TScadaYx           `json:"yx" form:"yx"`
	StationMrid               string                       `json:"stationMrid" form:"stationMrid"`
	BatchUpdateMarkYXDTO      *BatchUpdateMarkYXDTO        `json:"batchUpdateMarkYXDTO" form:"batchUpdateMarkYXDTO"`
	AlarmSwitch               bool                         `json:"alarmSwitch" form:"alarmSwitch"`
	YxAlarm                   *tscadayxalarm.TScadaYxAlarm `json:"yxAlarm" form:"yxAlarm"`
	BatchUpdateMarkYXAlarmDTO *BatchUpdateMarkYXAlarmDTO   `json:"batchUpdateMarkYXAlarmDTO" form:"batchUpdateMarkYXAlarmDTO"`
}

type ScadaYxPageQueryDTO struct {
	Page          *int64 `json:"page" form:"page"`
	Rows          *int64 `json:"rows" form:"rows"`
	StationMrid   string `json:"stationMrid" form:"stationMrid"`
	EquipmentMrid string `json:"equipmentMrid" form:"equipmentMrid"`
	Type          *int64 `json:"type" form:"type"`
	EquipmentName string `json:"equipmentName" form:"equipmentName"`
	SourceType    *int64 `json:"sourceType" form:"sourceType"`
	FeederMrid    string `json:"feederMrid" form:"feederMrid"`
	RadioAreaMrid string `json:"radioAreaMrid" form:"radioAreaMrid"`
	Keyword       string `json:"keyword" form:"keyword"`
}

type ScadaYkPageQueryDTO struct {
	Page          *int64    `json:"page" form:"page"`
	Rows          *int64    `json:"rows" form:"rows"`
	StationMrid   string    `json:"stationMrid" form:"stationMrid"`
	EquipmentMrid string    `json:"equipmentMrid" form:"equipmentMrid"`
	Type          *int64    `json:"type" form:"type"`
	MridList      []*string `json:"mridList" form:"mridList"`
	EquipmentName string    `json:"equipmentName" form:"equipmentName"`
	SourceType    *int64    `json:"sourceType" form:"sourceType"`
	FeederMrid    string    `json:"feederMrid" form:"feederMrid"`
	RadioAreaMrid string    `json:"radioAreaMrid" form:"radioAreaMrid"`
	Keyword       string    `json:"keyword" form:"keyword"`
}
type BatchUpdateYcAttr struct {
	MridList                []string `json:"mridList" form:"mridList"`                               //待修改的遥测点mrid列表
	EquipmentMridIsModified bool     `json:"equipmentMridIsModified" form:"equipmentMridIsModified"` //所属设备->是否需要修改
	EquipmentMrid           string   `json:"equipmentMrid" form:"equipmentMrid"`                     //所属设备
	TypeIsModified          bool     `json:"typeIsModified" form:"typeIsModified"`                   //遥测类型(或量测类型)->是否需要修改
	Type                    int64    `json:"type" form:"type"`                                       //遥测类型(或量测类型)
	SavePeriodIsModified    bool     `json:"savePeriodIsModified" form:"savePeriodIsModified"`       //存盘间隔->是否需要修改
	SavePeriod              int64    `json:"savePeriod" form:"savePeriod"`                           //存盘间隔
	UnitIsModified          bool     `json:"unitIsModified" form:"unitIsModified"`                   //量程单位编号->是否需要修改
	Unit                    int64    `json:"unit" form:"unit"`                                       //量程单位编号
	SourceTypeIsModified    bool     `json:"sourceTypeIsModified" form:"sourceTypeIsModified"`       //数据源类型->是否需要修改
	SourceType              int64    `json:"sourceType" form:"sourceType"`                           //数据源类型
}
type BatchUpdateYCDTO struct {
	MridList                  []string                     `json:"mridList" form:"mridList"`
	Yc                        *tscadayc.TScadaYc           `json:"yc" form:"yc"`
	StationMrid               string                       `json:"stationMrid" form:"stationMrid"`
	BatchUpdateMarkYCDTO      *BatchUpdateMarkYCDTO        `json:"batchUpdateMarkYCDTO" form:"batchUpdateMarkYCDTO"`
	AlarmSwitch               bool                         `json:"alarmSwitch" form:"alarmSwitch"`
	YcAlarm                   *tscadaycalarm.TScadaYcAlarm `json:"ycAlarm" form:"ycAlarm"`
	BatchUpdateMarkYCAlarmDTO *BatchUpdateMarkYCAlarmDTO   `json:"batchUpdateMarkYCAlarmDTO" form:"batchUpdateMarkYCAlarmDTO"`
}

type BatchUpdateMarkYCDTO struct {
	// 勾选框--前缀
	MarkPrefix bool `json:"markPrefix" form:"markPrefix"`
	// 勾选框--所属厂站
	MarkStationMrid bool `json:"markStationMrid" form:"markStationMrid"`
	// 勾选框--关联设备
	MarkEquipmentMrid bool `json:"markEquipmentMrid" form:"markEquipmentMrid"`
	// 勾选框--遥测类型
	MarkType bool `json:"markType" form:"markType"`
	// 勾选框--遥控标志
	MarkControlFlag bool `json:"markControlFlag" form:"markControlFlag"`
	// 勾选框--人工置数标志
	MarkManualFlag bool `json:"markManualFlag" form:"markManualFlag"`
	// 勾选框--小数位数
	MarkAccuracy bool `json:"markAccuracy" form:"markAccuracy"`
	// 勾选框--最大工程系数
	MarkMaxEnginerrunit bool `json:"markMaxEnginerrunit" form:"markMaxEnginerrunit"`
	// 勾选框--最小工程系数
	MarkMinEngineerunit bool `json:"markMinEngineerunit" form:"markMinEngineerunit"`
	// 勾选框--工程值转换系数
	MarkModulus bool `json:"markModulus" form:"markModulus"`
	// 勾选框--日存储标志
	MarkStatisticsFlag bool `json:"markStatisticsFlag" form:"markStatisticsFlag"`
	// 勾选框--存盘间隔
	MarkSavePeriod bool `json:"markSavePeriod" form:"markSavePeriod"`
	// 勾选框--量程单位编号
	MarkUnit bool `json:"markUnit" form:"markUnit"`
}

type BatchUpdateMarkYCAlarmDTO struct {
	// 勾选框--报警延时
	MarkAlarmDelay bool `json:"markAlarmDelay" form:"markAlarmDelay"`
	// 勾选框--抑制时长
	MarkForbitTime bool `json:"markForbitTime" form:"markForbitTime"`
	// 勾选框--报警关联
	MarkJoinFlag bool `json:"markJoinFlag" form:"markJoinFlag"`
	// 勾选框--限值123高限低限配置
	MarkLimit123HighLowCfg bool `json:"markLimit123HighLowCfg" form:"markLimit123HighLowCfg"`
}

type BatchUpdateYkDTO struct {
	MridList             []string              `json:"mridList" form:"mridList"`
	Yk                   *tscadayk.TScadaYk    `json:"yk" form:"yk"`
	StationMrid          string                `json:"stationMrid" form:"stationMrid"`
	BatchUpdateMarkYkDTO *BatchUpdateMarkYkDTO `json:"batchUpdateMarkYkDTO" form:"batchUpdateMarkYkDTO"`
}

type BatchUpdateMarkYkDTO struct {
	// 勾选框--前缀
	MarkPrefix bool `json:"markPrefix" form:"markPrefix"`
	// 勾选框--所属厂站
	MarkStationMrid bool `json:"markStationMrid" form:"markStationMrid"`
	// 勾选框--关联设备
	MarkEquipmentMrid bool `json:"markEquipmentMrid" form:"markEquipmentMrid"`
	// 勾选框--遥信类型
	MarkType bool `json:"markType" form:"markType"`
	// 勾选框--检查标志
	MarkCheckFlag bool `json:"markCheckFlag" form:"markCheckFlag"`
	// 勾选框--报警关联
	MarkJoinFlag bool `json:"markJoinFlag" form:"markJoinFlag"`
	// 勾选框--模型标志
	MarkModel bool `json:"markModel" form:"markModel"`
	// 勾选框--统计标志
	MarkStatisticsFlag bool `json:"markStatisticsFlag" form:"markStatisticsFlag"`
}

type CalculationPageDTO struct {
	Page              *int64   `json:"page" form:"page"`
	Rows              *int64   `json:"rows" form:"rows"`
	StationMrid       string   `json:"stationMrid" form:"stationMrid"`
	Keyword           string   `json:"keyword" form:"keyword"`
	EquipmentMrid     string   `json:"equipmentMrid" form:"equipmentMrid"`
	EquipmentMrids    string   `json:"equipmentMrids" form:"equipmentMrids"`
	EquipmentMridList []string `json:"equipmentMridList" form:"equipmentMridList"`
	EvalTypes         []*int32 `json:"evalTypes" form:"evalTypes"`
}

type BatchUpdateSetDTO struct {
	MridList              []string               `json:"mridList" form:"mridList"`
	Set                   *tscadaset.TScadaSet   `json:"set" form:"set"`
	StationMrid           string                 `json:"stationMrid" form:"stationMrid"`
	BatchUpdateMarkSetDto *BatchUpdateMarkSetDTO `json:"batchUpdateMarkSetDto" form:"batchUpdateMarkSetDto"`
}

type BatchUpdateMarkSetDTO struct {
	// 勾选框--前缀
	MarkPrefix bool `json:"markPrefix" form:"markPrefix"`
	// 勾选框--所属厂站
	MarkStationMrid bool `json:"markStationMrid" form:"markStationMrid"`
	// 勾选框--关联设备
	MarkEquipmentMrid bool `json:"markEquipmentMrid" form:"markEquipmentMrid"`
	// 勾选框--遥信类型
	MarkType bool `json:"markType" form:"markType"`
	// 勾选框--人工置数标志
	MarkManualFlag bool `json:"markManualFlag" form:"markManualFlag"`
	// 勾选框--绝对值标志
	MarkAbsoluteFlag bool `json:"markAbsoluteFlag" form:"markAbsoluteFlag"`
	// 勾选框--小数位数
	MarkAccuracy bool `json:"markAccuracy" form:"markAccuracy"`
	// 勾选框--偏移量标志
	MarkOffset bool `json:"markOffset" form:"markOffset"`
	// 勾选框--工程值转换系数
	MarkModulus bool `json:"markModulus" form:"markModulus"`
	// 勾选框--存盘间隔
	MarkSavePeriod bool `json:"markSavePeriod" form:"markSavePeriod"`
	// 勾选框--量程单位编号
	MarkUnit bool `json:"markUnit" form:"markUnit"`
}

type CheckExpressionDTO struct {
	Expression string `json:"expression" form:"expression"` // 表达式
	Type       int32  `json:"type" form:"type"`             // 表达式类型
}

type CalculationPageQueryDTO struct {
	//当前页
	Page *int64 `json:"page" form:"page"`
	//每页显示数
	Rows *int64 `json:"rows" form:"rows"`
	//所属厂站
	StationMrid string `json:"stationMrid" form:"stationMrid"`
	//结果类型1:数字量 2:模拟量
	MridType string `json:"mridType" form:"mridType"`
	//计算类型,0:表达式;1:凝露点计算;2:双遥信;
	EvalType *int32 `json:"evalType" form:"evalType"`
	//计算类型列表
	EvalTypes []int32 `json:"evalTypes" form:"evalTypes"`
	//关键字
	Keyword string `json:"keyword" form:"keyword"`
	//设备编号
	EquipmentMrid string `json:"equipmentMrid" form:"equipmentMrid"`
	//设备编号s
	EquipmentMrids string `json:"equipmentMrids" form:"equipmentMrids"`
	//设备编号列表
	EquipmentMridList []string `json:"equipmentMridList" form:"equipmentMridList"`
	//启用标志
	EnabledFlag *int32 `json:"enabledFlag" form:"enabledFlag"`
	//馈线编号
	FeederMrid string `json:"feederMrid" form:"feederMrid"`
	//台区编号
	RadioAreaMrid string `json:"radioAreaMrid" form:"radioAreaMrid"`
}

type Expression struct {
	// 表达式
	Expr string `json:"expr" form:"expr"`
}
