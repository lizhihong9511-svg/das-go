package controller

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/electricity_user"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseelectricityuser"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
	"reflect"
	"strconv"
	"time"
)

type ElectricityUserController struct {
	electricityUserService srv_interface.ElectricityUserService
}

func newElectricityUserController(srv srv_interface.ElectricityUserService) *ElectricityUserController {
	return &ElectricityUserController{
		electricityUserService: srv,
	}
}

func InstallElectricityUserRouter(router *gin.Engine) {
	g := router.Group("/config/base/baseElectricityUser")
	electricityUserCtrl := newElectricityUserController(service.NewService().ElectricityUserService())
	g.POST("/save", electricityUserCtrl.Save)
	g.PATCH("/update", electricityUserCtrl.Update)
	g.DELETE("/delete", electricityUserCtrl.Delete)
	g.POST("/batchDelete", electricityUserCtrl.BatchDelete)
	g.GET("/list", electricityUserCtrl.List)
	g.GET("/page", electricityUserCtrl.Page)
	g.GET("/getBaseElectricityUserCase", electricityUserCtrl.GetBaseElectricityUserCase)
	g.POST("/listBaseElectricityUser", electricityUserCtrl.ListBaseElectricityUser)
	g.GET("/excelExport", electricityUserCtrl.ExcelExport)
	g.POST("/excelImport/increment", electricityUserCtrl.ExcelImportIncrement)
	g.POST("/excelImport/incrementNew", electricityUserCtrl.ExcelImportIncrementNew)
	g.POST("/getUserDetail", electricityUserCtrl.GetUserDetail)
	g.GET("/getUserDetailByRadioAreaMrid", electricityUserCtrl.GetUserDetailByRadioAreaMrid)
	g.GET("/getUserAndEquipmentDetail", electricityUserCtrl.GetUserAndEquipmentDetail)
	g.GET("/getAllShellBreaker", electricityUserCtrl.GetAllShellBreaker)
	g.GET("/userBindGraph", electricityUserCtrl.UserBindGraph)

}

// Save godoc
// @Summary      新增用户
// @Description  新增用户
// @Tags         用户管理
// @Accept       json
// @Produce      json
// @Param        request body electricity_user.BaseElectricityUserDTO true "用户类"
// @Success      200 {object} "新增成功"
// @Router       /config/base/baseElectricityUser/save [post]
func (ctrl ElectricityUserController) Save(context *gin.Context) {
	var dto electricity_user.BaseElectricityUserDTO
	if err := context.ShouldBindBodyWithJSON(&dto); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.electricityUserService.Save(context, &dto)
	response.WriteYfkResponse(context, err, res)
}

// Update godoc
// @Summary      修改用户
// @Description  修改用户
// @Tags         用户管理
// @Accept       json
// @Produce      json
// @Param        request body electricity_user.BaseElectricityUserDTO true "用户类"
// @Success      200 {object} "修改成功"
// @Router       /config/base/baseElectricityUser/update [post]
func (ctrl ElectricityUserController) Update(context *gin.Context) {
	var dto electricity_user.BaseElectricityUserDTO
	if err := context.ShouldBindBodyWithJSON(&dto); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.electricityUserService.Update(context, &dto)
	response.WriteYfkResponse(context, err, res)
}

// Delete godoc
// @Summary      删除用户
// @Description  删除用户
// @Tags         用户管理
// @Accept       json
// @Produce      json
// @Param        mrid query string true "用户唯一标识"
// @Success      200 {object} "删除成功"
// @Router       /config/base/baseElectricityUser/delete [get]
func (ctrl ElectricityUserController) Delete(context *gin.Context) {
	mrid := context.Query("mrid")
	if mrid == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "参数错误"), nil)
		return
	}
	res, err := ctrl.electricityUserService.Delete(context, mrid)
	response.WriteYfkResponse(context, err, res)
}

// BatchDelete godoc
// @Summary      批量删除用户
// @Description  批量删除用户
// @Tags         用户管理
// @Accept       json
// @Produce      json
// @Param        request body api.BatchDeleteMridsDTO true "用户类"
// @Success      200 {object} "删除成功"
// @Router       /config/base/baseElectricityUser/batchDelete [post]
func (ctrl ElectricityUserController) BatchDelete(context *gin.Context) {
	var batchDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&batchDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.electricityUserService.BatchDelete(context, batchDTO.MridList)
	response.WriteYfkResponse(context, err, res)
}

