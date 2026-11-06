package scada_api

import "git.utapp.cn/das-go/internal/das-config-server/api/equipment"

type YxPageVO struct {
	Mrid                 string                     `json:"mrid" form:"mrid"`
	Prefix               string                     `json:"prefix" form:"prefix"`
	Name                 string                     `json:"name" form:"name"`
	ModelIndex           int                        `json:"modelIndex" form:"modelIndex"`
	ProAttr              string                     `json:"proAttr" form:"proAttr"`
	ProAttrName          string                     `json:"proAttrName" form:"proAttrName"`
	Description          string                     `json:"description" form:"description"`
	StationMrid          string                     `json:"stationMrid" form:"stationMrid"`
	StationName          string                     `json:"stationName" form:"stationName"`
	StationDescription   string                     `json:"stationDescription" form:"stationDescription"`
	EquipmentMrid        string                     `json:"equipmentMrid" form:"equipmentMrid"`
	EquipmentName        string                     `json:"equipmentName" form:"equipmentName"`
	EquipmentPrefix      string                     `json:"equipmentPrefix" form:"equipmentPrefix"`
	EquipmentDescription string                     `json:"equipmentDescription" form:"equipmentDescription"`
	Type                 int                        `json:"type" form:"type"`
	ManualFlag           int                        `json:"manualFlag" form:"manualFlag"`
	ComplementFlag       int                        `json:"complementFlag" form:"complementFlag"`
	TwoBitsFlag          int                        `json:"twoBitsFlag" form:"twoBitsFlag"`
	ControlFlag          int                        `json:"controlFlag" form:"controlFlag"`
	NormalValue          int                        `json:"normalValue" form:"normalValue"`
	Glossary             string                     `json:"glossary" form:"glossary"`
	SoeRecordFlag        int                        `json:"soeRecordFlag" form:"soeRecordFlag"`
	DataSource           string                     `json:"dataSource" form:"dataSource"`
	StatisticsFlag       int                        `json:"statisticsFlag" form:"statisticsFlag"`
	Extend               string                     `json:"extend" form:"extend"`
	SourceType           int                        `json:"sourceType" form:"sourceType"`
	EquipmentPageVO      *equipment.EquipmentPageVO `json:"equipmentPageVO" form:"equipmentPageVO" gorm:"-"`
}

type YcPageVO struct {
	Mrid                 string                     `json:"mrid"`                 // 唯一标识
	Prefix               string                     `json:"prefix"`               // 前缀
	Name                 string                     `json:"name"`                 // 点名
	ModelIndex           int                        `json:"modelIndex"`           // 顺序
	ProAttr              string                     `json:"proAttr"`              // 对应属性名
	ProAttrName          string                     `json:"proAttrName"`          // 对应属性名文本
	Description          string                     `json:"description"`          // 点描述
	StationMrid          string                     `json:"stationMrid"`          // 所属厂站号
	StationDescription   string                     `json:"stationDescription"`   // 所属厂站
	EquipmentMrid        string                     `json:"equipmentMrid"`        // 关联设备
	EquipmentName        string                     `json:"equipmentName"`        // 所属设备名称
	EquipmentPrefix      string                     `json:"equipmentPrefix"`      // 所属设备描述
	EquipmentDescription string                     `json:"equipmentDescription"` // 所属设备描述
	Type                 int                        `json:"type"`                 // 遥测类型,默认为0
	Unit                 int                        `json:"unit"`                 // 量程单位编号,默认为0
	UnitText             string                     `json:"unitText"`             // 单位
	Modulus              float64                    `json:"modulus"`              // 工程值转换系数,默认为1
	Offset               float64                    `json:"offset"`               // 工程值偏移量,默认为0
	AbsoluteFlag         int                        `json:"absoluteFlag"`         // 绝对值标识;是否取绝对值,0表示不取,1表示取,默认0
	Accuracy             int                        `json:"accuracy"`             // 小数位数,默认为2
	ManualFlag           int                        `json:"manualFlag"`           // 人工置数标志,默认为1
	ControlFlag          int                        `json:"controlFlag"`          // 是否控制点标志,默认为0
	MaxEnginerrunit      float64                    `json:"maxEnginerrunit"`      // 最大工程值
	MinEngineerunit      float64                    `json:"minEngineerunit"`      // 最小工程值
	DataSource           string                     `json:"dataSource"`           // 点值来源
	DacDband             float64                    `json:"dacDband"`             // 模拟量死区
	SavePeriod           int                        `json:"savePeriod"`           // 存盘间隔,间隔为0,表示不存盘,单位为分钟,默认0
	StatisticsFlag       int                        `json:"statisticsFlag"`       // 日统计存储标志
	Extend               string                     `json:"extend"`               // 扩展
	SourceType           int                        `json:"sourceType"`           // 来源类型:0采集;1非采集
	EquipmentPageVO      *equipment.EquipmentPageVO `json:"equipmentPageVO" form:"equipmentPageVO" gorm:"-"`
	FirstTag             string                     `json:"firstTag"`  // 一级标签
	SecondTag            string                     `json:"secondTag"` // 二级标签
}

