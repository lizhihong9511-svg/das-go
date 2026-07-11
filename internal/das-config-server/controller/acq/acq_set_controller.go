package acq

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqset"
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

type AcqSetController struct {
	acqSetService srv_interface.AcqSetService
}

func newAcqSetController(srv srv_interface.AcqSetService) *AcqSetController {
	return &AcqSetController{
		acqSetService: srv,
	}
}

func InstallAcqSetRouter(router *gin.Engine) {
	g := router.Group("/acq/set")
	acqSetCtrl := newAcqSetController(service.NewService().AcqService().AcqSetService())
	g.GET("/nextPointNo", acqSetCtrl.NextPointNo)
	g.POST("/add", acqSetCtrl.Add)
	g.POST("/batchAdd", acqSetCtrl.BatchAdd)
	g.PATCH("/update", acqSetCtrl.Update)
	g.POST("/updateAcqSet", acqSetCtrl.UpdateAcqSet)
	g.POST("/batchUpdatePrefix", acqSetCtrl.BatchUpdatePrefix)
	g.PATCH("/updatePrefix", acqSetCtrl.UpdatePrefix)
	g.POST("/batchReplacePrefixAndName", acqSetCtrl.BatchReplacePrefixAndName)
	g.PATCH("/replacePrefixAndName", acqSetCtrl.ReplacePrefixAndName)
	g.DELETE("/cascadeDelete", acqSetCtrl.CascadeDelete)
	g.DELETE("/batchDelete", acqSetCtrl.BatchDelete)
	g.POST("/batchDeleteByIds", acqSetCtrl.BatchDeleteByIds)
	g.GET("/batchDeleteByEquipment", acqSetCtrl.BatchDeleteByEquipment)
	g.GET("/page", acqSetCtrl.Page)
	g.POST("/excelExport", acqSetCtrl.ExcelExport)
	g.POST("/excelIncImport", acqSetCtrl.ExcelIncImport)
	g.GET("/noTransmitPage", acqSetCtrl.NoTransmitPage)
}

// NextPointNo godoc
// @Summary      根据rtuMrid获取下一个可用的点序号
// @Description  根据rtuMrid获取下一个可用的点序号
// @Tags         acq-set管理
// @Accept       json
// @Produce      json
// @Param        rtuMrid query string true "rtuMrid"
// @Success      200 {object} int
// @Router       /acq/set/nextPointNo [get]
func (ctrl AcqSetController) NextPointNo(context *gin.Context) {
	rtuMrid := context.Query("rtuMrid")
	if rtuMrid == "" {
		response.WriteYfkResponse(context, errors.New("rtuMrid is empty"), nil)
		return
	}
	pointNo, err := ctrl.acqSetService.NextPointNo(context, rtuMrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, pointNo)
}

