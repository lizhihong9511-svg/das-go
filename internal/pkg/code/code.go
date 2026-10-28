// @File code.go
// @Description
// @Author  wuhanqin
// @Create  2023/2/9 16:58

package code

import (
	"net/http"

	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/novalagung/gubrak"
)

// ErrCode 实现 `git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base`.Coder 接口
type ErrCode struct {
	// C 业务错误码
	C int

	// HTTP 状态码
	HTTP int

	// External 面向用户的信息
	Ext string
}

var _ errors.Coder = &ErrCode{}

// definitions is populated by this package's generated init registration.
// Expose a copy so resource validation uses the existing numeric registry.
var definitions []ErrCode

func Definitions() []ErrCode {
	return append([]ErrCode(nil), definitions...)
}

// Code returns the integer code of ErrCode.
func (coder ErrCode) Code() int {
	return coder.C
}

// String implements stringer. String returns the external error message,
// if any.
func (coder ErrCode) String() string {
	return coder.Ext
}

// HTTPStatus returns the associated HTTP status code, if any. Otherwise,
// returns 200.
func (coder ErrCode) HTTPStatus() int {
	if coder.HTTP == 0 {
		return http.StatusInternalServerError
	}

	return coder.HTTP
}

// nolint: unparam
func register(code int, httpStatus int, message string, refs ...string) {
	found, _ := gubrak.Includes([]int{200, 400, 401, 403, 404, 500}, httpStatus)
	if !found {
		panic("http code not in `200, 400, 401, 403, 404, 500`")
	}

	coder := &ErrCode{
		C:    code,
		HTTP: httpStatus,
		Ext:  message,
	}

	errors.MustRegister(coder)
	definitions = append(definitions, *coder)
}
