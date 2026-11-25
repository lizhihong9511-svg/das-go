package api

import "time"

// SimulationLogPageResult 仿真日志分页结果
type SimulationLogPageResult struct {
	// Records 数据列表
	Records []*SimulationLog `json:"rows"`
	// Page 当前页码
	Page int `json:"page"`
	// Size 每页大小
	Size int `json:"size"`
	// Total 总记录数
	Total int64 `json:"total"`
}

// StatisticsLogVO 仿真日志统计VO
type StatisticsLogVO struct {
	// TotalCount 总记录数
	TotalCount int64 `json:"totalCount"`

	// SuccessCount 成功记录数
	SuccessCount int64 `json:"successCount"`

	// FailCount 失败记录数
	FailCount int64 `json:"failCount"`

	// SuccessRate 成功率
	SuccessRate float64 `json:"successRate"`

	// SimulateTime 仿真时间
	SimulateTime time.Time `json:"simulateTime"`

	// NormalBreaker 正常开关数
	NormalBreaker int `json:"normalBreaker"`

	// AbnormalBreaker 异常开关数
	AbnormalBreaker int `json:"abnormalBreaker"`

	// NormalRadioArea 正常台区数（变压器）
	NormalRadioArea int `json:"normalRadioArea"`

	// AbnormalRadioArea 异常台区数（变压器）
	AbnormalRadioArea int `json:"abnormalRadioArea"`
}

// CalcReqDTO 潮流计算请求DTO
// 对应 Java 的 CalcReqDTO（calcByGraphId 方法入参），与 Java 版本保持一致
type CalcReqDTO struct {
	// GraphId 图形ID
	GraphId string `json:"graphId"`

	// FeederMaxRatedCurrent 馈线最大额定电流(kA)
	FeederMaxRatedCurrent *float64 `json:"feederMaxRatedCurrent"`

	// TransformerList 变压器参数
	TransformerList []*TransformerItemDTO `json:"transformerList"`

	// StorageItemDTOList 储能参数
	StorageItemDTOList []*StorageItemDTO `json:"storageItemDTOList"`
}

// TransformerItemDTO 变压器参数
// 对应 Java 的 CalcReqDTO.TransformerItemDTO，与 Java 版本保持一致
type TransformerItemDTO struct {
	// ID 变压器ID（设备mrid）
	ID string `json:"id"`

	// P 有功功率(mW)，正数为送电，负数为返送
	P *float64 `json:"p"`

	// Q 无功功率(mVar)
	Q *float64 `json:"q"`
}

// StorageItemDTO 储能参数
// 对应 Java 的 CalcReqDTO.StorageItemDTO，与 Java 版本保持一致
type StorageItemDTO struct {
	// ID 储能ID（设备mrid）
	ID string `json:"id"`

	// P 有功(mW)
	P *float64 `json:"p"`

	// Q 无功(mVar)
	Q *float64 `json:"q"`

	// MaxP 最大可调能力P(mW)
	MaxP *float64 `json:"maxP"`

	// MaxQ 最大可调能力Q(mVar)
	MaxQ *float64 `json:"maxQ"`

	// MinP 最小可调能力P(mW)
	MinP *float64 `json:"minP"`

	// MinQ 最小可调能力Q(mVar)
	MinQ *float64 `json:"minQ"`
}

