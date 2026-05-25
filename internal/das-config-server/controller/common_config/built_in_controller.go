package common_config

import (
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type builtInController struct {
	//注入服务
	builtInService srv_interface.BuiltInService
}

func newBuiltInController(srv srv_interface.BuiltInService) *builtInController {
	return &builtInController{
		builtInService: srv,
	}
}

func InstallBuiltInRouter(router *gin.Engine) {
	builtInCtrl := newBuiltInController(service.NewService().BuiltInService())
	g := router.Group("/config/base/professionType")
	g.GET("list", builtInCtrl.List)
	g2 := router.Group("/config/scada/setType")
	g2.GET("list", builtInCtrl.List)
}

func (ctrl builtInController) List(context *gin.Context) {
	name := context.Query("name")
	res, err := ctrl.builtInService.List(context, name)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}
