package acq

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqrtu"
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

type AcqRtuController struct {
	acqRtuService srv_interface.AcqRtuService
}

func newAcqRtuController(srv srv_interface.AcqRtuService) *AcqRtuController {
	return &AcqRtuController{
		acqRtuService: srv,
	}
}

func InstallAcqRtuRouter(router *gin.Engine) {
	g := router.Group("/acq/rtu")
	acqRtuCtrl := newAcqRtuController(service.NewService().AcqService().AcqRtuService())
	g.GET("/listExcept12", acqRtuCtrl.ListExcept12)
	g.POST("/addRtu", acqRtuCtrl.AddRtu)
	g.POST("/batchAddRtu", acqRtuCtrl.BatchAddRtu)
	g.PATCH("/updateRtu", acqRtuCtrl.UpdateRtu)
	g.DELETE("/cascadeDelete", acqRtuCtrl.CascadeDelete)
	g.POST("/batchDelete", acqRtuCtrl.BatchDelete)
	g.GET("/listExceptChildren", acqRtuCtrl.ListExceptChildren)
	g.GET("/count", acqRtuCtrl.Count)
	g.POST("/excelExport", acqRtuCtrl.ExcelExport)
	g.POST("/excelImport", acqRtuCtrl.ExcelImport)
	g.POST("/cloneRtu", acqRtuCtrl.CloneRtu)
	g.GET("/page", acqRtuCtrl.Page)
	g.GET("/iotRtuList", acqRtuCtrl.IotRtuList)
	g.GET("/hasChildrenRtu", acqRtuCtrl.HasChildrenRtu)
	g.GET("/existPoint", acqRtuCtrl.ExistPoint)
}

