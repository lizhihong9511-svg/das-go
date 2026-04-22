package scada

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadaycglossary"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
	"strconv"
)

type scadaYcGlossaryController struct {
	//注入服务
	scadaYcGlossaryService srv_interface.ScadaYcGlossaryService
}

func newScadaYcGlossaryController(srv srv_interface.ScadaYcGlossaryService) *scadaYcGlossaryController {
	return &scadaYcGlossaryController{
		scadaYcGlossaryService: srv,
	}
}

func InstallScadaYcGlossaryRouter(router *gin.Engine) {
	g := router.Group("/config/param/scadaYcGlossary")
	scadaYcGlossaryCtrl := newScadaYcGlossaryController(service.NewService().ScadaYcGlossaryService())
	g.POST("", scadaYcGlossaryCtrl.Add)
	g.PATCH("", scadaYcGlossaryCtrl.Update)
	g.DELETE("/delete", scadaYcGlossaryCtrl.Delete)
	g.GET("/addType", scadaYcGlossaryCtrl.AddType)
	g.GET("/updateType", scadaYcGlossaryCtrl.UpdateType)

}

func (ctrl scadaYcGlossaryController) Add(context *gin.Context) {
	var scadaYcGlossary tscadaycglossary.TScadaYcGlossary
	if err := context.ShouldBindBodyWithJSON(&scadaYcGlossary); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.scadaYcGlossaryService.Add(context, &scadaYcGlossary)
	response.WriteYfkResponse(context, err, res)
}

func (ctrl scadaYcGlossaryController) Update(context *gin.Context) {
	var scadaYcGlossary tscadaycglossary.TScadaYcGlossary
	if err := context.ShouldBindBodyWithJSON(&scadaYcGlossary); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.scadaYcGlossaryService.Update(context, &scadaYcGlossary)
	response.WriteYfkResponse(context, err, res)
}

func (ctrl scadaYcGlossaryController) Delete(context *gin.Context) {
	id := context.Query("id")
	if id == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	var idInt int64
	idInt, _ = strconv.ParseInt(id, 10, 64)
	res, err := ctrl.scadaYcGlossaryService.Delete(context, idInt)
	response.WriteYfkResponse(context, err, res)
}

func (ctrl scadaYcGlossaryController) AddType(context *gin.Context) {
	//todo 无用暂不开发
	response.WriteYfkResponse(context, nil, "无用暂不开发")
}

func (ctrl scadaYcGlossaryController) UpdateType(context *gin.Context) {
	//todo 无用暂不开发
	response.WriteYfkResponse(context, nil, "无用暂不开发")
}
