package response

import (
	"net/http"

	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/i18n"
	"git.utapp.cn/das-go/internal/pkg/locale"
	"git.utapp.cn/das-go/internal/pkg/messages"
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
	if err := i18n.WriteJSON(c, http.StatusOK, ApiResult{
		Success:    true,
		StatusCode: 200,
		Message:    apiSuccessMessage(c),
		Data:       nil,
	}); err != nil {
		writeAPITranslationUnavailable(c)
	}
}

// OkWithData 返回成功响应（带数据）
func OkWithData(c *gin.Context, data interface{}) {
	if err := i18n.WriteJSON(c, http.StatusOK, ApiResult{
		Success:    true,
		StatusCode: 200,
		Message:    apiSuccessMessage(c),
		Data:       data,
	}); err != nil {
		writeAPITranslationUnavailable(c)
	}
}

// OkWithMessage 返回成功响应（带自定义消息）
func OkWithMessage(c *gin.Context, message string) {
	if err := i18n.WriteJSON(c, http.StatusOK, ApiResult{
		Success:    true,
		StatusCode: 200,
		Message:    message,
		Data:       nil,
	}); err != nil {
		writeAPITranslationUnavailable(c)
	}
}

// Fail 返回失败响应
func Fail(c *gin.Context, err error) {
	failApiResult(c, err, nil)
}

func failApiResult(c *gin.Context, err error, key *messages.Key) {
	if key == nil {
		log.Errorf("API error: %v", err)
	} else {
		log.Errorf("查询失败；key=%q error=%+v", *key, err)
	}

	apiResult := ApiResult{
		Success: false,
		Data:    nil,
	}

	resolved, message := resolveError(c, err)
	if key != nil && resolved.Remote == nil {
		lang := locale.FromRequest(c.Request)
		var ok bool
		message, ok = messages.Business(*key, lang)
		if !ok {
			log.Errorf("国际化固定错误提示未注册；key=%q", *key)
			message, _ = messages.Error(code.ErrUnknown, lang)
		}
		resolved.MessageLanguage = lang
	}
	writeErrorHeaders(c, resolved, http.StatusOK)
	if resolved.LegacyBusiness {
		apiResult.StatusCode = 500
		apiResult.Message = message
	} else {
		apiResult.StatusCode = resolved.Code
		// 未知本地错误继续使用原始错误文本，保留原接口行为。
		if key == nil && resolved.Remote == nil && resolved.Owner == "" && (resolved.Message == "An internal server error occurred" || resolved.Code == 1) {
			apiResult.Message = err.Error()
		} else {
			apiResult.Message = message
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