// CalcReqHostDTO 主站/宿主计算请求DTO
// 对应 Java 的 CalcReqHostDTO（继承 CalcReqDTO），JSON 序列化时父类字段平铺到同一层级
type CalcReqHostDTO struct {
	// 继承 CalcReqDTO 的字段：graphId、feederMaxRatedCurrent、transformerList、storageItemDTOList
	CalcReqDTO

	// ExtGridMaxIKa 馈线最大额定电流(kA)
	ExtGridMaxIKa *float64 `json:"ext_grid_max_i_ka"`

	// LoadingLimitPct 线路允许最大负载率
	LoadingLimitPct *float64 `json:"loading_limit_pct"`

	// ExtGridLoadingLimitPct 平衡节点允许最大负载率
	ExtGridLoadingLimitPct *float64 `json:"ext_grid_loading_limit_pct"`

	// VmPuMin 电压越下限
	VmPuMin *float64 `json:"vm_pu_min"`

	// VmPuMax 电压越上限
	VmPuMax *float64 `json:"vm_pu_max"`

	// StepMw 光伏调节步长
	StepMw *float64 `json:"step_mw"`

	// MaxPMwPerNode 每个节点光伏最大功率
	MaxPMwPerNode *float64 `json:"max_p_mw_per_node"`

	// MaxIter 最大迭代次数
	MaxIter *float64 `json:"max_iter"`

	// PvNodes 所要安装的bus位置
	PvNodes []string `json:"pv_nodes"`
}

// PowerFlowRes 潮流计算结果项
// 对应 Java 的 PowerFlowRes，与 Java 版本保持一致
type PowerFlowRes struct {
	// Mrid 设备mrid
	Mrid string `json:"mrid"`

	// Name 设备名称
	Name string `json:"name"`

	// Type 设备类型
	Type string `json:"type"`

	// Current 设备电流
	Current *float64 `json:"current"`

	// Voltage 设备电压
	Voltage *float64 `json:"voltage"`

	// Power 设备功率
	Power *float64 `json:"power"`

	// ReactivePower 设备无功
	ReactivePower *float64 `json:"reactivePower"`

	// LoadFactor 设备负载率
	LoadFactor *float64 `json:"loadFactor"`
}

// CalcReqHostVO 主站容量计算结果VO
// 对应 Java 的 CalcReqHostVO，与 Java 版本保持一致
type CalcReqHostVO struct {
	// ExtGridIKaAtMax 平衡节点电流
	ExtGridIKaAtMax *float64 `json:"ext_grid_i_ka_at_max"`

	// ExtGridLoadingPctAtMax 平衡节点负载
	ExtGridLoadingPctAtMax *float64 `json:"ext_grid_loading_pct_at_max"`

	// MaxPvPerNode 每个节点最大功率
	MaxPvPerNode []*PerNodeVO `json:"max_pv_per_node"`

	// PowerFlow 潮流结果
	PowerFlow []*PowerFlowResultVO `json:"power_flow"`

	// TotalMaxPMw 总注入功率
	TotalMaxPMw *float64 `json:"total_max_p_mw"`
}

// PerNodeVO 节点最大功率明细
// 对应 Java 的 CalcReqHostVO.PerNodeVO，与 Java 版本保持一致
type PerNodeVO struct {
	// BusName 节点名称
	BusName string `json:"bus_name"`

	// PMw 有功功率(mW)
	PMw *float64 `json:"p_mw"`

	// BindingConstraint 约束条件
	BindingConstraint string `json:"binding_constraint"`
}

// BusInputDTO 母线节点输入参数
// 对应 Java 的 BusInputDTO，与 Java 版本保持一致
type BusInputDTO struct {
	// Name 母线节点名称，唯一标识
	Name string `json:"name"`

	// VnKv 节点额定电压，单位 kV
	VnKv *float64 `json:"vn_kv"`
}

// ExtGridInputDTO 外部电网（平衡节点）输入参数
// 对应 Java 的 ExtGridInputDTO，与 Java 版本保持一致
type ExtGridInputDTO struct {
	// Name 外部电网名称
	Name string `json:"name"`

	// BusName 所连接的母线节点名称
	BusName string `json:"bus_name"`

	// VmPu 平衡节点电压标幺值 pu
	VmPu *float64 `json:"vm_pu"`
}

