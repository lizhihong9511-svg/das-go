package t_history_operate

// GetTHistoryOperateListReq 获取遥控历史记录列表请求
type GetTHistoryOperateListReq struct {
	PageNum  int `json:"pageNum" form:"pageNum"`   // 页码
	PageSize int `json:"pageSize" form:"pageSize"` // 每页大小
}

// GetTHistoryOperateDetailReq 获取遥控历史记录详情请求
type GetTHistoryOperateDetailReq struct {
	Id int64 `json:"id" form:"id" binding:"required"` // 遥控历史记录ID
}

// CreateTHistoryOperateReq 创建遥控历史记录请求
type CreateTHistoryOperateReq struct {
	Id                  int64  `json:"id" binding:"required"` // 记录ID
	Mrid                string `json:"mrid"`                  // 遥控点标识
	Name                string `json:"name"`                  // 遥控点名称
	Type                int    `json:"type"`                  // 操作类型
	TypeText            string `json:"typeText"`              // 操作大类文本值
	SmallType           string `json:"smallType"`             // 操作小类
	Value               string `json:"value"`                 // 动作/值
	SmallTypeText       string `json:"smallTypeText"`         // 操作小类文本值
	Result              int    `json:"result"`                // 操作结果
	Params              string `json:"params"`                // 参数
	Reason              string `json:"reason"`                // 操作理由
	Operator            string `json:"operator"`              // 操作人
	Time                int64  `json:"time"`                  // 确认时间
	Content             string `json:"content"`               // 操作内容
	EquipmentMrid       string `json:"equipmentMrid"`         // 设备
	SubregionMrid       string `json:"subregionMrid"`         // 所属子区域
	StationMrid         string `json:"stationMrid"`           // 所属厂站
	FeederMrid          string `json:"feederMrid"`            // 所属馈线
	PowerAreaMrid       string `json:"powerAreaMrid"`         // 所属供区
	RadioAreaMrid       string `json:"radioAreaMrid"`         // 所属台区
	ElectricityUserMrid string `json:"electricityUserMrid"`   // 所属用户
	GraphId             string `json:"graphId"`               // 图id
	GraphName           string `json:"graphName"`             // 图名称
	EquipmentType       int    `json:"equipmentType"`         // 设备类型
	EquipmentSmallType  int    `json:"equipmentSmallType"`    // 设备小类
}

// UpdateTHistoryOperateReq 更新遥控历史记录请求
type UpdateTHistoryOperateReq struct {
	Id                  int64  `json:"id" binding:"required"` // 记录ID
	Mrid                string `json:"mrid"`                  // 遥控点标识
	Name                string `json:"name"`                  // 遥控点名称
	Type                int    `json:"type"`                  // 操作类型
	TypeText            string `json:"typeText"`              // 操作大类文本值
	SmallType           string `json:"smallType"`             // 操作小类
	Value               string `json:"value"`                 // 动作/值
	SmallTypeText       string `json:"smallTypeText"`         // 操作小类文本值
	Result              int    `json:"result"`                // 操作结果
	Params              string `json:"params"`                // 参数
	Reason              string `json:"reason"`                // 操作理由
	Operator            string `json:"operator"`              // 操作人
	Time                int64  `json:"time"`                  // 确认时间
	Content             string `json:"content"`               // 操作内容
	EquipmentMrid       string `json:"equipmentMrid"`         // 设备
	SubregionMrid       string `json:"subregionMrid"`         // 所属子区域
	StationMrid         string `json:"stationMrid"`           // 所属厂站
	FeederMrid          string `json:"feederMrid"`            // 所属馈线
	PowerAreaMrid       string `json:"powerAreaMrid"`         // 所属供区
	RadioAreaMrid       string `json:"radioAreaMrid"`         // 所属台区
	ElectricityUserMrid string `json:"electricityUserMrid"`   // 所属用户
	GraphId             string `json:"graphId"`               // 图id
	GraphName           string `json:"graphName"`             // 图名称
	EquipmentType       int    `json:"equipmentType"`         // 设备类型
	EquipmentSmallType  int    `json:"equipmentSmallType"`    // 设备小类
}
