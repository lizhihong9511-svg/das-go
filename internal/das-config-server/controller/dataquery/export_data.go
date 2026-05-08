// 文件路径：internal/das-config-server/controller/dataquery/export_data.go
package dataquery

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/dataquery_api"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
)

// InstallExportDataRouter 安装常规负荷监视路由
func InstallExportDataRouter(router *gin.Engine) {
	g := router.Group("/common/dataquery/export")
	ctrl := newExportDataController(service.NewService().DataQueryService().ExportDataService())

	// 获取统计数据
	g.GET("/getPropsByType", ctrl.GetPropsByType)

	// 获取本周绿电供应占比
	g.POST("/queryHistoryListPage", ctrl.QueryHistoryListPage)

	// 导出历史遥测数据到excel
	g.POST("/exportExcel", ctrl.ExportExcel)

}

// ExportDataController 配网历史数据导出接口
type ExportDataController struct {
	ExportDataService srv_interface.ExportDataService
}

func newExportDataController(srv srv_interface.ExportDataService) *ExportDataController {
	return &ExportDataController{
		ExportDataService: srv,
	}
}

// GetPropsByType 查询指定设备类型的属性
// @Summary 查询指定设备类型的属性
// @Tags 配网历史数据导出
// @Param equipmentType query int false "设备大类"
// @Param equipmentSmallType query int false "设备小类"
// @Success 200 {object} response.ResultData
// @Router /common/dataquery/export/getPropsByType [get]
func (ctrl *ExportDataController) GetPropsByType(c *gin.Context) {
	var equipmentType int
	var equipmentSmallType int

	if err := c.ShouldBindQuery(&struct {
		EquipmentType      *int `form:"equipmentType"`
		EquipmentSmallType *int `form:"equipmentSmallType"`
	}{
		EquipmentType:      &equipmentType,
		EquipmentSmallType: &equipmentSmallType,
	}); err != nil {
		response.WriteYfkResponse(c, nil, err)
		return
	}

	result, err := ctrl.ExportDataService.GetPropsByType(c, equipmentType, equipmentSmallType)
	if err != nil {
		response.WriteYfkResponse(c, nil, err)
		return
	}

	response.WriteYfkResponse(c, nil, result)
}

// QueryHistoryListPage 分页查询历史数据
// @Summary 分页查询历史数据
// @Tags 配网历史数据导出
// @Param exportDataDTO body dataquery_api.ExportDataDTO true "导出参数"
// @Success 200 {object} response.ResultData
// @Router /common/dataquery/export/queryHistoryListPage [post]
func (ctrl *ExportDataController) QueryHistoryListPage(c *gin.Context) {
	var exportDataDTO dataquery_api.ExportDataDTO
	if err := c.ShouldBindBodyWithJSON(&exportDataDTO); err != nil {
		response.WriteYfkResponse(c, nil, err)
		return
	}

	result, err := ctrl.ExportDataService.QueryHistoryListPage(c, &exportDataDTO)
	if err != nil {
		response.WriteYfkResponse(c, nil, err)
		return
	}

	response.WriteYfkResponse(c, nil, result)
}

// ExportExcel 导出历史遥测数据到excel
// @Summary 导出历史遥测数据到excel
// @Tags 配网历史数据导出
// @Param exportDataDTO body dataquery_api.ExportDataDTO true "导出参数"
// @Success 200 {file} file
// @Router /common/dataquery/export/exportExcel [post]
func (ctrl *ExportDataController) ExportExcel(c *gin.Context) {
	var exportDataDTO dataquery_api.ExportDataDTO
	if err := c.ShouldBindBodyWithJSON(&exportDataDTO); err != nil {
		response.WriteYfkResponse(c, nil, err)
		return
	}

	err := ctrl.ExportDataService.ExportExcel(c, c.Writer, &exportDataDTO)
	if err != nil {
		log.Errorf("导出Excel失败: %v", err)
		return
	}
}
