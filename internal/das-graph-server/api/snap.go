package api

/**
 * @author wangshuo1
 * @version 1.0
 * @description: 拓扑快照服务DTO（对齐Java ut.das.module.topo.api 相关DTO）
 */

// DeviceYxData 设备遥信数据（对应Java ut.das.module.topo.api.toolbox.dto.DeviceYxData）
type DeviceYxData struct {
	// Mrid 设备标识
	Mrid string `json:"mrid"`
	// Quality 质量码
	Quality string `json:"quality"`
	// Value 遥信值
	Value string `json:"value"`
}

// SnapGraphNode 快照图节点（对应Java GraphNode，仅保留id与开关状态字段）
type SnapGraphNode struct {
	// Id 节点id（设备mrid）
	Id string `json:"id"`
	// Closed 开关合闸状态
	Closed bool `json:"closed"`
}

// SnapGraphDTO 快照图形（对应Java GraphDTO，仅保留节点id映射）
type SnapGraphDTO struct {
	// NodeIdMap 节点id → 节点
	NodeIdMap map[string]*SnapGraphNode `json:"nodeIdMap"`
}

// SnapIslandColorReqDTO 断面着色请求（对应 /snap/snapIslandColor 请求体）
//
// 注意：json tag 必须与下游客户端保持一致，见
// internal/pkg/httpclient/dasclient/snap.go 中 SnapIslandColor 的 reqBody。
type SnapIslandColorReqDTO struct {
	// SnapName 断面名称
	SnapName string `json:"snapName" binding:"required"`
	// YxData 设备遥信数据，用于覆盖断面文件中的开关开合状态
	YxData map[string]*DeviceYxData `json:"yxData"`
}

// ---------------------------------------------------------------------------
// 断面文件落盘结构（对应 Java ut.das.module.topo.api.toolbox.dto.GraphData）
//
// 这些类型只用于断面文件的序列化/反序列化，不对外暴露为 HTTP 契约，
// 因此与对外 DTO（SnapGraphDTO 等）分离，避免接口结构随文件格式变化而破坏。
// ---------------------------------------------------------------------------

// SnapFileNode 断面文件中的节点（对应 Java GraphNode）。
type SnapFileNode struct {
	// Id 节点id
	Id string `json:"id"`
	// Name 节点名称
	Name string `json:"name,omitempty"`
	// Type 节点类型（Breaker/Disconnector/BusbarSection/...）
	Type string `json:"type,omitempty"`
	// Labels 节点标签集合
	Labels map[string]bool `json:"labels,omitempty"`
	// Properties 节点属性（含 open/normalOpen/EquipmentContainer 等）
	Properties map[string]string `json:"properties,omitempty"`
}

// SnapFileRelationship 断面文件中的连接关系（对应 Java GraphRelationship）。
type SnapFileRelationship struct {
	// From 起点节点id
	From string `json:"from"`
	// To 终点节点id
	To string `json:"to"`
}

// SnapFileData 断面文件根结构（对应 Java GraphData）。
type SnapFileData struct {
	// GraphId 断面所属图形id
	GraphId string `json:"graphId"`
	// Nodes 节点列表
	Nodes []*SnapFileNode `json:"nodes"`
	// Relationships 连接关系列表
	Relationships []*SnapFileRelationship `json:"relationships"`
}

// SnapSwitchDTO 断面下的开关节点（对应 Java getSwitchesFromSnap 返回的 GraphNode）。
//
// 与 api.SwitchDTO 的区别：SwitchDTO 是实时图库场景的 DTO，其 PsrTypeID/PointID 等字段
// 依赖实时点位数据，断面文件并不包含。此处仅暴露断面文件中实际存在的字段。
type SnapSwitchDTO struct {
	// Id 开关id（设备mrid）
	Id string `json:"id"`
	// Name 开关名称
	Name string `json:"name,omitempty"`
	// Type 开关类型（Breaker/Disconnector/GroundDisconnector 等）
	Type string `json:"type,omitempty"`
	// Labels 节点标签集合
	Labels map[string]bool `json:"labels,omitempty"`
	// Properties 节点属性（含 open/normalOpen/EquipmentContainer 等）
	Properties map[string]string `json:"properties,omitempty"`
	// Closed 开关合闸状态（由落盘的 open 属性反推：open != "true" 即闭合）
	Closed bool `json:"closed"`
}
