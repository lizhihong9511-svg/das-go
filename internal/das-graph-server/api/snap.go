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