type YkPageVO struct {
	Mrid                 string `json:"mrid" form:"mrid"`                                 // 唯一标识
	Prefix               string `json:"prefix" form:"prefix"`                             // 前缀
	Name                 string `json:"name" form:"name"`                                 // 点名
	ModelIndex           int    `json:"modelIndex" form:"modelIndex"`                     // 顺序
	ProAttr              string `json:"proAttr" form:"proAttr"`                           // 对应属性名
	ProAttrName          string `json:"proAttrName" form:"proAttrName"`                   // 对应属性名文本
	Description          string `json:"description" form:"description"`                   // 点描述
	AssociateMridType    int    `json:"associateMridType" form:"associateMridType"`       // 关联点类型:t_base_mrid_type(id),默认值为1
	AssociateMrid        string `json:"associateMrid" form:"associateMrid"`               // 关联点id
	AssociateName        string `json:"associateName" form:"associateName"`               // 关联点名称
	AssociatePrefix      string `json:"associatePrefix" form:"associatePrefix"`           // 关联点前缀
	CheckFlag            int    `json:"checkFlag" form:"checkFlag"`                       // 控前控后加判标志,0表示不加判,1表示加判,默认为0
	StationMrid          string `json:"stationMrid" form:"stationMrid"`                   // 所属厂站号
	StationDescription   string `json:"stationDescription" form:"stationDescription"`     // 所属厂站
	EquipmentMrid        string `json:"equipmentMrid" form:"equipmentMrid"`               // 关联设备
	EquipmentName        string `json:"equipmentName" form:"equipmentName"`               // 所属设备名称
	EquipmentPrefix      string `json:"equipmentPrefix" form:"equipmentPrefix"`           // 所属设备描述
	EquipmentDescription string `json:"equipmentDescription" form:"equipmentDescription"` // 所属设备描述
	JoinFlag             int    `json:"joinFlag" form:"joinFlag"`                         // 联动触发标志,是否触发联动,1触发,0不触发,缺省为0
	Model                int    `json:"model" form:"model"`                               // 控制方式,1.选择遥控;2.直接遥控;3.双席遥控;默认为1
	Type                 int    `json:"type" form:"type"`                                 // 遥控类型,t_scada_yk_type（id）,默认0
	OnAllow              string `json:"onAllow" form:"onAllow"`                           // on（控1）允许操作条件
	OffAllow             string `json:"offAllow" form:"offAllow"`                         // off（控0）允许操作条件
	Delay                int    `json:"delay" form:"delay"`                               // 操作间隔限值,默认0
	StatisticsFlag       int    `json:"statisticsFlag" form:"statisticsFlag"`             // 日统计存储标志
	FwFlag               int    `json:"fwFlag" form:"fwFlag"`                             // 防误校验类型,0：不校验；1：校验
	Extend               string `json:"extend" form:"extend"`                             // 扩展
}

