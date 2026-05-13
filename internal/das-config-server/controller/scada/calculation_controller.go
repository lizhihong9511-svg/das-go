package scada

import (
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tcalculation"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
	"strings"
)

type calculationController struct {
	//注入服务
	calculationService srv_interface.CalculationService
}

func newCalculationController(srv srv_interface.CalculationService) *calculationController {
	return &calculationController{
		calculationService: srv,
	}
}

func InstallScadaCalculationRouter(router *gin.Engine) {
	g := router.Group("/config/calculation")
	scadaCalculationCtrl := newCalculationController(service.NewService().CalculationService())
	g.GET("selectDigitalPage", scadaCalculationCtrl.SelectDigitalPage)
	g.GET("selectPointPage", scadaCalculationCtrl.SelectPointPage)
	g.POST("check", scadaCalculationCtrl.Check)
	g.POST("add", scadaCalculationCtrl.Add)
	g.PATCH("update", scadaCalculationCtrl.Update)
	g.DELETE("delete", scadaCalculationCtrl.Delete)
	g.POST("batchDelete", scadaCalculationCtrl.BatchDelete)
	g.GET("/:mrid", scadaCalculationCtrl.GetById)
	g.POST("findByMridLists", scadaCalculationCtrl.FindByMridLists)
	g.GET("page", scadaCalculationCtrl.Page)
	g.POST("getExprDesc", scadaCalculationCtrl.GetExprDesc)
	g.POST("findByMrid", scadaCalculationCtrl.FindByMrid)
}

