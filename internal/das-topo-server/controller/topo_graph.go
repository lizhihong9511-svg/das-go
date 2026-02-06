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

type TopoGraphController struct {
	topoGraphService service.TopoGraphService
}

func NewTopoGraphController(srv service.TopoGraphService) *TopoGraphController {
	return &TopoGraphController{topoGraphService: srv}
}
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
