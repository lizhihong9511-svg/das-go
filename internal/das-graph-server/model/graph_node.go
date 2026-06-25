package model

import (
	"strings"
)

// GraphBaseNode 图基础节点
type GraphBaseNode struct {
	ID         string
	Name       string
	Type       string
	Labels     map[string]bool   // 使用map模拟Set
	Properties map[string]string // 节点属性
}

func (n *GraphBaseNode) clone() *GraphBaseNode {
	clone := &GraphBaseNode{
		ID:   n.ID,
		Name: n.Name,
		Type: n.Type,
	}

	// 深拷贝 Labels
	if n.Labels != nil {
		clone.Labels = make(map[string]bool)
		for key, value := range n.Labels {
			clone.Labels[key] = value
		}
	}

	// 深拷贝 Properties
	if n.Properties != nil {
		clone.Properties = make(map[string]string)
		for key, value := range n.Properties {
			clone.Properties[key] = value
		}
	}

	return clone
}

// HasLabel 检查是否有指定标签
func (n *GraphBaseNode) HasLabel(label string) bool {
	if n.Labels == nil {
		return false
	}
	return n.Labels[label]
}
func (n *GraphBaseNode) AddLabel(label string) {
	if n.Labels == nil {
		n.Labels = make(map[string]bool)
	}
	n.Labels[label] = true
}

// SetProperty 设置属性
func (n *GraphBaseNode) SetProperty(key, value string) {
	if n.Properties == nil {
		n.Properties = make(map[string]string)
	}
	n.Properties[key] = value
}

// GetProperty 获取属性
func (n *GraphBaseNode) GetProperty(key string) string {
	if n.Properties == nil {
		return ""
	}
	return n.Properties[key]
}

// DeviceYxData 设备遥信数据
type DeviceYxData struct {
	// 设备MRID
	Mrid string `json:"mrid"`
	// 质量码
	Quality string `json:"quality" example:"1"`
	// 遥信值
	Value string `json:"value"`
}

// GraphNode 图节点
type GraphNode struct {
	*GraphBaseNode
	yxData map[string]*DeviceYxData
}

// NewGraphNode 创建新的GraphNode实例
func NewGraphNode(id, name, typ string) *GraphNode {
	node := &GraphNode{
		GraphBaseNode: &GraphBaseNode{
			ID:   id,
			Name: name,
			Type: typ,
		},
	}
	return node
}

func (n *GraphNode) CloneWithoutYxData() *GraphNode {
	clone := n.clone()
	return &GraphNode{GraphBaseNode: clone, yxData: nil}
}

// SetYxPropValue 设置遥信属性值
func (n *GraphNode) SetYxPropValue(typ string, data *DeviceYxData) {
	if n.yxData == nil {
		n.yxData = make(map[string]*DeviceYxData)
	}
	n.yxData[typ] = data
}

// GetYxPropValue 获取遥信属性值
func (n *GraphNode) GetYxPropValue(typ string) *DeviceYxData {
	if n.yxData == nil {
		return nil
	}
	if data, exists := n.yxData[typ]; exists {
		return data
	}
	return nil
}

// IsClosed 判断当前节点是否是闭合的
func (n *GraphNode) IsClosed() bool {
	if n.yxData == nil || n.yxData["SwitchPos"] == nil || n.yxData["SwitchPos"].Value == "" {
		// 无效给数据予默认值
		// 除联络开关和接地刀闸外其余设备默认都是闭合的
		return !n.IsLinkedSwitch() && n.Type != "GroundDisconnector"
	}
	switchYxProp := n.yxData["SwitchPos"]
	// 非开关节点，默认是闭合状态
	if !n.HasLabel("Switch") {
		return true
	}
	// 组合开关默认也是闭合的，该类设备没有采集数据
	if n.Type == "Disconnector" && strings.HasPrefix(n.ID, "PD_30600000_30500000_") {
		return true
	}

	// 判断质量码
	if switchYxProp.Quality == "1" {
		return switchYxProp.Value == "1"
	}
	// 无效给数据予默认值
	// 除联络开关和接地刀闸外其余设备默认都是闭合的
	return !n.IsLinkedSwitch() && n.Type != "GroundDisconnector"
}

// SetClosed 设置节点为闭合状态
func (n *GraphNode) SetClosed() {
	yxData := n.GetYxPropValue("SwitchPos")
	if yxData == nil {
		yxData = &DeviceYxData{
			Mrid: n.ID + ":SwitchPos",
		}
	}
	yxData.Quality = "1"
	yxData.Value = "1"
	n.SetYxPropValue("SwitchPos", yxData)

}
func (n *GraphNode) SetOpen() {
	yxData := n.GetYxPropValue("SwitchPos")
	if yxData == nil {
		yxData = &DeviceYxData{
			Mrid: n.ID + ":SwitchPos",
		}
	}
	yxData.Quality = "1"
	yxData.Value = "0"
	n.SetYxPropValue("SwitchPos", yxData)
}

// IsOutputSwitch 是否是出线开关
func (n *GraphNode) IsOutputSwitch() bool {
	if n.Type != "Breaker" {
		return false
	}
	equipmentContainer := n.GetProperty("EquipmentContainer")
	return strings.HasPrefix(equipmentContainer, "PD_30000000_")
}

// IsLinkedSwitch 是否是联络开关节点
func (n *GraphNode) IsLinkedSwitch() bool {
	// type = 'Disconnector' AND ID PD_30600000_开头的是组合开关，不算单独的开关
	// 这种通常是和断路器类型的开关组合在一起的，type = 'Breaker',ID 以PD_30500000_开头
	isCombineSwitch := n.Type == "Disconnector" && strings.HasPrefix(n.ID, "PD_30600000_30500000_")
	hasNormalOpen := n.GetProperty("normalOpen")
	return n.HasLabel("Switch") && !isCombineSwitch && hasNormalOpen == "true"
}

// IsPowerSource 是否是电源
func (n *GraphNode) IsPowerSource() bool {
	if n.Type != "BusbarSection" {
		return false
	}
	equipmentContainer := n.GetProperty("EquipmentContainer")
	return strings.HasPrefix(equipmentContainer, "PD_30000000_")
}

// GraphTreeNode 树形节点数据传输对象
type GraphTreeNode struct {
	// 继承 GraphNode 的字段
	*GraphNode
	// GraphTreeNode 特有字段
	ParentID string           `json:"parentId"`
	Children []*GraphTreeNode `json:"children"`
}