type SetPageVo struct {
	Mrid                 string  `json:"mrid" form:"mrid"`                                 // 唯一标识
	Prefix               string  `json:"prefix" form:"prefix"`                             // 前缀
	Name                 string  `json:"name" form:"name"`                                 // 点名
	ModelIndex           int     `json:"modelIndex" form:"modelIndex"`                     // 顺序
	ProAttr              string  `json:"proAttr" form:"proAttr"`                           // 对应属性名
	ProAttrName          string  `json:"proAttrName" form:"proAttrName"`                   // 对应属性名文本
	AssociateMridType    int     `json:"associateMridType" form:"associateMridType"`       // 关联点类型：t_base_mrid_type(id)默认值为2
	AssociateMrid        string  `json:"associateMrid" form:"associateMrid"`               // 关联点id
	AssociateName        string  `json:"associateName" form:"associateName"`               // 关联点名称
	Value                string  `json:"value" form:"value"`                               // 关联遥测点实时值
	Description          string  `json:"description" form:"description"`                   // 点描述
	StationMrid          string  `json:"stationMrid" form:"stationMrid"`                   // 所属厂站号
	StationDescription   string  `json:"stationDescription" form:"stationDescription"`     // 所属厂站
	EquipmentMrid        string  `json:"equipmentMrid" form:"equipmentMrid"`               // 关联设备
	EquipmentName        string  `json:"equipmentName" form:"equipmentName"`               // 所属设备名称
	EquipmentPrefix      string  `json:"equipmentPrefix" form:"equipmentPrefix"`           // 所属设备描述
	EquipmentDescription string  `json:"equipmentDescription" form:"equipmentDescription"` // 所属设备描述
	Type                 int     `json:"type" form:"type"`                                 // 设置点类型,t_scada_set_type（mrid）
	Unit                 int     `json:"unit" form:"unit"`                                 // 量程单位编号,默认0
	Modulus              float64 `json:"modulus" form:"modulus"`                           // 工程值转换系数,默认为1
	Offset               int     `json:"offset" form:"offset"`                             // 工程值偏移量,默认为0
	Accuracy             int     `json:"accuracy" form:"accuracy"`                         // 小数位数,默认为2
	AbsoluteFlag         int     `json:"absoluteFlag" form:"absoluteFlag"`                 // 绝对值标识,默认为0
	ControlFlag          int     `json:"controlFlag" form:"controlFlag"`                   // 是否控制点标志,默认为0
	ManualFlag           int     `json:"manualFlag" form:"manualFlag"`                     // 人工置数标志,默认为0
	SavePeriod           int     `json:"savePeriod" form:"savePeriod"`                     // 存盘间隔,默认0,表示不存盘
	MaxEnginerrunit      float64 `json:"maxEnginerrunit" form:"maxEnginerrunit"`           // 最大工程值
	MinEngineerunit      float64 `json:"minEngineerunit" form:"minEngineerunit"`           // 最小工程值
	DataSource           string  `json:"dataSource" form:"dataSource"`                     // 点值来源
	DacDband             float64 `json:"dacDband" form:"dacDband"`                         // 模拟量死区
	MaxValueFlag         int     `json:"maxValueFlag" form:"maxValueFlag"`                 // 实时值最大值统计标志,是否统计,0表示不统计,1表示统计,默认0
	MaxTimeFlag          int     `json:"maxTimeFlag" form:"maxTimeFlag"`                   // 实时值最大值出现时间统计标志,是否统计,0表示不统计,1表示统计,默认0
	MinValueFlag         int     `json:"minValueFlag" form:"minValueFlag"`                 // 实时值最小值统计标志,是否统计,0表示不统计,1表示统计,默认0
	MinTimeFlag          int     `json:"minTimeFlag" form:"minTimeFlag"`                   // 实时值最小值出现时间统计标志,是否统计,0表示不统计,1表示统计,默认0
	AverageValueFlag     int     `json:"averageValueFlag" form:"averageValueFlag"`         // 实时值平均值统计标志,是否统计,0表示不统计,1表示统计,默认0
	Extend               string  `json:"extend" form:"extend"`                             // 扩展
	FirstTag             string  `json:"firstTag" form:"firstTag"`                         // 一级标签
	SecondTag            string  `json:"secondTag" form:"secondTag"`                       // 二级标签
	UnitText             string  `json:"unitText" form:"unitText"`                         // 单位
}

