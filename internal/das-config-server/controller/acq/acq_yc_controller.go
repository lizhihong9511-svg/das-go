package acq

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqyc"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
	"reflect"
	"strconv"
	"strings"
	"time"
)

type AcqYcController struct {
	acqYcService srv_interface.AcqYcService
}

func newAcqYcController(srv srv_interface.AcqYcService) *AcqYcController {
	return &AcqYcController{
		acqYcService: srv,
	}
}

func InstallAcqYcRouter(router *gin.Engine) {
	g := router.Group("/acq/yc")
	acqYxCtrl := newAcqYcController(service.NewService().AcqService().AcqYcService())
	g.GET("/nextPointNo", acqYxCtrl.NextPointNo)
	g.POST("/add", acqYxCtrl.Add)
	g.POST("/batchAdd", acqYxCtrl.BatchAdd)
	g.PATCH("/update", acqYxCtrl.Update)
	g.POST("/updateAcqYc", acqYxCtrl.UpdateAcqYc)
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
	g.GET("/acqYcDtExcelExport", acqYxCtrl.AcqYcDtExcelExport)
	g.GET("/noTransmitPage", acqYxCtrl.NoTransmitPage)
}

// NextPointNo godoc
// @Summary      根据rtuMrid获取下一个可用的点序号
// @Description  根据rtuMrid获取下一个可用的点序号
// @Tags         acq-yc管理
// @Accept       json
// @Produce      json
// @Param        rtuMrid query string true "rtuMrid"
// @Success      200 {object} int
// @Router       /acq/yc/nextPointNo [get]
func (ctrl AcqYcController) NextPointNo(context *gin.Context) {
	rtuMrid := context.Query("rtuMrid")
	if rtuMrid == "" {
		response.WriteYfkResponse(context, errors.New("rtuMrid is empty"), nil)
		return
	}
	pointNo, err := ctrl.acqYcService.NextPointNo(context, rtuMrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, pointNo)
}

