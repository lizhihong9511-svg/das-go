package api

// YkReqDTO 遥控请求DTO
type YkReqDTO struct {
	MRID       string  `json:"mrid"`       // 采集点mrid
	Name       string  `json:"name"`       // 采集点名称
	Value      float64 `json:"value"`      // 遥控值
	DeviceId   string  `json:"deviceId"`   // 设备ID
	DeviceName string  `json:"deviceName"` // 设备名称
	Operator   string  `json:"operator"`   // 操作人
	Reason     string  `json:"reason"`     // 操作原因
	GraphId    string  `json:"graphId"`    // 监视图id
	UUID       string  `json:"uuid"`       // 遥控消息唯一ID
}
