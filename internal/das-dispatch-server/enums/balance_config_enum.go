package enums

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

// ==================== AreaTypeEnum 区域类型枚举 ====================

type AreaTypeEnum struct {
	Label       string `json:"label"`
	Description string `json:"description"`
}

var (
	AreaTypeSubstation  = AreaTypeEnum{Label: "SUBSTATION", Description: "厂站"}
	AreaTypeLine        = AreaTypeEnum{Label: "LINE", Description: "线路"}
	AreaTypeCourts      = AreaTypeEnum{Label: "COURTS", Description: "台区"}
	AreaTypeSoft        = AreaTypeEnum{Label: "SOFT", Description: "柔直"}
	AreaTypeNetwork     = AreaTypeEnum{Label: "NETWORK", Description: "微网"}
	AreaTypeMiniNetwork = AreaTypeEnum{Label: "MINI_NETWORK", Description: "微电网"}
)

var areaTypeEnums = map[string]AreaTypeEnum{
	// 数据库大写格式兼容
	"SUBSTATION":   AreaTypeSubstation,
	"LINE":         AreaTypeLine,
	"COURTS":       AreaTypeCourts,
	"SOFT":         AreaTypeSoft,
	"NETWORK":      AreaTypeNetwork,
	"MINI_NETWORK": AreaTypeMiniNetwork,
}

func (a *AreaTypeEnum) UnmarshalJSON(data []byte) error {
	var label string
	if err := json.Unmarshal(data, &label); err != nil {
		return err
	}
	if enum, exists := areaTypeEnums[label]; exists {
		*a = enum
		return nil
	}
	return fmt.Errorf("无效的 AreaTypeEnum label: %s", label)
}

func (a AreaTypeEnum) MarshalJSON() ([]byte, error) {
	return json.Marshal(a.Label)
}

func (a *AreaTypeEnum) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	label, ok := value.(string)
	if !ok {
		return fmt.Errorf("无法扫描 AreaTypeEnum: %v", value)
	}
	if enum, exists := areaTypeEnums[label]; exists {
		*a = enum
		return nil
	}
	return fmt.Errorf("无效的 AreaTypeEnum label: %s", label)
}

func (a AreaTypeEnum) Value() (driver.Value, error) {
	return a.Label, nil
}

// ==================== IdentifyTypeEnum 标识类型枚举 ====================

type IdentifyTypeEnum struct {
	Key  string `json:"key"`
	Desc string `json:"value"`
	Type string `json:"type"`
}

var (
	IdentifyVoltageQualified = IdentifyTypeEnum{
		Key:  "voltageQualified",
		Desc: "电压合格",
		Type: "Substation",
	}
	IdentifyLineNotOverload = IdentifyTypeEnum{
		Key:  "LineNotOverload",
		Desc: "线路不过载",
		Type: "Line",
	}
	IdentifyGreenPowerSupply = IdentifyTypeEnum{
		Key:  "greenPowerSupply",
		Desc: "100%绿电供应",
		Type: "Substation",
	}
	IdentifyNightGreen = IdentifyTypeEnum{
		Key:  "nightGreen",
		Desc: "夜间绿电",
		Type: "",
	}
	IdentifyExchangePower = IdentifyTypeEnum{
		Key:  "exchangePower",
		Desc: "交换功率平滑",
		Type: "Line",
	}
	IdentifyTransformerNotOver = IdentifyTypeEnum{
		Key:  "transformerNotOver",
		Desc: "配变不重过载",
		Type: "Courts",
	}
	IdentifyEnergyConsumption = IdentifyTypeEnum{
		Key:  "energyConsumption",
		Desc: "新能源消纳",
		Type: "Courts",
	}
	IdentifyEconomicObjectives = IdentifyTypeEnum{
		Key:  "economicObjectives",
		Desc: "经济性目标",
		Type: "Mini_Network",
	}
)

