// Package auth 提供最简的静态 token 鉴权：
//
//   - POST /auth/login：校验单账号（admin），成功返回 service-token 给前端。
//   - Middleware()：校验请求头 x-token 是否等于 service-token。
//   - ApplyServiceToken(req)：供 httpclient 服务间调用出口附加永久 token。
//
// 设计取舍（有意为之，见需求）：
//   - 无用户体系（仅一组硬编码账号）、无会话/过期/吊销、无角色权限。
//   - 账号密码硬编码在包内常量；token 读环境变量，服务无需改任何配置文件。
//   - 环境变量 DAS_SERVICE_TOKEN 未设置或为空时中间件直接放行（本地开发兼容）；
//     六个服务（k8s/容器内）注入同一个值即全链路生效。
//   - login 路由先于中间件注册，天然免鉴权。
//   - /auth/login 由提供登录的服务通过 Install 注册；其余服务只 Use(Middleware())。
package auth

import (
	"crypto/subtle"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
)

// EnvServiceToken 存放 service-token 的环境变量名。
// 六个服务注入同一个值即全链路生效；未设置/为空 = 鉴权关闭。
const EnvServiceToken = "DAS_SERVICE_TOKEN"

// HeaderAuth 鉴权 token 请求头。前端与服务间调用统一使用。
// HTTP 头名大小写不敏感，客户端发 x-token / X-Token / X-TOKEN 均可。
const HeaderAuth = "x-token"

// login 单账号（硬编码：不进配置、不进环境变量）。
const (
	loginUsername = "admin"
	loginPassword = "yuntu2020"
)

// ServiceToken 返回服务间互调的永久 token；环境变量未设置时返回空串。
func ServiceToken() string {
	return strings.TrimSpace(os.Getenv(EnvServiceToken))
}

// ApplyServiceToken 为服务间调用的请求附加永久 token（httpclient 统一出口调用）。
// 请求已带 token 时不覆盖；未设置环境变量时不附加。
func ApplyServiceToken(req *http.Request) {
	if req == nil {
		return
	}
	if t := ServiceToken(); t != "" && req.Header.Get(HeaderAuth) == "" {
		req.Header.Set(HeaderAuth, t)
	}
}

// skipPrefixes 免鉴权路径前缀：健康检查/探针/swagger 等（供 k8s 探针与开发调试）。
var skipPrefixes = []string{
	"/auth/login", // login 注册顺序已天然免鉴权，此处兜底防误挂顺序
	"/swagger",
	"/readyz",
	"/healthz",
	"/metrics",
	"/debug",
}

// Middleware 静态 token 鉴权中间件。
// 校验请求头 x-token 与 service-token 常量时间比对一致即放行。
// 环境变量 DAS_SERVICE_TOKEN 未设置或为空时直接放行（兼容本地开发）。
func Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		serviceToken := ServiceToken()
		if serviceToken == "" {
			c.Next()
			return
		}
		path := c.Request.URL.Path
		for _, p := range skipPrefixes {
			if strings.HasPrefix(path, p) {
				c.Next()
				return
			}
		}
		token := c.GetHeader(HeaderAuth)
		if token != "" && subtle.ConstantTimeCompare([]byte(token), []byte(serviceToken)) == 1 {
			c.Next()
			return
		}
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
			"statusCode": http.StatusUnauthorized,
			"message":    "unauthorized",
			"success":    false,
		})
	}
}

// LoginHandler POST /auth/login：校验账号密码，成功返回 service-token。
// 请求体：{"username":"admin","password":"..."}
// 响应与项目通用格式一致：{"statusCode":200,"message":"success","success":true,"data":{"token":"..."}}
func LoginHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"statusCode": http.StatusBadRequest,
				"message":    "参数错误",
				"success":    false,
			})
			return
		}
		u := subtle.ConstantTimeCompare([]byte(req.Username), []byte(loginUsername))
		p := subtle.ConstantTimeCompare([]byte(req.Password), []byte(loginPassword))
		if u != 1 || p != 1 {
			c.JSON(http.StatusUnauthorized, gin.H{
				"statusCode": http.StatusUnauthorized,
				"message":    "账号或密码错误",
				"success":    false,
			})
			return
		}
		token := ServiceToken()
		if token == "" {
			c.JSON(http.StatusInternalServerError, gin.H{
				"statusCode": http.StatusInternalServerError,
				"message":    "服务端未设置环境变量 " + EnvServiceToken,
				"success":    false,
			})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"statusCode": http.StatusOK,
			"message":    "success",
			"success":    true,
			"data":       gin.H{"token": token},
		})
	}
}

// Install 注册 login 路由并挂载鉴权中间件（仅提供登录的服务调用，如 das-basic-server）。
//
// 注册顺序：先注册 /auth/login（不受中间件拦截），再 Use(Middleware)，
// 之后注册的业务路由全部受鉴权保护。
// 必须在业务路由注册之前调用——各服务的 installMiddleware 末尾即正确位置。
func Install(g *gin.Engine) {
	g.POST("/auth/login", LoginHandler())
	g.Use(Middleware())
}
