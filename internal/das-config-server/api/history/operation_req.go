package history

// OperationReqDTO 操作记录查询请求
type OperationReqDTO struct {
	DeviceId *string `json:"deviceId" form:"deviceId"` // 设备 ID
	Uuid     *string `json:"uuid" form:"uuid"`         // 任务 UUID
}
