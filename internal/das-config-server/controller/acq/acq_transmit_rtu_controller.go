package acq

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmitrtu"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type TransmitRtuController struct {
	acqTransmitRtuService srv_interface.AcqTransmitRtuService
}

func newAcqTransmitRtuController(srv srv_interface.AcqTransmitRtuService) *TransmitRtuController {
	return &TransmitRtuController{
		acqTransmitRtuService: srv,
	}
}

func InstallAcqTransmitRtuRouter(router *gin.Engine) {
	g := router.Group("/acq/transmit/rtu")
	acqTransmitRtuCtrl := newAcqTransmitRtuController(service.NewService().AcqService().AcqTransmitRtuService())
	g.POST("/add", acqTransmitRtuCtrl.Add)
	g.PATCH("/update", acqTransmitRtuCtrl.Update)
	g.DELETE("/delete", acqTransmitRtuCtrl.Delete)
	g.DELETE("/batchDelete", acqTransmitRtuCtrl.BatchDelete)
	g.GET("/list", acqTransmitRtuCtrl.List)
	g.GET("/count", acqTransmitRtuCtrl.Count)
	g.GET("/excelExport", acqTransmitRtuCtrl.ExcelExport)
	g.POST("/excelImport", acqTransmitRtuCtrl.ExcelImport)
	g.GET("/page", acqTransmitRtuCtrl.Page)
}

func (c TransmitRtuController) Add(context *gin.Context) {
	var transmitRtu tacqtransmitrtu.TAcqTransmitRtu
	if err := context.ShouldBindBodyWithJSON(&transmitRtu); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.acqTransmitRtuService.Add(context, transmitRtu)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (c TransmitRtuController) Update(context *gin.Context) {
	var dto acq.UpdateTransmitRtuDTO
	if err := context.ShouldBindBodyWithJSON(&dto); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.acqTransmitRtuService.Update(context, dto)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (c TransmitRtuController) Delete(context *gin.Context) {
	mrid := context.Query("mrid")
	master := context.Query("master")
	res, err := c.acqTransmitRtuService.Delete(context, mrid, master)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (c TransmitRtuController) BatchDelete(context *gin.Context) {
	var transmitRtuKeyDTOList []acq.TransmitRtuKeyDTO
	if err := context.ShouldBindBodyWithJSON(&transmitRtuKeyDTOList); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.acqTransmitRtuService.BatchDelete(context, transmitRtuKeyDTOList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (c TransmitRtuController) List(context *gin.Context) {
	res, err := c.acqTransmitRtuService.List(context)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (c TransmitRtuController) Count(context *gin.Context) {
	res, err := c.acqTransmitRtuService.Count(context)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (c TransmitRtuController) ExcelExport(context *gin.Context) {

}

func (c TransmitRtuController) ExcelImport(context *gin.Context) {

}

func (c TransmitRtuController) Page(context *gin.Context) {
	var pageDTO acq.AcqRTUPageDTO
	if err := context.ShouldBindQuery(&pageDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.acqTransmitRtuService.Page(context, pageDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}