// ListExcept12 godoc
// @Summary      根据条件查询采集点相关的RTU列表（除物联网终端，除RTU组）
// @Description  列出所有区域
// @Tags         acq-RTU管理
// @Accept       json
// @Produce      json
// @Param        keyword query string true "关键字"
// @Success      200 {object} tacqrtu.TacqRtu
// @Router       /acq/rtu/listExcept12 [get]
func (ctrl AcqRtuController) ListExcept12(context *gin.Context) {
	keyword := context.Query("keyword")
	res, err := ctrl.acqRtuService.ListExcept12(context, keyword)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// AddRtu godoc
// @Summary      添加RTU
// @Description  添加RTU
// @Tags         acq-RTU管理
// @Accept       json
// @Produce      json
// @Param        rtu body acq.AddRtuDTO true "RTU"
// @Success      200 {object}
// @Router       /acq/rtu/addRtu [post]
func (ctrl AcqRtuController) AddRtu(context *gin.Context) {
	var dto acq.AddRtuDTO
	if err := context.ShouldBindBodyWithJSON(&dto); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqRtuService.AddRtu(context, dto)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// BatchAddRtu godoc
// @Summary      批量添加RTU
// @Description  批量添加RTU
// @Tags         acq-RTU管理
// @Accept       json
// @Produce      json
// @Param        rtus body []*tacqrtu.TacqRtu
// @Success      200 {object}
// @Router       /acq/rtu/batchAddRtu [post]
func (ctrl AcqRtuController) BatchAddRtu(context *gin.Context) {
	var rtus []*tacqrtu.TacqRtu
	if err := context.ShouldBindBodyWithJSON(&rtus); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqRtuService.BatchAddRtu(context, rtus)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// UpdateRtu godoc
// @Summary      更新RTU
// @Description  更新RTU
// @Tags         acq-RTU管理
// @Accept       json
// @Produce      json
// @Param        rtu body acq.AddRtuDTO true "RTU"
// @Success      200 {object}
// @Router       /acq/rtu/updateRtu [patch]
func (ctrl AcqRtuController) UpdateRtu(context *gin.Context) {
	var dto acq.AddRtuDTO
	if err := context.ShouldBindBodyWithJSON(&dto); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqRtuService.UpdateRtu(context, dto)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// CascadeDelete godoc
// @Summary      级联删除RTU
// @Description  级联删除RTU
// @Tags         acq-RTU管理
// @Accept       json
// @Produce      json
// @Param        id query string true "RTU ID"
// @Success      200 {object}
// @Router       /acq/rtu/cascadeDelete [delete]
func (ctrl AcqRtuController) CascadeDelete(context *gin.Context) {
	id := context.Query("id")
	if id == "" {
		response.WriteYfkResponse(context, nil, false)
		return
	}
	res, err := ctrl.acqRtuService.CascadeDelete(context, id)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// BatchDelete godoc
// @Summary      批量删除RTU
// @Description  批量删除RTU
// @Tags         acq-RTU管理
// @Accept       json
// @Produce      json
// @Param        ids body api.BatchDeleteMridsDTO true "RTU IDs"
// @Success      200 {object}
// @Router       /acq/rtu/batchDelete [post]
func (ctrl AcqRtuController) BatchDelete(context *gin.Context) {
	var batchDeleteIdListDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&batchDeleteIdListDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqRtuService.BatchDelete(context, batchDeleteIdListDTO.IdList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// ListExceptChildren godoc
// @Summary      根据条件查询采集点相关的RTU列表（除子RTU）
// @Description  列出所有区域
// @Tags         acq-RTU管理
// @Accept       json
// @Produce      json
// @Param        keyword query string true "关键字"
// @Success      200 {object} tacqrtu.TacqRtu
// @Router       /acq/rtu/listExceptChildren [get]
func (ctrl AcqRtuController) ListExceptChildren(context *gin.Context) {
	keyword := context.Query("keyword")
	res, err := ctrl.acqRtuService.ListExceptChildren(context, keyword)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// Count godoc
// @Summary      获取RTU数量
// @Description  获取RTU数量
// @Tags         acq-RTU管理
// @Accept       json
// @Produce      json
// @Success      200 {object}
// @Router       /acq/rtu/count [get]
func (ctrl AcqRtuController) Count(context *gin.Context) {
	res, err := ctrl.acqRtuService.Count(context)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// ExcelExport godoc
// @Summary      导出RTU Excel
// @Description  导出RTU Excel
// @Tags         acq-RTU管理
// @Accept       json
// @Produce      json
// @Param        dto body acq.AcqExcelDTO true "DTO"
// @Success      200 {object}
// @Router       /acq/rtu/excelExport [post]
func (ctrl AcqRtuController) ExcelExport(context *gin.Context) {
	var excelDTO acq.AcqExcelDTO
	if err := context.ShouldBindBodyWithJSON(&excelDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	list, err := ctrl.acqRtuService.ListByIds(context, excelDTO.RtuMrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	log.Infof("导出acqRTU数据%d条", len(list))
	// 配置 Excel
	config := &utils.ExcelConfig{
		SheetName:  "acqRTU数据",
		AutoFilter: true,
		FreezePane: "A2",
		Headers: []utils.ExcelHeader{
			{Field: "Mrid", Title: "唯一编号", Width: 25},
			{Field: "Name", Title: "RTU名称", Width: 20},
			{Field: "Description", Title: "RTU描述", Width: 20},
			{Field: "Addr", Title: "RTU地址", Width: 30},
			{Field: "Master", Title: "主通道", Width: 20},
			{Field: "Slave1", Title: "备通道1", Width: 20},
			{Field: "Slave2", Title: "备通道2", Width: 20},
			{Field: "Slave3", Title: "备通道3", Width: 20},
			{Field: "Slave4", Title: "备通道4", Width: 20},
			{Field: "Slave5", Title: "备通道5", Width: 20},
			{Field: "Extend", Title: "扩展预留", Width: 20},
			{Field: "Type", Title: "RTU类型", Width: 20},
			{Field: "ChildRtuFlag", Title: "是否为子RTU", Width: 20},
			{Field: "ParentRtu", Title: "所属RTU组", Width: 20},
			{Field: "IdentifyCode", Title: "终端识别码", Width: 20},
		},
	}

	// 导出
	excelUtil := utils.NewExcelUtil(config)
	if excelDTO.FileName == "" {
		excelDTO.FileName = fmt.Sprintf("acqRTU_%s.xlsx", time.Now().Format("20060102"))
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

// ExcelImport godoc
// @Summary      导入RTU Excel
// @Description  导入RTU Excel
// @Tags         acq-RTU管理
// @Accept       json
// @Produce      json
// @Param        file body acq.AcqExcelDTO true "DTO"
// @Success      200 {object}
// @Router       /acq/rtu/excelImport [post]
func (ctrl AcqRtuController) ExcelImport(context *gin.Context) {
	// 获取上传的文件
	file, err := context.FormFile("file")
	if err != nil {
		response.WriteYfkResponse(context, errors.WithCode(400, "请上传文件"), nil)
		return
	}
	// 配置导入规则
	config := &utils.ExcelConfig{
		SheetName:    "acqRTU数据",
		DataStartRow: 2,
		Headers: []utils.ExcelHeader{
			{Field: "Mrid", Title: "唯一编号", Required: true, Width: 25},
			{Field: "Name", Title: "RTU名称", Required: true, Width: 20},
			{Field: "Description", Title: "RTU描述", Width: 20},
			{Field: "Addr", Title: "RTU地址", Width: 30},
			{Field: "Master", Title: "主通道", Width: 20},
			{Field: "Slave1", Title: "备通道1", Width: 20},
			{Field: "Slave2", Title: "备通道2", Width: 20},
			{Field: "Slave3", Title: "备通道3", Width: 20},
			{Field: "Slave4", Title: "备通道4", Width: 20},
			{Field: "Slave5", Title: "备通道5", Width: 20},
			{Field: "Extend", Title: "扩展预留", Width: 20},
			{Field: "Type", Title: "RTU类型", Width: 20},
			{Field: "ChildRtuFlag", Title: "是否为子RTU", Width: 20},
			{Field: "ParentRtu", Title: "所属RTU组", Width: 20},
			{Field: "IdentifyCode", Title: "终端识别码", Width: 20},
		},
	}
	// 导入
	excelUtil := utils.NewExcelUtil(config)
	result, err := excelUtil.Import(file, reflect.TypeOf(tacqrtu.TacqRtu{}))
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
	acqRtuList := result.([]tacqrtu.TacqRtu)
	res, err := ctrl.acqRtuService.BatchCreateOrUpdate(context, acqRtuList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (ctrl AcqRtuController) CloneRtu(context *gin.Context) {
	rtuId := context.Query("rtuId")
	res, err := ctrl.acqRtuService.CloneRtu(context, rtuId)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// Page godoc
// @Summary      分页查询RTU
// @Description  分页查询RTU
// @Tags         acq-RTU管理
// @Accept       json
// @Produce      json
// @Param        page query int true "页码"
// @Param        rows query int true "每页数量"
// @Param        mrid query int true "RTU号"
// @Param        keyword query string true "关键字""
// @Success      200 {object}
// @Router       /acq/rtu/page [get]
func (ctrl AcqRtuController) Page(context *gin.Context) {
	var acqRTUPageDTO acq.AcqRTUPageDTO
	if err := context.ShouldBindQuery(&acqRTUPageDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, total, err := ctrl.acqRtuService.Page(context, acqRTUPageDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	var pageVo common.PageVO
	pageVo.Total = total
	pageVo.Records = res
	pageVo.Current = *acqRTUPageDTO.Page
	pageVo.Size = *acqRTUPageDTO.Rows
	pageVo.Pages = int64(int(total) / int(*acqRTUPageDTO.Rows))
	response.WriteYfkResponse(context, err, pageVo, response.WithYfkResponsePage(int(*acqRTUPageDTO.Rows), int(total)))
}

// IotRtuList godoc
// @Summary      获取IoT RTU列表
// @Description  获取IoT RTU列表
// @Tags         acq-RTU管理
// @Accept       json
// @Produce      json
// @Success      200 {object}
// @Router       /acq/rtu/iotRtuList [get]
func (ctrl AcqRtuController) IotRtuList(context *gin.Context) {
	res, err := ctrl.acqRtuService.IotRtuList(context)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// HasChildrenRtu godoc
// @Summary      判断RTU是否有子RTU
// @Description  判断RTU是否有子RTU
// @Tags         acq-RTU管理
// @Accept       json
// @Produce      json
// @Param        rtuId query string true "RTU ID"
// @Success      200 {object}
// @Router       /acq/rtu/hasChildrenRtu [get]
func (ctrl AcqRtuController) HasChildrenRtu(context *gin.Context) {
	mrids := context.Query("mrids")
	if mrids == "" {
		response.WriteYfkResponse(context, errors.WithCode(400, "mrids不能为空"), nil)
		return
	}
	res, err := ctrl.acqRtuService.HasChildrenRtu(context, mrids)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

func (ctrl AcqRtuController) ExistPoint(context *gin.Context) {
	response.WriteYfkResponse(context, nil, false)
}
