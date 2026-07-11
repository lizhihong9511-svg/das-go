package acq

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqyk"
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

type AcqYkController struct {
	acqYkService srv_interface.AcqYkService
}

func newAcqYkController(srv srv_interface.AcqYkService) *AcqYkController {
	return &AcqYkController{
		acqYkService: srv,
	}
}

func InstallAcqYkRouter(router *gin.Engine) {
	g := router.Group("/acq/yk")
	acqYkCtrl := newAcqYkController(service.NewService().AcqService().AcqYkService())
	g.GET("/nextPointNo", acqYkCtrl.NextPointNo)
	g.POST("/add", acqYkCtrl.Add)
	g.POST("/batchAdd", acqYkCtrl.BatchAdd)
	g.PATCH("/update", acqYkCtrl.Update)
	g.POST("/updateAcqYk", acqYkCtrl.UpdateAcqYk)
	g.POST("/batchUpdatePrefix", acqYkCtrl.BatchUpdatePrefix)
	g.PATCH("/updatePrefix", acqYkCtrl.UpdatePrefix)
	g.POST("/batchReplacePrefixAndName", acqYkCtrl.BatchReplacePrefixAndName)
	g.PATCH("/replacePrefixAndName", acqYkCtrl.ReplacePrefixAndName)
	g.DELETE("/cascadeDelete", acqYkCtrl.CascadeDelete)
	g.DELETE("/batchDelete", acqYkCtrl.BatchDelete)
	g.POST("/batchDeleteByIds", acqYkCtrl.BatchDeleteByIds)
	g.GET("/batchDeleteByEquipment", acqYkCtrl.BatchDeleteByEquipment)
	g.GET("/page", acqYkCtrl.Page)
	g.POST("/excelExport", acqYkCtrl.ExcelExport)
	g.POST("/excelIncImport", acqYkCtrl.ExcelIncImport)
	g.GET("/noTransmitPage", acqYkCtrl.NoTransmitPage)
}

// NextPointNo godoc
// @Summary      根据rtuMrid获取下一个可用的点序号
// @Description  根据rtuMrid获取下一个可用的点序号
// @Tags         acq-yk管理
// @Accept       json
// @Produce      json
// @Param        rtuMrid query string true "rtuMrid"
// @Success      200 {object} int
// @Router       /acq/yk/nextPointNo [get]
func (ctrl AcqYkController) NextPointNo(context *gin.Context) {
	rtuMrid := context.Query("rtuMrid")
	if rtuMrid == "" {
		response.WriteYfkResponse(context, errors.New("rtuMrid is empty"), nil)
		return
	}
	pointNo, err := ctrl.acqYkService.NextPointNo(context, rtuMrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, pointNo)
}