// Add godoc
// @Summary      新增采集遥测配置信息
// @Description  新增采集遥测配置信息
// @Tags         acq-yc管理
// @Accept       json
// @Produce      json
// @Param        acqYc body tacqyc.TacqYc true "acqYc"
// @Success      200 {object}
// @Router       /acq/yc/add [post]
func (ctrl AcqYcController) Add(context *gin.Context) {
	var acqYx tacqyc.TacqYc
	if err := context.ShouldBindBodyWithJSON(&acqYx); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqYcService.Add(context, acqYx)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// BatchAdd godoc
// @Summary      批量新增采集遥测配置信息
// @Description  批量新增采集遥测配置信息
// @Tags         acq-yc管理
// @Accept       json
// @Produce      json
// @Param        batchAcqPoint body acq.BatchAcqPoint true "batchAcqPoint"
// @Success      200 {object}
// @Router       /acq/yc/batchAdd [post]
func (ctrl AcqYcController) BatchAdd(context *gin.Context) {
	var batchAcqPoint acq.BatchAcqPoint
	if err := context.ShouldBindBodyWithJSON(&batchAcqPoint); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqYcService.BatchAdd(context, batchAcqPoint)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// Update godoc
// @Summary      更新采集遥测配置信息
// @Description  更新采集遥测配置信息
// @Tags         acq-yc管理
// @Accept       json
// @Produce      json
// @Param        acqYc body tacqyc.TacqYc true "acqYc"
// @Success      200 {object}
// @Router       /acq/yc/update [patch]
func (ctrl AcqYcController) Update(context *gin.Context) {
	var acqYc tacqyc.TacqYc
	if err := context.ShouldBindBodyWithJSON(&acqYc); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqYcService.Update(context, acqYc)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// UpdateAcqYc godoc
// @Summary      更新采集遥测配置信息
// @Description  更新采集遥测配置信息
// @Tags         acq-yc管理
// @Accept       json
// @Produce      json
// @Param        acqPoint body acq.AcqPoint true "acqPoint"
// @Success      200 {object}
// @Router       /acq/yc/updateAcqYc [post]
func (ctrl AcqYcController) UpdateAcqYc(context *gin.Context) {
	var acqPoint acq.AcqPoint
	if err := context.ShouldBindBodyWithJSON(&acqPoint); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqYcService.UpdateAcqYc(context, acqPoint)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// BatchUpdateListAcqPointPrefix godoc
// @Summary      批量更新采集遥测配置信息
// @Description  批量更新采集遥测配置信息
// @Tags         acq-yc管理
// @Accept       json
// @Produce      json
// @Param        acqPointList body acq.BatchAcqPoint true "acqPointList"
// @Success      200 {object}
// @Router       /acq/yc/batchUpdateListAcqPointPrefix [post]
func (ctrl AcqYcController) BatchUpdateListAcqPointPrefix(context *gin.Context) {
	var acqPointList []acq.AcqPoint
	if err := context.ShouldBindBodyWithJSON(&acqPointList); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqYcService.BatchUpdateListAcqPointPrefix(context, acqPointList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// BatchUpdatePrefix godoc
// @Summary      批量更新采集遥测配置信息
// @Description  批量更新采集遥测配置信息
// @Tags         acq-yc管理
// @Accept       json
// @Produce      json
// @Param        acqList body []tacqyc.TacqYc true "acqList"
// @Success      200 {object}
// @Router       /acq/yc/batchUpdatePrefix [post]
func (ctrl AcqYcController) BatchUpdatePrefix(context *gin.Context) {
	var acqList []tacqyc.TacqYc
	if err := context.ShouldBindBodyWithJSON(&acqList); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqYcService.BatchUpdatePrefix(context, acqList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// UpdatePrefix godoc
// @Summary      批量修改采集点前缀
// @Description  批量修改采集点前缀
// @Tags         acq-yc管理
// @Accept       json
// @Produce      json
// @Param        acqList body []tacqyc.TacqYc true "acqList"
// @Success      200 {object}
// @Router       /acq/yc/updatePrefix [patch]
func (ctrl AcqYcController) UpdatePrefix(context *gin.Context) {
	var acqList []tacqyc.TacqYc
	if err := context.ShouldBindBodyWithJSON(&acqList); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqYcService.UpdatePrefix(context, acqList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (ctrl AcqYcController) BatchReplacePrefixAndName(context *gin.Context) {

}

// ReplacePrefixAndName godoc
// @Summary      批量修改采集点前缀和名称
// @Description  批量修改采集点前缀和名称
// @Tags         acq-yc管理
// @Accept       json
// @Produce      json
// @Param        dtoList body []acq.ReplaceAcqDTO true "dtoList"
// @Success      200 {object}
// @Router       /acq/yc/replacePrefixAndName [patch]

func (ctrl AcqYcController) ReplacePrefixAndName(context *gin.Context) {
	var dtoList []acq.ReplaceAcqDTO
	if err := context.ShouldBindBodyWithJSON(&dtoList); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqYcService.ReplacePrefixAndName(context, dtoList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// CascadeDelete godoc
// @Summary      根据rtuMrid和pointNo级联删除采集遥测配置信息
// @Description  根据rtuMrid和pointNo级联删除采集遥测配置信息
// @Tags         acq-yc管理
// @Accept       json
// @Produce      json
// @Param        rtuMrid query string true "rtuMrid"
// @Param        pointNo query string true "pointNo"
// @Success      200 {object}
// @Router       /acq/yc/cascadeDelete [delete]
func (ctrl AcqYcController) CascadeDelete(context *gin.Context) {
	rtuMrid := context.Query("rtuMrid")
	pointNo := context.Query("pointNo")
	var pointNoInt32 int32
	if pointNo != "" {
		parseNO, _ := strconv.ParseInt(pointNo, 10, 32)
		pointNoInt32 = int32(parseNO)
	}
	res, err := ctrl.acqYcService.CascadeDelete(context, rtuMrid, pointNoInt32)
	if err != nil {
		response.WriteYfkResponse(context, err, false)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// BatchDelete godoc
// @Summary      批量删除采集遥测配置信息
// @Description  批量删除采集遥测配置信息
// @Tags         acq-yc管理
// @Accept       json
// @Produce      json
// @Param        acqPointKeyDTOS body []acq.AcqPointKeyDTO true "acqPointKeyDTOS"
// @Success      200 {object}
// @Router       /acq/yc/batchDelete [delete]
func (ctrl AcqYcController) BatchDelete(context *gin.Context) {
	var acqPointKeyDTOS []acq.AcqPointKeyDTO
	if err := context.ShouldBindBodyWithJSON(&acqPointKeyDTOS); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqYcService.BatchDelete(context, acqPointKeyDTOS)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// BatchDeleteByIds godoc
// @Summary      根据mrid列表批量删除采集遥测配置信息
// @Description  根据mrid列表批量删除采集遥测配置信息
// @Tags         acq-yc管理
// @Accept       json
// @Produce      json
// @Param        mridList body []string true "mridList"
// @Success      200 {object}
// @Router       /acq/yc/batchDeleteByIds [delete]
func (ctrl AcqYcController) BatchDeleteByIds(context *gin.Context) {
	var mridList []string
	if err := context.ShouldBindBodyWithJSON(&mridList); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqYcService.BatchDeleteByIds(context, mridList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// BatchDeleteByEquipment godoc
// @Summary      批量删除指定点号采集点通过设备id
// @Description  批量删除指定点号采集点通过设备id
// @Tags         acq-yc管理
// @Accept       json
// @Produce      json
// @Param        equipmentMrid query string true "equipmentMrid"
// @Success      200 {object}
// @Router       /acq/yc/batchDeleteByEquipment [get]
func (ctrl AcqYcController) BatchDeleteByEquipment(context *gin.Context) {
	equipmentMrid := context.Query("equipmentMrid")
	if equipmentMrid == "" {
		response.WriteYfkResponse(context, errors.New("equipmentMrid is empty"), nil)
		return
	}
	res, err := ctrl.acqYcService.BatchDeleteByEquipment(context, equipmentMrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// Page godoc
// @Summary      根据关键字搜（名称、前缀、描述）索多个字段并分页
// @Description  根据关键字搜（名称、前缀、描述）索多个字段并分页
// @Tags         acq-yc管理
// @Accept       json
// @Produce      json
// @Param        pageDTO body acq.AcqPointPageQueryDTO true "pageDTO"
// @Success      200 {object} []common.PageVO
// @Router       /acq/yc/page [get]
func (ctrl AcqYcController) Page(context *gin.Context) {
	var pageDTO acq.AcqPointPageQueryDTO
	if err := context.ShouldBindQuery(&pageDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, total, err := ctrl.acqYcService.Page(context, pageDTO)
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

// PageDt godoc
// @Summary      分页查询遥测采集点实时数据
// @Description  分页查询遥测采集点实时数据
// @Tags         acq-yc管理
// @Accept       json
// @Produce      json
// @Param        pageDTO body acq.AcqPointPageQueryDTO true "pageDTO"
// @Success      200 {object} []acq.AcqVO
// @Router       /acq/yc/pageDt [get]
func (ctrl AcqYcController) PageDt(context *gin.Context) {
	var pageDTO acq.AcqPointPageQueryDTO
	if err := context.ShouldBindQuery(&pageDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, total, err := ctrl.acqYcService.PageDt(context, pageDTO)
	var pageVO common.PageVO
	pageVO.Total = total
	pageVO.Records = res
	pageVO.Current = *pageDTO.Page
	pageVO.Size = *pageDTO.Rows
	pageVO.Pages = int64(int(total) / int(*pageDTO.Rows))
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, pageVO, response.WithYfkResponsePage(int(*pageDTO.Rows), int(total)))
}

// ExcelExport godoc
// @Summary      导出遥测采集点数据
// @Description  导出遥测采集点数据
// @Tags         acq-yc管理
// @Accept       json
// @Produce      json
// @Param        excelDTO body acq.AcqExcelDTO true "excelDTO"
// @Success      200 {object}
// @Router       /acq/yc/excelExport [post]
func (ctrl AcqYcController) ExcelExport(context *gin.Context) {
	var excelDTO acq.AcqExcelDTO
	if err := context.ShouldBindBodyWithJSON(&excelDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	list, err := ctrl.acqYcService.ListByRtuIds(context, excelDTO.RtuMrid, "")
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	log.Infof("导出acqYc数据%d条", len(list))
	// 配置 Excel
	config := &utils.ExcelConfig{
		SheetName:  "acqYc数据",
		AutoFilter: true,
		FreezePane: "A2",
		Headers: []utils.ExcelHeader{
			{Field: "Mrid", Title: "遥测点唯一标识", Width: 25},
			{Field: "RtuMrid", Title: "遥测RTU唯一编号", Width: 20},
			{Field: "PointNo", Title: "遥测点序号", Width: 20},
			{Field: "Prefix", Title: "遥测点名称前缀", Width: 30},
			{Field: "Name", Title: "遥测点名称", Width: 30},
			{Field: "Description", Title: "遥测点描述", Width: 20},
		},
	}

	// 导出
	excelUtil := utils.NewExcelUtil(config)
	if excelDTO.FileName == "" {
		excelDTO.FileName = fmt.Sprintf("acqYc_%s.xlsx", time.Now().Format("20060102"))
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

// ExcelIncImport godoc
// @Summary      导入遥测采集点数据
// @Description  导入遥测采集点数据
// @Tags         acq-yc管理
// @Accept       json
// @Produce      json
// @Param        file body file true "file"
// @Success      200 {object}
// @Router       /acq/yc/excelIncImport [post]
func (ctrl AcqYcController) ExcelIncImport(context *gin.Context) {
	// 获取上传的文件
	file, err := context.FormFile("file")
	if err != nil {
		response.WriteYfkResponse(context, errors.WithCode(400, "请上传文件"), nil)
		return
	}
	// 配置导入规则
	config := &utils.ExcelConfig{
		SheetName:    "acqYc数据",
		DataStartRow: 2,
		Headers: []utils.ExcelHeader{
			{Field: "Mrid", Title: "遥测点唯一标识", Required: true, Width: 25},
			{Field: "RtuMrid", Title: "遥测RTU唯一编号", Required: true, Width: 20},
			{Field: "PointNo", Title: "遥测点序号", Width: 20},
			{Field: "Prefix", Title: "遥测点名称前缀", Width: 30},
			{Field: "Name", Title: "遥测点名称", Width: 30},
			{Field: "Description", Title: "遥测点描述", Required: true, Width: 20},
		},
	}
	// 导入
	excelUtil := utils.NewExcelUtil(config)
	result, err := excelUtil.Import(file, reflect.TypeOf(tacqyc.TacqYc{}))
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
	acqYcList := result.([]tacqyc.TacqYc)
	res, err := ctrl.acqYcService.BatchCreateOrUpdate(context, acqYcList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// AcqYcDtExcelExport godoc
// @Summary      导出遥测采集点实时数据
// @Description  导出遥测采集点实时数据
// @Tags         acq-yc管理
// @Accept       json
// @Produce      json
// @Param        rtuMrids query string true "rtuMrids"
// @Param        fileName query string true "fileName"
// @Param        fileType query string true "fileType"
// @Param        keyword query string true "keyword"
// @Success      200 {object}
// @Router       /acq/yc/acqYcDtExcelExport [get]
func (ctrl AcqYcController) AcqYcDtExcelExport(context *gin.Context) {
	rtuMrids := context.Query("rtuMrids")
	fileName := context.Query("fileName")
	fileType := context.Query("fileType")
	keyword := context.Query("keyword")
	if rtuMrids == "" {
		response.WriteYfkResponse(context, errors.New("rtuMrids is empty"), nil)
		return
	}
	rtuMridsList := strings.Split(rtuMrids, ",")
	list, err := ctrl.acqYcService.ListDtByRtuIds(context, rtuMridsList, keyword)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	log.Infof("导出acqYc实时数据%d条", len(list))
	// 配置 Excel
	config := &utils.ExcelConfig{
		SheetName:  "acqYc实时数据",
		AutoFilter: true,
		FreezePane: "A2",
		Headers: []utils.ExcelHeader{
			{Field: "Mrid", Title: "遥测点唯一标识", Width: 25},
			{Field: "RtuMrid", Title: "遥测RTU唯一编号", Width: 20},
			{Field: "RtuName", Title: "遥测RTU名称", Width: 20},
			{Field: "PointNo", Title: "遥测点序号", Width: 20},
			{Field: "Prefix", Title: "遥测点名称前缀", Width: 30},
			{Field: "Name", Title: "遥测点名称", Width: 30},
			{Field: "Description", Title: "遥测点描述", Width: 20},
			{Field: "DtValue", Title: "遥测点实时值", Width: 20},
			{Field: "DtQuality", Title: "遥测点质量码", Width: 20},
			{Field: "UpdateTime", Title: "遥测点更新时间(时间戳)", Width: 20},
			{Field: "UpdateTimeStr", Title: "遥测点更新时间(字符串时间)", Width: 20},
		},
	}

	// 导出
	excelUtil := utils.NewExcelUtil(config)
	if fileName == "" {
		fileName = utils.DatedExportFileName(context, "acqYc实时数据", "acqYcRealTimeData")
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

func (ctrl AcqYcController) NoTransmitPage(context *gin.Context) {
	var pageDTO acq.AcqPointPageQueryDTO
	if err := context.ShouldBindQuery(&pageDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqYcService.NoTransmitPage(context, pageDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}
