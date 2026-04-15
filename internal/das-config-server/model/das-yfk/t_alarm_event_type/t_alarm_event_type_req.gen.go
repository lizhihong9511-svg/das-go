package t_alarm_event_type

// GetTAlarmEventTypeListReq 获取告警事件类型列表请求
type GetTAlarmEventTypeListReq struct {
	PageNum  int `json:"pageNum" form:"pageNum"`   // 页码
	PageSize int `json:"pageSize" form:"pageSize"` // 每页大小
}

// GetTAlarmEventTypeDetailReq 获取告警事件类型详情请求
type GetTAlarmEventTypeDetailReq struct {
	EventType string `json:"eventType" form:"eventType" binding:"required"` // 事件类型
}

// CreateTAlarmEventTypeReq 创建告警事件类型请求
type CreateTAlarmEventTypeReq struct {
	EventType      string `json:"eventType" binding:"required"` // 事件类型
	EventTypeName  string `json:"eventTypeName"`                // 事件类型
	EventClass     string `json:"eventClass"`                   // 事件分类
	EventClassName string `json:"eventClassName"`               // 事件分类
	EventLevelId   string `json:"eventLevelId"`                 // 事件等级id
	EventLevel     string `json:"eventLevel"`                   // 事件等级
	EventLevelMode int    `json:"eventLevelMode"`               // 事件等级方式
	Enabled        int    `json:"enabled"`                      // 是否启用
}

// UpdateTAlarmEventTypeReq 更新告警事件类型请求
type UpdateTAlarmEventTypeReq struct {
	EventType      string `json:"eventType" binding:"required"` // 事件类型
	EventTypeName  string `json:"eventTypeName"`                // 事件类型
	EventClass     string `json:"eventClass"`                   // 事件分类
	EventClassName string `json:"eventClassName"`               // 事件分类
	EventLevelId   string `json:"eventLevelId"`                 // 事件等级id
	EventLevel     string `json:"eventLevel"`                   // 事件等级
	EventLevelMode int    `json:"eventLevelMode"`               // 事件等级方式
	Enabled        int    `json:"enabled"`                      // 是否启用
}
