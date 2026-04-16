package t_message_history

import "github.com/go-playground/validator/v10"

// Validate 验证消息历史结构体
func (req *CreateMessageHistoryReq) Validate() error {
	validate := validator.New()
	return validate.Struct(req)
}

// Validate 验证更新消息历史请求
func (req *UpdateMessageHistoryReq) Validate() error {
	validate := validator.New()
	return validate.Struct(req)
}

// Validate 验证获取消息历史详情请求
func (req *GetMessageHistoryDetailReq) Validate() error {
	validate := validator.New()
	return validate.Struct(req)
}
