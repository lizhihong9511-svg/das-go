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

// Add godoc
// @Summary      新增遥测术语配置信息
// @Description  新增遥测术语配置信息
// @Tags         yc术语管理
// @Accept       json
// @Produce      json
// @Param        acqYc body tscadaycglossary.TScadaYcGlossary true "yc"
// @Success      200 {object}
// @Router       /config/param/scadaYcGlossary/add [post]
func (ctrl scadaYcGlossaryController) Add(context *gin.Context) {
	var scadaYcGlossary tscadaycglossary.TScadaYcGlossary
	if err := context.ShouldBindBodyWithJSON(&scadaYcGlossary); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.scadaYcGlossaryService.Add(context, &scadaYcGlossary)
	response.WriteYfkResponse(context, err, res)
}

// Update godoc
// @Summary      更新遥测术语配置信息
// @Description  更新遥测术语配置信息
// @Tags         yc术语管理
// @Accept       json
// @Produce      json
// @Param        acqYc body tscadaycglossary.TScadaYcGlossary true "yc"
// @Success      200 {object}
// @Router       /config/param/scadaYcGlossary/update [patch]
func (ctrl scadaYcGlossaryController) Update(context *gin.Context) {
	var scadaYcGlossary tscadaycglossary.TScadaYcGlossary
	if err := context.ShouldBindBodyWithJSON(&scadaYcGlossary); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.scadaYcGlossaryService.Update(context, &scadaYcGlossary)
	response.WriteYfkResponse(context, err, res)
}

// Delete godoc
// @Summary      删除遥测术语配置信息
// @Description  删除遥测术语配置信息
// @Tags         yc术语管理
// @Accept       json
// @Produce      json
// @Param        id query int true "id"
// @Success      200 {object}
// @Router       /config/param/scadaYcGlossary/delete [delete]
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

// AddType godoc
// @Summary      新增遥测术语配置类型
// @Description  新增遥测术语配置类型
// @Tags         yc术语管理
// @Accept       json
// @Produce      json
// @Success      200 {object}
// @Router       /config/param/scadaYcGlossary/addType [get]
func (ctrl scadaYcGlossaryController) AddType(context *gin.Context) {
	//todo 无用暂不开发
	response.WriteYfkResponse(context, nil, "无用暂不开发")
}

// UpdateType godoc
// @Summary      更新遥测术语配置类型
// @Description  更新遥测术语配置类型
// @Tags         yc术语管理
// @Accept       json
// @Produce      json
// @Success      200 {object}
// @Router       /config/param/scadaYcGlossary/updateType [get]
func (ctrl scadaYcGlossaryController) UpdateType(context *gin.Context) {
	//todo 无用暂不开发
	response.WriteYfkResponse(context, nil, "无用暂不开发")
}