type DdPageVo struct {
	Mrid                 string  `json:"mrid" form:"mrid"`                                 // mrid
	Prefix               string  `json:"prefix" form:"prefix"`                             // 前缀
	Name                 string  `json:"name" form:"name"`                                 // 点名
	ModelIndex           int     `json:"modelIndex" form:"modelIndex"`                     // 顺序
	ProAttr              string  `json:"proAttr" form:"proAttr"`                           // 对应属性名
	ProAttrName          string  `json:"proAttrName" form:"proAttrName"`                   // 对应属性名文本
	Description          string  `json:"description" form:"description"`                   // 点描述
	StationMrid          string  `json:"stationMrid" form:"stationMrid"`                   // 所属厂站号
	StationDescription   string  `json:"stationDescription" form:"stationDescription"`     // 所属厂站
	EquipmentMrid        string  `json:"equipmentMrid" form:"equipmentMrid"`               // 所属设备Mrid
	EquipmentName        string  `json:"equipmentName" form:"equipmentName"`               // 所属设备名称
	EquipmentPrefix      string  `json:"equipmentPrefix" form:"equipmentPrefix"`           // 所属设备描述
	EquipmentDescription string  `json:"equipmentDescription" form:"equipmentDescription"` // 所属设备描述
	Type                 int     `json:"type" form:"type"`                                 // 电度类型
	ManEntryFlag         int     `json:"manEntryFlag" form:"manEntryFlag"`                 // 人工置入标志,默认0
	BaseData             float64 `json:"baseData" form:"baseData"`                         // 基码
	FullData             float64 `json:"fullData" form:"fullData"`                         // 满码
	Mark                 float64 `json:"mark" form:"mark"`                                 // 标度
	Factor               float64 `json:"factor" form:"factor"`                             // 倍率
	RocLimit             float64 `json:"rocLimit" form:"rocLimit"`                         // 跳变范围
	Unit                 int     `json:"unit" form:"unit"`                                 // 量程单位编号,默认0
	UnitText             string  `json:"unitText" form:"unitText"`                         // 单位
	Accuracy             int     `json:"accuracy" form:"accuracy"`                         // 小数位数,默认为2
	Modulus              float64 `json:"modulus" form:"modulus"`                           // 工程值转换系数,默认为1
	BasicValue           int     `json:"basicValue" form:"basicValue"`                     // 脉冲基数,默认0
	IncrementFlag        int     `json:"incrementFlag" form:"incrementFlag"`               // 电量增量统计标志,按年月日统计;0为累计,默认0
	MaxIncreFlag         int     `json:"maxIncreFlag" form:"maxIncreFlag"`                 // 电量增量最大值统计标志,按年月日统计;0为累计,默认0
	MinIncreFlag         int     `json:"minIncreFlag" form:"minIncreFlag"`                 // 电量增量最小值统计标志,按年月日统计;0为累计,默认0
	MaxTimeFlag          int     `json:"maxTimeFlag" form:"maxTimeFlag"`                   // 电量增量最大值出现时间段统计标志,按年月日统计;0为累计,默认0
	MinTimeFlag          int     `json:"minTimeFlag" form:"minTimeFlag"`                   // 电量增量最小值出现时间段统计标志,按年月日统计;0为累计,默认0
	AverageFlag          int     `json:"averageFlag" form:"averageFlag"`                   // 电量增量平均值统计标志,按年月日统计;0为累计,默认0
	Extend               string  `json:"extend" form:"extend"`                             // 扩展
	FirstTag             string  `json:"firstTag" form:"firstTag"`                         // 一级标签
	SecondTag            string  `json:"secondTag" form:"secondTag"`                       // 二级标签
}

type YkOffOnAllowVo struct {
	OffAllowDesc string `json:"offAllowDesc" form:"offAllowDesc"` // off（控0）允许操作条件
	OnAllowDesc  string `json:"onAllowDesc" form:"onAllowDesc"`   // on（控1）允许操作条件
}

type CalculationPageVO struct {
	Mrid               string `json:"mrid" form:"mrid"`                             // 点ID
	Name               string `json:"name" form:"name"`                             // 点名
	Description        string `json:"description" form:"description"`               // 点描述
	Expr               string `json:"expr" form:"expr"`                             // 表达式
	MridType           *int   `json:"mridType" form:"mridType"`                     // 结果类型;1：数字量 2：模拟量
	EvalType           int    `json:"evalType" form:"evalType"`                     // 计算类型;0:表达式;1:凝露点计算；默认0
	Type               int    `json:"type" form:"type"`                             // 触发方式;0:周期.1:变化,默认0
	Period             int    `json:"period" form:"period"`                         // 计算周期（秒）
	StationMrid        string `json:"stationMrid" form:"stationMrid"`               // 关联厂站
	StationDescription string `json:"stationDescription" form:"stationDescription"` // 关联厂站描述
	EquipmentMrid      string `json:"equipmentMrid" form:"equipmentMrid"`           // 关联设备
	// 👇 重点：加了 gorm 标签，强制映射数据库别名
	EquipmentPrefix      string `json:"equipmentPrefix" gorm:"column:equipment_prefix"`
	EquipmentName        string `json:"equipmentName" gorm:"column:equipment_name"`
	EquipmentDescription string `json:"equipmentDescription" gorm:"column:equipment_description"`
	EnableFlag           *int   `json:"enableFlag" form:"enableFlag"`   // 启用标志,0:不启动；1:启用,默认1
	SavePeriod           int    `json:"savePeriod" form:"savePeriod"`   // 存盘间隔,单位分钟,为0表示不存盘
	Delay                int    `json:"delay" form:"delay"`             // 延时判断时长单位：秒
	Reset                int    `json:"reset" form:"reset"`             // 是否每日重置
	ExtremeFlag          int    `json:"extremeFlag" form:"extremeFlag"` // 是否极值统计,0:不启动；1:启用,默认0
}
