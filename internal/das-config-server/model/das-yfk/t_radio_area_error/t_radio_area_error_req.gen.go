package t_radio_area_error

// GetTRadioAreaErrorListReq 获取台区异常列表请求
type GetTRadioAreaErrorListReq struct {
	PageNum  int `json:"pageNum" form:"pageNum"`   // 页码
	PageSize int `json:"pageSize" form:"pageSize"` // 每页大小
}

// GetTRadioAreaErrorDetailReq 获取台区异常详情请求
type GetTRadioAreaErrorDetailReq struct {
	Id string `json:"id" form:"id" binding:"required"` // 台区异常ID
}

// CreateTRadioAreaErrorReq 创建台区异常请求
type CreateTRadioAreaErrorReq struct {
	Id            string `json:"id" binding:"required"` // 唯一标识
	RadioAreaMrid string `json:"radioAreaMrid"`         // 台区id
	EquipmentMrid string `json:"equipmentMrid"`         // 设备id
	ErrorValue    int64  `json:"errorValue"`            // 异常值
	ErrorType     string `json:"errorType"`             // 异常类型
	StartTime     string `json:"startTime"`             // 开始时间
	EndTime       string `json:"endTime"`               // 结束时间
	SaveFlag      bool   `json:"saveFlag"`              // 存盘标识
}

// UpdateTRadioAreaErrorReq 更新台区异常请求
type UpdateTRadioAreaErrorReq struct {
	Id            string `json:"id" binding:"required"` // 唯一标识
	RadioAreaMrid string `json:"radioAreaMrid"`         // 台区id
	EquipmentMrid string `json:"equipmentMrid"`         // 设备id
	ErrorValue    int64  `json:"errorValue"`            // 异常值
	ErrorType     string `json:"errorType"`             // 异常类型
	StartTime     string `json:"startTime"`             // 开始时间
	EndTime       string `json:"endTime"`               // 结束时间
	SaveFlag      bool   `json:"saveFlag"`              // 存盘标识
}
