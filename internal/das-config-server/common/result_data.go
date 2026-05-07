package common

const (
	// SUCCESS_CODE 成功返回码
	SUCCESS_CODE = 200
	// MUTI_ERROR_CODE 多行错误返回码
	MUTI_ERROR_CODE = 444
	// COMMON_ERROR_CODE 单行错误返回码
	COMMON_ERROR_CODE = 400
)

// ResultData 通用返回结果类
type ResultData[T any] struct {
	// Code 返回状态码,200:成功；444：多行错误返回码；400：单行错误返回码
	Code int `json:"code"`

	// Msg 消息说明
	Msg string `json:"msg"`

	// Total 记录总数
	Total int64 `json:"total"`

	// Pages 页码总数
	Pages int64 `json:"pages"`

	// Data 返回数据
	Data T `json:"data"`
}

// NewResultData 创建一个新的 ResultData
func NewResultData[T any]() *ResultData[T] {
	return &ResultData[T]{
		Code: SUCCESS_CODE,
	}
}

// NewResultDataWithCodeMsg 使用 code 和 msg 创建 ResultData
func NewResultDataWithCodeMsg[T any](code int, msg string) *ResultData[T] {
	return &ResultData[T]{
		Code: code,
		Msg:  msg,
	}
}

// NewResultDataFull 使用所有字段创建 ResultData
func NewResultDataFull[T any](code int, msg string, data T, total int64, pages int64) *ResultData[T] {
	return &ResultData[T]{
		Code:  code,
		Msg:   msg,
		Data:  data,
		Total: total,
		Pages: pages,
	}
}

// NewResultDataWithData 使用 code、msg 和 data 创建 ResultData
func NewResultDataWithData[T any](code int, msg string, data T) *ResultData[T] {
	return &ResultData[T]{
		Code: code,
		Msg:  msg,
		Data: data,
	}
}

// Failure 返回单行错误
func Failure[T any](msg string) *ResultData[T] {
	return &ResultData[T]{
		Code: COMMON_ERROR_CODE,
		Msg:  msg,
	}
}

// FailureWithCode 返回指定错误码的错误
func FailureWithCode[T any](code int, msg string) *ResultData[T] {
	return &ResultData[T]{
		Code: code,
		Msg:  msg,
	}
}

// FailData 返回多行错误数据
func FailData[T any](data T) *ResultData[T] {
	return &ResultData[T]{
		Code: MUTI_ERROR_CODE,
		Data: data,
	}
}

// FailMutiData 返回多行错误信息
func FailMutiData[T any](msg string) *ResultData[T] {
	return &ResultData[T]{
		Code: MUTI_ERROR_CODE,
		Msg:  msg,
	}
}

// Success 返回成功结果（无数据）
func Success[T any]() *ResultData[T] {
	return &ResultData[T]{
		Code: SUCCESS_CODE,
		Msg:  "",
	}
}

// SuccessMsg 返回带消息的成功结果
func SuccessMsg[T any](msg string) *ResultData[T] {
	return &ResultData[T]{
		Code: SUCCESS_CODE,
		Msg:  msg,
	}
}

// SuccessData 返回带数据的成功结果
func SuccessData[T any](data T) *ResultData[T] {
	return &ResultData[T]{
		Code: SUCCESS_CODE,
		Msg:  "",
		Data: data,
	}
}

// SuccessDataWithPage 返回带分页数据的成功结果
func SuccessDataWithPage[T any](data T, total int64, pages int64) *ResultData[T] {
	return &ResultData[T]{
		Code:  SUCCESS_CODE,
		Msg:   "",
		Data:  data,
		Total: total,
		Pages: pages,
	}
}

// IsSuccess 判断是否成功
func (r *ResultData[T]) IsSuccess() bool {
	return r.Code == SUCCESS_CODE
}

type PageVO struct {
	Records interface{} `json:"records"`
	Total   int64       `json:"total"`
	Size    int64       `json:"size"`
	Current int64       `json:"current"`
	Pages   int64       `json:"pages"`
}
