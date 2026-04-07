package api

// IslandDTO 岛屿数据传输对象
type IslandDTO struct {
	ID   string `json:"id"`
	MRID string `json:"mrid"`
	Type string `json:"type"`
	Name string `json:"name"`

	IslandNo     int    `json:"islandNo"`
	BaseVoltage  string `json:"baseVoltage"`
	ElectricEnum string `json:"electricEnum"`
}

type PSRTypeDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

type EquipmentContainerDTO struct {
	BaseVoltage string `json:"BaseVoltage"`
	Substation  string `json:"Substation"`
	ID          string `json:"id"`
	Name        string `json:"name"`
	Type        string `json:"type"`
}
type NodeDTO struct {
	ID      string `json:"id"`
	MRID    string `json:"mRID"`
	Type    string `json:"type"`
	Name    string `json:"name"`
	GraphID string `json:"graphId"`
}
