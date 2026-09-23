package controller

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/feeder"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasefeeder"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
	"reflect"
	"strings"
	"time"
)

func InstallFeederRouter(router *gin.Engine) {
	g := router.Group("/config/base/feeder")
	feederCtrl := newFeederController(service.NewService().FeederService())
	g.POST("/add", feederCtrl.Add)
	g.PATCH("/update", feederCtrl.Update)
	g.DELETE("/delete", feederCtrl.Delete)
	g.POST("/batchDelete", feederCtrl.BatchDelete)
	g.GET("/list", feederCtrl.List)
	g.GET("/getFeeder", feederCtrl.GetFeeder)
	g.GET("/getAllFeeder", feederCtrl.GetAllFeeder)
	g.POST("/pageNew", feederCtrl.PageNew)
	g.GET("/excelExport", feederCtrl.ExcelExport)
	g.POST("/excelIncImport", feederCtrl.ExcelIncImport)
	g.POST("/listByMridList", feederCtrl.ListByMridList)
	g.GET("/treeByFeederMrid", feederCtrl.TreeByFeederMrid)
	g.GET("/getBaseFeederCase", feederCtrl.GetBaseFeederCase)
}

type FeederController struct {
	feederService srv_interface.FeederService
}

func newFeederController(srv srv_interface.FeederService) *FeederController {
	return &FeederController{feederService: srv}
}

