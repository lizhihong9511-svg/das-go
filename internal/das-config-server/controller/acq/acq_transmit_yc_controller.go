package acq

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmityc"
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

type TransmitYcController struct {
	acqTransmitYcService srv_interface.AcqTransmitYcService
}

func newAcqTransmitYcController(srv srv_interface.AcqTransmitYcService) *TransmitYcController {
	return &TransmitYcController{
		acqTransmitYcService: srv,
	}
}

func InstallAcqTransmitYcRouter(router *gin.Engine) {
	g := router.Group("/acq/transmit/yc")
	acqTransmitYcCtrl := newAcqTransmitYcController(service.NewService().AcqService().AcqTransmitYcService())
	g.POST("/batchAdd", acqTransmitYcCtrl.BatchAdd)
	g.PATCH("/update", acqTransmitYcCtrl.Update)
	g.POST("/delete", acqTransmitYcCtrl.Delete)
	g.DELETE("/batchDelete", acqTransmitYcCtrl.BatchDelete)
	g.GET("/page", acqTransmitYcCtrl.Page)
	g.GET("/excelExport", acqTransmitYcCtrl.ExcelExport)
	g.POST("/excelIncImport", acqTransmitYcCtrl.ExcelIncImport)
}

func (c TransmitYcController) BatchAdd(context *gin.Context) {
	var addTransmitPointDTO acq.AddTransmitPointDTO
	if err := context.ShouldBindBodyWithJSON(&addTransmitPointDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.acqTransmitYcService.SaveTransmitByRtuList(context, &addTransmitPointDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)

}
func (c TransmitYcController) Update(context *gin.Context) {
	var acqTransmitYc tacqtransmityc.TAcqTransmitYc
	if err := context.ShouldBindBodyWithJSON(&acqTransmitYc); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.acqTransmitYcService.Update(context, &acqTransmitYc)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (c TransmitYcController) Delete(context *gin.Context) {
	var deleteByIdDTO acq.DeleteTransmitByIdDTO
	if err := context.ShouldBindBodyWithJSON(&deleteByIdDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.acqTransmitYcService.Delete(context, &deleteByIdDTO)

	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (c TransmitYcController) BatchDelete(context *gin.Context) {
	var deleteByIdDTOList []acq.DeleteTransmitByIdDTO
	if err := context.ShouldBindBodyWithJSON(&deleteByIdDTOList); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.acqTransmitYcService.BatchDelete(context, &deleteByIdDTOList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (c TransmitYcController) Page(context *gin.Context) {
	var pageDTO acq.TransmitPointPageDTO
	if err := context.ShouldBindQuery(&pageDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.acqTransmitYcService.Page(context, &pageDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (c TransmitYcController) ExcelExport(context *gin.Context) {
	var excelDTO acq.AcqExcelDTO
	if err := context.ShouldBindQuery(&excelDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	list, err := c.acqTransmitYcService.GetExportData(context, excelDTO.RtuMridList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	log.Infof("导出转发Yc数据%d条", len(list))
	// 配置 Excel
	config := &utils.ExcelConfig{
		SheetName:  "转发Yc数据",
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
		excelDTO.FileName = fmt.Sprintf("转发Yc_%s.xlsx", time.Now().Format("20060102"))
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

func (c TransmitYcController) ExcelIncImport(context *gin.Context) {
	// 获取上传的文件
	file, err := context.FormFile("file")
	if err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "请上传文件"), nil)
		return
	}
	// 配置导入规则
	config := &utils.ExcelConfig{
		SheetName:    "转发Yc数据",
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
	ycList := result.([]acq.TransmitExportVo)
	res, err := c.acqTransmitYcService.ExcelIncImport(context, ycList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}
