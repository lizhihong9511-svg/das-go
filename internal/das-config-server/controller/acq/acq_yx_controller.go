package acq

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqyx"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
	"reflect"
	"time"
)

type AcqYxController struct {
	acqYxService srv_interface.AcqYxService
}

func newAcqYxController(srv srv_interface.AcqYxService) *AcqYxController {
	return &AcqYxController{
		acqYxService: srv,
	}
}

func InstallAcqYxRouter(router *gin.Engine) {
	g := router.Group("/acq/yx")
	acqYxCtrl := newAcqYxController(service.NewService().AcqService().AcqYxService())
	g.GET("/nextPointNo", acqYxCtrl.NextPointNo)
	g.POST("/add", acqYxCtrl.Add)
	g.POST("/batchAdd", acqYxCtrl.BatchAdd)
	g.POST("/update", acqYxCtrl.Update)
	g.POST("/updateAcqYx", acqYxCtrl.UpdateAcqYx)
	g.POST("/batchUpdateListAcqPointPrefix", acqYxCtrl.BatchUpdateListAcqPointPrefix)
	g.POST("/batchUpdatePrefix", acqYxCtrl.BatchUpdatePrefix)
	g.PATCH("/updatePrefix", acqYxCtrl.UpdatePrefix)
	g.POST("/batchReplacePrefixAndName", acqYxCtrl.BatchReplacePrefixAndName)
	g.PATCH("/replacePrefixAndName", acqYxCtrl.ReplacePrefixAndName)
	g.DELETE("/cascadeDelete", acqYxCtrl.CascadeDelete)
	g.DELETE("/batchDelete", acqYxCtrl.BatchDelete)
	g.POST("/batchDeleteByIds", acqYxCtrl.BatchDeleteByIds)
	g.GET("/batchDeleteByEquipment", acqYxCtrl.BatchDeleteByEquipment)
	g.GET("/page", acqYxCtrl.Page)
	g.GET("/pageDt", acqYxCtrl.PageDt)
	g.POST("/excelExport", acqYxCtrl.ExcelExport)
	g.POST("/excelIncImport", acqYxCtrl.ExcelIncImport)
	g.GET("/acqYxDtExcelExport", acqYxCtrl.AcqYxDtExcelExport)
}

func (ctrl AcqYxController) NextPointNo(context *gin.Context) {
	rtuMrid := context.Query("rtuMrid")
	if rtuMrid == "" {
		response.WriteYfkResponse(context, errors.New("rtuMrid is empty"), nil)
		return
	}
	pointNo, err := ctrl.acqYxService.NextPointNo(context, rtuMrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, pointNo)
}