// Add godoc
// @Summary      新增馈线
// @Description  新增馈线
// @Tags         馈线管理
// @Accept       json
// @Produce      json
// @Param        request body tbasefeeder.TBaseFeeder true "馈线类"
// @Success      200 {object} "新增成功"
// @Router       /config/base/feeder/add [post]
func (ctrl FeederController) Add(context *gin.Context) {
	var feederEntity tbasefeeder.TBaseFeeder
	if err := context.ShouldBindBodyWithJSON(&feederEntity); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	res, err := ctrl.feederService.Add(context, &feederEntity)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// Update godoc
// @Summary      修改馈线
// @Description  修改馈线
// @Tags         馈线管理
// @Accept       json
// @Produce      json
// @Param        request body tbasefeeder.TBaseFeeder true "馈线类"
// @Success      200 {object} "修改成功"
// @Router       /config/base/feeder/update [post]
func (ctrl FeederController) Update(context *gin.Context) {
	var feederEntity tbasefeeder.TBaseFeeder
	if err := context.ShouldBindBodyWithJSON(&feederEntity); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	res, err := ctrl.feederService.Update(context, &feederEntity)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// Delete godoc
// @Summary      删除馈线
// @Description  删除馈线
// @Tags         馈线管理
// @Accept       json
// @Produce      json
// @Param        mrid query string true "馈线mrid"
// @Success      200 {object} "获取成功"
// @Router       /config/base/feeder/delete [get]
func (ctrl FeederController) Delete(context *gin.Context) {
	mrid := context.Query("mrid")
	if mrid == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "参数错误"), nil)
		return
	}
	res, err := ctrl.feederService.Delete(context, mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// BatchDelete godoc
// @Summary      批量删除馈线
// @Description  批量删除馈线
// @Tags         馈线管理
// @Accept       json
// @Produce      json
// @Param        mrid query string true "馈线mrid"
// @Success      200 {object} "删除成功"
// @Router       /config/base/feeder/batchDelete [post]
func (ctrl FeederController) BatchDelete(context *gin.Context) {
	var batchDeleteMridDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&batchDeleteMridDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	mrids := batchDeleteMridDTO.Mrids
	if mrids == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "mrid入参不能为空"), nil)
		return
	}
	res, err := ctrl.feederService.BatchDelete(context, mrids)
	if err != nil {
		response.WriteYfkResponse(context, err, res)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// List godoc
// @Summary      获取馈线列表
// @Description  获取馈线列表
// @Tags         馈线管理
// @Accept       json
// @Produce      json
// @Param        feedrId query string true "馈线mrid"
// @Success      200 {object} "获取成功"
// @Router       /config/base/feeder/list [get]
func (ctrl FeederController) List(context *gin.Context) {
	var feederDTO feeder.FeederQueryDTO
	if err := context.ShouldBindQuery(&feederDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	res, err := ctrl.feederService.List(context, &feederDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// GetFeeder godoc
// @Summary      获取馈线
// @Description  获取馈线
// @Tags         馈线管理
// @Accept       json
// @Produce      json
// @Param        feedrId query string true "馈线mrid"
// @Success      200 {object} "获取成功"
// @Router       /config/base/feeder/getFeeder [get]
func (ctrl FeederController) GetFeeder(context *gin.Context) {
	feedrId := context.Query("feedrId")
	if feedrId == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "参数错误"), nil)
		return
	}
	res, err := ctrl.feederService.GetFeeder(context, feedrId)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// GetAllFeeder godoc
// @Summary      获取所有馈线
// @Description  获取所有馈线
// @Tags         馈线管理
// @Accept       json
// @Produce      json
// @Success      200 {object} "获取成功"
// @Router       /config/base/feeder/getAllFeeder [get]

func (ctrl FeederController) GetAllFeeder(context *gin.Context) {
	var feederDTO feeder.FeederQueryDTO
	if err := context.ShouldBindQuery(&feederDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	res, err := ctrl.feederService.GetAllFeeder(context, &feederDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// PageNew godoc
// @Summary      获取馈线分页列表
// @Description  获取馈线分页列表
// @Tags         馈线管理
// @Accept       json
// @Produce      json
// @Success      200 {object} "获取成功"
// @Router       /config/base/feeder/pageNew [post]
func (ctrl FeederController) PageNew(context *gin.Context) {
	var feederDTO feeder.FeederQueryDTO
	if err := context.ShouldBindBodyWithJSON(&feederDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	res, total, err := ctrl.feederService.PageNew(context, &feederDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res, response.WithYfkResponsePage(int(*feederDTO.Rows), total))
}

// ExcelExport godoc
// @Summary      导出馈线Excel
// @Description  导出馈线Excel
// @Tags         馈线管理
// @Accept       json
// @Produce      json
// @Success      200 {object} "导出成功"
// @Router       /config/base/feeder/excelExport [get]
func (ctrl FeederController) ExcelExport(context *gin.Context) {
	var feederDTO feeder.FeederExportDTO
	if err := context.ShouldBindQuery(&feederDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	var mridList []string
	if feederDTO.MridList != "" {
		mridList = strings.Split(feederDTO.MridList, ",")
	}
	var feederQueryDTO = feeder.FeederQueryDTO{
		StationMrid: feederDTO.StationMrid,
		BusMrid:     feederDTO.BusMrid,
		MridSet:     mridList,
	}
	list, err := ctrl.feederService.List(context, &feederQueryDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	log.Infof("导出馈线数据%d条", len(list))
	// 配置 Excel
	config := &utils.ExcelConfig{
		SheetName:  "馈线数据",
		AutoFilter: true,
		FreezePane: "A2",
		Headers: []utils.ExcelHeader{
			{Field: "Mrid", Title: "唯一标识", Width: 25},
			{Field: "Name", Title: "名称", Width: 20},
			{Field: "AliasName", Title: "别名", Width: 20},
			{Field: "Description", Title: "描述", Width: 30},
			{Field: "Prefix", Title: "前缀", Width: 30},
			{Field: "RegionMrid", Title: "所属区域", Width: 30},
			{Field: "StationMrid", Title: "所属变电站", Width: 20},
			{Field: "SubregionMrid", Title: "所属的子区域", Width: 20},
			{Field: "VoltageBaseMrid", Title: "基准电压等级", Width: 15},
			{Field: "BusMrid", Title: "所属母线", Width: 15},
			{Field: "MonitorGraph", Title: "监视图", Width: 30},
			{Field: "ActiveBalanceGraph", Title: "主动平衡图", Width: 30},
			{Field: "ReactivePowerControlGraph", Title: "无功功率控制图", Width: 30},
			{Field: "Type", Title: "类型", Width: 15},
		},
	}

	// 导出
	fileName := feederDTO.FileName
	fileType := feederDTO.FileType
	excelUtil := utils.NewExcelUtil(config)
	if fileName == "" {
		fileName = fmt.Sprintf("馈线_%s.xlsx", time.Now().Format("20060102"))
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
	response.WriteYfkResponse(context, nil, true)
}

// ExcelIncImport godoc
// @Summary      导入馈线Excel
// @Description  导入馈线Excel
// @Tags         馈线管理
// @Accept       json
// @Produce      json
// @Success      200 {object} "导入成功"
// @Router       /config/base/feeder/excelIncImport [post]

func (ctrl FeederController) ExcelIncImport(context *gin.Context) {
	// 获取上传的文件
	file, err := context.FormFile("file")
	if err != nil {
		response.WriteYfkResponse(context, errors.WithCode(400, "请上传文件"), nil)
		return
	}
	// 配置导入规则
	config := &utils.ExcelConfig{
		SheetName:    "馈线数据",
		DataStartRow: 2,
		Headers: []utils.ExcelHeader{
			{Field: "Mrid", Title: "唯一标识", Required: true, Width: 25},
			{Field: "Name", Title: "名称", Required: true, Width: 20},
			{Field: "AliasName", Title: "别名", Width: 20},
			{Field: "Description", Title: "描述", Required: true, Width: 30},
			{Field: "Prefix", Title: "前缀", Width: 30},
			{Field: "RegionMrid", Title: "所属区域", Width: 30},
			{Field: "StationMrid", Title: "所属变电站", Width: 20},
			{Field: "SubregionMrid", Title: "所属的子区域", Width: 20},
			{Field: "VoltageBaseMrid", Title: "基准电压等级", Width: 15},
			{Field: "BusMrid", Title: "所属母线", Width: 15},
			{Field: "MonitorGraph", Title: "监视图", Width: 30},
			{Field: "ActiveBalanceGraph", Title: "主动平衡图", Width: 30},
			{Field: "ReactivePowerControlGraph", Title: "无功功率控制图", Width: 30},
			{Field: "Type", Title: "类型", Width: 15},
		},
	}
	// 导入
	excelUtil := utils.NewExcelUtil(config)
	result, err := excelUtil.Import(file, reflect.TypeOf(tbasefeeder.TBaseFeeder{}))
	if err != nil {
		if importErr, ok := err.(*utils.ImportError); ok {
			response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, importErr.Error()), nil)
			return
		}
		response.WriteYfkResponse(context, errors.WithCode(500, err.Error()), nil)
		return
	}
	feeders := result.([]tbasefeeder.TBaseFeeder)
	res, err := ctrl.feederService.BatchCreateOrUpdate(context, feeders)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// ListByMridList godoc
// @Summary      获取馈线列表
// @Description  获取馈线列表
// @Tags         馈线管理
// @Accept       json
// @Produce      json
// @Param        mridList query string true "馈线mrid列表"
// @Success      200 {object} "获取成功"
// @Router       /config/base/feeder/listByMridList [post]
func (ctrl FeederController) ListByMridList(context *gin.Context) {
	var feederDTO feeder.FeederQueryDTO
	if err := context.ShouldBindBodyWithJSON(&feederDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	res, err := ctrl.feederService.ListByMridList(context, &feederDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// TreeByFeederMrid godoc
// @Summary      获取馈线树
// @Description  获取馈线树
// @Tags         馈线管理
// @Accept       json
// @Produce      json
// @Param        feederMrid query string true "馈线mrid"
// @Success      200 {object} "获取成功"
// @Router       /config/base/feeder/treeByFeederMrid [get]
func (ctrl FeederController) TreeByFeederMrid(context *gin.Context) {
	//todo 已停止使用
	feederMrid := context.Query("feederMrid")
	res, err := ctrl.feederService.TreeByFeederMrid(context, feederMrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (ctrl FeederController) GetBaseFeederCase(context *gin.Context) {
	mrid := context.Query("mrid")
	if mrid == "" {
		response.WriteYfkResponse(context, nil, nil)
		return
	}
	res, err := ctrl.feederService.GetBaseFeederCase(context, mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}
