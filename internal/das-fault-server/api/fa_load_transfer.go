package api

/**
 * @author wangshuo1
 * @time 2026/6/9 14:38
 * @desc 负荷转供相关参数DTO
 * @version 1.0
 */

// FaLoadTransferDTO 负荷转供相关参数DTO
type FaLoadTransferDTO struct {
	// 业务类型 =1 事故业务
	NService int `json:"nService"`

	// 请求种别
	// =1 隔离操作票编制
	// =2 电源侧恢复供电
	// =3 负荷侧恢复供电
	// =4 负荷转供计算
	// =5 编制恢复操作票
	NReqKind int `json:"nReqKind"`

	// 故障件名id
	FaultId string `json:"FaultId"`

	// 配电线id
	FeederID string `json:"feedId"`

	// 配电线name
	FeederName string `json:"feederName"`

	// 变电站name
	StationName string `json:"stationName"`

	// 图id
	GraphID string `json:"graphId"`

	// 跳闸设备或者转供设备ID
	TripDevID string `json:"tripDevId"`

	// 排除区间id
	StrDelAreaID string `json:"strDelAreaId"`

	// 获取所有设备
	StrTransferList string `json:"strTransferList"`

	// 排除的设备id
	StrDelEquip string `json:"strDelEquip"`

	// 是否自动标识
	// =1此时为自动模式=0此时为手动模式
	IsAutos int `json:"isAutos"`
}
