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
	"strconv"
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
	g.PATCH("/update", acqYxCtrl.Update)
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
	g.GET("/noTransmitPage", acqYxCtrl.NoTransmitPage)
}

// NextPointNo godoc
// @Summary      根据rtuMrid获取下一个可用的点序号
// @Description  根据rtuMrid获取下一个可用的点序号
// @Tags         acq-yx管理
// @Accept       json
// @Produce      json
// @Param        rtuMrid query string true "rtuMrid"
// @Success      200 {object} int
// @Router       /acq/yx/nextPointNo [get]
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

// Add godoc
// @Summary      添加acqYx
// @Description  添加acqYx
// @Tags         acq-yx管理
// @Accept       json
// @Produce      json
// @Param        acqYx body tacqyx.TacqYx true "acqYx"
// @Success      200 {object} int
// @Router       /acq/yx/add [post]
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

// BatchAdd godoc
// @Summary      批量添加acqYx
// @Description  批量添加acqYx
// @Tags         acq-yx管理
// @Accept       json
// @Produce      json
// @Param        batchAcqPoint body acq.BatchAcqPoint true "batchAcqPoint"
// @Success      200 {object} int
// @Router       /acq/yx/batchAdd [post]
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

// Update godoc
// @Summary      更新acqYx
// @Description  更新acqYx
// @Tags         acq-yx管理
// @Accept       json
// @Produce      json
// @Param        acqYx body tacqyx.TacqYx true "acqYx"
// @Success      200 {object} int
// @Router       /acq/yx/update [patch]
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

// UpdateAcqYx godoc
// @Summary      更新acqYx
// @Description  更新acqYx
// @Tags         acq-yx管理
// @Accept       json
// @Produce      json
// @Param        acqPoint body acq.AcqPoint true "acqPoint"
// @Success      200 {object} int
// @Router       /acq/yx/updateAcqYx [patch]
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

// BatchUpdateListAcqPointPrefix godoc
// @Summary      批量修改采集遥信配置信息-post
// @Description  批量修改采集遥信配置信息-post
// @Tags         acq-yx管理
// @Accept       json
// @Produce      json
// @Param        acqPointList body []acq.AcqPoint true "acqPointList"
// @Success      200 {object} int
// @Router       /acq/yx/batchUpdateListAcqPointPrefix [post]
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

// BatchUpdatePrefix godoc
// @Summary      批量修改采集点前缀-Post
// @Description  批量修改采集点前缀-Post
// @Tags         acq-yx管理
// @Accept       json
// @Produce      json
// @Param        acqList body []tacqyx.TacqYx true "acqList"
// @Success      200 {object} int
// @Router       /acq/yx/batchUpdatePrefix [post]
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

// UpdatePrefix godoc
// @Summary      修改采集点前缀-Patch
// @Description  修改采集点前缀-Patch
// @Tags         acq-yx管理
// @Accept       json
// @Produce      json
// @Param        acqList body []tacqyx.TacqYx true "acqList"
// @Success      200 {object} int
// @Router       /acq/yx/updatePrefix [patch]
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

// ReplacePrefixAndName godoc
// @Summary      批量替换采集点前缀和名称-patch
// @Description  批量修改采集点前缀和名称-patch
// @Tags         acq-yx管理
// @Accept       json
// @Produce      json
// @Param        dtoList body []acq.ReplaceAcqDTO true "dtoList"
// @Success      200 {object} int
// @Router       /acq/yx/replacePrefixAndName [patch]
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

