package controller

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/radio_area"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseradioarea"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
	"reflect"
	"time"
)

type RadioAreaController struct {
	//注入服务
	radioAreaService srv_interface.RadioAreaService
}

func newRadioAreaController(srv srv_interface.RadioAreaService) *RadioAreaController {
	return &RadioAreaController{
		radioAreaService: srv,
	}
}

func InstallRadioAreaRouter(router *gin.Engine) {
	g := router.Group("/config/base/baseRadioArea")
	radioAreaCtrl := newRadioAreaController(service.NewService().RadioAreaService())
	g.POST("/add", radioAreaCtrl.Add)
	g.PATCH("/update", radioAreaCtrl.Update)
	g.DELETE("/delete", radioAreaCtrl.Delete)
	g.POST("/batchDelete", radioAreaCtrl.BatchDelete)
	g.GET("/list", radioAreaCtrl.List)
	g.GET("/listCommonList", radioAreaCtrl.ListCommonList)
	g.GET("/page", radioAreaCtrl.Page)
	g.POST("/pageNew", radioAreaCtrl.PageNew)
	g.GET("/excelExport", radioAreaCtrl.ExcelExport)
	g.POST("/excelIncImport", radioAreaCtrl.ExcelIncImport)
	g.POST("/listByMridList", radioAreaCtrl.ListByMridList)
	g.GET("/getBaseRadioAreaCase", radioAreaCtrl.GetBaseRadioAreaCase)
	g.GET("/radioBindGraph", radioAreaCtrl.RadioBindGraph)
	g.GET("/getRadioAreaById", radioAreaCtrl.GetRadioAreaById)
	g.GET("/listByFeederHasTransfer", radioAreaCtrl.ListByFeederHasTransfer)
	//【武汉配网】根据台区mrid查询相关信息
	g1 := router.Group("/config/radioArea")
	g1.GET("/getRadioAreaBreakerNumber", radioAreaCtrl.GetRadioAreaBreakerNumber)
	g1.GET("/queryPhotovoltaicRadio", radioAreaCtrl.QueryPhotovoltaicRadio)
}

// Add godoc
// @Summary      新增台区
// @Description  新增台区
// @Tags         台区管理
// @Accept       json
// @Produce      json
// @Param        request body tbaseradioarea.TBaseRadioArea true "台区类"
// @Success      200 {object} "新增成功"
// @Router       /config/base/baseRadioArea/add [post]
func (ctrl RadioAreaController) Add(context *gin.Context) {
	var radioArea radio_area.BaseRadioAreaDTO
	if err := context.ShouldBindBodyWithJSON(&radioArea); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.radioAreaService.Add(context, &radioArea)
	response.WriteYfkResponse(context, err, res)
}

// Update godoc
// @Summary      修改台区
// @Description  修改台区
// @Tags         台区管理
// @Accept       json
// @Produce      json
// @Param        request body tbaseradioarea.TBaseRadioArea true "台区类"
// @Success      200 {object} "修改成功"
// @Router       /config/base/baseRadioArea/update [post]
func (ctrl RadioAreaController) Update(context *gin.Context) {
	var radioArea radio_area.BaseRadioAreaDTO
	if err := context.ShouldBindBodyWithJSON(&radioArea); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.radioAreaService.Update(context, &radioArea)
	response.WriteYfkResponse(context, err, res)
}

// Delete godoc
// @Summary      删除台区
// @Description  删除台区
// @Tags         台区管理
// @Accept       json
// @Produce      json
// @Param        mrid query string true "台区ID"
// @Success      200 {object} "删除成功"
// @Router       /config/base/baseRadioArea/delete [get]
func (ctrl RadioAreaController) Delete(context *gin.Context) {
	mrid := context.Query("mrid")
	if mrid == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "参数错误"), nil)
		return
	}
	res, err := ctrl.radioAreaService.Delete(context, mrid)
	response.WriteYfkResponse(context, err, res)
}

// BatchDelete godoc
// @Summary      批量删除台区
// @Description  批量删除台区
// @Tags         台区管理
// @Accept       json
// @Produce      json
// @Param        request body api.BatchDeleteMridsDTO true "台区ID列表"
// @Success      200 {object} "删除成功"
// @Router       /config/base/baseRadioArea/batchDelete [post]
func (ctrl RadioAreaController) BatchDelete(context *gin.Context) {
	var batchDeleteMridsDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&batchDeleteMridsDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.radioAreaService.BatchDelete(context, batchDeleteMridsDTO.MridList)
	response.WriteYfkResponse(context, err, res)
}

