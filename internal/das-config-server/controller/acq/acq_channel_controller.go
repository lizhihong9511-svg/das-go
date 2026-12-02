package acq

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqcch"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
	"reflect"
	"strconv"
	"time"
)

type AcqChannelController struct {
	acqChannelService srv_interface.AcqChannelService
}

func newAcqChannelController(srv srv_interface.AcqChannelService) *AcqChannelController {
	return &AcqChannelController{
		acqChannelService: srv,
	}
}

func InstallAcqChannelRouter(router *gin.Engine) {
	g := router.Group("/acq/channel")
	acqChannelCtrl := newAcqChannelController(service.NewService().AcqService().AcqChannelService())
	g.POST("/add", acqChannelCtrl.Add)
	g.PATCH("/update", acqChannelCtrl.Update)
	g.DELETE("/delete", acqChannelCtrl.Delete)
	g.POST("/batchDelete", acqChannelCtrl.BatchDelete)
	g.GET("/listChannelView", acqChannelCtrl.ListChannelView)
	g.GET("/count", acqChannelCtrl.Count)
	g.GET("/page", acqChannelCtrl.Page)
	g.POST("/excelImport", acqChannelCtrl.ExcelImport)
	g.POST("/excelExport", acqChannelCtrl.ExcelExport)
	g2 := router.Group("/acq/acq-gui")
	g2.POST("/listByDb", acqChannelCtrl.ListByDb)
	g2.GET("/getCchStatusCount", acqChannelCtrl.GetCchStatusCount)
	g3 := router.Group("/acq/point")
	g3.GET("/count", acqChannelCtrl.PointCount)
	g4 := router.Group("/acq/excel")
	g4.GET("/excelExportCCH", acqChannelCtrl.ExcelExportCCH)

}