// Add godoc
// @Summary      新增采集遥控配置信息
// @Description  新增采集遥控配置信息
// @Tags         acq-yk管理
// @Accept       json
// @Produce      json
// @Param        acqYk body tacqyk.TacqYk true "acqYk"
// @Success      200 {object}
// @Router       /acq/yk/add [post]
func (ctrl AcqYkController) Add(context *gin.Context) {
	var acqYk tacqyk.TacqYk
	if err := context.ShouldBindBodyWithJSON(&acqYk); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqYkService.Add(context, acqYk)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// BatchAdd godoc
// @Summary      批量新增采集遥控配置信息
// @Description  批量新增采集遥控配置信息
// @Tags         acq-yk管理
// @Accept       json
// @Produce      json
// @Param        batchAcqPoint body acq.BatchAcqPoint true "batchAcqPoint"
// @Success      200 {object}
// @Router       /acq/yk/batchAdd [post]
func (ctrl AcqYkController) BatchAdd(context *gin.Context) {
	var batchAcqPoint acq.BatchAcqPoint
	if err := context.ShouldBindBodyWithJSON(&batchAcqPoint); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqYkService.BatchAdd(context, batchAcqPoint)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// Update godoc
// @Summary      修改采集遥控配置信息
// @Description  修改采集遥控配置信息
// @Tags         acq-yk管理
// @Accept       json
// @Produce      json
// @Param        acqYk body tacqyk.TacqYk true "acqYk"
// @Success      200 {object}
// @Router       /acq/yk/update [patch]
func (ctrl AcqYkController) Update(context *gin.Context) {
	var acqYk tacqyk.TacqYk
	if err := context.ShouldBindBodyWithJSON(&acqYk); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqYkService.Update(context, acqYk)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// UpdateAcqYk godoc
// @Summary      修改采集遥控配置信息-post
// @Description  修改采集遥控配置信息-post
// @Tags         acq-yk管理
// @Accept       json
// @Produce      json
// @Param        acqPoint body acq.AcqPoint true "acqPoint"
// @Success      200 {object}
// @Router       /acq/yk/updateAcqYk [post]
func (ctrl AcqYkController) UpdateAcqYk(context *gin.Context) {
	var acqPoint acq.AcqPoint
	if err := context.ShouldBindBodyWithJSON(&acqPoint); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqYkService.UpdateAcqYk(context, acqPoint)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// BatchUpdatePrefix godoc
// @Summary      批量修改采集点前缀-Post
// @Description  批量修改采集点前缀-Post
// @Tags         acq-yk管理
// @Accept       json
// @Produce      json
// @Param        acqList body []tacqyk.TacqYk true "acqList"
// @Success      200 {object}
// @Router       /acq/yk/batchUpdatePrefix [post]
func (ctrl AcqYkController) BatchUpdatePrefix(context *gin.Context) {
	var acqList []tacqyk.TacqYk
	if err := context.ShouldBindBodyWithJSON(&acqList); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqYkService.BatchUpdatePrefix(context, acqList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// UpdatePrefix godoc
// @Summary      修改采集点前缀-Post
// @Description  修改采集点前缀-Post
// @Tags         acq-yk管理
// @Accept       json
// @Produce      json
// @Param        acqList body []tacqyk.TacqYk true "acqList"
// @Success      200 {object}
// @Router       /acq/yk/updatePrefix [patch]
func (ctrl AcqYkController) UpdatePrefix(context *gin.Context) {
	var acqList []tacqyk.TacqYk
	if err := context.ShouldBindBodyWithJSON(&acqList); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqYkService.UpdatePrefix(context, acqList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (ctrl AcqYkController) BatchReplacePrefixAndName(context *gin.Context) {

}

// ReplacePrefixAndName godoc
// @Summary      批量替换采集点前缀和名称
// @Description  批量替换采集点前缀和名称
// @Tags         acq-yk管理
// @Accept       json
// @Produce      json
// @Param        dtoList body []acq.ReplaceAcqDTO true "dtoList"
// @Success      200 {object}
// @Router       /acq/yk/batchReplacePrefixAndName [patch]
func (ctrl AcqYkController) ReplacePrefixAndName(context *gin.Context) {
	var dtoList []acq.ReplaceAcqDTO
	if err := context.ShouldBindBodyWithJSON(&dtoList); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqYkService.ReplacePrefixAndName(context, dtoList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// CascadeDelete godoc
// @Summary      根据rtuMrid和pointNo级联删除采集遥控配置信息
// @Description  根据rtuMrid和pointNo级联删除采集遥控配置信息
// @Tags         acq-yk管理
// @Accept       json
// @Produce      json
// @Param        rtuMrid query string true "rtuMrid"
// @Param        pointNo query string true "pointNo"
// @Success      200 {object}
// @Router       /acq/yk/cascadeDelete [delete]
func (ctrl AcqYkController) CascadeDelete(context *gin.Context) {
	rtuMrid := context.Query("rtuMrid")
	pointNo := context.Query("pointNo")
	var pointNoInt32 int32
	if pointNo != "" {
		parseNO, _ := strconv.ParseInt(pointNo, 10, 32)
		pointNoInt32 = int32(parseNO)
	}
	res, err := ctrl.acqYkService.CascadeDelete(context, rtuMrid, pointNoInt32)
	if err != nil {
		response.WriteYfkResponse(context, err, false)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// BatchDelete godoc
// @Summary      根据ids批量删除采集遥控配置信息
// @Description  根据ids批量删除采集遥控配置信息
// @Tags         acq-yk管理
// @Accept       json
// @Produce      json
// @Param        acqPointKeyDTOS body []acq.AcqPointKeyDTO true "acqPointKeyDTOS"
// @Success      200 {object}
// @Router       /acq/yk/batchDelete [delete]
func (ctrl AcqYkController) BatchDelete(context *gin.Context) {
	var acqPointKeyDTOS []acq.AcqPointKeyDTO
	if err := context.ShouldBindBodyWithJSON(&acqPointKeyDTOS); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqYkService.BatchDelete(context, acqPointKeyDTOS)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// BatchDeleteByIds godoc
// @Summary      批量删除指定点号采集点
// @Description  批量删除指定点号采集点
// @Tags         acq-yk管理
// @Accept       json
// @Produce      json
// @Param        mridList body []string true "mridList"
// @Success      200 {object}
// @Router       /acq/yk/batchDeleteByIds [post]
func (ctrl AcqYkController) BatchDeleteByIds(context *gin.Context) {
	var mridList []string
	if err := context.ShouldBindBodyWithJSON(&mridList); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqYkService.BatchDeleteByIds(context, mridList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// BatchDeleteByEquipment godoc
// @Summary      批量删除指定设备下的采集点
// @Description  批量删除指定设备下的采集点
// @Tags         acq-yk管理
// @Accept       json
// @Produce      json
// @Param        equipmentMrid query string true "equipmentMrid"
// @Success      200 {object}
// @Router       /acq/yk/batchDeleteByEquipment [get]
func (ctrl AcqYkController) BatchDeleteByEquipment(context *gin.Context) {
	equipmentMrid := context.Query("equipmentMrid")
	if equipmentMrid == "" {
		response.WriteYfkResponse(context, errors.New("equipmentMrid is empty"), nil)
		return
	}
	res, err := ctrl.acqYkService.BatchDeleteByEquipment(context, equipmentMrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// Page godoc
// @Summary      根据关键字（名称、前缀、描述）搜索多个字段并分页
// @Description  根据关键字（名称、前缀、描述）搜索多个字段并分页
// @Tags         acq-yk管理
// @Accept       json
// @Produce      json
// @Param        pageDTO query acq.AcqPointPageQueryDTO true "pageDTO"
// @Success      200 {object}
// @Router       /acq/yk/page [get]
func (ctrl AcqYkController) Page(context *gin.Context) {
	var pageDTO acq.AcqPointPageQueryDTO
	if err := context.ShouldBindQuery(&pageDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, total, err := ctrl.acqYkService.Page(context, pageDTO)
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
// @Summary      导出采集遥控配置信息
// @Description  导出采集遥控配置信息
// @Tags         acq-yk管理
// @Accept       json
// @Produce      json
// @Param        excelDTO body acq.AcqExcelDTO true "excelDTO"
// @Success      200 {object}
// @Router       /acq/yk/excelExport [post]
func (ctrl AcqYkController) ExcelExport(context *gin.Context) {
	var excelDTO acq.AcqExcelDTO
	if err := context.ShouldBindBodyWithJSON(&excelDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	list, err := ctrl.acqYkService.ListByRtuIds(context, excelDTO.RtuMrid, "")
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	log.Infof("导出acqYk数据%d条", len(list))
	// 配置 Excel
	config := &utils.ExcelConfig{
		SheetName:  "acqYk数据",
		AutoFilter: true,
		FreezePane: "A2",
		Headers: []utils.ExcelHeader{
			{Field: "Mrid", Title: "遥控点唯一标识", Width: 25},
			{Field: "RtuMrid", Title: "遥控RTU唯一编号", Width: 20},
			{Field: "PointNo", Title: "遥控点序号", Width: 20},
			{Field: "Prefix", Title: "遥控点名称前缀", Width: 30},
			{Field: "Name", Title: "遥控点名称", Width: 30},
			{Field: "Description", Title: "遥控点描述", Width: 20},
		},
	}

	// 导出
	excelUtil := utils.NewExcelUtil(config)
	if excelDTO.FileName == "" {
		excelDTO.FileName = fmt.Sprintf("acqYk_%s.xlsx", time.Now().Format("20060102"))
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
// @Summary      导入采集遥控配置信息
// @Description  导入采集遥控配置信息
// @Tags         acq-yk管理
// @Accept       json
// @Produce      json
// @Param        file body file true "file"
// @Success      200 {object}
// @Router       /acq/yk/excelIncImport [post]
func (ctrl AcqYkController) ExcelIncImport(context *gin.Context) {
	// 获取上传的文件
	file, err := context.FormFile("file")
	if err != nil {
		response.WriteYfkResponse(context, errors.WithCode(400, "请上传文件"), nil)
		return
	}
	// 配置导入规则
	config := &utils.ExcelConfig{
		SheetName:    "acqYk数据",
		DataStartRow: 2,
		Headers: []utils.ExcelHeader{
			{Field: "Mrid", Title: "遥控点唯一标识", Required: true, Width: 25},
			{Field: "RtuMrid", Title: "遥控RTU唯一编号", Required: true, Width: 20},
			{Field: "PointNo", Title: "遥控点序号", Width: 20},
			{Field: "Prefix", Title: "遥控点名称前缀", Width: 30},
			{Field: "Name", Title: "遥控点名称", Width: 30},
			{Field: "Description", Title: "遥控点描述", Required: true, Width: 20},
		},
	}
	// 导入
	excelUtil := utils.NewExcelUtil(config)
	result, err := excelUtil.Import(file, reflect.TypeOf(tacqyk.TacqYk{}))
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
	acqYkList := result.([]tacqyk.TacqYk)
	res, err := ctrl.acqYkService.BatchCreateOrUpdate(context, acqYkList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (ctrl AcqYkController) NoTransmitPage(context *gin.Context) {
	var pageDTO acq.AcqPointPageQueryDTO
	if err := context.ShouldBindQuery(&pageDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqYkService.NoTransmitPage(context, pageDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}
