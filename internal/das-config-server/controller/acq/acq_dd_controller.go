package acq

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqdd"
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

type AcqDdController struct {
	acqDdService srv_interface.AcqDdService
}

func newAcqDdController(srv srv_interface.AcqDdService) *AcqDdController {
	return &AcqDdController{
		acqDdService: srv,
	}
}

func InstallAcqDdRouter(router *gin.Engine) {
	g := router.Group("/acq/dd")
	acqDdCtrl := newAcqDdController(service.NewService().AcqService().AcqDdService())
	g.GET("/nextPointNo", acqDdCtrl.NextPointNo)
	g.POST("/add", acqDdCtrl.Add)
	g.POST("/batchAdd", acqDdCtrl.BatchAdd)
	g.PATCH("/update", acqDdCtrl.Update)
	g.POST("/updateAcqSet", acqDdCtrl.UpdateAcqSet)
	g.POST("/batchUpdatePrefix", acqDdCtrl.BatchUpdatePrefix)
	g.PATCH("/updatePrefix", acqDdCtrl.UpdatePrefix)
	g.POST("/batchReplacePrefixAndName", acqDdCtrl.BatchReplacePrefixAndName)
	g.PATCH("/replacePrefixAndName", acqDdCtrl.ReplacePrefixAndName)
	g.DELETE("/cascadeDelete", acqDdCtrl.CascadeDelete)
	g.DELETE("/batchDelete", acqDdCtrl.BatchDelete)
	g.POST("/batchDeleteByIds", acqDdCtrl.BatchDeleteByIds)
	g.GET("/batchDeleteByEquipment", acqDdCtrl.BatchDeleteByEquipment)
	g.GET("/page", acqDdCtrl.Page)
	g.POST("/excelExport", acqDdCtrl.ExcelExport)
	g.POST("/excelIncImport", acqDdCtrl.ExcelIncImport)
	g.GET("/noTransmitPage", acqDdCtrl.NoTransmitPage)
}

// NextPointNo godoc
// @Summary      根据rtuMrid获取下一个可用的点序号
// @Description  根据rtuMrid获取下一个可用的点序号
// @Tags         acq-dd管理
// @Accept       json
// @Produce      json
// @Param        rtuMrid query string true "rtuMrid"
// @Success      200 {object} int
// @Router       /acq/dd/nextPointNo [get]
func (ctrl AcqDdController) NextPointNo(context *gin.Context) {
	rtuMrid := context.Query("rtuMrid")
	if rtuMrid == "" {
		response.WriteYfkResponse(context, errors.New("rtuMrid is empty"), nil)
		return
	}
	pointNo, err := ctrl.acqDdService.NextPointNo(context, rtuMrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, pointNo)
}

// Add godoc
// @Summary      添加acqDd
// @Description  添加acqDd
// @Tags         acq-dd管理
// @Accept       json
// @Produce      json
// @Param        acqDd body tacqdd.TacqDd true "acqDd"
// @Success      200 {object}
// @Router       /acq/dd/add [post]
func (ctrl AcqDdController) Add(context *gin.Context) {
	var acqDd tacqdd.TacqDd
	if err := context.ShouldBindBodyWithJSON(&acqDd); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqDdService.Add(context, acqDd)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)

}