// Add godoc
// @Summary      添加通道
// @Description  添加通道
// @Tags         acq-通道管理
// @Accept       json
// @Produce      json
// @Param        channel body tacqcch.TacqCch true "Channel"
// @Success      200 {object}
// @Router       /acq/channel/add [post]
func (ctrl AcqChannelController) Add(context *gin.Context) {
	var channel tacqcch.TacqCch
	if err := context.ShouldBindBodyWithJSON(&channel); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqChannelService.Add(context, channel)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// Update godoc
// @Summary      更新通道
// @Description  更新通道
// @Tags         acq-通道管理
// @Accept       json
// @Produce      json
// @Param        channel body tacqcch.TacqCch true "Channel"
// @Success      200 {object}
// @Router       /acq/channel/update [patch]
func (ctrl AcqChannelController) Update(context *gin.Context) {
	var channel tacqcch.TacqCch
	if err := context.ShouldBindBodyWithJSON(&channel); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqChannelService.Update(context, channel)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// Delete godoc
// @Summary      删除通道
// @Description  删除通道
// @Tags         acq-通道管理
// @Accept       json
// @Produce      json
// @Param        id query string true "ID"
// @Success      200 {object}
// @Router       /acq/channel/delete [delete]
func (ctrl AcqChannelController) Delete(context *gin.Context) {
	id := context.Query("id")
	res, err := ctrl.acqChannelService.Delete(context, id)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// BatchDelete godoc
// @Summary      批量删除通道
// @Description  批量删除通道
// @Tags         acq-通道管理
// @Accept       json
// @Produce      json
// @Param        idList body api.BatchDeleteMridsDTO true "ID List"
// @Success      200 {object}
// @Router       /acq/channel/batchDelete [post]
func (ctrl AcqChannelController) BatchDelete(context *gin.Context) {
	var batchDeleteIdListDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&batchDeleteIdListDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqChannelService.BatchDelete(context, batchDeleteIdListDTO.IdList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// ListChannelView godoc
// @Summary      获取通道列表
// @Description  获取通道列表
// @Tags         acq-通道管理
// @Accept       json
// @Produce      json
// @Success      200 {object}
// @Router       /acq/channel/listChannelView [get]
func (ctrl AcqChannelController) ListChannelView(context *gin.Context) {
	res, err := ctrl.acqChannelService.ListChannelView(context)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// Count godoc
// @Summary      获取通道数量
// @Description  获取通道数量
// @Tags         acq-通道管理
// @Accept       json
// @Produce      json
// @Success      200 {object}
// @Router       /acq/channel/count [get]
func (ctrl AcqChannelController) Count(context *gin.Context) {
	res, err := ctrl.acqChannelService.Count(context)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// Page godoc
// @Summary      获取通道分页列表
// @Description  获取通道分页列表
// @Tags         acq-通道管理
// @Accept       json
// @Produce      json
// @Param        page query int true "Page"
// @Param        rows query int true "Rows"
// @Success      200 {object}
// @Router       /acq/channel/page [get]
func (ctrl AcqChannelController) Page(context *gin.Context) {
	var acqCchPageDTO acq.AcqCchPageDTO
	if err := context.ShouldBindQuery(&acqCchPageDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	useFlag := context.Query("useFlag")
	if useFlag == "" {
		acqCchPageDTO.UseFlag = nil
	}
	res, total, err := ctrl.acqChannelService.Page(context, acqCchPageDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	var pageVo common.PageVO
	pageVo.Total = total
	pageVo.Records = res
	pageVo.Current = *acqCchPageDTO.Page
	pageVo.Size = *acqCchPageDTO.Rows
	pageVo.Pages = int64(int(total) / int(*acqCchPageDTO.Rows))
	response.WriteYfkResponse(context, err, pageVo, response.WithYfkResponsePage(int(*acqCchPageDTO.Rows), int(total)))
}

// ExcelImport godoc
// @Summary      通道Excel导入
// @Description  通道Excel导入
// @Tags         acq-通道管理
// @Accept       json
// @Produce      json
// @Param        file body acq.AcqExcelDTO true "File"
// @Success      200 {object}
// @Router       /acq/channel/excelImport [post]
func (ctrl AcqChannelController) ExcelImport(context *gin.Context) {
	// 获取上传的文件
	file, err := context.FormFile("file")
	if err != nil {
		response.WriteYfkResponse(context, errors.WithCode(400, "请上传文件"), nil)
		return
	}
	// 配置导入规则
	config := &utils.ExcelConfig{
		SheetName:    "acqCch数据",
		DataStartRow: 2,
		Headers: []utils.ExcelHeader{
			{Field: "Mrid", Title: "唯一编号", Required: true, Width: 25},
			{Field: "Name", Title: "通道名称", Required: true, Width: 20},
			{Field: "Description", Title: "通道描述", Width: 20},
			{Field: "Type", Title: "通道类型", Width: 30},
			{Field: "NodeMrid", Title: "所属采集节点", Width: 20},
			{Field: "LocalIp", Title: "本机IP", Width: 20},
			{Field: "LocalPort", Title: "本机监听端口", Width: 20},
			{Field: "RemoteIp", Title: "远端设备IP", Width: 20},
			{Field: "RemotePort", Title: "远端设备端口", Width: 20},
			{Field: "ComParam", Title: "串口参数", Width: 20},
			{Field: "ProtocolId", Title: "协议ID", Width: 20},
			{Field: "ProtocolParam", Title: "通道规约参数", Width: 20},
			{Field: "UseFlag", Title: "启用标志", Width: 20},
			{Field: "Extend", Title: "扩展预留", Width: 20},
			{Field: "WlglFlag", Title: "是否正反向隔离", Width: 20},
		},
	}
	// 导入
	excelUtil := utils.NewExcelUtil(config)
	result, err := excelUtil.Import(file, reflect.TypeOf(tacqcch.TacqCch{}))
	if err != nil {
		if importErr, ok := err.(*utils.ImportError); ok {
			context.JSON(400, gin.H{
				"code":    400,
				"message": importErr.Error(),
				"errors":  importErr.Errors,
			})
			return
		}
		response.WriteYfkResponse(context, errors.WithCode(500, err.Error()), nil)
		return
	}
	acqCchList := result.([]tacqcch.TacqCch)
	res, err := ctrl.acqChannelService.BatchCreateOrUpdate(context, acqCchList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// ExcelExport godoc
// @Summary      通道Excel导出
// @Description  通道Excel导出
// @Tags         acq-通道管理
// @Accept       json
// @Produce      json
// @Param        excelDTO body acq.AcqExcelDTO true "ExcelDTO"
// @Success      200 {object}
// @Router       /acq/channel/excelExport [post]
func (ctrl AcqChannelController) ExcelExport(context *gin.Context) {
	var excelDTO acq.AcqExcelDTO
	if err := context.ShouldBindBodyWithJSON(&excelDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	list, err := ctrl.acqChannelService.ListByIds(context, excelDTO.RtuMrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	log.Infof("导出acqCch数据%d条", len(list))
	// 配置 Excel
	config := &utils.ExcelConfig{
		SheetName:  "acqCch数据",
		AutoFilter: true,
		FreezePane: "A2",
		Headers: []utils.ExcelHeader{
			{Field: "Mrid", Title: "唯一编号", Width: 25},
			{Field: "Name", Title: "通道名称", Width: 20},
			{Field: "Description", Title: "通道描述", Width: 20},
			{Field: "Type", Title: "通道类型", Width: 30},
			{Field: "NodeMrid", Title: "所属采集节点", Width: 20},
			{Field: "LocalIp", Title: "本机IP", Width: 20},
			{Field: "LocalPort", Title: "本机监听端口", Width: 20},
			{Field: "RemoteIp", Title: "远端设备IP", Width: 20},
			{Field: "RemotePort", Title: "远端设备端口", Width: 20},
			{Field: "ComParam", Title: "串口参数", Width: 20},
			{Field: "ProtocolId", Title: "协议ID", Width: 20},
			{Field: "ProtocolParam", Title: "通道规约参数", Width: 20},
			{Field: "UseFlag", Title: "启用标志", Width: 20},
			{Field: "Extend", Title: "扩展预留", Width: 20},
			{Field: "WlglFlag", Title: "是否正反向隔离", Width: 20},
		},
	}

	// 导出
	excelUtil := utils.NewExcelUtil(config)
	if excelDTO.FileName == "" {
		excelDTO.FileName = fmt.Sprintf("acqCch_%s.xlsx", time.Now().Format("20060102"))
	} else {
		if excelDTO.FileType != "" {
			excelDTO.FileName = excelDTO.FileName + "." + excelDTO.FileType
		} else {
			excelDTO.FileName = excelDTO.FileName + ".xlsx" // 默认使用 xlsx 格式
		}
	}
	if err := excelUtil.Export(context, list, excelDTO.FileName); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(500, err.Error()), nil)
		return
	}
	response.WriteYfkResponse(context, nil, true)
}

// ListByDb godoc
// @Summary      根据数据库条件查询通道列表
// @Description  根据数据库条件查询通道列表
// @Tags         acq-通道管理
// @Accept       json
// @Produce      json
// @Param        acqDTO body acq.AcqDTO true "AcqDTO"
// @Success      200 {object}
// @Router       /acq/channel/listByDb [post]
func (ctrl AcqChannelController) ListByDb(context *gin.Context) {
	var acqDTO acq.AcqDTO
	if err := context.ShouldBindBodyWithJSON(&acqDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqChannelService.ListByDb(context, acqDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	//手动分页
	records := make([]*acq.AcqOnlineVO, 0)
	// 计算分页起止
	start := (*acqDTO.Page - 1) * *acqDTO.Rows
	end := *acqDTO.Page * *acqDTO.Rows
	total := int64(len(res))
	// 防止越界
	if start <= total {
		if end > total {
			end = total
		}
		records = res[start:end]
	}
	response.WriteYfkResponse(context, nil, records, response.WithYfkResponsePage(int(*acqDTO.Rows), int(total)))
}

// GetCchStatusCount godoc
// @Summary      获取通道状态数量
// @Description  获取通道状态数量
// @Tags         acq-通道管理
// @Accept       json
// @Produce      json
// @Success      200 {object}
// @Router       /acq/channel/getCchStatusCount [get]
func (ctrl AcqChannelController) GetCchStatusCount(context *gin.Context) {
	res, err := ctrl.acqChannelService.GetCchStatusCount(context)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)

}

// PointCount godoc
// @Summary      获取通道点数统计
// @Description  获取通道点数统计
// @Tags         acq-通道管理
// @Accept       json
// @Produce      json
// @Success      200 {object}
// @Router       /acq/channel/pointCount [get]
func (ctrl AcqChannelController) PointCount(context *gin.Context) {
	res, err := ctrl.acqChannelService.PointCount(context)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

func (ctrl AcqChannelController) ExcelExportCCH(context *gin.Context) {
	fileName := context.Query("fileName")
	fileType := context.Query("fileType")
	status := context.Query("status")
	statusInt, _ := strconv.Atoi(status)
	acqDTO := acq.AcqDTO{Status: &statusInt}
	res, err := ctrl.acqChannelService.ListByDb(context, acqDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	log.Infof("导出通道在线数据%d条", len(res))
	// 配置 Excel
	config := &utils.ExcelConfig{
		SheetName:  "acqCch数据",
		AutoFilter: true,
		FreezePane: "A2",
		Headers: []utils.ExcelHeader{
			{Field: "CchId", Title: "通道的id", Width: 25},
			{Field: "CchName", Title: "通道名称", Width: 20},
			{Field: "RtuId", Title: "rtu的id", Width: 20},
			{Field: "RtuName", Title: "所属RTU", Width: 20},
			{Field: "MasterFlag", Title: "通道类型", Width: 20},
			{Field: "RemoteIp", Title: "ip", Width: 20},
			{Field: "RemotePort", Title: "端口", Width: 20},
			{Field: "Status", Title: "通道状态", Width: 20},
			{Field: "StatusName", Title: "状态名称", Width: 20},
			{Field: "RtuStatus", Title: "RTU链路状态", Width: 20},
			{Field: "RtuStatusName", Title: "RTU状态名称", Width: 20},
			{Field: "RecentLinkTime", Title: "上线时间", Width: 20},
			{Field: "RecentUnlinkTime", Title: "离线时间", Width: 20},
			{Field: "ConnectTimes", Title: "连接次数", Width: 20},
			{Field: "NodeName", Title: "所属节点", Width: 20},
			{Field: "NodeMrid", Title: "所属采集节点", Width: 20},
			{Field: "SubregionMrid", Title: "所属子区域", Width: 20},
			{Field: "SubregionName", Title: "所属子区域名称", Width: 20},
		},
	}

	// 导出
	excelUtil := utils.NewExcelUtil(config)
	if fileName == "" {
		fileName = utils.DatedExportFileName(context, "通道在线数据", "ChannelOnlineData")
	} else {
		if fileType != "" {
			fileName = fileName + "." + fileType
		} else {
			fileName = fileName + ".xlsx" // 默认使用 xlsx 格式
		}
	}
	if err := excelUtil.Export(context, res, fileName); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(500, err.Error()), nil)
		return
	}
	response.WriteYfkResponse(context, nil, true)
}
