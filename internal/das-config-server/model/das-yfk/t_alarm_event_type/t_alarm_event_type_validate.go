package t_alarm_event_type

import "github.com/go-playground/validator/v10"

// Validate 验证告警事件类型结构体
func (req *CreateTAlarmEventTypeReq) Validate() error {
	validate := validator.New()
	return validate.Struct(req)
}

// Validate 验证更新告警事件类型请求
func (req *UpdateTAlarmEventTypeReq) Validate() error {
	validate := validator.New()
	return validate.Struct(req)
}

// Validate 验证获取告警事件类型详情请求
func (req *GetTAlarmEventTypeDetailReq) Validate() error {
	validate := validator.New()
	return validate.Struct(req)
}
