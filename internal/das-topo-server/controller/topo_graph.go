package controller

import (
	"git.utapp.cn/das-go/internal/das-topo-server/api"
	"git.utapp.cn/das-go/internal/das-topo-server/service"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/core"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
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

// GraphPageQuery godoc
// @Summary      拓扑图分页查询
// @Description  根据图形名称、目录ID、图状态等条件分页查询拓扑图列表，支持模糊查询和状态筛选
// @Tags         拓扑图管理
// @Accept       json
// @Produce      json
// @Param        request body api.TopoGraphReq true "查询条件（所有字段均为可选）"
// @Success      200 {object} core.Response{data=[]api.TopoGraphResp,meta=v1.ListMeta} "查询成功"
// @Router       /topoGraph/graphPageQuery [post]
func (ctrl *TopoGraphController) GraphPageQuery(c *gin.Context) {
	var topoGraphReq api.TopoGraphReq
	if err := c.ShouldBindBodyWithJSON(&topoGraphReq); err != nil {
		core.WriteResponse(c, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	list, total, err := ctrl.topoGraphService.GraphPageQuery(c, &topoGraphReq)
	//err = errors.WithCodeAndMessage(code.ErrBusinessCode, "", "业务错误")
	err = errors.WithCode(code.ErrBusinessCode, "业务错误")
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, list, response.WithYfkResponsePage(10, int(total)))
}
