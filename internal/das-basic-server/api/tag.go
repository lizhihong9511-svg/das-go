package api

import "time"

// TagHangReqDTO 挂牌请求DTO
type TagHangReqDTO struct {
	DeviceId   string `json:"deviceId"`   // 设备ID
	DeviceName string `json:"deviceName"` // 设备名称
	TagTypeId  string `json:"tagTypeId"`  // 牌类型ID
	TagName    string `json:"tagName"`    // 牌名称
	Operator   string `json:"operator"`   // 操作者
	Reason     string `json:"reason"`     // 操作原因
	GraphId    string `json:"graphId"`    // 监视图id
}

// TagBatchQueryReqDTO 批量查询设备挂牌请求DTO
type TagBatchQueryReqDTO struct {
	DeviceIds []string `json:"deviceIds"` // 设备ID列表
}

// TagDeleteReqDTO 摘牌请求DTO
type TagDeleteReqDTO struct {
	DeviceId   string `json:"deviceId"`   // 设备ID
	DeviceName string `json:"deviceName"` // 设备名称
	TagTypeId  string `json:"tagTypeId"`  // 牌类型ID
	TagName    string `json:"tagName"`    // 牌名称
	Operator   string `json:"operator"`   // 操作人
	Reason     string `json:"reason"`     // 操作原因
	GraphId    string `json:"graphId"`    // 监视图id
}

// HangtagReqDto 挂牌/摘牌MQ请求包装器
type HangtagReqDto struct {
	Operator string           `json:"operator"` // 操作人
	UUID     string           `json:"uuid"`     // 唯一标识
	Token    string           `json:"token"`    // 令牌
	Status   string           `json:"status"`   // 多态状态
	Data     []HangtagReqData `json:"data"`     // 数据列表
}

// HangtagReqData 挂牌/摘牌MQ请求数据项
type HangtagReqData struct {
	MridType int     `json:"mridType"` // 点类型
	Mrid     string  `json:"mrid"`     // 点唯一标识（设备ID）
	TagMrid  string  `json:"tagMrid"`  // 牌唯一标识
	Type     int     `json:"type"`     // 0-取消挂牌, 1-挂牌
	Value    float64 `json:"value"`    // 值
}

// HangtagRspInfo 挂牌/摘牌响应信息
type HangtagRspInfo struct {
	Code     string           `json:"code"`     // 命令码
	Time     int64            `json:"time"`     // 时间戳
	Operator string           `json:"operator"` // 操作人
	UUID     string           `json:"uuid"`     // 唯一标识
	Token    string           `json:"token"`    // 令牌
	Result   int              `json:"result"`   // 结果
	Reason   string           `json:"reason"`   // 失败原因
	Data     []HangtagRspData `json:"data"`     // 响应数据列表
}

// HangtagRspData 挂牌/摘牌响应数据项
type HangtagRspData struct {
	MridType int     `json:"mridType"` // 点类型
	Mrid     string  `json:"mrid"`     // 点唯一标识
	TagMrid  string  `json:"tagMrid"`  // 牌唯一标识
	Type     int     `json:"type"`     // 0-取消挂牌, 1-挂牌
	Value    float64 `json:"value"`    // 值
	Result   int     `json:"result"`   // 0-失败, 1-成功, 2-超时
	Reason   string  `json:"reason"`   // 失败原因
}

// BaseTagDTO 牌属性DTO
type BaseTagDTO struct {
	Mrid               string `json:"mrid"`               // 唯一标识
	TypeName           string `json:"typeName"`           // 标识牌类型名称
	TypeCode           string `json:"typeCode"`           // 标识牌类型编码
	Description        string `json:"description"`        // 标识牌描述
	LockRemoteControl  int    `json:"lockRemoteControl"`  // 闭锁遥控
	LockClosing        int    `json:"lockClosing"`        // 禁止合
	LockOpening        int    `json:"lockOpening"`        // 禁止分
	SuppressAlarm      int    `json:"suppressAlarm"`      // 抑制告警
	EnableTestMode     int    `json:"enableTestMode"`     // 启用试验模式
	StateGrounded      int    `json:"stateGrounded"`      // 状态_接地
	ForceConfirm       int    `json:"forceConfirm"`       // 强制确认
	FallbackCustomMsg  string `json:"fallbackCustomMsg"`  // 缺省自定义提示信息
	CreateTime         int64  `json:"createTime"`         // 创建时间
	CreateUser         string `json:"createUser"`         // 创建人
	BuiltIn            int    `json:"builtIn"`            // 是否固有标识牌：0-自定义, 1-固有
}

// TagDTO 设备牌信息DTO
type TagDTO struct {
	BaseTagDTO
	TagId      string     `json:"tagId"`      // 牌id
	TagName    string     `json:"tagName"`    // 牌名称
	Reason     string     `json:"reason"`     // 操作原因
	Operator   string     `json:"operator"`   // 操作人
	SectionId  string     `json:"sectionId"`  // 断面id
	OperateTime *time.Time `json:"operateTime"` // 操作时间
}

// BaseTagDeviceDTO 图上设备牌信息DTO
type BaseTagDeviceDTO struct {
	TagDTO
	DeviceId   string `json:"deviceId"`   // 设备ID
	DeviceName string `json:"deviceName"` // 设备名称
	GraphId    string `json:"graphId"`    // 监视图
}

// HangTags 设备挂牌结果（Redis查询返回）
type HangTags struct {
	ID   string   `json:"id"`   // 设备ID
	Tags []string `json:"tags"` // 牌类型id列表
}