var identifyTypeEnums = map[string]IdentifyTypeEnum{
	"voltageQualified":   IdentifyVoltageQualified,
	"LineNotOverload":    IdentifyLineNotOverload,
	"greenPowerSupply":   IdentifyGreenPowerSupply,
	"nightGreen":         IdentifyNightGreen,
	"exchangePower":      IdentifyExchangePower,
	"transformerNotOver": IdentifyTransformerNotOver,
	"energyConsumption":  IdentifyEnergyConsumption,
	"economicObjectives": IdentifyEconomicObjectives,
	// 数据库下划线格式兼容
	"VOLTAGE_QUALIFIED":    IdentifyVoltageQualified,
	"LINE_NOT_OVERLOAD":    IdentifyLineNotOverload,
	"GREEN_POWER_SUPPLY":   IdentifyGreenPowerSupply,
	"NIGHT_GREEN":          IdentifyNightGreen,
	"EXCHANGE_POWER":       IdentifyExchangePower,
	"TRANSFORMER_NOT_OVER": IdentifyTransformerNotOver,
	"ENERGY_CONSUMPTION":   IdentifyEnergyConsumption,
	"ECONOMIC_OBJECTIVES":  IdentifyEconomicObjectives,
}

func (i *IdentifyTypeEnum) UnmarshalJSON(data []byte) error {
	var key string
	if err := json.Unmarshal(data, &key); err != nil {
		return err
	}
	if enum, exists := identifyTypeEnums[key]; exists {
		*i = enum
		return nil
	}
	return fmt.Errorf("无效的 IdentifyTypeEnum key: %s", key)
}

func (i IdentifyTypeEnum) MarshalJSON() ([]byte, error) {
	return json.Marshal(i.Key)
}

func (i *IdentifyTypeEnum) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	key, ok := value.(string)
	if !ok {
		return fmt.Errorf("无法扫描 IdentifyTypeEnum: %v", value)
	}
	if key == "" {
		return nil
	}
	if enum, exists := identifyTypeEnums[key]; exists {
		*i = enum
		return nil
	}
	return fmt.Errorf("无效的 IdentifyTypeEnum key: %s", key)
}

func (i IdentifyTypeEnum) Value() (driver.Value, error) {
	return i.Key, nil
}

// ==================== AllotTypeEnum 分配方式枚举 ====================

type AllotTypeEnum struct {
	Key  string `json:"key"`
	Desc string `json:"value"`
}

var (
	AllotAdjustAllot = AllotTypeEnum{
		Key:  "ADJUST_ALLOT",
		Desc: "按可调能力分配",
	}
	AllotAdjustMean = AllotTypeEnum{
		Key:  "ADJUST_MEAN",
		Desc: "按可调能力轮控",
	}
)

var allotTypeEnums = map[string]AllotTypeEnum{
	// 数据库下划线格式兼容
	"ADJUST_ALLOT": AllotAdjustAllot,
	"ADJUST_MEAN":  AllotAdjustMean,
}

func (a *AllotTypeEnum) UnmarshalJSON(data []byte) error {
	var key string
	if err := json.Unmarshal(data, &key); err != nil {
		return err
	}
	if enum, exists := allotTypeEnums[key]; exists {
		*a = enum
		return nil
	}
	return fmt.Errorf("无效的 AllotTypeEnum key: %s", key)
}

func (a AllotTypeEnum) MarshalJSON() ([]byte, error) {
	return json.Marshal(a.Key)
}

func (a *AllotTypeEnum) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	key, ok := value.(string)
	if !ok {
		return fmt.Errorf("无法扫描 AllotTypeEnum: %v", value)
	}
	if enum, exists := allotTypeEnums[key]; exists {
		*a = enum
		return nil
	}
	return fmt.Errorf("无效的 AllotTypeEnum key: %s", key)
}

func (a AllotTypeEnum) Value() (driver.Value, error) {
	return a.Key, nil
}

// ==================== PriorityTypeEnum 优先级枚举 ====================

type PriorityTypeEnum struct {
	Name string `json:"name"`
	Code int    `json:"code"`
}

var (
	PriorityOne   = PriorityTypeEnum{Name: "优先级(1)", Code: 1}
	PriorityTwo   = PriorityTypeEnum{Name: "优先级(2)", Code: 2}
	PriorityThree = PriorityTypeEnum{Name: "优先级(3)", Code: 3}
	PriorityFour  = PriorityTypeEnum{Name: "优先级(4)", Code: 4}
)

var priorityTypeEnums = map[int]PriorityTypeEnum{
	1: PriorityOne,
	2: PriorityTwo,
	3: PriorityThree,
	4: PriorityFour,
}

// 字符串到枚举的映射（用于数据库字符串格式）
var priorityTypeEnumsByString = map[string]PriorityTypeEnum{
	"ONE":   PriorityOne,
	"TWO":   PriorityTwo,
	"THREE": PriorityThree,
	"FOUR":  PriorityFour,
}

