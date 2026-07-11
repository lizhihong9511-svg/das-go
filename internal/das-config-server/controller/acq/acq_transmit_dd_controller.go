package acq

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmitdd"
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

type TransmitDdController struct {
	acqTransmitDdService srv_interface.AcqTransmitDdService
}

func newAcqTransmitDdController(srv srv_interface.AcqTransmitDdService) *TransmitDdController {
	return &TransmitDdController{
		acqTransmitDdService: srv,
	}
}

func InstallAcqTransmitDdRouter(router *gin.Engine) {
	g := router.Group("/acq/transmit/dd")
	acqTransmitDdCtrl := newAcqTransmitDdController(service.NewService().AcqService().AcqTransmitDdService())
	g.POST("/batchAdd", acqTransmitDdCtrl.BatchAdd)
	g.PATCH("/update", acqTransmitDdCtrl.Update)
	g.POST("/delete", acqTransmitDdCtrl.Delete)
	g.DELETE("/batchDelete", acqTransmitDdCtrl.BatchDelete)
	g.GET("/page", acqTransmitDdCtrl.Page)
	g.GET("/excelExport", acqTransmitDdCtrl.ExcelExport)
	g.POST("/excelIncImport", acqTransmitDdCtrl.ExcelIncImport)
}

func (c TransmitDdController) BatchAdd(context *gin.Context) {
	var addTransmitPointDTO acq.AddTransmitPointDTO
	if err := context.ShouldBindBodyWithJSON(&addTransmitPointDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.acqTransmitDdService.SaveTransmitByRtuList(context, &addTransmitPointDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)

}
func (c TransmitDdController) Update(context *gin.Context) {
	var acqTransmitDd tacqtransmitdd.TAcqTransmitDd
	if err := context.ShouldBindBodyWithJSON(&acqTransmitDd); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.acqTransmitDdService.Update(context, &acqTransmitDd)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (c TransmitDdController) Delete(context *gin.Context) {
	var deleteByIdDTO acq.DeleteTransmitByIdDTO
	if err := context.ShouldBindBodyWithJSON(&deleteByIdDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.acqTransmitDdService.Delete(context, &deleteByIdDTO)

	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (c TransmitDdController) BatchDelete(context *gin.Context) {
	var deleteByIdDTOList []acq.DeleteTransmitByIdDTO
	if err := context.ShouldBindBodyWithJSON(&deleteByIdDTOList); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.acqTransmitDdService.BatchDelete(context, &deleteByIdDTOList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (c TransmitDdController) Page(context *gin.Context) {
	var pageDTO acq.TransmitPointPageDTO
	if err := context.ShouldBindQuery(&pageDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.acqTransmitDdService.Page(context, &pageDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (c TransmitDdController) ExcelExport(context *gin.Context) {
	var excelDTO acq.AcqExcelDTO
	if err := context.ShouldBindQuery(&excelDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	list, err := c.acqTransmitDdService.GetExportData(context, excelDTO.RtuMridList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	log.Infof("导出转发Dd数据%d条", len(list))
	// 配置 Excel
	config := &utils.ExcelConfig{
		SheetName:  "转发Dd数据",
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
		excelDTO.FileName = fmt.Sprintf("转发Dd_%s.xlsx", time.Now().Format("20060102"))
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

func (c TransmitDdController) ExcelIncImport(context *gin.Context) {
	// 获取上传的文件
	file, err := context.FormFile("file")
	if err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "请上传文件"), nil)
		return
	}
	// 配置导入规则
	config := &utils.ExcelConfig{
		SheetName:    "转发Dd数据",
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
	ddList := result.([]acq.TransmitExportVo)
	res, err := c.acqTransmitDdService.ExcelIncImport(context, ddList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}
