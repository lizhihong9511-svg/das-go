package common_config

import (
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type mridTypeController struct {
	//注入服务
	mridTypeService srv_interface.MridTypeService
}

func newMridTypeController(srv srv_interface.MridTypeService) *mridTypeController {
	return &mridTypeController{
		mridTypeService: srv,
	}
}

func InstallMridTypeRouter(router *gin.Engine) {
	g := router.Group("/config/base/mridType")
	mapInfoCtrl := newMridTypeController(service.NewService().MridTypeService())
	g.GET("list", mapInfoCtrl.List)
}

func (c mridTypeController) List(context *gin.Context) {
	res, err := c.mridTypeService.List(context)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}