// BatchAdd godoc
// @Summary      批量添加acqDd
// @Description  批量添加acqDd
// @Tags         acq-dd管理
// @Accept       json
// @Produce      json
// @Param        batchAcqPoint body acq.BatchAcqPoint true "batchAcqPoint"
// @Success      200 {object}
// @Router       /acq/dd/batchAdd [post]
func (ctrl AcqDdController) BatchAdd(context *gin.Context) {
	var batchAcqPoint acq.BatchAcqPoint
	if err := context.ShouldBindBodyWithJSON(&batchAcqPoint); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqDdService.BatchAdd(context, batchAcqPoint)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// Update godoc
// @Summary      更新acqDd
// @Description  更新acqDd
// @Tags         acq-dd管理
// @Accept       json
// @Produce      json
// @Param        acqDd body tacqdd.TacqDd true "acqDd"
// @Success      200 {object}
// @Router       /acq/dd/update [patch]
func (ctrl AcqDdController) Update(context *gin.Context) {
	var acqDd tacqdd.TacqDd
	if err := context.ShouldBindBodyWithJSON(&acqDd); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqDdService.Update(context, acqDd)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// UpdateAcqSet godoc
// @Summary      修改采集电度配置信息-post
// @Description  修改采集电度配置信息-post
// @Tags         acq-dd管理
// @Accept       json
// @Produce      json
// @Param        acqPoint body acq.AcqPoint true "acqPoint"
// @Success      200 {object}
// @Router       /acq/dd/updateAcqSet [post]
func (ctrl AcqDdController) UpdateAcqSet(context *gin.Context) {
	var acqPoint acq.AcqPoint
	if err := context.ShouldBindBodyWithJSON(&acqPoint); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqDdService.UpdateAcqDd(context, acqPoint)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// BatchUpdatePrefix godoc
// @Summary      批量修改采集点前缀-Post
// @Description  批量修改采集点前缀-Post
// @Tags         acq-dd管理
// @Accept       json
// @Produce      json
// @Param        acqList body []tacqdd.TacqDd true "acqList"
// @Success      200 {object}
// @Router       /acq/dd/batchUpdatePrefix [post]
func (ctrl AcqDdController) BatchUpdatePrefix(context *gin.Context) {
	var acqList []tacqdd.TacqDd
	if err := context.ShouldBindBodyWithJSON(&acqList); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqDdService.BatchUpdatePrefix(context, acqList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// UpdatePrefix godoc
// @Summary      修改采集点前缀-Patch
// @Description  修改采集点前缀-Patch
// @Tags         acq-dd管理
// @Accept       json
// @Produce      json
// @Param        acqList body []tacqdd.TacqDd true "acqList"
// @Success      200 {object}
// @Router       /acq/dd/updatePrefix [patch]
func (ctrl AcqDdController) UpdatePrefix(context *gin.Context) {
	var acqList []tacqdd.TacqDd
	if err := context.ShouldBindBodyWithJSON(&acqList); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqDdService.UpdatePrefix(context, acqList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (ctrl AcqDdController) BatchReplacePrefixAndName(context *gin.Context) {

}

// ReplacePrefixAndName godoc
// @Summary      修改采集点前缀和名称-Patch
// @Description  修改采集点前缀和名称-Patch
// @Tags         acq-dd管理
// @Accept       json
// @Produce      json
// @Param        dtoList body []acq.ReplaceAcqDTO true "dtoList"
// @Success      200 {object}
// @Router       /acq/dd/replacePrefixAndName [patch]
func (ctrl AcqDdController) ReplacePrefixAndName(context *gin.Context) {
	var dtoList []acq.ReplaceAcqDTO
	if err := context.ShouldBindBodyWithJSON(&dtoList); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqDdService.ReplacePrefixAndName(context, dtoList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// CascadeDelete godoc
// @Summary      根据rtuMrid和pointNo级联删除acqDd
// @Description  根据rtuMrid和pointNo级联删除acqDd
// @Tags         acq-dd管理
// @Accept       json
// @Produce      json
// @Param        rtuMrid query string true "rtuMrid"
// @Param        pointNo query int true "pointNo"
// @Success      200 {object}
// @Router       /acq/dd/cascadeDelete [delete]
func (ctrl AcqDdController) CascadeDelete(context *gin.Context) {
	rtuMrid := context.Query("rtuMrid")
	pointNo := context.Query("pointNo")
	var pointNoInt32 int32
	if pointNo != "" {
		parseNO, _ := strconv.ParseInt(pointNo, 10, 32)
		pointNoInt32 = int32(parseNO)
	}
	res, err := ctrl.acqDdService.CascadeDelete(context, rtuMrid, pointNoInt32)
	if err != nil {
		response.WriteYfkResponse(context, err, false)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// BatchDelete godoc
// @Summary      根据ids批量删除acqDd
// @Description  根据ids批量删除acqDd
// @Tags         acq-dd管理
// @Accept       json
// @Produce      json
// @Param        ids body []string true "ids"
// @Success      200 {object}
// @Router       /acq/dd/batchDelete [delete]
func (ctrl AcqDdController) BatchDelete(context *gin.Context) {
	var acqPointKeyDTOS []acq.AcqPointKeyDTO
	if err := context.ShouldBindBodyWithJSON(&acqPointKeyDTOS); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqDdService.BatchDelete(context, acqPointKeyDTOS)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// BatchDeleteByIds godoc
// @Summary      批量删除指定点号采集点通过设备id
// @Description  批量删除指定点号采集点通过设备id
// @Tags         acq-dd管理
// @Accept       json
// @Produce      json
// @Param        ids body []string true "ids"
// @Success      200 {object}
// @Router       /acq/dd/batchDeleteByIds [get]
func (ctrl AcqDdController) BatchDeleteByIds(context *gin.Context) {
	var mridList []string
	if err := context.ShouldBindBodyWithJSON(&mridList); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqDdService.BatchDeleteByIds(context, mridList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// BatchDeleteByEquipment godoc
// @Summary      根据设备id批量删除采集点
// @Description  根据设备id批量删除采集点
// @Tags         acq-dd管理
// @Accept       json
// @Produce      json
// @Param        equipmentMrid query string true "equipmentMrid"
// @Success      200 {object}
// @Router       /acq/dd/batchDeleteByEquipment [delete]
func (ctrl AcqDdController) BatchDeleteByEquipment(context *gin.Context) {
	equipmentMrid := context.Query("equipmentMrid")
	if equipmentMrid == "" {
		response.WriteYfkResponse(context, errors.New("equipmentMrid is empty"), nil)
		return
	}
	res, err := ctrl.acqDdService.BatchDeleteByEquipment(context, equipmentMrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// Page godoc
// @Summary      分页查询采集点
// @Description  分页查询采集点
// @Tags         acq-dd管理
// @Accept       json
// @Produce      json
// @Param        pageDTO query acq.AcqPointPageQueryDTO true "pageDTO"
// @Success      200 {object}
// @Router       /acq/dd/page [get]
func (ctrl AcqDdController) Page(context *gin.Context) {
	var pageDTO acq.AcqPointPageQueryDTO
	if err := context.ShouldBindQuery(&pageDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, total, err := ctrl.acqDdService.Page(context, pageDTO)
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

// ExcelExport godoc
// @Summary      导出采集点数据
// @Description  导出采集点数据
// @Tags         acq-dd管理
// @Accept       json
// @Produce      json
// @Param        excelDTO body acq.AcqExcelDTO true "excelDTO"
// @Success      200 {object}
// @Router       /acq/dd/excelExport [post]
func (ctrl AcqDdController) ExcelExport(context *gin.Context) {
	var excelDTO acq.AcqExcelDTO
	if err := context.ShouldBindBodyWithJSON(&excelDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	list, err := ctrl.acqDdService.ListByRtuIds(context, excelDTO.RtuMrid, "")
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	log.Infof("导出acqDd数据%d条", len(list))
	// 配置 Excel
	config := &utils.ExcelConfig{
		SheetName:  "acqDd数据",
		AutoFilter: true,
		FreezePane: "A2",
		Headers: []utils.ExcelHeader{
			{Field: "Mrid", Title: "电度点唯一标识", Width: 25},
			{Field: "RtuMrid", Title: "电度点RTU唯一编号", Width: 20},
			{Field: "PointNo", Title: "电度点序号", Width: 20},
			{Field: "Prefix", Title: "电度点名称前缀", Width: 30},
			{Field: "Name", Title: "电度点名称", Width: 30},
			{Field: "Description", Title: "电度点描述", Width: 20},
		},
	}

	// 导出
	excelUtil := utils.NewExcelUtil(config)
	if excelDTO.FileName == "" {
		excelDTO.FileName = fmt.Sprintf("acqDd_%s.xlsx", time.Now().Format("20060102"))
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
// @Summary      采集点数据增量导入
// @Description  采集点数据增量导入
// @Tags         acq-dd管理
// @Accept       json
// @Produce      json
// @Param        file body file true "file"
// @Success      200 {object}
// @Router       /acq/dd/excelIncImport [post]
func (ctrl AcqDdController) ExcelIncImport(context *gin.Context) {
	// 获取上传的文件
	file, err := context.FormFile("file")
	if err != nil {
		response.WriteYfkResponse(context, errors.WithCode(400, "请上传文件"), nil)
		return
	}
	// 配置导入规则
	config := &utils.ExcelConfig{
		SheetName:    "acqDd数据",
		DataStartRow: 2,
		Headers: []utils.ExcelHeader{
			{Field: "Mrid", Title: "电度点唯一标识", Required: true, Width: 25},
			{Field: "RtuMrid", Title: "电度点RTU唯一编号", Required: true, Width: 20},
			{Field: "PointNo", Title: "电度点序号", Width: 20},
			{Field: "Prefix", Title: "电度点名称前缀", Width: 30},
			{Field: "Name", Title: "电度点名称", Width: 30},
			{Field: "Description", Title: "电度点描述", Required: true, Width: 20},
		},
	}
	// 导入
	excelUtil := utils.NewExcelUtil(config)
	result, err := excelUtil.Import(file, reflect.TypeOf(tacqdd.TacqDd{}))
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
	acqDdList := result.([]tacqdd.TacqDd)
	res, err := ctrl.acqDdService.BatchCreateOrUpdate(context, acqDdList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (ctrl AcqDdController) NoTransmitPage(context *gin.Context) {
	var pageDTO acq.AcqPointPageQueryDTO
	if err := context.ShouldBindQuery(&pageDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqDdService.NoTransmitPage(context, pageDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}