func (p *PriorityTypeEnum) UnmarshalJSON(data []byte) error {
	// 先尝试解析为 int（Code）
	var code int
	if err := json.Unmarshal(data, &code); err == nil {
		if enum, exists := priorityTypeEnums[code]; exists {
			*p = enum
			return nil
		}
		return fmt.Errorf("无效的 PriorityTypeEnum code: %d", code)
	}

	// 再尝试解析为字符串（Name）
	var name string
	if err := json.Unmarshal(data, &name); err == nil {
		if enum, exists := priorityTypeEnumsByString[name]; exists {
			*p = enum
			return nil
		}
		return fmt.Errorf("无效的 PriorityTypeEnum name: %s", name)
	}

	return fmt.Errorf("无效的 PriorityTypeEnum: %s", string(data))
}

func (p PriorityTypeEnum) MarshalJSON() ([]byte, error) {
	return json.Marshal(p.Code)
}

func (p *PriorityTypeEnum) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	var code int
	switch v := value.(type) {
	case int64:
		code = int(v)
		if enum, exists := priorityTypeEnums[code]; exists {
			*p = enum
			return nil
		}
		return fmt.Errorf("无效的 PriorityTypeEnum code: %d", code)
	case int:
		code = v
		if enum, exists := priorityTypeEnums[code]; exists {
			*p = enum
			return nil
		}
		return fmt.Errorf("无效的 PriorityTypeEnum code: %d", code)
	case string:
		if enum, exists := priorityTypeEnumsByString[v]; exists {
			*p = enum
			return nil
		}
		return fmt.Errorf("无效的 PriorityTypeEnum string: %s", v)
	default:
		return fmt.Errorf("无法扫描 PriorityTypeEnum: %v", value)
	}
}

func (p PriorityTypeEnum) Value() (driver.Value, error) {
	if p.Code == 0 {
		return nil, nil
	}
	return int64(p.Code), nil
}

// ==================== ConditionTypeEnum 边界条件枚举 ====================
// 数据库存储值为 GE/LE/GEEQ/LEEQ/EQ，与 Java 枚举保持一致

type ConditionTypeEnum string

const (
	ConditionGE   ConditionTypeEnum = "GE"    // 大于 >
	ConditionLE   ConditionTypeEnum = "LE"    // 小于 <
	ConditionGEEQ ConditionTypeEnum = "GE_EQ" // 大于等于 >=
	ConditionLEEQ ConditionTypeEnum = "LE_EQ" // 小于等于 <=
	ConditionEQ   ConditionTypeEnum = "EQ"    // 等于 ==
)

// ConditionTypeEnumSymbolMap 枚举值到数学符号的映射
var ConditionTypeEnumSymbolMap = map[ConditionTypeEnum]string{
	ConditionGE:   ">",
	ConditionLE:   "<",
	ConditionGEEQ: ">=",
	ConditionLEEQ: "<=",
	ConditionEQ:   "==",
}

// ConditionTypeEnumValueMap 支持多种输入格式的映射（用于 JSON 反序列化）
var ConditionTypeEnumValueMap = map[string]ConditionTypeEnum{
	// 英文缩写（数据库存储格式，带下划线）
	"GE":    ConditionGE,
	"LE":    ConditionLE,
	"GE_EQ": ConditionGEEQ,
	"LE_EQ": ConditionLEEQ,
	"EQ":    ConditionEQ,
	// 兼容旧格式（不带下划线）
	"GEEQ": ConditionGEEQ,
	"LEEQ": ConditionLEEQ,
	// 数学符号（表达式计算格式）
	">":  ConditionGE,
	"<":  ConditionLE,
	">=": ConditionGEEQ,
	"<=": ConditionLEEQ,
	"==": ConditionEQ,
}

func (c *ConditionTypeEnum) UnmarshalJSON(data []byte) error {
	var name string
	if err := json.Unmarshal(data, &name); err != nil {
		return err
	}
	if enum, exists := ConditionTypeEnumValueMap[name]; exists {
		*c = enum
		return nil
	}
	return fmt.Errorf("无效的 ConditionTypeEnum: %s", name)
}

func (c ConditionTypeEnum) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(c))
}

// Symbol 获取枚举对应的数学符号（用于表达式计算）
func (c *ConditionTypeEnum) Symbol() string {
	if c == nil {
		return ""
	}
	if symbol, exists := ConditionTypeEnumSymbolMap[*c]; exists {
		return symbol
	}
	return string(*c)
}

// ==================== BreakerStatusTypeEnum 设备状态枚举 ====================
// 对应Java的StatusType，用于电压/电流状态判断

