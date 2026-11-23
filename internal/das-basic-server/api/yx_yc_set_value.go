package api

// YxSetReqDTO 遥信置位请求DTO
type YxSetReqDTO struct {
	DeviceId            string `json:"deviceId"`            // 设备ID
	DeviceName          string `json:"deviceName"`          // 设备名称
	Operator            string `json:"operator"`            // 操作人
	Reason              string `json:"reason"`              // 操作原因
	Value               int    `json:"value"`               // 遥信值
	Name                string `json:"name"`                // 点位名称
	SubregionMrid       string `json:"subregionMrid"`       // 子区域MRID
	FeederMrid          string `json:"feederMrid"`          // 馈线ID
	FeederName          string `json:"feederName"`          // 馈线名称
	PowerAreaMrid       string `json:"powerAreaMrid"`       // 供电区域MRID
	RadioAreaMrid       string `json:"radioAreaMrid"`       // 台区ID
	RadioAreaName       string `json:"radioAreaName"`       // 台区名称
	ElectricityUserMrid string `json:"electricityUserMrid"` // 用电用户MRID
	PointId             string `json:"pointId"`             // 点位ID
	StationMrid         string `json:"stationMrid"`         // 变电站ID
	StationName         string `json:"stationName"`         // 变电站名称
	GraphId             string `json:"graphId"`             // 图形ID
	Desc                string `json:"desc"`                // 描述
}

// YcSetReqDTO 遥测置数请求DTO
type YcSetReqDTO struct {
	PointId             string  `json:"pointId"`             // 点id
	PointType           string  `json:"pointType"`           // 点类型
	Operator            string  `json:"operator"`            // 操作人
	Reason              string  `json:"reason"`              // 操作原因
	Value               float64 `json:"value"`               // 遥测值
	Name                string  `json:"name"`                // 点位名称
	SubregionMrid       string  `json:"subregionMrid"`       // 子区域MRID
	FeederMrid          string  `json:"feederMrid"`          // 馈线ID
	FeederName          string  `json:"feederName"`          // 馈线名称
	PowerAreaMrid       string  `json:"powerAreaMrid"`       // 供电区域MRID
	RadioAreaMrid       string  `json:"radioAreaMrid"`       // 台区ID
	RadioAreaName       string  `json:"radioAreaName"`       // 台区名称
	ElectricityUserMrid string  `json:"electricityUserMrid"` // 用电用户MRID
	StationMrid         string  `json:"stationMrid"`         // 变电站ID
	StationName         string  `json:"stationName"`         // 变电站名称
	GraphId             string  `json:"graphId"`             // 图形ID
	DeviceId            string  `json:"deviceId"`            // 设备ID
	DeviceName          string  `json:"deviceName"`          // 设备名称
	Desc                string  `json:"desc"`                // 描述
}

// YxChangeWrapper3 遥信置位MQ请求包装器
type YxChangeWrapper3 struct {
	Code string                 `json:"code"` // 请求代码
	UUID string                 `json:"uuid"` // 唯一标识符
	Data []YxChangeWrapper3Item `json:"data"` // 数据项列表
}

// YxChangeWrapper3Item 遥信置位MQ请求数据项
type YxChangeWrapper3Item struct {
	Mrid     string `json:"mrid"`     // 点唯一标识
	MridType int    `json:"mridType"` // 标识类型：1是遥信
	Type     int    `json:"type"`     // 类型：1置位
	Value    int    `json:"value"`    // 值
}

// YcChangeWrapper3 遥测置数MQ请求包装器
type YcChangeWrapper3 struct {
	Code string                 `json:"code"` // 请求代码
	UUID string                 `json:"uuid"` // 唯一标识符
	Data []YcChangeWrapper3Item `json:"data"` // 数据项列表
}

// YcChangeWrapper3Item 遥测置数MQ请求数据项
type YcChangeWrapper3Item struct {
	Mrid     string  `json:"mrid"`     // 点唯一标识
	MridType int     `json:"mridType"` // 标识类型：2是遥测
	Type     int     `json:"type"`     // 类型：1置数
	Value    float64 `json:"value"`    // 值
}

// YxYcSetValueRspInfo 人工置数置位响应信息
type YxYcSetValueRspInfo struct {
	Code     string                `json:"code"`     // 请求代码
	Time     int64                 `json:"time"`     // 时间戳
	Operator string                `json:"operator"` // 操作员
	UUID     string                `json:"uuid"`     // 唯一标识符
	Token    string                `json:"token"`    // 令牌
	Result   int                   `json:"result"`   // 结果
	Reason   string                `json:"reason"`   // 原因
	Data     []YxYcSetValueRspData `json:"data"`     // 响应数据列表
}

// YxYcSetValueRspData 人工置数置位响应数据项
type YxYcSetValueRspData struct {
	MridType int     `json:"mridType"` // 点类型(1是遥信, 2是遥测)
	Mrid     string  `json:"mrid"`     // 点唯一标识
	Type     int     `json:"type"`     // 置数置位类型:0取消, 1置数/置位
	Value    float64 `json:"value"`    // 值
	Result   int     `json:"result"`   // 结果：0-失败, 1-成功, 2-超时
	Reason   string  `json:"reason"`   // 原因
}

// YxChangeWrapper2 发送到ZNYFK_ACQ_YX主题的MQTT消息包装器
type YxChangeWrapper2 struct {
	Code       string                 `json:"code"`       // 代码，默认YXCHG
	Time       int64                  `json:"time"`       // 时间戳
	ManSetFlag string                 `json:"manSetFlag"` // 标志，默认operation
	Data       []YxChangeWrapper2Item `json:"data"`       // 数据项列表
}

// YxChangeWrapper2Item YxChangeWrapper2数据项
type YxChangeWrapper2Item struct {
	Mrid    string `json:"mrid"`    // 点唯一标识
	Value   int    `json:"value"`   // 值
	Quality int    `json:"quality"` // 质量码，默认1
}

// YxSetWithSnapDTO 断面遥信置位请求DTO
// 对齐Java ut.pw.das.basic.api.dto.YxSetWithSnapDTO
type YxSetWithSnapDTO struct {
	DeviceId   string `json:"deviceId"`   // 设备ID
	DeviceName string `json:"deviceName"` // 设备名称
	Value      *int   `json:"value"`      // 值（指针区分未传与0，对齐Java Integer null语义）
	PointId    string `json:"pointId"`    // 点id
	SectionId  string `json:"sectionId"`  // 断面id
	GraphId    string `json:"graphId"`    // 监视图id
	Operator   string `json:"operator"`   // 操作人
	Reason     string `json:"reason"`     // 操作原因
	Name       string `json:"name"`       // 点名称
}
