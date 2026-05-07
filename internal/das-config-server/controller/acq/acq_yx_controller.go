package acq

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqyx"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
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
	g.POST("/updatePrefix", acqYxCtrl.UpdatePrefix)
	g.POST("/batchReplacePrefixAndName", acqYxCtrl.BatchReplacePrefixAndName)
	g.PATCH("/replacePrefixAndName", acqYxCtrl.ReplacePrefixAndName)
	g.DELETE("/cascadeDelete", acqYxCtrl.CascadeDelete)
	g.DELETE("/batchDelete", acqYxCtrl.BatchDelete)
	g.POST("/batchDeleteByIds", acqYxCtrl.BatchDeleteByIds)
	g.GET("/batchDeleteByEquipment", acqYxCtrl.BatchDeleteByEquipment)
	g.GET("/page", acqYxCtrl.Page)
	g.GET("/pageDt", acqYxCtrl.PageDt)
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
	//todo implement me
	//暂时为用到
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
	response.WriteYfkResponse(context, err, res, response.WithYfkResponsePage(int(*pageDTO.Rows), int(total)))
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
