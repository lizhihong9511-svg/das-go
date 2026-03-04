package response

import (
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
	"net/http"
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
}

// WriteYfkResponse yfk输出请求响应
func WriteYfkResponse(c *gin.Context, err error, data interface{}, opts ...YfkOption) {
	resp := &YfkResponse{
		Code:    200,
		Msg:     "",
		Success: true,
	}
	// 添加可选参数
	if len(opts) > 0 {
		for _, o := range opts {
			o(resp)
		}
	}

	if err != nil {
		log.Errorf("%s%#+v", err.Error(), err)
		if e, ok := err.(errors.CustomError); ok && e.GetErrCode() == code.ErrBusinessCode {
			resp.Success = false
			resp.Code = 500
			resp.Msg = e.GetErrMessage()
			c.JSON(http.StatusInternalServerError, resp)
			return
		}
		coder := errors.ParseCoder(err)
		resp.Code = coder.Code()
		resp.Msg = coder.String()
		c.JSON(coder.HTTPStatus(), resp)
		return
	}

	resp.Data = data
	c.JSON(http.StatusOK, resp)
}

type YfkOption func(resp *YfkResponse)

func WithYfkResponsePage(pageSize int, total int) YfkOption {
	return func(resp *YfkResponse) {
		if pageSize != 0 {
			pageSize = gormutil.DefaultLimit
			resp.Pages = (total + pageSize - 1) / pageSize
		}
		resp.Total = total
	}
}
