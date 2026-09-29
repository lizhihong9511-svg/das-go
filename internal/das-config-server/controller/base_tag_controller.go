package controller

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasetag"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
)

func InstallBaseTagRouter(router *gin.Engine) {
	g := router.Group("/config/tag")
	baseTagCtrl := newBaseTagController(service.NewService().BaseTagService())
	g.POST("/add", baseTagCtrl.Add)
	g.POST("/update", baseTagCtrl.Update)
	g.GET("/delete", baseTagCtrl.Delete)
	g.GET("/page", baseTagCtrl.Page)
	g.GET("/list", baseTagCtrl.List)
	g.GET("/getById", baseTagCtrl.GetById)
	g.POST("/getBatchByIds", baseTagCtrl.GetBatchByIds)

}

type BaseTagController struct {
	baseTagService srv_interface.BaseTagService
}

func newBaseTagController(srv srv_interface.BaseTagService) *BaseTagController {
	return &BaseTagController{baseTagService: srv}
}

// Add 新增自定义标识牌
func (ctr *BaseTagController) Add(context *gin.Context) {
	var tag tbasetag.TBaseTag
	if err := context.ShouldBindBodyWithJSON(&tag); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, err.Error()), nil)
		return
	}
	res, err := ctr.baseTagService.Add(context, &tag)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// Update 更新自定义标识牌
func (ctr *BaseTagController) Update(context *gin.Context) {
	var tag tbasetag.TBaseTag
	if err := context.ShouldBindBodyWithJSON(&tag); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, err.Error()), nil)
		return
	}
	res, err := ctr.baseTagService.Update(context, &tag)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// Delete 根据 mrid 删除单条标识牌
func (ctr *BaseTagController) Delete(context *gin.Context) {
	mrid := context.Query("mrid")
	if mrid == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "标识牌 mrid 不能为空"), nil)
		return
	}
	res, err := ctr.baseTagService.Delete(context, mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// Page 分页查询标识牌
func (ctr *BaseTagController) Page(context *gin.Context) {
	var queryDTO tbasetag.TBaseTagQueryDTO
	if err := context.ShouldBindQuery(&queryDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, err.Error()), nil)
		return
	}
	list, total, err := ctr.baseTagService.Page(context, &queryDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	pageSize := 20
	if queryDTO.Rows != nil && *queryDTO.Rows > 0 {
		pageSize = int(*queryDTO.Rows)
	}
	response.WriteYfkResponse(context, nil, list, response.WithYfkResponsePage(pageSize, int(total)))
}

// List 全量/条件查询标识牌（不分页，支持 typeCode / keyword / logicFactorCode 多条件）
func (ctr *BaseTagController) List(context *gin.Context) {
	var queryDTO tbasetag.TBaseTagQueryDTO
	if err := context.ShouldBindQuery(&queryDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, err.Error()), nil)
		return
	}
	list, err := ctr.baseTagService.List(context, &queryDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, list)
}

// GetById 按 mrid 查询单条标识牌
func (ctr *BaseTagController) GetById(context *gin.Context) {
	mrid := context.Query("mrid")
	if mrid == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "标识牌 mrid 不能为空"), nil)
		return
	}
	res, _, err := ctr.baseTagService.GetById(context, mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// GetBatchByIds 批量按 mrid 查询标识牌
func (ctr *BaseTagController) GetBatchByIds(context *gin.Context) {
	var req struct {
		Mrids []string `json:"mrids" form:"mrids"`
	}
	if err := context.ShouldBindBodyWithJSON(&req); err != nil {
		// 兼容表单/查询参数提交
		if err2 := context.ShouldBindQuery(&req); err2 != nil {
			response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, err.Error()), nil)
			return
		}
	}
	res, err := ctr.baseTagService.GetBatchByIds(context, req.Mrids)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}
