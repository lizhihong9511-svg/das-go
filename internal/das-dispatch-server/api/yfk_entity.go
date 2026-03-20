package api

// PowerInfo 功率信息
type PowerInfo struct {
	LoadPac         *float64 `json:"loadPac"`         // 负荷功率
	PhotovoltaicPac *float64 `json:"photovoltaicPac"` // 光伏发电功率
	StoragePac      *float64 `json:"storagePac"`      // 储能功率
	TransformerPac  *float64 `json:"transformerPac"`  // 配变功率
}
