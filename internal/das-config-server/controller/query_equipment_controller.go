package controller

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/equipment"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
)

type QueryEquipmentController struct {
	queryEquipmentService srv_interface.QueryEquipmentService
}

func newQueryEquipmentController(srv srv_interface.QueryEquipmentService) *QueryEquipmentController {
	return &QueryEquipmentController{queryEquipmentService: srv}
}

func InstallQueryEquipmentRouter(router *gin.Engine) {
	g := router.Group("/queryEquipment")
	queryEquipmentCtrl := newQueryEquipmentController(service.NewService().QueryEquipmentService())
	g.POST("/listSwitch", queryEquipmentCtrl.ListSwitch)
	g.GET("/queryCourtsScuId", queryEquipmentCtrl.QueryCourtsScuId)
	g.POST("/listAllBindSecondEquipment", queryEquipmentCtrl.ListAllBindSecondEquipment)
	g.GET("/querySeconEquipmentHaveOne", queryEquipmentCtrl.QuerySeconEquipmentHaveOne)
	g.GET("/queryAllMicroSwitch", queryEquipmentCtrl.QueryAllMicroSwitch)
	g.GET("/pageOneNoParent", queryEquipmentCtrl.PageOneNoParent)
	g.POST("/deleteEquipmentPartPoint", queryEquipmentCtrl.DeleteEquipmentPartPoint)
	g.GET("/queryTerminalSecondLedger", queryEquipmentCtrl.QueryTerminalSecondLedger)
	//查询指定台区下或者具体光伏设备的装机容量
	g.GET("/queryPhotovoltaicCapacity", queryEquipmentCtrl.QueryPhotovoltaicCapacity)
}

// ListSwitch godoc
// @Summary 列出所有开关设备
// @Description 列出所有开关设备
// @Tags 特殊查询设备接口
// @Accept json
// @Produce json
// @Param switchQueryVO body equipment.SwitchQueryVO true "开关设备查询参数"
// @Success 200 {object} equipment.SwitchEquipmentVO
// @Router /queryEquipment/listSwitch [post]
func (ctrl QueryEquipmentController) ListSwitch(context *gin.Context) {
	var switchQueryVO equipment.SwitchQueryVO
	if err := context.ShouldBindBodyWithJSON(&switchQueryVO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.queryEquipmentService.ListSwitch(context, switchQueryVO)
	response.WriteYfkResponse(context, err, res)
}

// QueryCourtsScuId godoc
// @Summary 查询台区的scuId
// @Description 查询台区的scuId
// @Tags 特殊查询设备接口
// @Accept json
// @Produce json
// @Param courtsId query string true "球场ID"
// @Success 200 {object} []*string
// @Router /queryEquipment/queryCourtsScuId [get]
func (ctrl QueryEquipmentController) QueryCourtsScuId(context *gin.Context) {
	courtsId := context.Query("courtsId")
	if courtsId == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "ID不能为空"), nil)
		return
	}
	res, err := ctrl.queryEquipmentService.QueryCourtsScuId(context, courtsId)
	response.WriteYfkResponse(context, err, res)
}

