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