// Add godoc
// @Summary      新增采集设置点配置信息
// @Description  新增采集设置点配置信息
// @Tags         acq-set管理
// @Accept       json
// @Produce      json
// @Param        acqSet body tacqset.TacqSet true "acqSet"
// @Success      200 {object} int
// @Router       /acq/set/add [post]
func (ctrl AcqSetController) Add(context *gin.Context) {
	var acqSet tacqset.TacqSet
	if err := context.ShouldBindBodyWithJSON(&acqSet); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqSetService.Add(context, acqSet)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// BatchAdd godoc
// @Summary      批量新增采集设置点配置信息
// @Description  批量新增采集设置点配置信息
// @Tags         acq-set管理
// @Accept       json
// @Produce      json
// @Param        batchAcqPoint body acq.BatchAcqPoint true "batchAcqPoint"
// @Success      200 {object} int
// @Router       /acq/set/batchAdd [post]
func (ctrl AcqSetController) BatchAdd(context *gin.Context) {
	var batchAcqPoint acq.BatchAcqPoint
	if err := context.ShouldBindBodyWithJSON(&batchAcqPoint); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqSetService.BatchAdd(context, batchAcqPoint)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// Update godoc
// @Summary      更新采集设置点配置信息
// @Description  更新采集设置点配置信息
// @Tags         acq-set管理
// @Accept       json
// @Produce      json
// @Param        acqSet body tacqset.TacqSet true "acqSet"
// @Success      200 {object} int
// @Router       /acq/set/update [patch]
func (ctrl AcqSetController) Update(context *gin.Context) {
	var acqSet tacqset.TacqSet
	if err := context.ShouldBindBodyWithJSON(&acqSet); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqSetService.Update(context, acqSet)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// UpdateAcqSet godoc
// @Summary      更新采集设置点配置信息
// @Description  更新采集设置点配置信息
// @Tags         acq-set管理
// @Accept       json
// @Produce      json
// @Param        acqPoint body acq.AcqPoint true "acqPoint"
// @Success      200 {object} int
// @Router       /acq/set/updateAcqSet [post]
func (ctrl AcqSetController) UpdateAcqSet(context *gin.Context) {
	var acqPoint acq.AcqPoint
	if err := context.ShouldBindBodyWithJSON(&acqPoint); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqSetService.UpdateAcqSet(context, acqPoint)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// BatchUpdatePrefix godoc
// @Summary      批量更新采集设置点配置信息
// @Description  批量更新采集设置点配置信息
// @Tags         acq-set管理
// @Accept       json
// @Produce      json
// @Param        acqList body []tacqset.TacqSet true "acqList"
// @Success      200 {object} int
// @Router       /acq/set/batchUpdatePrefix [post]
func (ctrl AcqSetController) BatchUpdatePrefix(context *gin.Context) {
	var acqList []tacqset.TacqSet
	if err := context.ShouldBindBodyWithJSON(&acqList); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqSetService.BatchUpdatePrefix(context, acqList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// UpdatePrefix godoc
// @Summary      批量修改采集点前缀
// @Description  批量修改采集点前缀
// @Tags         acq-set管理
// @Accept       json
// @Produce      json
// @Param        acqList body []tacqset.TacqSet true "acqList"
// @Success      200 {object} int
// @Router       /acq/set/prefix [patch]
func (ctrl AcqSetController) UpdatePrefix(context *gin.Context) {
	var acqList []tacqset.TacqSet
	if err := context.ShouldBindBodyWithJSON(&acqList); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqSetService.UpdatePrefix(context, acqList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (ctrl AcqSetController) BatchReplacePrefixAndName(context *gin.Context) {
	response.WriteYfkResponse(context, nil, true)
}

// ReplacePrefixAndName godoc
// @Summary      批量修改采集点前缀和名称
// @Description  批量修改采集点前缀和名称
// @Tags         acq-set管理
// @Accept       json
// @Produce      json
// @Param        dtoList body []acq.ReplaceAcqDTO true "dtoList"
// @Success      200 {object} int
// @Router       /acq/set/replacePrefixAndName [patch]
func (ctrl AcqSetController) ReplacePrefixAndName(context *gin.Context) {
	var dtoList []acq.ReplaceAcqDTO
	if err := context.ShouldBindBodyWithJSON(&dtoList); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqSetService.ReplacePrefixAndName(context, dtoList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// CascadeDelete godoc
// @Summary      根据rtuMrid和pointNo删除采集设置点配置信息
// @Description  根据rtuMrid和pointNo删除采集设置点配置信息
// @Tags         acq-set管理
// @Accept       json
// @Produce      json
// @Param        rtuMrid query string true "rtuMrid"
// @Param        pointNo query string true "pointNo"
// @Success      200 {object} bool
// @Router       /acq/set/cascadeDelete [delete]
func (ctrl AcqSetController) CascadeDelete(context *gin.Context) {
	rtuMrid := context.Query("rtuMrid")
	pointNo := context.Query("pointNo")
	var pointNoInt32 int32
	if pointNo != "" {
		parseNO, _ := strconv.ParseInt(pointNo, 10, 32)
		pointNoInt32 = int32(parseNO)
	}
	res, err := ctrl.acqSetService.CascadeDelete(context, rtuMrid, pointNoInt32)
	if err != nil {
		response.WriteYfkResponse(context, err, false)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// BatchDelete godoc
// @Summary      根据rtuMrid和pointNo批量删除采集设置点配置信息
// @Description  根据rtuMrid和pointNo批量删除采集设置点配置信息
// @Tags         acq-set管理
// @Accept       json
// @Produce      json
// @Param        acqPointKeyDTOs body []acq.AcqPointKeyDTO true "acqPointKeyDTOs"
// @Success      200 {object} int
// @Router       /acq/set/batchDelete [delete]
func (ctrl AcqSetController) BatchDelete(context *gin.Context) {
	var acqPointKeyDTOS []acq.AcqPointKeyDTO
	if err := context.ShouldBindBodyWithJSON(&acqPointKeyDTOS); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqSetService.BatchDelete(context, acqPointKeyDTOS)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// BatchDeleteByIds godoc
// @Summary      根据ids批量删除采集设置点配置信息
// @Description  根据ids批量删除采集设置点配置信息
// @Tags         acq-set管理
// @Accept       json
// @Produce      json
// @Param        mridList body []string true "mridList"
// @Success      200 {object} int
// @Router       /acq/set/batchDeleteByIds [post]
func (ctrl AcqSetController) BatchDeleteByIds(context *gin.Context) {
	var mridList []string
	if err := context.ShouldBindBodyWithJSON(&mridList); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqSetService.BatchDeleteByIds(context, mridList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// BatchDeleteByEquipment godoc
// @Summary      根据设备mrid批量删除采集设置点配置信息
// @Description  根据设备mrid批量删除采集设置点配置信息
// @Tags         acq-set管理
// @Accept       json
// @Produce      json
// @Param        equipmentMrid query string true "equipmentMrid"
// @Success      200 {object} int
// @Router       /acq/set/batchDeleteByEquipment [get]
func (ctrl AcqSetController) BatchDeleteByEquipment(context *gin.Context) {
	equipmentMrid := context.Query("equipmentMrid")
	if equipmentMrid == "" {
		response.WriteYfkResponse(context, errors.New("equipmentMrid is empty"), nil)
		return
	}
	res, err := ctrl.acqSetService.BatchDeleteByEquipment(context, equipmentMrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// Page godoc
// @Summary      分页查询采集设置点配置信息
// @Description  分页查询采集设置点配置信息
// @Tags         acq-set管理
// @Accept       json
// @Produce      json
// @Param        pageDTO query acq.AcqPointPageQueryDTO true "pageDTO"
// @Success      200 {object} common.PageVO
// @Router       /acq/set/page [get]
func (ctrl AcqSetController) Page(context *gin.Context) {
	var pageDTO acq.AcqPointPageQueryDTO
	if err := context.ShouldBindQuery(&pageDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, total, err := ctrl.acqSetService.Page(context, pageDTO)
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
// @Summary      导出采集设置点配置信息
// @Description  导出采集设置点配置信息
// @Tags         acq-set管理
// @Accept       json
// @Produce      json
// @Success      200 {object} string
// @Router       /acq/set/excelExport [post]
func (ctrl AcqSetController) ExcelExport(context *gin.Context) {
	var excelDTO acq.AcqExcelDTO
	if err := context.ShouldBindBodyWithJSON(&excelDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	list, err := ctrl.acqSetService.ListByRtuIds(context, excelDTO.RtuMrid, "")
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	log.Infof("导出acqSet数据%d条", len(list))
	// 配置 Excel
	config := &utils.ExcelConfig{
		SheetName:  "acqSet数据",
		AutoFilter: true,
		FreezePane: "A2",
		Headers: []utils.ExcelHeader{
			{Field: "Mrid", Title: "设置点唯一标识", Width: 25},
			{Field: "RtuMrid", Title: "设置点RTU唯一编号", Width: 20},
			{Field: "PointNo", Title: "设置点序号", Width: 20},
			{Field: "Prefix", Title: "设置点名称前缀", Width: 30},
			{Field: "Name", Title: "设置点名称", Width: 30},
			{Field: "Description", Title: "设置点描述", Width: 20},
		},
	}

	// 导出
	excelUtil := utils.NewExcelUtil(config)
	if excelDTO.FileName == "" {
		excelDTO.FileName = fmt.Sprintf("acqSet_%s.xlsx", time.Now().Format("20060102"))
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
// @Summary      导入采集设置点配置信息
// @Description  导入采集设置点配置信息
// @Tags         acq-set管理
// @Accept       json
// @Produce      json
// @Param        file body file true "file"
// @Success      200 {object} bool
// @Router       /acq/set/excelIncImport [post]
func (ctrl AcqSetController) ExcelIncImport(context *gin.Context) {
	// 获取上传的文件
	file, err := context.FormFile("file")
	if err != nil {
		response.WriteYfkResponse(context, errors.WithCode(400, "请上传文件"), nil)
		return
	}
	// 配置导入规则
	config := &utils.ExcelConfig{
		SheetName:    "acqSet数据",
		DataStartRow: 2,
		Headers: []utils.ExcelHeader{
			{Field: "Mrid", Title: "设置点唯一标识", Required: true, Width: 25},
			{Field: "RtuMrid", Title: "设置点RTU唯一编号", Required: true, Width: 20},
			{Field: "PointNo", Title: "设置点序号", Width: 20},
			{Field: "Prefix", Title: "设置点名称前缀", Width: 30},
			{Field: "Name", Title: "设置点名称", Width: 30},
			{Field: "Description", Title: "设置点描述", Required: true, Width: 20},
		},
	}
	// 导入
	excelUtil := utils.NewExcelUtil(config)
	result, err := excelUtil.Import(file, reflect.TypeOf(tacqset.TacqSet{}))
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
	acqSetList := result.([]tacqset.TacqSet)
	res, err := ctrl.acqSetService.BatchCreateOrUpdate(context, acqSetList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (ctrl AcqSetController) NoTransmitPage(context *gin.Context) {
	var pageDTO acq.AcqPointPageQueryDTO
	if err := context.ShouldBindQuery(&pageDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqSetService.NoTransmitPage(context, pageDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}
