package history

// DtYc 遥测实时数据对象（Redis 存储格式）
type DtYc struct {
	// 唯一标识
	Mrid string `json:"mrid"`

	// 质量码
	Quality *int `json:"quality"`

	// 动态遥测值
	Value *float64 `json:"value"`
}