// ListAllBindSecondEquipment godoc
// @Summary 查询馈线下所有绑定过二次设备的一次设备
// @Description 查询馈线下所有绑定过二次设备的一次设备
// @Tags 特殊查询设备接口
// @Accept json
// @Produce json
// @Param bindSecondFeederDTO body equipment.BindSecondFeederDTO true "绑定二级设备参数"
// @Success 200 {object} equipment.BindSecondFeederDTO
// @Router /queryEquipment/listAllBindSecondEquipment [post]
func (ctrl QueryEquipmentController) ListAllBindSecondEquipment(context *gin.Context) {
	var bindSecondFeederDTO equipment.BindSecondFeederDTO
	if err := context.ShouldBindBodyWithJSON(&bindSecondFeederDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.queryEquipmentService.ListAllBindSecondEquipment(context, bindSecondFeederDTO)
	response.WriteYfkResponse(context, err, res)
}

// QuerySeconEquipmentHaveOne godoc
// @Summary 查询绑定过一次设备的二次设备
// @Description 查询绑定过一次设备的二次设备
// @Tags 特殊查询设备接口
// @Accept json
// @Produce json
// @Param queryEquipmentDTO query equipment.QueryEquipmentDTO true "查询参数"
// @Success 200 {object}
// @Router /queryEquipment/querySeconEquipmentHaveOne [get]
func (ctrl QueryEquipmentController) QuerySeconEquipmentHaveOne(context *gin.Context) {
	var queryEquipmentDTO equipment.QueryEquipmentDTO
	if err := context.ShouldBindQuery(&queryEquipmentDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.queryEquipmentService.QuerySeconEquipmentHaveOne(context, queryEquipmentDTO)
	response.WriteYfkResponse(context, err, res)
}

// QueryAllMicroSwitch godoc
// @Summary 查询所有微开关设备
// @Description 查询所有微开关设备
// @Tags 特殊查询设备接口
// @Accept json
// @Produce json
// @Param queryEquipmentDTO query equipment.QueryEquipmentDTO true "查询参数"
// @Success 200 {object}
// @Router /queryEquipment/queryAllMicroSwitch [get]
func (ctrl QueryEquipmentController) QueryAllMicroSwitch(context *gin.Context) {
	var queryEquipmentDTO equipment.QueryEquipmentDTO
	if err := context.ShouldBindQuery(&queryEquipmentDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.queryEquipmentService.QueryAllMicroSwitch(context, queryEquipmentDTO)
	response.WriteYfkResponse(context, err, res)
}

// PageOneNoParent godoc
// @Summary 分页查询所有未绑定过二次设备的一次设备
// @Description 分页查询所有未绑定过二次设备的一次设备
// @Tags 特殊查询设备接口
// @Accept json
// @Produce json
// @Param queryEquipmentDTO query equipment.QueryEquipmentDTO true "查询参数"
// @Success 200 {object}
// @Router /queryEquipment/pageOneNoParent [get]
func (ctrl QueryEquipmentController) PageOneNoParent(context *gin.Context) {
	var queryEquipmentDTO equipment.QueryEquipmentDTO
	if err := context.ShouldBindQuery(&queryEquipmentDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, total, err := ctrl.queryEquipmentService.PageOneNoParent(context, queryEquipmentDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res, response.WithYfkResponsePage(int(*queryEquipmentDTO.Rows), total))
}

// DeleteEquipmentPartPoint godoc
// @Summary 删除单个设备部分点表
// @Description 删除单个设备部分点表
// @Tags 特殊查询设备接口
// @Accept json
// @Produce json
// @Param deleteEquipmentPartPointDTO body equipment.DeleteEquipmentPartPointDTO true "删除设备绑定关系参数"
// @Success 200 {object}
// @Router /queryEquipment/deleteEquipmentPartPoint [post]
func (ctrl QueryEquipmentController) DeleteEquipmentPartPoint(context *gin.Context) {
	var deleteEquipmentPartPointDTO equipment.DeleteEquipmentPartPointDTO
	if err := context.ShouldBindBodyWithJSON(&deleteEquipmentPartPointDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.queryEquipmentService.DeleteEquipmentPartPoint(context, deleteEquipmentPartPointDTO)
	response.WriteYfkResponse(context, err, res)
}

// QueryTerminalSecondLedger godoc
// @Summary 查询终端二次设备台账
// @Description 查询终端二次设备台账
// @Tags 特殊查询设备接口
// @Accept json
// @Produce json
// @Param queryEquipmentDTO query equipment.QueryEquipmentDTO true "查询参数"
// @Success 200 {object}
// @Router /queryEquipment/queryTerminalSecondLedger [get]
func (ctrl QueryEquipmentController) QueryTerminalSecondLedger(context *gin.Context) {
	var queryEquipmentDTO equipment.QueryEquipmentDTO
	if err := context.ShouldBindQuery(&queryEquipmentDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.queryEquipmentService.QueryTerminalSecondLedger(context, queryEquipmentDTO)
	response.WriteYfkResponse(context, err, res)
}

func (ctrl QueryEquipmentController) QueryPhotovoltaicCapacity(context *gin.Context) {
	radioAreaMrid := context.Query("radioAreaMrid")
	mrid := context.Query("mrid")
	res, err := ctrl.queryEquipmentService.QueryPhotovoltaicCapacity(context, radioAreaMrid, mrid)
	response.WriteYfkResponse(context, err, res)
}