// List godoc
// @Summary      获取用户列表
// @Description  获取用户列表
// @Tags         用户管理
// @Accept       json
// @Produce      json
// @Param        request query electricity_user.BaseElectricityUserQueryDTO true "用户类"
// @Success      200 {object} "成功"
// @Router       /config/base/baseElectricityUser/list [get]
func (ctrl ElectricityUserController) List(context *gin.Context) {
	var queryDTO electricity_user.BaseElectricityUserQueryDTO
	if err := context.ShouldBindQuery(&queryDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.electricityUserService.List(context, queryDTO)
	response.WriteYfkResponse(context, err, res)
}

// Page godoc
// @Summary      获取用户分页列表
// @Description  获取用户分页列表
// @Tags         用户管理
// @Accept       json
// @Produce      json
// @Param        request query electricity_user.BaseElectricityUserPageDTO true "用户类"
// @Success      200 {object} "成功"
// @Router       /config/base/baseElectricityUser/page [get]
func (ctrl ElectricityUserController) Page(context *gin.Context) {
	var queryDTO electricity_user.BaseElectricityUserPageDTO
	if err := context.ShouldBindQuery(&queryDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, total, err := ctrl.electricityUserService.Page(context, queryDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res, response.WithYfkResponsePage(int(*queryDTO.Rows), total))
}

// GetBaseElectricityUserCase godoc
// @Summary      获取用户案例
// @Description  获取用户案例
// @Tags         用户管理
// @Accept       json
// @Produce      json
// @Param        mrid query string true "用户唯一标识"
// @Success      200 {object} "成功"
// @Router       /config/base/baseElectricityUser/getBaseElectricityUserCase [get]
func (ctrl ElectricityUserController) GetBaseElectricityUserCase(context *gin.Context) {
	mrid := context.Query("mrid")
	if mrid == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "参数错误"), nil)
		return
	}
	res, err := ctrl.electricityUserService.GetBaseElectricityUserCase(context, mrid)
	response.WriteYfkResponse(context, err, res)
}

// ListBaseElectricityUser godoc
// @Summary      获取用户列表
// @Description  获取用户列表
// @Tags         用户管理
// @Accept       json
// @Produce      json
// @Param        request body electricity_user.BaseElectricityUserQueryDTO true "用户类"
// @Success      200 {object} "成功"
// @Router       /config/base/baseElectricityUser/listBaseElectricityUser [post]
func (ctrl ElectricityUserController) ListBaseElectricityUser(context *gin.Context) {
	var queryDTO electricity_user.BaseElectricityUserQueryDTO
	if err := context.ShouldBindBodyWithJSON(&queryDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.electricityUserService.ListBaseElectricityUser(context, queryDTO)
	response.WriteYfkResponse(context, err, res)
}

// ExcelExport godoc
// @Summary      导出用户列表
// @Description  导出用户列表
// @Tags         用户管理
// @Accept       json
// @Produce      json
// @Param        request query electricity_user.BaseElectricityUserExportDTO true "用户类"
// @Success      200 {object} "成功"
// @Router       /config/base/baseElectricityUser/excelExport [get]
func (ctrl ElectricityUserController) ExcelExport(context *gin.Context) {
	var dto electricity_user.BaseElectricityUserExportDTO
	if err := context.ShouldBindQuery(&dto); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	queryDTO := electricity_user.BaseElectricityUserQueryDTO{
		FeederMrid:    dto.FeederMrid,
		RadioAreaMrid: dto.RadioAreaMrid,
		RegionMrid:    dto.RegionMrid,
		StationMrid:   dto.StationMrid,
		SubregionMrid: dto.SubregionMrid,
	}
	res, err := ctrl.electricityUserService.List(context, queryDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	log.Infof("导出用户列表%d条", len(res))
	// 配置 Excel
	config := &utils.ExcelConfig{
		SheetName:  "台区数据",
		AutoFilter: true,
		FreezePane: "A2",
		Headers: []utils.ExcelHeader{
			{Field: "Mrid", Title: "唯一标识", Width: 25},
			{Field: "Name", Title: "名称", Width: 20},
			{Field: "AliasName", Title: "别名", Width: 20},
			{Field: "Description", Title: "描述", Width: 30},
			{Field: "Prefix", Title: "前缀", Width: 30},
			{Field: "FeederMrid", Title: "所属馈线", Width: 20},
			{Field: "PowerAreaMrid", Title: "所属供区", Width: 20},
			{Field: "PowerGridMrid", Title: "所属网格", Width: 15},
			{Field: "PowerGridUnitMrid", Title: "所属网格单元", Width: 15},
			{Field: "RadioAreaMrid", Title: "所属台区", Width: 15},
			{Field: "GraphMain", Title: "台区总览图", Width: 30},
			{Field: "GraphGf", Title: "光伏图", Width: 30},
			{Field: "GraphCn", Title: "储能图", Width: 30},
			{Field: "GraphZq", Title: "沼气图", Width: 30},
			{Field: "GraphCd", Title: "充电桩图", Width: 30},
			{Field: "GraphFh", Title: "常规负荷图", Width: 30},
			{Field: "GraphFd", Title: "风力发电图", Width: 30},
			{Field: "Grade", Title: "用户等级", Width: 30},
			{Field: "RegionMrid", Title: "所属区域", Width: 30},
			{Field: "SubregionMrid", Title: "所属子区域", Width: 30},
			{Field: "StationMrid", Title: "所属厂站", Width: 30},
			{Field: "MeterBarcode", Title: "电能表条形码", Width: 30},
			{Field: "Type", Title: "类型", Width: 15},
		},
	}

	// 导出
	excelUtil := utils.NewExcelUtil(config)
	if dto.FileName == "" {
		dto.FileName = fmt.Sprintf("用户_%s.xlsx", time.Now().Format("20060102"))
	} else {
		if dto.FileType != "" {
			dto.FileName = dto.FileName + "." + dto.FileType
		} else {
			dto.FileName = dto.FileName + ".xlsx" // 默认使用 xlsx 格式
		}
	}
	if err := excelUtil.Export(context, res, dto.FileName); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(500, err.Error()), nil)
		return
	}
	response.WriteYfkResponse(context, nil, "导出成功")
	response.WriteYfkResponse(context, err, res)
}

