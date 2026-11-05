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

type YfkResponse struct {
	// Code 业务错误码
	Code int `json:"code"`

	// Msg 对外展示的信息
	Msg string `json:"msg"`

	// Data 数据
	Data    interface{} `json:"data"`
	Success bool        `json:"success"`
	Pages   int         `json:"pages"`
	Total   int         `json:"total"`

	// The optional fixed error prompt is local to this response, never wire data.
	errorMessageKey *messages.Key
	errorCode       *fixedErrorCode
}

// WriteYfkResponse yfk输出请求响应
func WriteYfkResponse(c *gin.Context, err error, data interface{}, opts ...YfkOption) {
	resp := &YfkResponse{
		Code:    200,
		Msg:     messages.Success(locale.FromRequest(c.Request)),
		Success: true,
	}
	// 添加可选参数
	if len(opts) > 0 {
		for _, o := range opts {
			o(resp)
		}
	}

	if err != nil {
		err = recodeLocalFailure(err, resp.errorCode)
		if resp.errorMessageKey != nil {
			log.Errorf("查询处理失败；key=%q error=%+v", *resp.errorMessageKey, err)
		} else {
			log.Errorf("%s%#+v", err.Error(), err)
		}
		resolved, message := resolveError(c, err)
		if resp.errorMessageKey != nil && resolved.Remote == nil {
			lang := locale.FromRequest(c.Request)
			var ok bool
			message, ok = messages.Business(*resp.errorMessageKey, lang)
			if !ok {
				log.Errorf("国际化固定错误提示未注册；key=%q", *resp.errorMessageKey)
				message, _ = messages.Error(code.ErrUnknown, lang)
			}
			resolved.MessageLanguage = lang
		}
		if policy := resolved.ResponsePolicy; policy != nil {
			resp.Code, resp.Msg, resp.Success = resolved.Code, message, policy.Success
			writeErrorHeaders(c, resolved, policy.HTTPStatus)
			c.JSON(policy.HTTPStatus, resp)
			return
		}
		if resolved.LegacyBusiness {
			writeErrorHeaders(c, resolved, http.StatusOK)
			resp.Success = false
			resp.Code = 500
			resp.Msg = message
			c.JSON(http.StatusOK, resp)
			return
		}
		resp.Code = resolved.Code
		resp.Msg = message
		writeErrorHeaders(c, resolved, resolved.HTTPStatus)
		c.JSON(resolved.HTTPStatus, resp)
		return
	}

	resp.Data = data
	if err := i18n.WriteJSON(c, http.StatusOK, resp); err != nil {
		writeYFKTranslationUnavailable(c)
	}
}

type YfkOption func(resp *YfkResponse)

// WithYfkErrorMessageKey changes only a local error's prompt. The existing
// error determines HTTP status, code and success; remote messages stay intact.
// Successful responses ignore this option, including an unknown or empty key.
func WithYfkErrorMessageKey(key messages.Key) YfkOption {
	return func(resp *YfkResponse) {
		resp.errorMessageKey = &key
	}
}

func WithYfkResponsePage(pageSize int, total int) YfkOption {
	return func(resp *YfkResponse) {
		if pageSize == 0 {
			pageSize = 20
		}
		resp.Pages = (total + pageSize - 1) / pageSize
		resp.Total = total
	}
}
