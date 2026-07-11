package acq

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmityx"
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

type TransmitYxController struct {
	acqTransmitYxService srv_interface.AcqTransmitYxService
}

func newAcqTransmitYxController(srv srv_interface.AcqTransmitYxService) *TransmitYxController {
	return &TransmitYxController{
		acqTransmitYxService: srv,
	}
}

func InstallAcqTransmitYxRouter(router *gin.Engine) {
	g := router.Group("/acq/transmit/yx")
	acqTransmitYxCtrl := newAcqTransmitYxController(service.NewService().AcqService().AcqTransmitYxService())
	g.POST("/batchAdd", acqTransmitYxCtrl.BatchAdd)
	g.PATCH("/update", acqTransmitYxCtrl.Update)
	g.POST("/delete", acqTransmitYxCtrl.Delete)
	g.DELETE("/batchDelete", acqTransmitYxCtrl.BatchDelete)
	g.GET("/page", acqTransmitYxCtrl.Page)
	g.GET("/excelExport", acqTransmitYxCtrl.ExcelExport)
	g.POST("/excelIncImport", acqTransmitYxCtrl.ExcelIncImport)
}

func (c TransmitYxController) BatchAdd(context *gin.Context) {
	var addTransmitPointDTO acq.AddTransmitPointDTO
	if err := context.ShouldBindBodyWithJSON(&addTransmitPointDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.acqTransmitYxService.SaveTransmitByRtuList(context, &addTransmitPointDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)

}
func (c TransmitYxController) Update(context *gin.Context) {
	var acqTransmitYx tacqtransmityx.TAcqTransmitYx
	if err := context.ShouldBindBodyWithJSON(&acqTransmitYx); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.acqTransmitYxService.Update(context, &acqTransmitYx)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (c TransmitYxController) Delete(context *gin.Context) {
	var deleteByIdDTO acq.DeleteTransmitByIdDTO
	if err := context.ShouldBindBodyWithJSON(&deleteByIdDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.acqTransmitYxService.Delete(context, &deleteByIdDTO)

	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (c TransmitYxController) BatchDelete(context *gin.Context) {
	var deleteByIdDTOList []acq.DeleteTransmitByIdDTO
	if err := context.ShouldBindBodyWithJSON(&deleteByIdDTOList); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.acqTransmitYxService.BatchDelete(context, &deleteByIdDTOList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (c TransmitYxController) Page(context *gin.Context) {
	var pageDTO acq.TransmitPointPageDTO
	if err := context.ShouldBindQuery(&pageDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.acqTransmitYxService.Page(context, &pageDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (c TransmitYxController) ExcelExport(context *gin.Context) {
	var excelDTO acq.AcqExcelDTO
	if err := context.ShouldBindQuery(&excelDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	list, err := c.acqTransmitYxService.GetExportData(context, excelDTO.RtuMridList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	log.Infof("导出转发Yx数据%d条", len(list))
	// 配置 Excel
	config := &utils.ExcelConfig{
		SheetName:  "转发Yx数据",
		AutoFilter: true,
		FreezePane: "A2",
		Headers: []utils.ExcelHeader{
			{Field: "Mrid", Title: "点ID", Width: 25},
			{Field: "RtuMrid", Title: "RTU唯一编号", Width: 20},
			{Field: "PointNo", Title: "点序号", Width: 20},
			{Field: "PointPrefix", Title: "点名称前缀", Width: 20},
			{Field: "PointName", Title: "点名称", Width: 30},
		},
	}

	// 导出
	excelUtil := utils.NewExcelUtil(config)
	if excelDTO.FileName == "" {
		excelDTO.FileName = fmt.Sprintf("转发Yx_%s.xlsx", time.Now().Format("20060102"))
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

func (c TransmitYxController) ExcelIncImport(context *gin.Context) {
	// 获取上传的文件
	file, err := context.FormFile("file")
	if err != nil {
		response.WriteYfkResponse(context, errors.WithCode(400, "请上传文件"), nil)
		return
	}
	// 配置导入规则
	config := &utils.ExcelConfig{
		SheetName:    "转发Yx数据",
		DataStartRow: 2,
		Headers: []utils.ExcelHeader{
			{Field: "Mrid", Title: "点ID", Width: 25},
			{Field: "RtuMrid", Title: "RTU唯一编号", Width: 20},
			{Field: "PointNo", Title: "点序号", Width: 20},
			{Field: "PointPrefix", Title: "点名称前缀", Width: 20},
			{Field: "PointName", Title: "点名称", Width: 30},
		},
	}
	// 导入
	excelUtil := utils.NewExcelUtil(config)
	result, err := excelUtil.Import(file, reflect.TypeOf(acq.TransmitExportVo{}))
	if err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, err.Error()), nil)
		return
	}
	yxxList := result.([]acq.TransmitExportVo)
	res, err := c.acqTransmitYxService.ExcelIncImport(context, yxxList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}
