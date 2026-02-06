package controller

import (
	"git.utapp.cn/das-go/internal/das-topo-server/api"
	"git.utapp.cn/das-go/internal/das-topo-server/service"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/core"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	v1 "git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/meta/v1"
	"github.com/gin-gonic/gin"
)

func InstallTopoGraphRouter(router *gin.Engine) {
	g := router.Group("/topoGraph")
	topoGraphCtrl := newTopoGraphController(service.NewService().TopoGraphService())

	g.POST("/graphPageQuery", topoGraphCtrl.GraphPageQuery)
}

type TopoGraphController struct {
	topoGraphService service.TopoGraphService
}

func newTopoGraphController(srv service.TopoGraphService) *TopoGraphController {
	return &TopoGraphController{topoGraphService: srv}
}

// GraphPageQuery GetList
// @Summary 分页查询图形列表
// @Schemes
// @Description 描述
// @Tags 标签
// @Param Id query int true "参数描述" 分别表示 ：@Param 参数名 位置（query或path或body） 类型 是否必需 注释
// @Accept json
// @Produce json
// @Router /user [get]
func (ctrl *TopoGraphController) GraphPageQuery(c *gin.Context) {
	var topoGraphReq api.TopoGraphReq
	if err := c.ShouldBindBodyWithJSON(&topoGraphReq); err != nil {
		core.WriteResponse(c, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	list, total, err := ctrl.topoGraphService.GraphPageQuery(c, &topoGraphReq)
	if err != nil {
		core.WriteResponse(c, err, nil)
		return
	}
	core.WriteResponse(c, nil, list, core.WithMeta(&v1.ListMeta{Total: total}))
}