// ExcelImportIncrement godoc
// @Summary      导入用户列表
// @Description  导入用户列表
// @Tags         用户管理
// @Accept       json
// @Produce      json
// @Param        file formData file true "用户类"
// @Success      200 {object} "成功"
// @Router       /config/base/baseElectricityUser/excelImport/increment [post]
func (ctrl ElectricityUserController) ExcelImportIncrement(context *gin.Context) {
	// 获取上传的文件
	file, err := context.FormFile("file")
	if err != nil {
		response.WriteYfkResponse(context, errors.WithCode(400, "请上传文件"), nil)
		return
	}
	// 配置导入规则
	config := &utils.ExcelConfig{
		SheetName:    "台区数据",
		DataStartRow: 2,
		Headers: []utils.ExcelHeader{
			{Field: "Mrid", Title: "唯一标识", Required: true, Width: 25},
			{Field: "Name", Title: "名称", Required: true, Width: 20},
			{Field: "AliasName", Title: "别名", Width: 20},
			{Field: "Description", Title: "描述", Required: true, Width: 30},
			{Field: "Prefix", Title: "前缀", Width: 30},
			{Field: "FeederMrid", Title: "所属馈线", Width: 20},
			{Field: "PowerAreaMrid", Title: "所属供区", Width: 20},
			{Field: "PowerGridMrid", Title: "所属网格", Width: 15},
			{Field: "PowerGridUnitMrid", Title: "所属网格单元", Width: 15},
			{Field: "RadioAreaMrid", Title: "所属台区", Width: 15},
			{Field: "GraphMain", Title: "台区总览图", Width: 30},
			{Field: "GraphGf", Title: "光伏图", Width: 30},
			{Field: "GraphCn", Title: "储能图", Width: 30},
			{Field: "GraphZq", Title: "沼气图", Width: 30},
			{Field: "GraphCd", Title: "充电桩图", Width: 30},
			{Field: "GraphFh", Title: "常规负荷图", Width: 30},
			{Field: "GraphFd", Title: "风力发电图", Width: 30},
			{Field: "Grade", Title: "用户等级", Width: 30},
			{Field: "RegionMrid", Title: "所属区域", Width: 30},
			{Field: "SubregionMrid", Title: "所属子区域", Width: 30},
			{Field: "StationMrid", Title: "所属厂站", Width: 30},
			{Field: "MeterBarcode", Title: "电能表条形码", Width: 30},
			{Field: "Type", Title: "类型", Width: 15},
		},
	}
	// 导入
	excelUtil := utils.NewExcelUtil(config)
	result, err := excelUtil.Import(file, reflect.TypeOf(tbaseelectricityuser.TBaseElectricityUser{}))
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
	electricityUsers := result.([]tbaseelectricityuser.TBaseElectricityUser)
	res, err := ctrl.electricityUserService.BatchCreateOrUpdate(context, electricityUsers)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// ExcelImportIncrementNew godoc
// @Summary      导入用户列表
// @Description  导入用户列表
// @Tags         用户管理
// @Accept       json
// @Produce      json
// @Param        file formData file true "用户类"
// @Success      200 {object} "成功"
// @Router       /config/base/baseElectricityUser/excelImport/incrementNew [post]
func (ctrl ElectricityUserController) ExcelImportIncrementNew(context *gin.Context) {
	//todo 新的导入逻辑适配武汉，暂时不开发
	response.WriteYfkResponse(context, errors.WithCode(500, "新的导入逻辑适配武汉，暂时未开发"), nil)
}

// GetUserDetail godoc
// @Summary      获取用户详情
// @Description  获取用户详情
// @Tags         用户管理
// @Accept       json
// @Produce      json
// @Param        mrid query string true "用户唯一标识"
// @Success      200 {object} "成功"
// @Router       /config/base/baseElectricityUser/getUserDetail [get]
func (ctrl ElectricityUserController) GetUserDetail(context *gin.Context) {
	//todo 新的导入逻辑适配武汉，暂时不开发
	response.WriteYfkResponse(context, errors.WithCode(500, "新的导入逻辑适配武汉，暂时未开发"), nil)
}

// GetUserDetailByRadioAreaMrid godoc
// @Summary      获取用户详情
// @Description  获取用户详情
// @Tags         用户管理
// @Accept       json
// @Produce      json
// @Param        mrid query string true "用户唯一标识"
// @Param        type query string true "参数类型"
// @Success      200 {object} "成功"
// @Router       /config/base/baseElectricityUser/getUserDetailByRadioAreaMrid [get]
func (ctrl ElectricityUserController) GetUserDetailByRadioAreaMrid(context *gin.Context) {
	mrid := context.Query("mrid")       //台区mrid
	typeString := context.Query("type") //参数类型
	if mrid == "" || typeString == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "参数错误"), nil)
		return
	}
	typeInt, _ := strconv.Atoi(typeString) // 用户类型
	res, err := ctrl.electricityUserService.GetUserDetailByRadioAreaMrid(context, mrid, typeInt)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// GetUserAndEquipmentDetail godoc
