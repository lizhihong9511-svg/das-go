package controller

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/station"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasestation"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
	"reflect"
	"strconv"
	"time"
)

func InstallStationRouter(router *gin.Engine) {
	g := router.Group("/config/base/station")
	stationCtrl := newStationController(service.NewService().StationService())
	g.POST("/add", stationCtrl.Add)
	g.POST("/batchDelete", stationCtrl.BatchDelete)
	g.DELETE("/delete", stationCtrl.Delete)
	g.GET("/list", stationCtrl.List)
	g.GET("/listByRegion", stationCtrl.ListByRegion)
	g.POST("/page", stationCtrl.Page)
	g.GET("/getStationList", stationCtrl.GetStationList)
	g.GET("/excelExport", stationCtrl.ExcelExport)
	g.POST("/excelImport", stationCtrl.ExcelImport)
	g.PATCH("/update", stationCtrl.Update)
	g.POST("/listByMridList", stationCtrl.ListByMridList)
	g.POST("/getByStationId", stationCtrl.GetByStationId)
}

type StationController struct {
	stationService srv_interface.StationService
}

func newStationController(srv srv_interface.StationService) *StationController {
	return &StationController{stationService: srv}
}

// Add godoc
// @Summary      新增变电站
// @Description  新增变电站
// @Tags         厂站管理
// @Accept       json
// @Produce      json
// @Param        request body tbasestation.TBaseStation true "变电站类"
// @Success      200 {object} "新增成功"
// @Router       /config/base/station/add [post]
func (ctr StationController) Add(context *gin.Context) {
	var stationEntity tbasestation.TBaseStation
	if err := context.ShouldBindBodyWithJSON(&stationEntity); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	res, err := ctr.stationService.Add(context, &stationEntity)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// Delete godoc
// @Summary      删除变电站
// @Description  删除变电站
// @Tags         厂站管理
// @Accept       json
// @Produce      json
// @Param        id query string true "查询条件"
// @Success      200 {object} "新增成功"
// @Router       /config/base/station/delete [get]
func (ctr StationController) Delete(context *gin.Context) {
	id := context.Query("id")
	if id == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "入参不能为空"), nil)
		return
	}
	res, err := ctr.stationService.Delete(context, id)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (ctr StationController) Update(context *gin.Context) {
	var station tbasestation.TBaseStation
	if err := context.ShouldBindBodyWithJSON(&station); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	res, err := ctr.stationService.Update(context, &station)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// BatchDelete godoc
// @Summary      删除变电站
// @Description  删除变电站
// @Tags         厂站管理
// @Accept       json
// @Produce      json
// @Param        request body station.BatchDeleteMridsDTO true "删除类"
// @Success      200 {object} "新增成功"
// @Router       /config/base/station/batchDelete [get]
func (ctr StationController) BatchDelete(context *gin.Context) {
	var batchDeleteMridsDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&batchDeleteMridsDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	mrids := batchDeleteMridsDTO.Mrids
	if mrids == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "入参不能为空"), nil)
		return
	}
	res, err := ctr.stationService.BatchDelete(context, mrids)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// List godoc
