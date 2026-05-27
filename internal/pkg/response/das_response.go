package response

import (
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
	"net/http"
)

type DasResponse struct {
	// Code 业务错误码
	Code int `json:"statusCode"`

	// Msg 对外展示的信息
	Msg string `json:"message"`

	// Data 数据
	Data    interface{} `json:"data"`
	Success bool        `json:"success"`
}

// WriteDasResponse das输出请求响应
func WriteDasResponse(c *gin.Context, err error, data interface{}, opts ...DasOption) {
	resp := &DasResponse{
		Code:    200,
		Msg:     "成功",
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
			c.JSON(http.StatusOK, resp)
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

type DasOption func(resp *DasResponse)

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