// @Summary      获取用户和设备详情
// @Description  获取用户和设备详情
// @Tags         用户管理
// @Accept       json
// @Produce      json
// @Param        mrid query string true "用户唯一标识"
// @Param        type query string true "参数类型"
// @Success      200 {object} "成功"
// @Router       /config/base/baseElectricityUser/getUserAndEquipmentDetail [get]
func (ctrl ElectricityUserController) GetUserAndEquipmentDetail(context *gin.Context) {
	mrid := context.Query("mrid")       //台区mrid
	typeString := context.Query("type") //参数类型
	if mrid == "" || typeString == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "参数错误"), nil)
		return
	}
	typeInt, _ := strconv.Atoi(typeString)
	res, err := ctrl.electricityUserService.GetUserAndEquipmentDetail(context, mrid, typeInt)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// GetAllShellBreaker godoc
// @Summary      获取所有刀闸
// @Description  获取所有刀闸
// @Tags         用户管理
// @Accept       json
// @Produce      json
// @Param        mrid query string true "用户唯一标识"
// @Param        type query string true "参数类型"
// @Success      200 {object} "成功"
// @Router       /config/base/baseElectricityUser/getAllShellBreaker [get]
func (ctrl ElectricityUserController) GetAllShellBreaker(context *gin.Context) {
	mrid := context.Query("mrid")       //台区mrid
	typeString := context.Query("type") //参数类型
	if mrid == "" || typeString == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "参数错误"), nil)
		return
	}
	typeInt, _ := strconv.Atoi(typeString)
	res, err := ctrl.electricityUserService.GetAllShellBreaker(context, mrid, typeInt)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// UserBindGraph godoc
// @Summary      用户绑定设备
// @Description  用户绑定设备
// @Tags         用户管理
// @Accept       json
// @Produce      json
// @Param        electricityUserId query string true "用户唯一标识"
// @Param        graphId query string true "设备唯一标识"
// @Success      200 {object} "成功"
// @Router       /config/base/baseElectricityUser/userBindGraph [get]
func (ctrl ElectricityUserController) UserBindGraph(context *gin.Context) {
	electricityUserId := context.Query("electricityUserId")
	graphId := context.Query("graphId")
	if electricityUserId == "" || graphId == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "参数错误"), nil)
		return
	}
	res, err := ctrl.electricityUserService.UserBindGraph(context, electricityUserId, graphId)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}