// TrafoInputDTO 配变输入参数（pandapower模型参数）
// 对应 Java 的 TrafoInputDTO，与 Java 版本保持一致
type TrafoInputDTO struct {
	// Name 变压器名称
	Name string `json:"name"`

	// HvBusName 高压侧所接母线名称
	HvBusName string `json:"hv_bus_name"`

	// LvBusName 低压侧所接母线名称
	LvBusName string `json:"lv_bus_name"`

	// SnMva 额定容量，单位 MVA
	SnMva *float64 `json:"sn_mva"`

	// VnHvKv 高压侧额定电压 kV
	VnHvKv *float64 `json:"vn_hv_kv"`

	// VnLvKv 低压侧额定电压 kV
	VnLvKv *float64 `json:"vn_lv_kv"`

	// VkPercent 短路电压百分比 %
	VkPercent *float64 `json:"vk_percent"`

	// VkrPercent 短路电阻百分比 %
	VkrPercent *float64 `json:"vkr_percent"`

	// PfeKw 铁耗（空载损耗）单位 kW
	PfeKw *float64 `json:"pfe_kw"`

	// I0Percent 空载电流百分比 %
	I0Percent *float64 `json:"i0_percent"`
}

// LineInputDTO 架空/电缆线路输入参数
// 对应 Java 的 LineInputDTO，与 Java 版本保持一致
type LineInputDTO struct {
	// Name 线路名称编号
	Name string `json:"name"`

	// FromBusName 线路首端母线名称
	FromBusName string `json:"from_bus_name"`

	// ToBusName 线路末端母线名称
	ToBusName string `json:"to_bus_name"`

	// LengthKm 线路长度 km
	LengthKm *float64 `json:"length_km"`

	// ROhmPerKm 单位长度电阻 Ω/km
	ROhmPerKm *float64 `json:"r_ohm_per_km"`

	// XOhmPerKm 单位长度电抗 Ω/km
	XOhmPerKm *float64 `json:"x_ohm_per_km"`

	// CNfPerKm 单位长度对地电容 nF/km
	CNfPerKm *float64 `json:"c_nf_per_km"`

	// MaxIKa 线路允许最大载流量 kA
	MaxIKa *float64 `json:"max_i_ka"`
}

// LoadInputDTO 负荷节点输入参数
// 对应 Java 的 LoadInputDTO，与 Java 版本保持一致
type LoadInputDTO struct {
	// Name 负荷名称
	Name string `json:"name"`

	// BusName 负荷挂靠的母线节点名称
	BusName string `json:"bus_name"`

	// PMw 负荷有功功率 MW
	PMw *float64 `json:"p_mw"`

	// QMvar 负荷无功功率 Mvar
	QMvar *float64 `json:"q_mvar"`
}

// SgenInputDTO 发电节点输入参数
// 对应 Java 的 SgenInputDTO，与 Java 版本保持一致
type SgenInputDTO struct {
	// Name 节点名称
	Name string `json:"name"`

	// BusName 节点挂靠的母线节点名称
	BusName string `json:"bus_name"`

	// PMw 节点有功功率 MW
	PMw *float64 `json:"p_mw"`

	// QMvar 节点无功功率 Mvar
	QMvar *float64 `json:"q_mvar"`
}

// PowerNetworkDTO 潮流计算网络参数
// 对应 Java 的 PowerNetworkDTO，与 Java 版本保持一致
type PowerNetworkDTO struct {
	// BusList 母线节点列表
	BusList []*BusInputDTO `json:"bus"`

	// ExtGridList 外部电网（平衡节点）列表
	ExtGridList []*ExtGridInputDTO `json:"ext_grid"`

	// TrafoList 配变列表
	TrafoList []*TrafoInputDTO `json:"trafo"`

	// LineList 线路列表
	LineList []*LineInputDTO `json:"line"`

	// LoadList 负荷列表
	LoadList []*LoadInputDTO `json:"load"`

	// SgenList 发电节点列表
	SgenList []*SgenInputDTO `json:"sgen"`
}