// SelectDigitalPage godoc
// @Summary      查询数字量分页信息
// @Description  查询数字量分页信息
// @Tags         计算点管理
// @Accept       json
// @Produce      json
// @Param        dto body scada_api.CalculationPageDTO true "selectDigitalPageDTO"
// @Success      200 {object} int
// @Router       /config/calculation/selectDigitalPage [get]
func (ctrl calculationController) SelectDigitalPage(context *gin.Context) {
	var selectDigitalPageDTO scada_api.CalculationPageDTO
	if err := context.ShouldBindQuery(&selectDigitalPageDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, total, err := ctrl.calculationService.SelectDigitalPage(context, selectDigitalPageDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res, response.WithYfkResponsePage(int(*selectDigitalPageDTO.Rows), total))
}

// SelectPointPage godoc
// @Summary      查询点分页信息
// @Description  查询点分页信息
// @Tags         计算点管理
// @Accept       json
// @Produce      json
// @Param        dto body scada_api.CalculationPageDTO true "selectPointPageDTO"
// @Success      200 {object} int
// @Router       /config/calculation/selectPointPage [get]
func (ctrl calculationController) SelectPointPage(context *gin.Context) {
	var selectDigitalPageDTO scada_api.CalculationPageDTO
	if err := context.ShouldBindQuery(&selectDigitalPageDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, total, err := ctrl.calculationService.SelectPointPage(context, selectDigitalPageDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res, response.WithYfkResponsePage(int(*selectDigitalPageDTO.Rows), total))
}

// Check godoc
// @Summary      检查表达式
// @Description  检查表达式
// @Tags         计算点管理
// @Accept       json
// @Produce      json
// @Param        dto body scada_api.CheckExpressionDTO true "checkExpressionDTO"
// @Success      200 {object} int
// @Router       /config/calculation/check [post]
func (ctrl calculationController) Check(context *gin.Context) {
	var checkExpressionDTO scada_api.CheckExpressionDTO
	if err := context.ShouldBindBodyWithJSON(&checkExpressionDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.calculationService.Check(context, checkExpressionDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// Add godoc
// @Summary      添加计算点
// @Description  添加计算点
// @Tags         计算点管理
// @Accept       json
// @Produce      json
// @Param        dto body tcalculation.TCalculation true "calculation"
// @Success      200 {object} int
// @Router       /config/calculation/add [post]
func (ctrl calculationController) Add(context *gin.Context) {
	var calculation tcalculation.TCalculation
	if err := context.ShouldBindBodyWithJSON(&calculation); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.calculationService.Add(context, calculation)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// Update godoc
// @Summary      更新计算点
// @Description  更新计算点
// @Tags         计算点管理
// @Accept       json
// @Produce      json
// @Param        dto body tcalculation.TCalculation true "calculation"
// @Success      200 {object} int
// @Router       /config/calculation/update [post]
func (ctrl calculationController) Update(context *gin.Context) {
	var calculation tcalculation.TCalculation
	if err := context.ShouldBindBodyWithJSON(&calculation); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.calculationService.Update(context, calculation)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// Delete godoc
// @Summary      删除计算点
// @Description  删除计算点
// @Tags         计算点管理
// @Accept       json
// @Produce      json
// @Param        mrid query string true "mrid"
// @Success      200 {object} int
// @Router       /config/calculation/delete [delete]
func (ctrl calculationController) Delete(context *gin.Context) {
	mrid := context.Query("mrid")
	if mrid == "" {
		response.WriteYfkResponse(context, errors.New("mrid is empty"), nil)
		return
	}
	res, err := ctrl.calculationService.Delete(context, mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// BatchDelete godoc
// @Summary      批量删除计算点
// @Description  批量删除计算点
// @Tags         计算点管理
// @Accept       json
// @Produce      json
// @Param        dto body api.BatchDeleteMridsDTO true "batchDeleteDTO"
// @Success      200 {object} int
// @Router       /config/calculation/batchDelete [post]
func (ctrl calculationController) BatchDelete(context *gin.Context) {
	var batchDeleteDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&batchDeleteDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.calculationService.BatchDelete(context, batchDeleteDTO.Mrids)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// GetById godoc
// @Summary      根据mrid获取计算点
// @Description  根据mrid获取计算点
// @Tags         计算点管理
// @Accept       json
// @Produce      json
// @Param        mrid path string true "mrid"
// @Success      200 {object} int
// @Router       /config/calculation/{mrid} [get]
func (ctrl calculationController) GetById(context *gin.Context) {
	mrid := context.Param("mrid")
	if mrid == "" {
		response.WriteYfkResponse(context, errors.New("mrid is empty"), nil)
		return
	}
	res, err := ctrl.calculationService.GetOneById(context, mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// FindByMridLists godoc
// @Summary      根据mrid列表获取计算点
// @Description  根据mrid列表获取计算点
// @Tags         计算点管理
// @Accept       json
// @Produce      json
// @Param        dto body api.BatchDeleteMridsDTO true "batchDeleteDTO"
// @Success      200 {object} int
// @Router       /config/calculation/findByMridLists [post]
func (ctrl calculationController) FindByMridLists(context *gin.Context) {
	var batchDeleteDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&batchDeleteDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	mrids := batchDeleteDTO.Mrids
	if mrids == "" {
		response.WriteYfkResponse(context, errors.New("mrids is empty"), nil)
		return
	}
	mridList := strings.Split(mrids, ",")
	res, err := ctrl.calculationService.GetByMrids(mridList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// Page godoc
// @Summary      分页查询计算点
// @Description  分页查询计算点
// @Tags         计算点管理
// @Accept       json
// @Produce      json
// @Param        dto query scada_api.CalculationPageQueryDTO true "calculationPageQueryDTO"
// @Success      200 {object} int
// @Router       /config/calculation/page [get]
func (ctrl calculationController) Page(context *gin.Context) {
	var calculationPageQueryDTO scada_api.CalculationPageQueryDTO
	if err := context.ShouldBindQuery(&calculationPageQueryDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, total, err := ctrl.calculationService.Page(context, calculationPageQueryDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res, response.WithYfkResponsePage(int(*calculationPageQueryDTO.Rows), total))
}

// GetExprDesc godoc
// @Summary      获取表达式描述
// @Description  获取表达式描述
// @Tags         计算点管理
// @Accept       json
// @Produce      json
// @Param        expr query scada_api.Expression true "expr"
// @Success      200 {object} int
// @Router       /config/calculation/getExprDesc [post]
func (ctrl calculationController) GetExprDesc(context *gin.Context) {
	var expr scada_api.Expression
	if err := context.ShouldBindBodyWithJSON(&expr); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.calculationService.GetExprDesc(context, expr.Expr)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// FindByMrid godoc
// @Summary      根据mrid获取计算点
// @Description  根据mrid获取计算点
// @Tags         计算点管理
// @Accept       json
// @Produce      json
// @Param        dto body api.BatchDeleteMridsDTO true "batchDeleteDTO"
// @Success      200 {object} int
// @Router       /config/calculation/findByMrid [post]
func (ctrl calculationController) FindByMrid(context *gin.Context) {
	var batchDeleteDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&batchDeleteDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.calculationService.FindByMrid(context, batchDeleteDTO.Mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}
