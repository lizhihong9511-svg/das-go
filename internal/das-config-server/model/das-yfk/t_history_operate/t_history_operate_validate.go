package t_history_operate

import "github.com/go-playground/validator/v10"

// Validate 验证遥控历史记录结构体
func (req *CreateTHistoryOperateReq) Validate() error {
	validate := validator.New()
	return validate.Struct(req)
}

// Validate 验证更新遥控历史记录请求
func (req *UpdateTHistoryOperateReq) Validate() error {
	validate := validator.New()
	return validate.Struct(req)
}

// Validate 验证获取遥控历史记录详情请求
func (req *GetTHistoryOperateDetailReq) Validate() error {
	validate := validator.New()
	return validate.Struct(req)
}