type BreakerStatusTypeEnum string

const (
	StatusOverVol BreakerStatusTypeEnum = "OVER_VOL"
	StatusOverCur BreakerStatusTypeEnum = "OVER_CURRENT"
	StatusLowVol  BreakerStatusTypeEnum = "LOW_VOL"
	StatusNormal  BreakerStatusTypeEnum = "NORMAL"
)

// ==================== StatusTypeEnum 启用状态枚举 ====================
// 数据库存储值为 RUN/STOP，与 Java 枚举保持一致

type StatusTypeEnum string

const (
	StatusRun  StatusTypeEnum = "RUN"
	StatusStop StatusTypeEnum = "STOP"
)

// StatusTypeEnumNameMap 枚举值到中文名称的映射
var StatusTypeEnumNameMap = map[StatusTypeEnum]string{
	StatusRun:  "投入",
	StatusStop: "退出",
}

// StatusTypeEnumValueMap 中文名称到枚举值的映射（用于 JSON 反序列化）
var StatusTypeEnumValueMap = map[string]StatusTypeEnum{
	"投入":   StatusRun,
	"退出":   StatusStop,
	"RUN":  StatusRun,
	"STOP": StatusStop,
}

func (s *StatusTypeEnum) UnmarshalJSON(data []byte) error {
	var name string
	if err := json.Unmarshal(data, &name); err != nil {
		return err
	}
	if enum, exists := StatusTypeEnumValueMap[name]; exists {
		*s = enum
		return nil
	}
	return fmt.Errorf("无效的 StatusTypeEnum: %s", name)
}

func (s StatusTypeEnum) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(s))
}

// Name 获取枚举的中文名称
func (s StatusTypeEnum) Name() string {
	if name, exists := StatusTypeEnumNameMap[s]; exists {
		return name
	}
	return string(s)
}

// ==================== RunModeEnum 运行模式枚举 ====================

type RunModeEnum string

const (
	RunModeACNetwork   RunModeEnum = "交流联网"
	RunModeIndependent RunModeEnum = "独立运行"
)

var runModeEnums = map[string]RunModeEnum{
	"交流联网": RunModeACNetwork,
	"独立运行": RunModeIndependent,
}

func (r *RunModeEnum) UnmarshalJSON(data []byte) error {
	var name string
	if err := json.Unmarshal(data, &name); err != nil {
		return err
	}
	if enum, exists := runModeEnums[name]; exists {
		*r = enum
		return nil
	}
	return fmt.Errorf("无效的 RunModeEnum: %s", name)
}

func (r RunModeEnum) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(r))
}

// ==================== InvestEnum 投入退出枚举 ====================

type InvestEnum string

const (
	InvestInput InvestEnum = "投入"
	InvestQuit  InvestEnum = "退出"
)

var investEnums = map[string]InvestEnum{
	"投入": InvestInput,
	"退出": InvestQuit,
}

func (i *InvestEnum) UnmarshalJSON(data []byte) error {
	var name string
	if err := json.Unmarshal(data, &name); err != nil {
		return err
	}
	if enum, exists := investEnums[name]; exists {
		*i = enum
		return nil
	}
	return fmt.Errorf("无效的 InvestEnum: %s", name)
}

func (i InvestEnum) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(i))
}

// ==================== ControlTypeEnum 控制类型枚举 ====================

type ControlTypeEnum string

const (
	ControlAuto   ControlTypeEnum = "自动控制"
	ControlManual ControlTypeEnum = "手动控制"
)

var controlTypeEnums = map[string]ControlTypeEnum{
	"自动控制": ControlAuto,
	"手动控制": ControlManual,
}

func (c *ControlTypeEnum) UnmarshalJSON(data []byte) error {
	var name string
	if err := json.Unmarshal(data, &name); err != nil {
		return err
	}
	if enum, exists := controlTypeEnums[name]; exists {
		*c = enum
		return nil
	}
	return fmt.Errorf("无效的 ControlTypeEnum: %s", name)
}

func (c ControlTypeEnum) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(c))
}

// ==================== EquipmentTypeEnum 设备类型枚举 ====================

type EquipmentTypeEnum struct {
	Label       int    `json:"label"`
	Name        string `json:"name"`
	Description string `json:"description"`
	JavaName    string `json:"-"`
}

