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

type DasResponse struct {
	// Code 业务错误码
	Code int `json:"statusCode"`

	// Msg 对外展示的信息
	Msg string `json:"message"`

	// Data 数据
	Data    interface{} `json:"data"`
	Success bool        `json:"success"`

	// Fixed local error prompts are response options, never wire data.
	errorMessageKey *messages.Key
	errorCode       *fixedErrorCode
}

// WriteDasResponse das输出请求响应
func WriteDasResponse(c *gin.Context, err error, data interface{}, opts ...DasOption) {
	resp := &DasResponse{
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
		writeDASTranslationUnavailable(c)
	}
}

type DasOption func(resp *DasResponse)

// WithDasErrorMessageKey changes only a selected local error's fixed prompt.
// The original error owns HTTP status, code, success and response policy.
// Remote errors and successful responses ignore this option.
func WithDasErrorMessageKey(key messages.Key) DasOption {
	return func(resp *DasResponse) {
		resp.errorMessageKey = &key
	}
}

func WrapDasResponsePage(rows interface{}, pageIndex int, pageSize int, total int) interface{} {
	var data = map[string]interface{}{}
	data["rows"] = rows
	data["total"] = total

	if pageIndex == 0 {
		pageIndex = 1
	}
	data["pageIndex"] = pageIndex
	if pageSize == 0 {
		pageSize = 10
	}
	data["pageSize"] = pageSize

	data["pageCount"] = (total + pageSize - 1) / pageSize
	return data
}

func WrapDasResponsePage2(rows interface{}, pageIndex int, pageSize int, total int) interface{} {
	var data = map[string]interface{}{}
	data["records"] = rows
	data["total"] = total

	if pageIndex == 0 {
		pageIndex = 1
	}
	data["pageIndex"] = pageIndex
	if pageSize == 0 {
		pageSize = 10
	}
	data["pageSize"] = pageSize

	data["pageCount"] = (total + pageSize - 1) / pageSize
	return data
}