// CascadeDelete godoc
// @Summary      删除采集点配置信息
// @Description  删除采集点配置信息
// @Tags         acq-yx管理
// @Accept       json
// @Produce      json
// @Param        rtuMrid query string true "rtuMrid"
// @Param        pointNo query string true "pointNo"
// @Success      200 {object} bool
// @Router       /acq/yx/cascadeDelete [delete]
func (ctrl AcqYxController) CascadeDelete(context *gin.Context) {
	rtuMrid := context.Query("rtuMrid")
	pointNo := context.Query("pointNo")
	var pointNoInt32 int32
	if pointNo != "" {
		parseNO, _ := strconv.ParseInt(pointNo, 10, 32)
		pointNoInt32 = int32(parseNO)
	}
	res, err := ctrl.acqYxService.CascadeDelete(context, rtuMrid, pointNoInt32)
	if err != nil {
		response.WriteYfkResponse(context, err, false)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// BatchDelete godoc
// @Summary      批量删除采集点配置信息
// @Description  批量删除采集点配置信息
// @Tags         acq-yx管理
// @Accept       json
// @Produce      json
// @Param        acqPointKeyDTOS body []acq.AcqPointKeyDTO true "acqPointKeyDTOS"
// @Success      200 {object} int
// @Router       /acq/yx/batchDelete [delete]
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

// BatchDeleteByIds godoc
// @Summary      批量删除指定点号采集点
// @Description  批量删除指定点号采集点
// @Tags         acq-yx管理
// @Accept       json
// @Produce      json
// @Param        mridList body []string true "mridList"
// @Success      200 {object} int
// @Router       /acq/yx/batchDeleteByIds [post]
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

// BatchDeleteByEquipment godoc
// @Summary      批量删除指定设备采集点
// @Description  批量删除指定设备采集点
// @Tags         acq-yx管理
// @Accept       json
// @Produce      json
// @Param        equipmentMrid query string true "equipmentMrid"
// @Success      200 {object} int
// @Router       /acq/yx/batchDeleteByEquipment [get]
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

// Page godoc
// @Summary      分页查询采集点配置信息
// @Description  分页查询采集点配置信息
// @Tags         acq-yx管理
// @Accept       json
// @Produce      json
// @Param        pageDTO query acq.AcqPointPageQueryDTO true "pageDTO"
// @Success      200 {object} common.PageVO
// @Router       /acq/yx/page [get]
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

// PageDt godoc
// @Summary      分页查询采集点配置信息
// @Description  分页查询采集点配置信息
// @Tags         acq-yx管理
// @Accept       json
// @Produce      json
// @Param        pageDTO query acq.AcqPointPageQueryDTO true "pageDTO"
// @Success      200 {object} common.PageVO
// @Router       /acq/yx/pageDt [get]
func (ctrl AcqYxController) PageDt(context *gin.Context) {
	var pageDTO acq.AcqPointPageQueryDTO
	if err := context.ShouldBindQuery(&pageDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, total, err := ctrl.acqYxService.PageDt(context, pageDTO)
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
// @Summary      导出采集点配置信息
// @Description  导出采集点配置信息
// @Tags         acq-yx管理
// @Accept       json
// @Produce      json
// @Param        excelDTO body acq.AcqExcelDTO true "excelDTO"
// @Success      200 {object} bool
// @Router       /acq/yx/excelExport [post]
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

// ExcelIncImport godoc
// @Summary      导入采集点配置信息
// @Description  导入采集点配置信息
// @Tags         acq-yx管理
// @Accept       json
// @Produce      json
// @Param        file body file true "file"
// @Success      200 {object} bool
// @Router       /acq/yx/excelIncImport [post]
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

// AcqYxDtExcelExport godoc
// @Summary      导出采集点实时数据
// @Description  导出采集点实时数据
// @Tags         acq-yx管理
// @Accept       json
// @Produce      json
// @Param        rtuMrids query string true "rtuMrids"
// @Param        fileName query string false "fileName"
// @Param        fileType query string false "fileType"
// @Param        keyword query string false "keyword"
// @Success      200 {object} bool
// @Router       /acq/yx/acqYxDtExcelExport [get]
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
		fileName = utils.DatedExportFileName(context, "acqYx实时数据", "acqYxRealTimeData")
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

func (ctrl AcqYxController) NoTransmitPage(context *gin.Context) {
	var pageDTO acq.AcqPointPageQueryDTO
	if err := context.ShouldBindQuery(&pageDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqYxService.NoTransmitPage(context, pageDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}
