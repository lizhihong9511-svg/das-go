package dto

/**
 * @author wangshuo1
 * @time 2026/6/12 09:47
 * @desc
 * @version 1.0
 */

// MinTransferBlock 最小转供块
type MinTransferBlock struct {
	BlockNo           int
	BlockLoad         float64
	ParentBlock       *MinTransferBlock
	ChildrenBlocks    []*MinTransferBlock
	Devices           map[string]struct{}
	PowerSourceDevice string
	LoadSideDevices   map[string]struct{}
	BoundaryDevices   map[string]struct{}
	HasTieSwitch      bool
	TieSwitchId       string
	TransferPathId    string
	AllocatedPathId   string
	InitialPathIds    map[string]struct{}
	PrevBlock         *MinTransferBlock
}

// NewMinTransferBlock 创建并初始化集合字段
func NewMinTransferBlock() *MinTransferBlock {
	return &MinTransferBlock{
		ChildrenBlocks:  make([]*MinTransferBlock, 0),
		Devices:         make(map[string]struct{}),
		LoadSideDevices: make(map[string]struct{}),
		BoundaryDevices: make(map[string]struct{}),
		InitialPathIds:  make(map[string]struct{}),
	}
}

// IsNoTieBlock 是否无联络设备块
func (m *MinTransferBlock) IsNoTieBlock() bool {
	return !m.HasTieSwitch
}

// IsAllocated 是否已分配
func (m *MinTransferBlock) IsAllocated() bool {
	return m.AllocatedPathId != ""
}

// IsInInitialPath 是否属于某路径的初始构建
func (m *MinTransferBlock) IsInInitialPath(pathId string) bool {
	if m.InitialPathIds == nil {
		return false
	}
	_, ok := m.InitialPathIds[pathId]
	return ok
}

// AddInitialPathId 添加初始路径标记
func (m *MinTransferBlock) AddInitialPathId(pathId string) {
	if m.InitialPathIds == nil {
		m.InitialPathIds = make(map[string]struct{})
	}
	m.InitialPathIds[pathId] = struct{}{}
}

// AddDevice 添加设备
func (m *MinTransferBlock) AddDevice(deviceId string) {
	if m.Devices == nil {
		m.Devices = make(map[string]struct{})
	}
	m.Devices[deviceId] = struct{}{}
}

// AddBoundaryDevice 添加边界设备
func (m *MinTransferBlock) AddBoundaryDevice(deviceId string) {
	if m.BoundaryDevices == nil {
		m.BoundaryDevices = make(map[string]struct{})
	}
	m.BoundaryDevices[deviceId] = struct{}{}
}

// BlockCollectResult 块收集结果
type BlockCollectResult struct {
	Devices          map[string]struct{}
	BoundarySwitches map[string]struct{}
}
