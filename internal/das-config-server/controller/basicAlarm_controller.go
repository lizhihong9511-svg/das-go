package controller

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/basicAlarm"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	_ "git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/core"
	_ "git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
)

type BasicAlarmController struct {
	//注入服务
	basicAlarmService srv_interface.BasicAlarmService
}

func newBasicAlarmController(srv srv_interface.BasicAlarmService) *BasicAlarmController {
	return &BasicAlarmController{
		basicAlarmService: srv,
	}
}

func InstallBasicAlarmRouter(router *gin.Engine) {
	g := router.Group("/alarm/basicAlarm")
	basicAlarmCtrl := newBasicAlarmController(service.NewService().BasicAlarmService())
	//g.POST("/add", basicAlarmCtrl.Add)
	//g.POST("/update", basicAlarmCtrl.Update)
	//g.GET("/delete", basicAlarmCtrl.Delete)
	//g.POST("/batchDelete", basicAlarmCtrl.BatchDelete)
	//g.GET("/list", basicAlarmCtrl.List)
	g.GET("/page", basicAlarmCtrl.Page)
	//g.POST("/listRegion", basicAlarmCtrl.ListRegion)
}

func (ctrl BasicAlarmController) Page(context *gin.Context) {
	var req basicAlarm.BasicAlarmReqPage
	err := context.ShouldBindQuery(&req)
	if err != nil {
		core.WriteResponse(context, err, nil)
		return
	}
	res, total, err := ctrl.basicAlarmService.Page(context, req)
	if err != nil {
		core.WriteResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res, response.WithYfkResponsePage(int(*req.Rows), int(total)))
}
