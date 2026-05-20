package acq

import (
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqprotocol"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
	"strconv"
)

type AcqProtocolController struct {
	acqProtocolService srv_interface.AcqProtocolService
}

func newAcqProtocolController(srv srv_interface.AcqProtocolService) *AcqProtocolController {
	return &AcqProtocolController{
		acqProtocolService: srv,
	}
}

func InstallAcqProtocolRouter(router *gin.Engine) {
	g := router.Group("/acq/protocol")
	acqProtocolCtrl := newAcqProtocolController(service.NewService().AcqService().AcqProtocolService())
	g.GET("/nextId", acqProtocolCtrl.NextId)
	g.POST("/add", acqProtocolCtrl.Add)
	g.PATCH("/update", acqProtocolCtrl.Update)
	g.DELETE("/delete", acqProtocolCtrl.Delete)
	g.POST("/batchDelete", acqProtocolCtrl.BatchDelete)
	g.GET("/queryById", acqProtocolCtrl.QueryById)
	g.GET("/list", acqProtocolCtrl.List)
	g.GET("/page", acqProtocolCtrl.Page)
}

// NextId godoc
// @Summary 获取下一个ID
// @Description 获取下一个ID
// @Tags acq规约管理
// @Accept json
// @Produce json
// @Success 200 {object}
// @Router /acq/protocol/nextId [get]
func (ctrl AcqProtocolController) NextId(context *gin.Context) {
	res, err := ctrl.acqProtocolService.NextId(context)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// Add godoc
// @Summary 添加规约
// @Description 添加规约
// @Tags acq规约管理
// @Accept json
// @Produce json
// @Param protocol body tacqprotocol.TacqProtocol true "规约"
// @Success 200 {object}
// @Router /acq/protocol/add [post]
func (ctrl AcqProtocolController) Add(context *gin.Context) {
	var protocol tacqprotocol.TacqProtocol
	if err := context.ShouldBindBodyWithJSON(&protocol); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqProtocolService.Add(context, &protocol)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// Update godoc
// @Summary 更新规约
// @Description 更新规约
// @Tags acq规约管理
// @Accept json
// @Produce json
// @Param protocol body tacqprotocol.TacqProtocol true "规约"
// @Success 200 {object}
// @Router /acq/protocol/update [patch]
func (ctrl AcqProtocolController) Update(context *gin.Context) {
	var protocol tacqprotocol.TacqProtocol
	if err := context.ShouldBindBodyWithJSON(&protocol); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqProtocolService.Update(context, &protocol)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// Delete godoc
// @Summary 删除规约
// @Description 删除规约
// @Tags acq规约管理
// @Accept json
// @Produce json
// @Param id query string true "ID"
// @Success 200 {object}
// @Router /acq/protocol/delete [delete]
func (ctrl AcqProtocolController) Delete(context *gin.Context) {
	id := context.Query("id")
	if id == "" {
		response.WriteYfkResponse(context, nil, nil)
		return
	}
	idInt, err := strconv.ParseInt(id, 10, 64)
	res, err := ctrl.acqProtocolService.Delete(context, int32(idInt))
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// BatchDelete godoc
// @Summary 批量删除规约
// @Description 批量删除规约
// @Tags acq规约管理
// @Accept json
// @Produce json
// @Param ids body api.BatchDeleteMridsDTO true "ID列表"
// @Success 200 {object}
// @Router /acq/protocol/batchDelete [post]
func (ctrl AcqProtocolController) BatchDelete(context *gin.Context) {
	var batchDeleteIdListDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&batchDeleteIdListDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqProtocolService.BatchDelete(context, batchDeleteIdListDTO.IdList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// QueryById godoc
// @Summary 根据ID查询规约
// @Description 根据ID查询规约
// @Tags acq规约管理
// @Accept json
// @Produce json
// @Param id query string true "ID"
// @Success 200 {object}
// @Router /acq/protocol/queryById [get]
func (ctrl AcqProtocolController) QueryById(context *gin.Context) {
	id := context.Query("id")
	if id == "" {
		response.WriteYfkResponse(context, nil, nil)
		return
	}
	idInt, err := strconv.ParseInt(id, 10, 64)
	res, err := ctrl.acqProtocolService.QueryById(context, int32(idInt))
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// List godoc
// @Summary 查询规约列表
// @Description 查询规约列表
// @Tags acq规约管理
// @Accept json
// @Produce json
// @Success 200 {object}
// @Router /acq/protocol/list [get]
func (ctrl AcqProtocolController) List(context *gin.Context) {
	res, err := ctrl.acqProtocolService.List(context)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// Page godoc
// @Summary 查询规约分页列表
// @Description 查询规约分页列表
// @Tags acq规约管理
// @Accept json
// @Produce json
// @Param pageDTO query acq.AcqCchPageDTO true "分页查询参数"
// @Success 200 {object}
// @Router /acq/protocol/page [get]
func (ctrl AcqProtocolController) Page(context *gin.Context) {
	var pageDTO acq.AcqCchPageDTO
	if err := context.ShouldBindQuery(&pageDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, total, err := ctrl.acqProtocolService.Page(context, pageDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	var pageVo common.PageVO
	pageVo.Total = total
	pageVo.Records = res
	pageVo.Current = *pageDTO.Page
	pageVo.Size = *pageDTO.Rows
	pageVo.Pages = int64(int(total) / int(*pageDTO.Rows))
	response.WriteYfkResponse(context, err, pageVo, response.WithYfkResponsePage(int(*pageDTO.Rows), int(total)))
}
