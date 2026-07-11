package acq

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmityk"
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

type TransmitYkController struct {
	acqTransmitYkService srv_interface.AcqTransmitYkService
}

func newAcqTransmitYkController(srv srv_interface.AcqTransmitYkService) *TransmitYkController {
	return &TransmitYkController{
		acqTransmitYkService: srv,
	}
}

func InstallAcqTransmitYkRouter(router *gin.Engine) {
	g := router.Group("/acq/transmit/yk")
	acqTransmitYkCtrl := newAcqTransmitYkController(service.NewService().AcqService().AcqTransmitYkService())
	g.POST("/batchAdd", acqTransmitYkCtrl.BatchAdd)
	g.PATCH("/update", acqTransmitYkCtrl.Update)
	g.POST("/delete", acqTransmitYkCtrl.Delete)
	g.DELETE("/batchDelete", acqTransmitYkCtrl.BatchDelete)
	g.GET("/page", acqTransmitYkCtrl.Page)
	g.GET("/excelExport", acqTransmitYkCtrl.ExcelExport)
	g.POST("/excelIncImport", acqTransmitYkCtrl.ExcelIncImport)
}

func (c TransmitYkController) BatchAdd(context *gin.Context) {
	var addTransmitPointDTO acq.AddTransmitPointDTO
	if err := context.ShouldBindBodyWithJSON(&addTransmitPointDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.acqTransmitYkService.SaveTransmitByRtuList(context, &addTransmitPointDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)

}
func (c TransmitYkController) Update(context *gin.Context) {
	var acqTransmitYk tacqtransmityk.TAcqTransmitYk
	if err := context.ShouldBindBodyWithJSON(&acqTransmitYk); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.acqTransmitYkService.Update(context, &acqTransmitYk)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (c TransmitYkController) Delete(context *gin.Context) {
	var deleteByIdDTO acq.DeleteTransmitByIdDTO
	if err := context.ShouldBindBodyWithJSON(&deleteByIdDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.acqTransmitYkService.Delete(context, &deleteByIdDTO)

	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (c TransmitYkController) BatchDelete(context *gin.Context) {
	var deleteByIdDTOList []acq.DeleteTransmitByIdDTO
	if err := context.ShouldBindBodyWithJSON(&deleteByIdDTOList); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.acqTransmitYkService.BatchDelete(context, &deleteByIdDTOList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (c TransmitYkController) Page(context *gin.Context) {
	var pageDTO acq.TransmitPointPageDTO
	if err := context.ShouldBindQuery(&pageDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.acqTransmitYkService.Page(context, &pageDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (c TransmitYkController) ExcelExport(context *gin.Context) {
	var excelDTO acq.AcqExcelDTO
	if err := context.ShouldBindQuery(&excelDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	list, err := c.acqTransmitYkService.GetExportData(context, excelDTO.RtuMridList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	log.Infof("导出转发Yk数据%d条", len(list))
	// 配置 Excel
	config := &utils.ExcelConfig{
		SheetName:  "转发Yk数据",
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
		excelDTO.FileName = fmt.Sprintf("转发Yk_%s.xlsx", time.Now().Format("20060102"))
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

func (c TransmitYkController) ExcelIncImport(context *gin.Context) {
	// 获取上传的文件
	file, err := context.FormFile("file")
	if err != nil {
		response.WriteYfkResponse(context, errors.WithCode(400, "请上传文件"), nil)
		return
	}
	// 配置导入规则
	config := &utils.ExcelConfig{
		SheetName:    "转发Yk数据",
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
	ykList := result.([]acq.TransmitExportVo)
	res, err := c.acqTransmitYkService.ExcelIncImport(context, ykList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}
