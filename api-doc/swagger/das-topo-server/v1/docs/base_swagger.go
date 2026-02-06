// @File base_swagger.go
// @Description
// @Author  wuhanqin
// @Create  2023/3/3 16:22

package docs

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/core"
)

// swagger:response errResponse
type errResponseWrapper struct {
	// in:body
	Body core.Response
}

// swagger:response okResponse
type okResponseWrapper struct {
	// in:body
	Body core.Response
}
