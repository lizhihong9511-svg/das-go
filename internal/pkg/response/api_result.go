package response

import (
	"net/http"

	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
)

// ApiResult 统一API响应结构体
// 类似Java的ApiResult<T>，包含success、statusCode、message、data字段
type ApiResult struct {
	// Success 请求处理是否成功
	Success bool `json:"success"`

	// StatusCode 服务处理结果编码
	StatusCode int `json:"statusCode"`

	// Message 编码对应的文本信息
	Message string `json:"message"`

	// Data 返回值（任意类型）
	Data interface{} `json:"data"`
}

// Ok 返回成功响应（无数据）
func Ok(c *gin.Context) {
	c.JSON(http.StatusOK, ApiResult{
		Success:    true,
		StatusCode: 200,
		Message:    "success",
		Data:       nil,
	})
}

// OkWithData 返回成功响应（带数据）
func OkWithData(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, ApiResult{
		Success:    true,
		StatusCode: 200,
		Message:    "success",
		Data:       data,
	})
}

// OkWithMessage 返回成功响应（带自定义消息）
func OkWithMessage(c *gin.Context, message string) {
	c.JSON(http.StatusOK, ApiResult{
		Success:    true,
		StatusCode: 200,
		Message:    message,
		Data:       nil,
	})
}

// Fail 返回失败响应
func Fail(c *gin.Context, err error) {
	log.Errorf("API error: %v", err)

	apiResult := ApiResult{
		Success: false,
		Data:    nil,
	}

	if e, ok := err.(errors.CustomError); ok && e.GetErrCode() == code.ErrBusinessCode {
		apiResult.StatusCode = 500
		apiResult.Message = e.GetErrMessage()
	} else {
		coder := errors.ParseCoder(err)
		apiResult.StatusCode = coder.Code()
		// 如果 ParseCoder 返回的是通用错误消息，则使用原始错误消息
		if coder.String() == "An internal server error occurred" || coder.Code() == 1 {
			apiResult.Message = err.Error()
		} else {
			apiResult.Message = coder.String()
		}
	}

	c.JSON(http.StatusOK, apiResult)
}

// FailWithMessage 返回失败响应（带自定义消息）
func FailWithMessage(c *gin.Context, statusCode int, message string) {
	c.JSON(http.StatusOK, ApiResult{
		Success:    false,
		StatusCode: statusCode,
		Message:    message,
		Data:       nil,
	})
}

// WriteApiResult 统一的API响应写入方法
// 根据err判断成功或失败，自动封装ApiResult
func WriteApiResult(c *gin.Context, err error, data interface{}) {
	if err != nil {
		Fail(c, err)
		return
	}
	OkWithData(c, data)
}