// CalcHostDTO 宿主容量计算请求参数
// 对应 Java 的 CalcHostDTO（extends PowerNetworkDTO），与 Java 版本保持一致
type CalcHostDTO struct {
	PowerNetworkDTO

	// ExtGridMaxIKa 馈线最大额定电流kA
	ExtGridMaxIKa *float64 `json:"ext_grid_max_i_ka"`

	// LoadingLimitPct 线路允许最大负载率
	LoadingLimitPct *float64 `json:"loading_limit_pct"`

	// ExtGridLoadingLimitPct 平衡节点允许最大负载率
	ExtGridLoadingLimitPct *float64 `json:"ext_grid_loading_limit_pct"`

	// VmPuMin 电压越下限
	VmPuMin *float64 `json:"vm_pu_min"`

	// VmPuMax 电压越上限
	VmPuMax *float64 `json:"vm_pu_max"`

	// StepMw 光伏调节步长
	StepMw *float64 `json:"step_mw"`

	// MaxPMwPerNode 每个节点光伏最大功率
	MaxPMwPerNode *float64 `json:"max_p_mw_per_node"`

	// MaxIter 最大迭代次数
	MaxIter *float64 `json:"max_iter"`

	// PvNodes 所要安装的bus位置
	PvNodes []string `json:"pv_nodes"`
}

// CalcHostApiResult 宿主容量计算服务响应包装
// 对应 Java 的 CalcHostResult（{code, message, data} 结构），与 Java 版本保持一致
type CalcHostApiResult struct {
	// Code 返回码
	Code *int `json:"code"`

	// Message 提示信息
	Message string `json:"message"`

	// Data 宿主容量计算结果
	Data *CalcReqHostVO `json:"data"`
}

// BusVO 节点潮流计算结果
// 对应 Java 的 BusVO，与 Java 版本保持一致
type BusVO struct {
	// Name 节点名称
	Name string `json:"name"`

	// PMw 节点有功功率，单位MW；注入功率：发电机为正，负荷为负（出现开关取反）
	PMw *float64 `json:"p_mw"`

	// ITotalKa 节点总注入电流，单位kA；正值流出节点，负值流入节点
	ITotalKa *float64 `json:"i_total_ka"`

	// QMvar 节点无功功率，单位Mvar；注入无功，容性正，感性负
	QMvar *float64 `json:"q_mvar"`

	// VaDegree 节点电压相角，单位度(°)
	VaDegree *float64 `json:"va_degree"`

	// VmPu 节点电压标幺值 pu；实际电压=vm_pu * vn_kv
	VmPu *float64 `json:"vm_pu"`

	// VnKv 节点额定电压，单位kV
	VnKv *float64 `json:"vn_kv"`
}

// LineVO 线路潮流计算结果
// 对应 Java 的 LineVO，与 Java 版本保持一致
type LineVO struct {
	// IFromKa 线路送端（from侧）电流，单位kA
	IFromKa *float64 `json:"i_from_ka"`

	// IKa 线路电流幅值，单位kA
	IKa *float64 `json:"i_ka"`

	// IToKa 线路受端（to侧）电流，单位kA
	IToKa *float64 `json:"i_to_ka"`

	// LengthKm 线路长度，单位km
	LengthKm *float64 `json:"length_km"`

	// LoadingPercent 线路负载率 %；实际电流 / 额定载流量 *100
	LoadingPercent *float64 `json:"loading_percent"`

	// Name 线路名称编号
	Name string `json:"name"`

	// PFromMw from侧流出线路有功功率，单位MW
	PFromMw *float64 `json:"p_from_mw"`

	// PToMw to侧流出线路有功功率，单位MW
	PToMw *float64 `json:"p_to_mw"`

	// PlMw 线路有功损耗，单位MW；pl = p_from + p_to
	PlMw *float64 `json:"pl_mw"`

	// QFromMvar from侧流出线路无功功率，单位Mvar
	QFromMvar *float64 `json:"q_from_mvar"`

	// QToMvar to侧流出线路无功功率，单位Mvar
	QToMvar *float64 `json:"q_to_mvar"`

	// QlMvar 线路无功损耗，单位Mvar；ql = q_from + q_to
	QlMvar *float64 `json:"ql_mvar"`

	// VaFromDegree from侧母线电压相角，单位度
	VaFromDegree *float64 `json:"va_from_degree"`

	// VaToDegree to侧母线电压相角，单位度
	VaToDegree *float64 `json:"va_to_degree"`

	// VmFromPu from侧母线电压标幺值 pu
	VmFromPu *float64 `json:"vm_from_pu"`

	// VmToPu to侧母线电压标幺值 pu
	VmToPu *float64 `json:"vm_to_pu"`
}

