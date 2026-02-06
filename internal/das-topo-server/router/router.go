package router

import (
	"github.com/gin-gonic/gin"
)

func InstallRouter(router *gin.Engine) {
	installTopoGraphRouter(router)
}