var (
	TRANSFORMER = EquipmentTypeEnum{
		Label:       10001,
		Name:        "PowerTransformer",
		Description: "变压器",
		JavaName:    "TRANSFORMER",
	}
	NORMAL_LOAD = EquipmentTypeEnum{
		Label:       10006,
		Name:        "EnergyConsumer",
		Description: "负荷",
		JavaName:    "NORMAL_LOAD",
	}
	BREAKER = EquipmentTypeEnum{
		Label:       10007,
		Name:        "Breaker",
		Description: "断路器",
		JavaName:    "BREAKER",
	}
	PHOTOVOLTAIC = EquipmentTypeEnum{
		Label:       10012,
		Name:        "SolarPower",
		Description: "光伏",
		JavaName:    "PHOTOVOLTAIC",
	}
	BIOGAS = EquipmentTypeEnum{
		Label:       10013,
		Name:        "BiogasPower",
		Description: "沼气",
		JavaName:    "BIOGAS",
	}
	STORAGE = EquipmentTypeEnum{
		Label:       10014,
		Name:        "EnergyStorage",
		Description: "储能",
		JavaName:    "STORAGE",
	}
	CHARGING = EquipmentTypeEnum{
		Label:       10017,
		Name:        "ChargingGun",
		Description: "充电枪",
		JavaName:    "CHARGING",
	}
	QYCOMMBOARD = EquipmentTypeEnum{
		Label:       100002,
		Name:        "QYCommBoard",
		Description: "柔直装置",
		JavaName:    "QYCOMMBOARD",
	}
	WIND = EquipmentTypeEnum{
		Label:       10011,
		Name:        "WindPower",
		Description: "风机",
		JavaName:    "WIND",
	}
	SCU_APP = EquipmentTypeEnum{
		Label:       100090,
		Name:        "VisualAnalysis",
		Description: "SCU可视化APP",
		JavaName:    "SCU_APP",
	}
	HVDC_FLEXANA = EquipmentTypeEnum{
		Label:       100118,
		Name:        "HvdcFlexana",
		Description: "柔直APP",
		JavaName:    "HVDC_FLEXANA",
	}
)

var equipmentTypeEnums = map[int]EquipmentTypeEnum{
	10001:  TRANSFORMER,
	10006:  NORMAL_LOAD,
	10007:  BREAKER,
	10011:  WIND,
	10012:  PHOTOVOLTAIC,
	10013:  BIOGAS,
	10014:  STORAGE,
	10017:  CHARGING,
	100002: QYCOMMBOARD,
	100090: SCU_APP,
	100118: HVDC_FLEXANA,
}

var equipmentTypeEnumsByName = map[string]EquipmentTypeEnum{
	"TRANSFORMER":  TRANSFORMER,
	"NORMAL_LOAD":  NORMAL_LOAD,
	"BREAKER":      BREAKER,
	"PHOTOVOLTAIC": PHOTOVOLTAIC,
	"BIOGAS":       BIOGAS,
	"STORAGE":      STORAGE,
	"CHARGING":     CHARGING,
	"QYCOMMBOARD":  QYCOMMBOARD,
	"WIND":         WIND,
	"SCU_APP":      SCU_APP,
	"HVDC_FLEXANA": HVDC_FLEXANA,
}

func (e *EquipmentTypeEnum) UnmarshalJSON(data []byte) error {
	// 先尝试按 int 解析（兼容旧数据）
	var typeCode int
	if err := json.Unmarshal(data, &typeCode); err == nil {
		if enum, exists := equipmentTypeEnums[typeCode]; exists {
			*e = enum
			return nil
		}
		return fmt.Errorf("无效的 EquipmentTypeEnum type: %d", typeCode)
	}

	// 再尝试按字符串（Java 枚举名）解析
	var javaName string
	if err := json.Unmarshal(data, &javaName); err != nil {
		return err
	}
	if enum, exists := equipmentTypeEnumsByName[javaName]; exists {
		*e = enum
		return nil
	}
	return fmt.Errorf("无效的 EquipmentTypeEnum name: %s", javaName)
}

func (e EquipmentTypeEnum) MarshalJSON() ([]byte, error) {
	return json.Marshal(e.JavaName)
}

func (e *EquipmentTypeEnum) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	var typeCode int
	switch v := value.(type) {
	case int64:
		typeCode = int(v)
	case int:
		typeCode = v
	default:
		return fmt.Errorf("无法扫描 EquipmentTypeEnum: %v", value)
	}
	if enum, exists := equipmentTypeEnums[typeCode]; exists {
		*e = enum
		return nil
	}
	return fmt.Errorf("无效的 EquipmentTypeEnum type: %d", typeCode)
}

