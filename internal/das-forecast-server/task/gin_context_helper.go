// @File gin_context_helper.go
// @Description 为定时任务（无 HTTP 请求）构造一个 *gin.Context，
// @Description 让 service 既有的 "WithContext(*gin.Context)" 入参可以正常执行。

package task

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
)

// newTaskGinContext 把 context.Context 包装成 *gin.Context。
//
// 实现思路：
//  1. 通过 gin.New() 创建一个空白 Engine；
//  2. 用 gin.CreateTestContextOnly(nil, engine) 拿到一个最小可用的 *gin.Context；
//  3. 用 ctx 构造一个 http.Request 并塞入 Context.Request，使 GORM 的
//     db.WithContext(ginCtx) 能感知到 deadline / cancel 等信号。
//
// 返回的 *gin.Context 仅用于"传参"，不要调用 c.JSON / c.ShouldBindQuery 等
// 写响应或解析请求体的方法（这些会在 nil Writer 上 panic）。
func newTaskGinContext(ctx context.Context) *gin.Context {
	engine := gin.New()
	c := gin.CreateTestContextOnly(nil, engine)
	if ctx == nil {
		ctx = context.Background()
	}
	// 注意：必须先判空再调用 WithContext。
	// gin.CreateTestContextOnly 传入 nil writer 时，c.Request 初始就是 nil，
	// 直接 c.Request.WithContext(ctx) 会 nil 解引用 panic。
	if c.Request == nil {
		c.Request, _ = http.NewRequest(http.MethodGet, "/task", nil)
	}
	c.Request = c.Request.WithContext(ctx)
	return c
}
