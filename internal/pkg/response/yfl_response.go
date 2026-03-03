package response

import (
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
		log.Errorf("%#+v", err)
		resp.Code = 500
		resp.Msg = "服务器内部错误"
		resp.Success = false
		c.JSON(http.StatusInternalServerError, resp)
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
