package t_message_history

// GetMessageHistoryListReq 获取消息历史列表请求
type GetMessageHistoryListReq struct {
	PageNum  int `json:"pageNum" form:"pageNum"`   // 页码
	PageSize int `json:"pageSize" form:"pageSize"` // 每页大小
}

// GetMessageHistoryDetailReq 获取消息历史详情请求
type GetMessageHistoryDetailReq struct {
	Id string `json:"id" form:"id" binding:"required"` // 消息历史ID
}

// CreateMessageHistoryReq 创建消息历史请求
type CreateMessageHistoryReq struct {
	Id                string `json:"id" binding:"required"` // 消息的uuid
	HandleSuccessFlag bool   `json:"handleSuccessFlag"`     // 消息处理成功与否
	Message           string `json:"message"`               // 消息，一般错误入库
	CreateTime        string `json:"createTime"`            // 记录入库时间
	MessageTime       string `json:"messageTime"`           // 消息时间
	FrequentAlarmId   string `json:"frequentAlarmId"`       // 频繁告警id（可能会清除）
	ActionTime        int    `json:"actionTime"`            // 属于频繁告警链条里的第几次动作消息
}

// UpdateMessageHistoryReq 更新消息历史请求
type UpdateMessageHistoryReq struct {
	Id                string `json:"id" binding:"required"` // 消息的uuid
	HandleSuccessFlag bool   `json:"handleSuccessFlag"`     // 消息处理成功与否
	Message           string `json:"message"`               // 消息，一般错误入库
	CreateTime        string `json:"createTime"`            // 记录入库时间
	MessageTime       string `json:"messageTime"`           // 消息时间
	FrequentAlarmId   string `json:"frequentAlarmId"`       // 频繁告警id（可能会清除）
	ActionTime        int    `json:"actionTime"`            // 属于频繁告警链条里的第几次动作消息
}