// TrafoVO 变压器潮流计算结果
// 对应 Java 的 TrafoVO，与 Java 版本保持一致
type TrafoVO struct {
	// IHvKa 变压器高压侧电流，单位kA
	IHvKa *float64 `json:"i_hv_ka"`

	// ILvKa 变压器低压侧电流，单位kA
	ILvKa *float64 `json:"i_lv_ka"`

	// LoadingPercent 变压器负载率 %；视在功率 / 额定容量Sn *100；>100%代表过载
	LoadingPercent *float64 `json:"loading_percent"`

	// Name 变压器名称
	Name string `json:"name"`

	// PHvMw 高压侧有功功率，单位MW；流入变压器为正
	PHvMw *float64 `json:"p_hv_mw"`

	// PLvMw 低压侧有功功率，单位MW；流出变压器为正
	PLvMw *float64 `json:"p_lv_mw"`

	// PlMw 变压器有功损耗(铁损+铜损)，单位MW；pl = |p_hv| - |p_lv|
	PlMw *float64 `json:"pl_mw"`

	// QHvMvar 高压侧无功功率，单位Mvar
	QHvMvar *float64 `json:"q_hv_mvar"`

	// QLvMvar 低压侧无功功率，单位Mvar
	QLvMvar *float64 `json:"q_lv_mvar"`

	// QlMvar 变压器无功损耗，单位Mvar（励磁无功+漏抗无功）
	QlMvar *float64 `json:"ql_mvar"`

	// SnMva 变压器额定容量，单位MVA
	SnMva *float64 `json:"sn_mva"`

	// VaHvDegree 高压侧电压相角，单位度
	VaHvDegree *float64 `json:"va_hv_degree"`

	// VaLvDegree 低压侧电压相角，单位度
	VaLvDegree *float64 `json:"va_lv_degree"`

	// VmHvPu 高压侧电压标幺值 pu
	VmHvPu *float64 `json:"vm_hv_pu"`

	// VmLvPu 低压侧电压标幺值 pu
	VmLvPu *float64 `json:"vm_lv_pu"`

	// VnHvKv 高压侧额定电压，单位kV
	VnHvKv *float64 `json:"vn_hv_kv"`

	// VnLvKv 低压侧额定电压，单位kV
	VnLvKv *float64 `json:"vn_lv_kv"`
}

// PowerFlowResultVO 潮流计算结果
// 对应 Java 的 PowerFlowResultVO，与 Java 版本保持一致
type PowerFlowResultVO struct {
	// Bus 母线节点集合
	Bus []*BusVO `json:"bus"`

	// Line 线路集合（电缆/架空线）
	Line []*LineVO `json:"line"`

	// Trafo 变压器集合（配变）
	Trafo []*TrafoVO `json:"trafo"`
}

// CalcApiResult 潮流计算服务响应包装
// 对应 Java 的 CalcApiResult，与 Java 版本保持一致
type CalcApiResult struct {
	// Code 返回码
	Code *int `json:"code"`

	// Message 提示信息
	Message string `json:"message"`

	// Data 潮流计算结果
	Data *PowerFlowResultVO `json:"data"`
}
