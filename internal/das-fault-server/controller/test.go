package controller

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/core"
	"github.com/gin-gonic/gin"
)

func InstallHelloRoute(r *gin.Engine) {
	// 注册接口 /hello
	r.GET("/hello", HelloReturnOne)
}

// HelloReturnOne 页面访问返回 1
func HelloReturnOne(c *gin.Context) {
	// 直接返回数字 1
	core.WriteResponse(c, nil, 1)
}
