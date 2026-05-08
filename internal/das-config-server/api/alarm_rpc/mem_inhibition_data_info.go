package alarm_rpc

// MemInhibitionDataInfo 告警抑制数据信息
// 用来记录实时库中关于告警抑制相关的数据，定时向实时库取以及拿当前的数据
// 对应Java: MemInhibitionDataInfo
type MemInhibitionDataInfo struct {
	// 需要设置的告警抑制时间，由客户端发送过来
	ForbitTime *int `json:"forbitTime"`
	// 设置当前告警抑制的时间戳
	TimeStamp *int64 `json:"timeStamp"`
	// 厂站唯一索引号
	StationMrid *string `json:"stationMrid"`
	// 点唯一索引号
	Mrid *string `json:"mrid"`
	// 点类型
	MridType *int `json:"mridType"`
}