func (ctrl AcqYxController) Add(context *gin.Context) {
	var acqYx tacqyx.TacqYx
	if err := context.ShouldBindBodyWithJSON(&acqYx); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqYxService.Add(context, acqYx)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (ctrl AcqYxController) BatchAdd(context *gin.Context) {
	var batchAcqPoint acq.BatchAcqPoint
	if err := context.ShouldBindBodyWithJSON(&batchAcqPoint); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqYxService.BatchAdd(context, batchAcqPoint)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (ctrl AcqYxController) Update(context *gin.Context) {
	var acqYx tacqyx.TacqYx
	if err := context.ShouldBindBodyWithJSON(&acqYx); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqYxService.Update(context, acqYx)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (ctrl AcqYxController) UpdateAcqYx(context *gin.Context) {
	var acqPoint acq.AcqPoint
	if err := context.ShouldBindBodyWithJSON(&acqPoint); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqYxService.UpdateAcqYx(context, acqPoint)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (ctrl AcqYxController) BatchUpdateListAcqPointPrefix(context *gin.Context) {
	var acqPointList []acq.AcqPoint
	if err := context.ShouldBindBodyWithJSON(&acqPointList); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqYxService.BatchUpdateListAcqPointPrefix(context, acqPointList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (ctrl AcqYxController) BatchUpdatePrefix(context *gin.Context) {
	var acqList []tacqyx.TacqYx
	if err := context.ShouldBindBodyWithJSON(&acqList); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqYxService.BatchUpdatePrefix(context, acqList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (ctrl AcqYxController) UpdatePrefix(context *gin.Context) {
	var acqList []tacqyx.TacqYx
	if err := context.ShouldBindBodyWithJSON(&acqList); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqYxService.UpdatePrefix(context, acqList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (ctrl AcqYxController) BatchReplacePrefixAndName(context *gin.Context) {
	//todo implement me
	//暂时为用到
}

func (ctrl AcqYxController) ReplacePrefixAndName(context *gin.Context) {
	var dtoList []acq.ReplaceAcqDTO
	if err := context.ShouldBindBodyWithJSON(&dtoList); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqYxService.ReplacePrefixAndName(context, dtoList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (ctrl AcqYxController) CascadeDelete(context *gin.Context) {
	rtuMrid := context.Query("rtuMrid")
	pointNo := context.Query("pointNo")
	res, err := ctrl.acqYxService.CascadeDelete(context, rtuMrid, pointNo)
	if err != nil {
		response.WriteYfkResponse(context, err, false)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (ctrl AcqYxController) BatchDelete(context *gin.Context) {
	var acqPointKeyDTOS []acq.AcqPointKeyDTO
	if err := context.ShouldBindBodyWithJSON(&acqPointKeyDTOS); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqYxService.BatchDelete(context, acqPointKeyDTOS)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (ctrl AcqYxController) BatchDeleteByIds(context *gin.Context) {
	var mridList []string
	if err := context.ShouldBindBodyWithJSON(&mridList); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqYxService.BatchDeleteByIds(context, mridList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (ctrl AcqYxController) BatchDeleteByEquipment(context *gin.Context) {
	equipmentMrid := context.Query("equipmentMrid")
	if equipmentMrid == "" {
		response.WriteYfkResponse(context, errors.New("equipmentMrid is empty"), nil)
		return
	}
	res, err := ctrl.acqYxService.BatchDeleteByEquipment(context, equipmentMrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (ctrl AcqYxController) Page(context *gin.Context) {
	var pageDTO acq.AcqPointPageQueryDTO
	if err := context.ShouldBindQuery(&pageDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, total, err := ctrl.acqYxService.Page(context, pageDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	var pageVo common.PageVO
	pageVo.Total = total
	pageVo.Records = res
	pageVo.Current = *pageDTO.Page
	pageVo.Size = *pageDTO.Rows
	pageVo.Pages = int64(int(total) / int(*pageDTO.Rows))
	response.WriteYfkResponse(context, err, pageVo, response.WithYfkResponsePage(int(*pageDTO.Rows), int(total)))
}

func (ctrl AcqYxController) PageDt(context *gin.Context) {
	var pageDTO acq.AcqPointPageQueryDTO
	if err := context.ShouldBindQuery(&pageDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, total, err := ctrl.acqYxService.PageDt(context, pageDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res, response.WithYfkResponsePage(int(*pageDTO.Rows), int(total)))
}

func (ctrl AcqYxController) ExcelExport(context *gin.Context) {
	var excelDTO acq.AcqExcelDTO
	if err := context.ShouldBindBodyWithJSON(&excelDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	if len(excelDTO.RtuMrid) == 0 {
		response.WriteYfkResponse(context, errors.New("rtuMrid is empty"), nil)
		return
	}
	list, err := ctrl.acqYxService.ListByRtuList(context, excelDTO.RtuMrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	log.Infof("导出acqYx数据%d条", len(list))
	// 配置 Excel
	config := &utils.ExcelConfig{
		SheetName:  "acqYx数据",
		AutoFilter: true,
		FreezePane: "A2",
		Headers: []utils.ExcelHeader{
			{Field: "Mrid", Title: "遥信点唯一标识", Width: 25},
			{Field: "RtuMrid", Title: "遥信RTU唯一编号", Width: 20},
			{Field: "PointNo", Title: "遥信点序号", Width: 20},
			{Field: "Prefix", Title: "遥信点名称前缀", Width: 30},
			{Field: "Name", Title: "遥信点名称", Width: 30},
			{Field: "Description", Title: "遥信点描述", Width: 20},
		},
	}

	// 导出
	excelUtil := utils.NewExcelUtil(config)
	if excelDTO.FileName == "" {
		excelDTO.FileName = fmt.Sprintf("acqYx_%s.xlsx", time.Now().Format("20060102"))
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

func (ctrl AcqYxController) ExcelIncImport(context *gin.Context) {
	// 获取上传的文件
	file, err := context.FormFile("file")
	if err != nil {
		response.WriteYfkResponse(context, errors.WithCode(400, "请上传文件"), nil)
		return
	}
	// 配置导入规则
	config := &utils.ExcelConfig{
		SheetName:    "acqYx数据",
		DataStartRow: 2,
		Headers: []utils.ExcelHeader{
			{Field: "Mrid", Title: "遥信点唯一标识", Required: true, Width: 25},
			{Field: "RtuMrid", Title: "遥信RTU唯一编号", Required: true, Width: 20},
			{Field: "PointNo", Title: "遥信点序号", Width: 20},
			{Field: "Prefix", Title: "遥信点名称前缀", Width: 30},
			{Field: "Name", Title: "遥信点名称", Width: 30},
			{Field: "Description", Title: "遥信点描述", Required: true, Width: 20},
		},
	}
	// 导入
	excelUtil := utils.NewExcelUtil(config)
	result, err := excelUtil.Import(file, reflect.TypeOf(tacqyx.TacqYx{}))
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
	acqYxList := result.([]tacqyx.TacqYx)
	res, err := ctrl.acqYxService.BatchCreateOrUpdate(context, acqYxList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (ctrl AcqYxController) AcqYxDtExcelExport(context *gin.Context) {
	rtuMrids := context.Query("rtuMrids")
	fileName := context.Query("fileName")
	fileType := context.Query("fileType")
	keyword := context.Query("keyword")
	if rtuMrids == "" {
		response.WriteYfkResponse(context, errors.New("rtuMrids is empty"), nil)
		return
	}
	list, err := ctrl.acqYxService.ListByRtuIds(context, rtuMrids, keyword)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	log.Infof("导出acqYx实时数据%d条", len(list))
	// 配置 Excel
	config := &utils.ExcelConfig{
		SheetName:  "acqYx实时数据",
		AutoFilter: true,
		FreezePane: "A2",
		Headers: []utils.ExcelHeader{
			{Field: "Mrid", Title: "遥信点唯一标识", Width: 25},
			{Field: "RtuMrid", Title: "遥信RTU唯一编号", Width: 20},
			{Field: "RtuName", Title: "遥信RTU名称", Width: 20},
			{Field: "PointNo", Title: "遥信点序号", Width: 20},
			{Field: "Prefix", Title: "遥信点名称前缀", Width: 30},
			{Field: "Name", Title: "遥信点名称", Width: 30},
			{Field: "Description", Title: "遥信点描述", Width: 20},
			{Field: "DtValue", Title: "遥信点实时值", Width: 20},
			{Field: "DtQuality", Title: "遥信点质量码", Width: 20},
			{Field: "UpdateTime", Title: "遥信点更新时间(时间戳)", Width: 20},
			{Field: "UpdateTimeStr", Title: "遥信点更新时间(字符串时间)", Width: 20},
		},
	}

	// 导出
	excelUtil := utils.NewExcelUtil(config)
	if fileName == "" {
		fileName = fmt.Sprintf("acqYx_%s.xlsx", time.Now().Format("20060102"))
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
