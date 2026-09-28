package api

// YxYcYkLockReqDTO 遥信遥测遥控封锁请求DTO
type YxYcYkLockReqDTO struct {
	Mrid       string `json:"mrid"`       // 采集点mrid
	Name       string `json:"name"`       // 采集点名称
	DeviceId   string `json:"deviceId"`   // 设备ID
	DeviceName string `json:"deviceName"` // 设备名称
	Operator   string `json:"operator"`   // 操作人
	Reason     string `json:"reason"`     // 操作原因
	GraphId    string `json:"graphId"`    // 监视图id
	SectionId  string `json:"sectionId"`  // 断面id
}

// YxYcYkUnLockReqDTO 遥信遥测遥控解锁请求DTO
type YxYcYkUnLockReqDTO struct {
	Mrid       string `json:"mrid"`       // 采集点mrid
	Name       string `json:"name"`       // 采集点名称
	DeviceId   string `json:"deviceId"`   // 设备ID
	DeviceName string `json:"deviceName"` // 设备名称
	Operator   string `json:"operator"`   // 操作人
	Reason     string `json:"reason"`     // 操作原因
	GraphId    string `json:"graphId"`    // 监视图id
	SectionId  string `json:"sectionId"`  // 断面id
}

// YxYcLockAndUnlockMQReqDTO MQ封锁/解锁请求DTO
type YxYcLockAndUnlockMQReqDTO struct {
	Operator string                `json:"operator"` // 操作员
	Token    string                `json:"token"`    // 令牌
	Code     string                `json:"code"`     // 请求代码
	Time     int64                 `json:"time"`     // 时间戳
	UUID     string                `json:"uuid"`     // 唯一标识符
	Data     []YxYcLockMQReqItem   `json:"data"`     // 数据项列表
}

// YxYcLockMQReqItem MQ请求数据项
type YxYcLockMQReqItem struct {
	Mrid     string `json:"mrid"`     // 采集点mrid
	MridType int    `json:"mridType"` // 标识类型：1是遥信，2是遥测
	Type     int    `json:"type"`     // 类型：0解封，1封锁
}

// YxYcLockRspInfo MQ封锁/解锁响应信息
type YxYcLockRspInfo struct {
	Code     string              `json:"code"`     // 请求代码
	Time     int64               `json:"time"`     // 时间戳
	Operator string              `json:"operator"` // 操作员
	UUID     string              `json:"uuid"`     // 唯一标识符
	Token    string              `json:"token"`    // 令牌
	Result   int                 `json:"result"`   // 结果：0-失败, 1-成功, 2-超时
	Reason   string              `json:"reason"`   // 原因
	Data     []YxYcLockRspData   `json:"data"`     // 响应数据列表
}

// YxYcLockRspData MQ响应数据项
type YxYcLockRspData struct {
	MridType int     `json:"mridType"` // 点类型(1是遥信, 2是遥测)
	Mrid     string  `json:"mrid"`     // 点唯一标识
	Type     int     `json:"type"`     // 封锁解锁类型:0：解锁、1：封锁
	Value    float64 `json:"value"`    // 值
	Result   int     `json:"result"`   // 结果：0-失败, 1-成功, 2-超时
	Reason   string  `json:"reason"`   // 原因
}