// List godoc
// @Summary      获取台区列表
// @Description  获取台区列表
// @Tags         台区管理
// @Accept       json
// @Produce      json
// @Param        request query radio_area.RadioAreaQueryDTO true "台区查询类"
// @Success      200 {object} "获取成功"
// @Router       /config/base/baseRadioArea/list [get]
func (ctrl RadioAreaController) List(context *gin.Context) {
	var radioAreaQueryDTO radio_area.RadioAreaQueryDTO
	if err := context.ShouldBindQuery(&radioAreaQueryDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.radioAreaService.List(context, radioAreaQueryDTO)
	response.WriteYfkResponse(context, err, res)
}

// ListCommonList godoc
// @Summary      获取台区列表
// @Description  获取台区列表
// @Tags         台区管理
// @Accept       json
// @Produce      json
// @Param        request query radio_area.RadioAreaQueryDTO true "台区查询类"
// @Success      200 {object} "获取成功"
// @Router       /config/base/baseRadioArea/listCommonList [get]
func (ctrl RadioAreaController) ListCommonList(context *gin.Context) {
	var radioAreaQueryDTO radio_area.RadioAreaQueryDTO
	if err := context.ShouldBindQuery(&radioAreaQueryDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.radioAreaService.ListCommonList(context, radioAreaQueryDTO)
	response.WriteYfkResponse(context, err, res)
}

// Page godoc
// @Summary      获取台区分页列表
// @Description  获取台区分页列表
// @Tags         台区管理
// @Accept       json
// @Produce      json
// @Param        request query radio_area.RadioAreaPageDTO true "台区分页查询类"
// @Success      200 {object} "获取成功"
// @Router       /config/base/baseRadioArea/page [get]
func (ctrl RadioAreaController) Page(context *gin.Context) {
	var radioAreaQueryDTO radio_area.RadioAreaPageDTO
	if err := context.ShouldBindQuery(&radioAreaQueryDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, total, err := ctrl.radioAreaService.Page(context, radioAreaQueryDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res, response.WithYfkResponsePage(int(*radioAreaQueryDTO.Rows), total))
}

// PageNew godoc
// @Summary      获取台区分页列表（新）
// @Description  获取台区分页列表（新）
// @Tags         台区管理
// @Accept       json
// @Produce      json
// @Param        request body radio_area.RadioAreaPageDTO true "台区分页查询类"
// @Success      200 {object} "获取成功"
// @Router       /config/base/baseRadioArea/pageNew [post]
func (ctrl RadioAreaController) PageNew(context *gin.Context) {
	var radioAreaQueryDTO radio_area.RadioAreaPageDTO
	if err := context.ShouldBindBodyWithJSON(&radioAreaQueryDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, total, err := ctrl.radioAreaService.PageNew(context, radioAreaQueryDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res, response.WithYfkResponsePage(int(*radioAreaQueryDTO.Rows), total))
}

// ExcelExport godoc
// @Summary      导出台区列表
// @Description  导出台区列表
// @Tags         台区管理
// @Accept       json
// @Produce      json
// @Success      200 {object} "导出成功"
// @Router       /config/base/baseRadioArea/excelExport [get]
func (ctrl RadioAreaController) ExcelExport(context *gin.Context) {
	fileName := context.Query("fileName")
	fileType := context.Query("fileType")
	list, err := ctrl.radioAreaService.List(context, radio_area.RadioAreaQueryDTO{})
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	log.Infof("导出台区列表%d条", len(list))
	// 配置 Excel
	config := &utils.ExcelConfig{
		SheetName:  "台区数据",
		AutoFilter: true,
		FreezePane: "A2",
		Headers: []utils.ExcelHeader{
			{Field: "Mrid", Title: "唯一标识", Width: 25},
			{Field: "Name", Title: "名称", Width: 20},
			{Field: "AliasName", Title: "别名", Width: 20},
			{Field: "Description", Title: "描述", Width: 30},
			{Field: "Prefix", Title: "前缀", Width: 30},
			{Field: "StationMrid", Title: "所属变电站", Width: 20},
			{Field: "FeederMrid", Title: "所属馈线", Width: 30},
			{Field: "PowerAreaMrid", Title: "所属供区", Width: 20},
			{Field: "PowerGridMrid", Title: "所属网格", Width: 15},
			{Field: "PowerGridUnitMrid", Title: "所属网格单元", Width: 15},
			{Field: "Area", Title: "供电范围", Width: 15},
			{Field: "GraphMain", Title: "台区总览图", Width: 30},
			{Field: "GraphGf", Title: "光伏图", Width: 30},
			{Field: "GraphCn", Title: "储能图", Width: 30},
			{Field: "GraphZq", Title: "沼气图", Width: 30},
			{Field: "GraphCd", Title: "充电桩图", Width: 30},
			{Field: "GraphFh", Title: "常规负荷图", Width: 30},
			{Field: "RegionMrid", Title: "所属区域", Width: 30},
			{Field: "SubregionMrid", Title: "所属子区域", Width: 30},
			{Field: "Type", Title: "类型", Width: 15},
		},
	}

	// 导出
	excelUtil := utils.NewExcelUtil(config)
	if fileName == "" {
		fileName = fmt.Sprintf("台区_%s.xlsx", time.Now().Format("20060102"))
	} else {
		if fileType != "" {
			fileName = fileName + "." + fileType
		} else {
			fileName = fileName + ".xlsx" // 默认使用 xlsx 格式
		}
	}
	if err := excelUtil.Export(context, list, fileName); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(500, err.Error()), nil)
		return
	}
	response.WriteYfkResponse(context, nil, "导出成功")
}

// ExcelIncImport godoc
// @Summary      导入台区列表
// @Description  导入台区列表
// @Tags         台区管理
// @Accept       json
// @Produce      json
// @Param        file formData file true "上传的文件"
// @Success      200 {object} "导入成功"
// @Router       /config/base/baseRadioArea/excelIncImport [post]
func (ctrl RadioAreaController) ExcelIncImport(context *gin.Context) {
	// 获取上传的文件
	file, err := context.FormFile("file")
	if err != nil {
		response.WriteYfkResponse(context, errors.WithCode(400, "请上传文件"), nil)
		return
	}
	// 配置导入规则
	config := &utils.ExcelConfig{
		SheetName:    "台区数据",
		DataStartRow: 2,
		Headers: []utils.ExcelHeader{
			{Field: "Mrid", Title: "唯一标识", Required: true, Width: 25},
			{Field: "Name", Title: "名称", Required: true, Width: 20},
			{Field: "AliasName", Title: "别名", Width: 20},
			{Field: "Description", Title: "描述", Required: true, Width: 30},
			{Field: "Prefix", Title: "前缀", Width: 30},
			{Field: "StationMrid", Title: "所属变电站", Width: 20},
			{Field: "FeederMrid", Title: "所属馈线", Width: 30},
			{Field: "PowerAreaMrid", Title: "所属供区", Width: 20},
			{Field: "PowerGridMrid", Title: "所属网格", Width: 15},
			{Field: "PowerGridUnitMrid", Title: "所属网格单元", Width: 15},
			{Field: "Area", Title: "供电范围", Width: 15},
			{Field: "GraphMain", Title: "台区总览图", Width: 30},
			{Field: "GraphGf", Title: "光伏图", Width: 30},
			{Field: "GraphCn", Title: "储能图", Width: 30},
			{Field: "GraphZq", Title: "沼气图", Width: 30},
			{Field: "GraphCd", Title: "充电桩图", Width: 30},
			{Field: "GraphFh", Title: "常规负荷图", Width: 30},
			{Field: "RegionMrid", Title: "所属区域", Width: 30},
			{Field: "SubregionMrid", Title: "所属子区域", Width: 30},
			{Field: "Type", Title: "类型", Width: 15},
		},
	}
	// 导入
	excelUtil := utils.NewExcelUtil(config)
	result, err := excelUtil.Import(file, reflect.TypeOf(tbaseradioarea.TBaseRadioArea{}))
	if err != nil {
		if importErr, ok := err.(*utils.ImportError); ok {
			response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, importErr.Error()), nil)
			return
		}
		response.WriteYfkResponse(context, errors.WithCode(500, err.Error()), nil)
		return
	}
	radioAreas := result.([]tbaseradioarea.TBaseRadioArea)
	res, err := ctrl.radioAreaService.BatchCreateOrUpdate(context, radioAreas)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// ListByMridList godoc
// @Summary      根据台区ID列表获取台区列表
// @Description  根据台区ID列表获取台区列表
// @Tags         台区管理
// @Accept       json
// @Produce      json
// @Param        request body radio_area.RadioAreaQueryDTO true "台区ID列表"
// @Success      200 {object} "获取成功"
// @Router       /config/base/baseRadioArea/listByMridList [post]
func (ctrl RadioAreaController) ListByMridList(context *gin.Context) {
	var radioAreaQueryDTO radio_area.RadioAreaQueryDTO
	if err := context.ShouldBindBodyWithJSON(&radioAreaQueryDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.radioAreaService.ListByMridList(context, radioAreaQueryDTO)
	response.WriteYfkResponse(context, err, res)
}

// GetBaseRadioAreaCase godoc
// @Summary      根据台区ID获取台区物模型
// @Description  根据台区ID获取台区物模型
// @Tags         台区管理
// @Accept       json
// @Produce      json
// @Param        mrid query string true "台区ID"
// @Success      200 {object} "获取成功"
// @Router       /config/base/baseRadioArea/getBaseRadioAreaCase [get]
func (ctrl RadioAreaController) GetBaseRadioAreaCase(context *gin.Context) {
	mrid := context.Query("mrid")
	if mrid == "" {
		response.WriteYfkResponse(context, nil, nil)
		return
	}
	res, err := ctrl.radioAreaService.GetBaseRadioAreaCase(context, mrid)
	response.WriteYfkResponse(context, err, res)
}

// RadioBindGraph godoc
// @Summary      绑定台区和图形
// @Description  绑定台区和图形
// @Tags         台区管理
// @Accept       json
// @Produce      json
// @Param        powerTransformId query string true "台区ID"
// @Param        graphId query string true "图形ID"
// @Success      200 {object} "绑定成功"
// @Router       /config/base/baseRadioArea/radioBindGraph [get]
func (ctrl RadioAreaController) RadioBindGraph(context *gin.Context) {
	powerTransformId := context.Query("powerTransformId")
	graphId := context.Query("graphId")
	if powerTransformId == "" || graphId == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "参数错误"), nil)
		return
	}
	res, err := ctrl.radioAreaService.RadioBindGraph(context, powerTransformId, graphId)
	response.WriteYfkResponse(context, err, res)
}