func (e EquipmentTypeEnum) Value() (driver.Value, error) {
	return int64(e.Label), nil
}

// ==================== AssessTypeEnum 控制类型枚举（有功/无功控制） ====================

type AssessTypeEnum string

const (
	AssessActive   AssessTypeEnum = "ACTIVE"   // 有功控制
	AssessReactive AssessTypeEnum = "REACTIVE" // 无功控制
)

var assessTypeEnums = map[string]AssessTypeEnum{
	"ACTIVE":   AssessActive,
	"REACTIVE": AssessReactive,
}

func (a *AssessTypeEnum) UnmarshalJSON(data []byte) error {
	var name string
	if err := json.Unmarshal(data, &name); err != nil {
		return err
	}
	if enum, exists := assessTypeEnums[name]; exists {
		*a = enum
		return nil
	}
	return fmt.Errorf("无效的 AssessTypeEnum: %s", name)
}

func (a AssessTypeEnum) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(a))
}

func (a *AssessTypeEnum) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	name, ok := value.(string)
	if !ok {
		return fmt.Errorf("无法扫描 AssessTypeEnum: %v", value)
	}
	if enum, exists := assessTypeEnums[name]; exists {
		*a = enum
		return nil
	}
	return fmt.Errorf("无效的 AssessTypeEnum: %s", name)
}

func (a AssessTypeEnum) Value() (driver.Value, error) {
	return string(a), nil
}

// ==================== ControlStatusEnum 控制状态枚举 ====================

type ControlStatusEnum string

const (
	ControlStatusSuccess ControlStatusEnum = "SUCCESS"  // 成功
	ControlStatusFail    ControlStatusEnum = "FAIL"     // 失败
	ControlStatusRun     ControlStatusEnum = "RUN"      // 进行中
	ControlStatusTimeOut ControlStatusEnum = "TIME_OUT" // 超时
)

var controlStatusEnums = map[string]ControlStatusEnum{
	"SUCCESS":  ControlStatusSuccess,
	"FAIL":     ControlStatusFail,
	"RUN":      ControlStatusRun,
	"TIME_OUT": ControlStatusTimeOut,
}

func (c *ControlStatusEnum) UnmarshalJSON(data []byte) error {
	var name string
	if err := json.Unmarshal(data, &name); err != nil {
		return err
	}
	if enum, exists := controlStatusEnums[name]; exists {
		*c = enum
		return nil
	}
	return fmt.Errorf("无效的 ControlStatusEnum: %s", name)
}

func (c ControlStatusEnum) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(c))
}

func (c *ControlStatusEnum) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	name, ok := value.(string)
	if !ok {
		return fmt.Errorf("无法扫描 ControlStatusEnum: %v", value)
	}
	if enum, exists := controlStatusEnums[name]; exists {
		*c = enum
		return nil
	}
	return fmt.Errorf("无效的 ControlStatusEnum: %s", name)
}

func (c ControlStatusEnum) Value() (driver.Value, error) {
	return string(c), nil
}

// ==================== BalanceDispatchType 平衡调度类型枚举 ====================

type BalanceDispatchType string

const (
	BalanceDispatchToDown BalanceDispatchType = "TO_DOWN" // 下调
	BalanceDispatchToUp   BalanceDispatchType = "TO_UP"   // 上调
)

var balanceDispatchTypeEnums = map[string]BalanceDispatchType{
	"TO_DOWN": BalanceDispatchToDown,
	"TO_UP":   BalanceDispatchToUp,
}

func (b *BalanceDispatchType) UnmarshalJSON(data []byte) error {
	var name string
	if err := json.Unmarshal(data, &name); err != nil {
		return err
	}
	if enum, exists := balanceDispatchTypeEnums[name]; exists {
		*b = enum
		return nil
	}
	return fmt.Errorf("无效的 BalanceDispatchType: %s", name)
}

func (b BalanceDispatchType) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(b))
}

func (b *BalanceDispatchType) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	name, ok := value.(string)
	if !ok {
		return fmt.Errorf("无法扫描 BalanceDispatchType: %v", value)
	}
	// 处理空字符串情况
	if name == "" {
		*b = ""
		return nil
	}
	if enum, exists := balanceDispatchTypeEnums[name]; exists {
		*b = enum
		return nil
	}
	return fmt.Errorf("无效的 BalanceDispatchType: %s", name)
}

func (b BalanceDispatchType) Value() (driver.Value, error) {
	return string(b), nil
}
