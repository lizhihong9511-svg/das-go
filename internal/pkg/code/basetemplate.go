// @File das-graph-server-server.go
// @Description
// @Author  wuhanqin
// @Create  2023/2/9 16:58

package code

//go:generate codegen -type=int

const (
	// ErrUserNotFound - 404: 用户位未找到
	ErrUserNotFound int = iota + 110001

	// ErrUserAlreadyExist - 400: 用户已存在
	ErrUserAlreadyExist
)
