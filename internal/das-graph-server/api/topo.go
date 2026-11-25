package api

// IslandDTO 岛屿数据传输对象
type IslandDTO struct {
	ID           string `json:"id"`
	MRID         string `json:"mrid"`
	Type         string `json:"type"`
	Name         string `json:"name"`
	IslandNo     int    `json:"islandNo"`
	BaseVoltage  string `json:"baseVoltage"`
	ElectricEnum string `json:"electricEnum"`
	// GraphID 所属图形id（对应 Java IslandDTO.graphId，来源节点 fileName 属性）。
	// 用于前端按图分组展示；未赋值时序列化为空字符串。
	GraphID string `json:"graphId,omitempty"`
	// YxForbidden 遥信是否被禁止（对应 Java IslandDTO.yxForbidden）。
	// 依赖遥信的人工置数标志 manualFlag，当前图服务遥信缓存未提供该字段，
	// 故暂由 LinkGraphIslandColorSimulation 填充。
	YxForbidden bool `json:"yxForbidden,omitempty"`
}

// LinkGraphIslandColorSimulationReqDTO 联络图着色仿真请求（对应 /color/linkGraphIslandColorSimulation）。
type LinkGraphIslandColorSimulationReqDTO struct {
	// Ids 待仿真的设备id列表；为空时服务返回空列表，不报错
	Ids []string `json:"ids"`
}

type PSRTypeDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

type NodeDTO struct {
	ID      string `json:"id"`
	MRID    string `json:"mRID"`
	Type    string `json:"type"`
	Name    string `json:"name"`
	GraphID string `json:"graphId"`
}

// FaultColorRespDTO 故障着色响应（对应 Java FaultColorRespDTO）。
//
// 上/下游以"故障点是否已被 DFS 访问"为界：
//   - FaultUpstream：从变电站母线段出发、到达故障点之前已访问的节点（不含故障点本身）；
//   - FaultDownstream：同图内其余未访问节点（含故障点本身，与 Java 行为一致）。
//
// 两者均不包含 ConnectivityNode 类型节点。
type FaultColorRespDTO struct {
	// FaultPoint 故障点节点（图中未命中该 ID 时为空）
	FaultPoint *NodeDTO `json:"faultPoint"`
	// FaultUpstream 故障上游着色节点集合
	FaultUpstream []*NodeDTO `json:"faultUpstream"`
	// FaultDownstream 故障下游着色节点集合
	FaultDownstream []*NodeDTO `json:"faultDownstream"`
}

// CloseRingNodeDTO 合环分析结果节点（对应 Java analysisCloseRing 返回的 NodeDTO 元素）。
type CloseRingNodeDTO struct {
	ID                      string `json:"id"`
	Name                    string `json:"name"`
	Type                    string `json:"type"`
	EquipmentContainer      string `json:"equipmentContainer"`
	EquipmentBelongtoFeeder string `json:"equipmentBelongtoFeeder"`
	MRID                    string `json:"mRID"`
	GraphID                 string `json:"graphId"`
}

type SwitchRelationship struct {
	Parent   *NodeDTO   `json:"parent"`
	Children []*NodeDTO `json:"children"`
}

// RunModeDTO 线路运行方式数据传输对象
type RunModeDTO struct {
	// Xlgd 线路供电运行方式
	Xlgd []*LinePowerSupply `json:"xlgd"`

	// Dlyx 独立运行方式，所有开关的正常状态
	Dlyx []int `json:"dlyx"`

	// Kgs 图内所有开关
	Kgs []DevsDTO `json:"kgs"`
}

// DevsDTO 开关设备信息DTO
type DevsDTO struct {
	// 开关设备的基本信息字段
	// 注意：这里需要根据实际的设备信息结构进行定义
	ID      string `json:"id"`
	Name    string `json:"name"`
	Type    string `json:"type"`
	Status  int    `json:"status"`
	MRID    string `json:"mrid"`
	GraphID string `json:"graphId"`
}

// LinePowerSupply 线路供电信息
type LinePowerSupply struct {
	// Line 线路名称
	Line string `json:"line"`

	// Status 设备状态
	Status []int `json:"status"`
}

type OutputSwitchBusbarSectionPair struct {
	Relationship map[string]string   `json:"relationship"`
	Nodes        map[string]*NodeDTO `json:"nodes"`
}

// SwitchDTO 对应Java的SwitchDTO，继承NodeDTO
type SwitchDTO struct {
	ID                        string            `json:"id"`
	MRID                      string            `json:"mRID"`
	Type                      string            `json:"type"`
	Name                      string            `json:"name"`
	GraphID                   string            `json:"graphId"`
	IsOpen                    bool              `json:"isOpen"`                    // 是否断开
	PsrTypeID                 string            `json:"psrTypeId"`                 // 设备子类型ID
	EquipmentContainerID      string            `json:"equipmentContainerId"`      // 父容器ID
	PointID                   string            `json:"pointId"`                   // 点位ID
	PointTypeID               string            `json:"pointTypeId"`               // 点位类型ID
	IsNormalOpen              bool              `json:"isNormalOpen"`              // 是否常开
	EquipmentBelongtoFeederID string            `json:"equipmentBelongtoFeederId"` // 所属馈线Id
	Properties                map[string]string `json:"properties"`                // 节点属性
}

func (s *SwitchDTO) FromMap(prop map[string]string) *SwitchDTO {
	s.ID = prop["id"]
	s.MRID = prop["mRID"]
	s.Name = prop["name"]
	s.Type = prop["type"]
	s.IsOpen = prop["open"] == "true"
	s.PsrTypeID = prop["PSRType"]
	s.EquipmentContainerID = prop["EquipmentContainer"]
	s.EquipmentBelongtoFeederID = prop["EquipmentBelongtoFeeder"]
	s.GraphID = prop["fileName"]
	s.PointID = prop["pointID"]
	s.PointTypeID = prop["pointTypeID"]
	s.IsNormalOpen = prop["normalOpen"] == "true"
	return s
}

// BalanceRespDTO 主动平衡拓扑查询返回结果
type BalanceRespDTO struct {
	CurrentNodeDTO     *NodeDTO `json:"currentNodeDTO"`     // 查询节点DTO
	TransformerNodeDTO *NodeDTO `json:"transformerNodeDTO"` // 台区变压器节点DTO
	SubstationDTO      *NodeDTO `json:"substationDTO"`      // 台区容器DTO
	Distance           float64  `json:"distance"`           // 当前查询节点到变压器的距离
}

type FeederDTO struct {
	NodeDTO
	MainFeederGraphId string `json:"mainFeederGraphId"`
}

type TopoRelationshipDTO struct {
	Nodes        map[string]*NodeDTO        `json:"nodes"`
	Relationship map[string]map[string]bool `json:"relationship"`
}

// DeviceElectricSideType 电气侧类型枚举
type DeviceElectricSideType string

const (
	// PowerSide 电源侧
	PowerSide DeviceElectricSideType = "POWER_SIDE"
	// LoadSide 负载侧
	LoadSide DeviceElectricSideType = "LOAD_SIDE"
)

// DeviceElectricSide 设备电气侧信息
type DeviceElectricSide struct {
	ID   string                 `json:"id"`
	Type DeviceElectricSideType `json:"type"`
	// 电源侧出线开关id
	PowerDeviceID string `json:"powerDeviceId"`
}