// GetRadioAreaById godoc
// @Summary      根据台区ID获取台区详情
// @Description  根据台区ID获取台区详情
// @Tags         台区管理
// @Accept       json
// @Produce      json
// @Param        mrid query string true "台区ID"
// @Success      200 {object} "获取成功"
// @Router       /config/base/baseRadioArea/getRadioAreaById [get]
func (ctrl RadioAreaController) GetRadioAreaById(context *gin.Context) {
	mrid := context.Query("mrid")
	if mrid == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "参数错误"), nil)
		return
	}
	res, err := ctrl.radioAreaService.GetRadioAreaById(context, mrid)
	response.WriteYfkResponse(context, err, res)
}

// GetRadioAreaBreakerNumber godoc
// @Summary      根据台区ID获取台区断路器数量
// @Description  根据台区ID获取台区断路器数量
// @Tags         台区管理
// @Accept       json
// @Produce      json
// @Param        mrid query string true "台区ID"
// @Success      200 {object} "获取成功"
// @Router       /config/base/baseRadioArea/getRadioAreaBreakerNumber [get]
func (ctrl RadioAreaController) GetRadioAreaBreakerNumber(context *gin.Context) {
	mrid := context.Query("mrid")
	if mrid == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "参数错误"), nil)
		return
	}
	res, err := ctrl.radioAreaService.GetRadioAreaBreakerNumber(context, mrid)
	response.WriteYfkResponse(context, err, res)
}

