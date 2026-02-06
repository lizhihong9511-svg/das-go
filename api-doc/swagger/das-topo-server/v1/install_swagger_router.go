// @File install_swagger_router.go
// @Description
// @Author  wuhanqin
// @Create  2024/8/27 14:54

package v1

import (
	_ "embed"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-openapi/runtime/middleware"
)

//go:embed swagger.yaml
var swaggerYAML []byte

func InstallSwaggerRouter(router *gin.Engine) {
	// 提供 swagger.yaml 文件
	router.GET("/swagger/swagger.yaml", func(c *gin.Context) {
		c.Data(http.StatusOK, "application/x-yaml", swaggerYAML)
	})

	// 使用 go-openapi/runtime/middleware 提供的 Redoc 中间件来展示 Swagger 文档
	opts := middleware.RedocOpts{
		SpecURL: "/swagger/swagger.yaml",
		Path:    "docs",
	}
	redocHandler := middleware.Redoc(opts, nil)

	router.GET("/docs", gin.WrapH(redocHandler))
}
