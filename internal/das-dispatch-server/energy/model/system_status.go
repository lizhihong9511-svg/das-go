package model

// SystemStatus 系统状态
// 存储调控时的系统状态数据
type SystemStatus struct {
	TransformerCurrentPower float64 // 配变当前功率
	PVCurrentPower          float64 // 光伏当前功率
	PVMaxPower              float64 // 光伏额定功率
	BiogasCurrentPower      float64 // 沼气当前功率
	BiogasMaxPossiblePower  float64 // 沼气额定功率
	EnergyCurrentPower      float64 // 储能当前功率
	EnergyStorageSOC        float64 // 储能SOC
	EnergyStorageRatedPower float64 // 储能额定功率
	TotalLoad               float64 // 总负荷
	LoadPower               float64 // 可控负荷功率
	LoadMinPower            float64 // 可控负荷最小功率
	LoadMaxPower            float64 // 可控负荷最大功率
	NeedCtl                 bool    // 是否需要调控
	CtlPower                float64 // 调控功率
	EnergyCtlPower          float64 // 储能调控功率
	BiogasCtlPower          float64 // 沼气调控功率
	LoadCtlPower            float64 // 可控负荷调控功率
}