// QueryPhotovoltaicRadio godoc
// @Summary      根据子区域ID获取光伏台区列表
// @Description  根据子区域ID获取光伏台区列表
// @Tags         台区管理
// @Accept       json
// @Produce      json
// @Param        subregionMrid query string true "子区域ID"
// @Success      200 {object} "获取成功"
// @Router       /config/base/baseRadioArea/queryPhotovoltaicRadio [get]
func (ctrl RadioAreaController) QueryPhotovoltaicRadio(context *gin.Context) {
	subregionMrid := context.Query("subregionMrid")
	if subregionMrid == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "参数错误"), nil)
		return
	}
	res, err := ctrl.radioAreaService.QueryPhotovoltaicRadio(context, subregionMrid)
	response.WriteYfkResponse(context, err, res)
}

// ListByFeederHasTransfer godoc
// @Summary      根据馈线ID获取有转供的台区列表包含变压器
// @Description  根据馈线ID获取有转供的台区列表
// @Tags         台区管理
// @Accept       json
// @Produce      json
// @Param        feederMrid query string true "馈线ID"
// @Success      200 {object} "获取成功"
// @Router       /config/base/baseRadioArea/listByFeederHasTransfer [get]
func (ctrl RadioAreaController) ListByFeederHasTransfer(context *gin.Context) {
	feederMrid := context.Query("feederMrid")
	if feederMrid == "" {
		response.WriteYfkResponse(context, nil, nil)
		return
	}
	res, err := ctrl.radioAreaService.ListByFeederHasTransfer(context, feederMrid)
	response.WriteYfkResponse(context, err, res)
}
