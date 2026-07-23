package common

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tcalculation"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tcalculationycalarm"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tcalculationyxalarm"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tstatisticscfg"
)

type LogicCalculationTemplate struct {
	Calculation        *tcalculation.TCalculation               `json:"calculation"`        //逻辑计算模板
	CalculationYcAlarm *tcalculationycalarm.TCalculationYcAlarm `json:"calculationYcAlarm"` // 遥测告警
	CalculationYxAlarm *tcalculationyxalarm.TCalculationYxAlarm `json:"calculationYxAlarm"` // 遥信告警
}

// ModelXML 设备模型对象
type ModelXML struct {
	ModelIndex               int                            `json:"modelIndex"`               // 顺序
	Name                     string                         `json:"name"`                     // 属性名
	Desc                     string                         `json:"desc"`                     // 描述
	DataType                 string                         `json:"dataType"`                 // 数据类型
	Mrid                     string                         `json:"mrid"`                     // 实列MRID
	MridName                 string                         `json:"mridName"`                 // 实列MRID对应名称
	MeasType                 *int                           `json:"measType"`                 // 量测类型
	Display                  *bool                          `json:"display"`                  // 是否展示
	Unit                     string                         `json:"unit"`                     // 单位
	Accuracy                 *int                           `json:"accuracy"`                 // 精度
	PointNo                  *int                           `json:"pointNo"`                  // 104地址点号
	FirstTag                 string                         `json:"firstTag"`                 // 一级标签
	SecondTag                string                         `json:"secondTag"`                // 二级标签
	MaxEnginerrunit          *float64                       `json:"maxEnginerrunit"`          // 最大工程值
	MinEngineerunit          *float64                       `json:"minEngineerunit"`          // 最小工程值
	Symbol                   string                         `json:"symbol"`                   // 符号
	Modulus                  *float64                       `json:"modulus"`                  // 工程转换系数
	AlarmFlag                *bool                          `json:"alarmFlag"`                // 告警开关配置
	StatisticsCfg            *tstatisticscfg.TStatisticsCfg `json:"statisticsCfg"`            // 统计属性-仅用于统计点
	AcqFlag                  *bool                          `json:"acqFlag"`                  // 是否生成采集点标志位
	SavePeriod               *int                           `json:"savePeriod"`               // 存盘间隔
	LogicCalculationTemplate *LogicCalculationTemplate      `json:"logicCalculationTemplate"` // 逻辑计算模板

}

type XmlTypeDto struct {
	ObjectModelDigital    []*ModelXML `json:"objectModelDigital"`    // 对象模型-数字量
	ObjectModelAnalog     []*ModelXML `json:"objectModelAnalog"`     // 对象模型-模拟量
	ObjectModelControl    []*ModelXML `json:"objectModelControl"`    // 对象模型-控制量
	ObjectModelSetting    []*ModelXML `json:"objectModelSetting"`    // 对象模型-遥调量
	ObjectModelAccumulate []*ModelXML `json:"objectModelAccumulate"` // 对象模型-遥脉量
	ObjectModelCalculate  []*ModelXML `json:"objectModelCalculate"`  // 对象模型-计算量
	ObjectModelStatics    []*ModelXML `json:"objectModelStatics"`    // 对象模型-统计量
	ObjectModelLedger     []*ModelXML `json:"objectModelLedger"`     // 台账模型
}

// BaseEquipmentSmalltypeDto 基础设备小类型DTO
type BaseEquipmentSmalltypeDto struct {
	// XmlTypeDto 的字段
	ObjectModelDigital    []*ModelXML `json:"objectModelDigital"`    // 对象模型-数字量
	ObjectModelAnalog     []*ModelXML `json:"objectModelAnalog"`     // 对象模型-模拟量
	ObjectModelControl    []*ModelXML `json:"objectModelControl"`    // 对象模型-控制量
	ObjectModelSetting    []*ModelXML `json:"objectModelSetting"`    // 对象模型-遥调量
	ObjectModelAccumulate []*ModelXML `json:"objectModelAccumulate"` // 对象模型-遥脉量
	ObjectModelCalculate  []*ModelXML `json:"objectModelCalculate"`  // 对象模型-计算量
	ObjectModelStatics    []*ModelXML `json:"objectModelStatics"`    // 对象模型-统计量
	ObjectModelLedger     []*ModelXML `json:"objectModelLedger"`     // 台账模型

	// BaseEquipmentSmalltypeDto 自己的字段
	ID             *int   `json:"id"`             // 唯一标识
	Name           string `json:"name"`           // 名称
	AliasName      string `json:"aliasName"`      // 别名
	Description    string `json:"description"`    // 描述
	PathName       string `json:"pathName"`       // 路径名
	PathAliasName  string `json:"pathAliasName"`  // 路径别名
	AttributeModel string `json:"attributeModel"` // 设备扩展属性模型
	PsrtypeId      string `json:"psrtypeId"`      // 同源类型编号
	EquipmentType  *int   `json:"equipmentType"`  // 所属设备大类
}
