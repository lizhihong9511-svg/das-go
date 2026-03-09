package api

// MockLineBalanceVO 模拟馈线主动平衡调试请求参数
type MockLineBalanceVO struct {
	// 区域ID
	AreaID string `json:"areaId"`

	// 区域类型
	AreaType string `json:"areaType"`

	// 调节值
	AdjustValue float32 `json:"adjustValue"`

	// 调节方向
	AdjustDirection string `json:"adjustDirection"`

	// 设备列表
	Devices []*MockDevice `json:"devices"`
}

// MockDevice 模拟设备信息
type MockDevice struct {
	// 设备ID
	DeviceID string `json:"deviceId"`

	// 设备名称
	DeviceName string `json:"deviceName"`

	// 设备类型
	DeviceType string `json:"deviceType"`

	// 当前值
	CurrentValue float32 `json:"currentValue"`

	// 目标值
	TargetValue float32 `json:"targetValue"`
}