// @Summary      根据条件查询变电站信息列表
// @Description  根据条件查询变电站信息列表
// @Tags         厂站管理
// @Accept       json
// @Produce      json
// @Param        subregionMrid query string true "所属的子地理区域mrid"
// @Param        voltageLevel query int32 true "电压等级"
// @Param        name query string true "名称(模糊查询)"
// @Success      200 {object} "新增成功"
// @Router       /config/base/station/list [get]
func (ctr StationController) List(context *gin.Context) {
	subregionMrid := context.Query("subregionMrid")
	voltageLevelStr := context.Query("voltageLevel")
	voltageLevel, err := strconv.Atoi(voltageLevelStr)
	if err != nil {
		voltageLevel = 0
	}
	name := context.Query("name")
	res, _, err1 := ctr.stationService.List(context, subregionMrid, voltageLevel, name)
	if err1 != nil {
		response.WriteYfkResponse(context, err1, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// Page godoc
// @Summary      根据条件变电站查询分页
// @Description  根据条件变电站查询分页
// @Tags         厂站管理
// @Accept       json
// @Produce      json
// @Param        request body station.StationQueryDTO true "变电站查询类"
// @Success      200 {object} core.Response{data=[]station.StationPageVO,meta=v1.ListMeta} "查询成功"
// @Router       /config/base/station/page [post]
func (ctr StationController) Page(context *gin.Context) {
	var stationQueryDTO station.StationQueryDTO
	if err := context.ShouldBindBodyWithJSON(&stationQueryDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	list, total, err := ctr.stationService.Page(context, &stationQueryDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, list, response.WithYfkResponsePage(int(*stationQueryDTO.PageSize), int(total)))
}

// ListByRegion godoc
// @Summary      根据条件查询变电站信息列表
// @Description  根据条件查询变电站信息列表
// @Tags         厂站管理
// @Accept       json
// @Produce      json
// @Param        regionMrid query string true "所属的区域mrid"
// @Param        subregionMrid query int32 true "所属的子地理区域mrid"
// @Success      200 {object} core.Response{data=[]tbasestation.TBaseStation,meta=v1.ListMeta} "查询成功"
// @Router       /config/base/station/listByRegion [get]
func (ctr StationController) ListByRegion(context *gin.Context) {
	regionMrid := context.Query("regionMrid")
	subregionMrid := context.Query("subregionMrid")
	res, err := ctr.stationService.ListByRegion(context, regionMrid, subregionMrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// GetStationList godoc
// @Summary      根据条件变电站查询分页
// @Description  根据条件变电站查询分页
// @Tags         厂站管理
// @Accept       json
// @Produce      json
// @Param        request body station.StationQueryDTO true "变电站查询类"
// @Success      200 {object} core.Response{data=[]station.StationPageVO,meta=v1.ListMeta} "查询成功"
// @Router       /config/base/station/getStationList [get]
func (ctr StationController) GetStationList(context *gin.Context) {
	var stationQueryDTO station.StationQueryDTO
	if err := context.ShouldBindQuery(&stationQueryDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, err.Error()), nil)
	}
	list, total, err := ctr.stationService.GetStationList(context, &stationQueryDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, list, response.WithYfkResponsePage(int(*stationQueryDTO.PageSize), int(total)))
}

// ExcelExport godoc
// @Summary      导出excel
// @Description  导出excel
// @Tags         厂站管理
// @Accept       json
// @Produce      json
// @Param        fileName query string true "fileName"
// @Param        subregionMrid query string true "所属的子地理区域mrid"
// @Param        fileType query string true "fileType(csv,xsl,xslx)"
// @Success      200 {object}  "导出成功"
// @Router       /config/base/station/excelExport [get]
func (ctr StationController) ExcelExport(context *gin.Context) {
	fileName := context.Query("fileName")
	subregionMrid := context.Query("subregionMrid")
	//fileType := context.Query("fileType")
	list, total, err := ctr.stationService.List(context, subregionMrid, 0, "")
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	log.Infof("导出变电站数据%d条", total)
	// 配置 Excel
	config := &utils.ExcelConfig{
		SheetName:  "变电站数据",
		AutoFilter: true,
		FreezePane: "A2",
		Headers: []utils.ExcelHeader{
			{Field: "Mrid", Title: "MRID", Width: 25},
			{Field: "Name", Title: "名称", Width: 20},
			{Field: "AliasName", Title: "别名", Width: 20},
			{Field: "Description", Title: "描述", Width: 30},
			{Field: "PathName", Title: "路径名", Width: 30},
			{Field: "PathAliasName", Title: "路径别名", Width: 30},
			{Field: "StationType", Title: "变电站类型", Width: 15},
			{Field: "SubregionMrid", Title: "所属的子区域", Width: 20},
			{Field: "VoltageLevel", Title: "电压等级(kV)", Width: 15},
			{Field: "SystemType", Title: "系统类型", Width: 15},
			{Field: "Capacity", Title: "变电容量(兆伏安)", Width: 15},
			{Field: "MainPicture", Title: "主接线图名称", Width: 30},
		},
	}

	// 导出
	excelUtil := utils.NewExcelUtil(config)
	if fileName == "" {
		fileName = fmt.Sprintf("变电站_%s.xlsx", time.Now().Format("20060102"))
	} else {
		fileName = fileName + ".xlsx"
	}
	if err := excelUtil.Export(context, list, fileName); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(500, err.Error()), nil)
		return
	}
	response.WriteYfkResponse(context, nil, true)
}

// ExcelImport godoc
// @Summary      导入excel
// @Description  导入excel
// @Tags         厂站管理
// @Accept       json
// @Produce      json
// @Param        file form __file true "file"
// @Success      200 {object}  "导入成功"
// @Router       /config/base/station/excelImport [post]
func (ctr StationController) ExcelImport(context *gin.Context) {
	// 获取上传的文件
	file, err := context.FormFile("file")
	if err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "请上传文件"), nil)
		return
	}
	// 配置导入规则
	config := &utils.ExcelConfig{
		SheetName:    "变电站数据",
		DataStartRow: 2,
		Headers: []utils.ExcelHeader{
			{Field: "Mrid", Title: "MRID", Required: true, Width: 25},
			{Field: "Name", Title: "名称", Required: true, Width: 20},
			{Field: "AliasName", Title: "别名", Width: 20},
			{Field: "Description", Title: "描述", Required: true, Width: 30},
			{Field: "PathName", Title: "路径名", Width: 30},
			{Field: "PathAliasName", Title: "路径别名", Width: 30},
			{Field: "StationType", Title: "变电站类型", Required: true, Width: 15},
			{Field: "SubregionMrid", Title: "所属的子区域", Required: true, Width: 20},
			{Field: "VoltageLevel", Title: "电压等级(kV)", Width: 15},
			{Field: "SystemType", Title: "系统类型", Width: 15},
			{Field: "Capacity", Title: "变电容量(兆伏安)", Width: 15},
			{Field: "MainPicture", Title: "主接线图名称", Width: 30},
		},
	}
	// 导入
	excelUtil := utils.NewExcelUtil(config)
	result, err := excelUtil.Import(file, reflect.TypeOf(tbasestation.TBaseStation{}))
	if err != nil {
		if importErr, ok := err.(*utils.ImportError); ok {
			response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, importErr.Error()), nil)
			return
		}
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "导入失败,文件格式错误"), nil)
		return
	}
	stations := result.([]tbasestation.TBaseStation)
	res, err := ctr.stationService.BatchCreateOrUpdate(context, stations)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (ctr StationController) ListByMridList(context *gin.Context) {
	//todo 暂时不用
}

func (ctr StationController) GetByStationId(context *gin.Context) {
	mrid := context.Query("mrid")
	if mrid == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "mrid不能为空！"), nil)
		return
	}
	res, _ := ctr.stationService.GetById(context, mrid)
	response.WriteYfkResponse(context, nil, res)
}
