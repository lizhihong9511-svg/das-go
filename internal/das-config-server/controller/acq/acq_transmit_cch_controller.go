package acq

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmitchannel"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
	"strings"
)

type TransmitCchController struct {
	acqTransmitCchService srv_interface.AcqTransmitCchService
}

func newAcqTransmitCchController(srv srv_interface.AcqTransmitCchService) *TransmitCchController {
	return &TransmitCchController{
		acqTransmitCchService: srv,
	}
}

func InstallAcqTransmitCchRouter(router *gin.Engine) {
	g := router.Group("/acq/transmit/channel")
	acqTransmitCchCtrl := newAcqTransmitCchController(service.NewService().AcqService().AcqTransmitCchService())
	g.POST("/add", acqTransmitCchCtrl.Add)
	g.PATCH("/update", acqTransmitCchCtrl.Update)
	g.DELETE("/delete", acqTransmitCchCtrl.Delete)
	g.DELETE("/batchDelete", acqTransmitCchCtrl.BatchDelete)
	g.GET("/findByMrid", acqTransmitCchCtrl.FindByMrid)
	g.GET("/listChannelView", acqTransmitCchCtrl.ListChannelView)
	g.GET("/count", acqTransmitCchCtrl.Count)
	g.GET("/unConnectList", acqTransmitCchCtrl.UnConnectList)
	g.GET("/page", acqTransmitCchCtrl.Page)
	g.GET("/excelExport", acqTransmitCchCtrl.ExcelExport)
	g.POST("/excelImport", acqTransmitCchCtrl.ExcelImport)
}

func (c TransmitCchController) Add(context *gin.Context) {
	var channel tacqtransmitchannel.TTransmitCch
	if err := context.ShouldBindBodyWithJSON(&channel); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.acqTransmitCchService.Add(context, channel)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (c TransmitCchController) Update(context *gin.Context) {
	var channel tacqtransmitchannel.TTransmitCch
	if err := context.ShouldBindBodyWithJSON(&channel); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.acqTransmitCchService.Update(context, channel)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (c TransmitCchController) Delete(context *gin.Context) {
	id := context.Query("id")
	res, err := c.acqTransmitCchService.Delete(context, id)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (c TransmitCchController) BatchDelete(context *gin.Context) {
	ids := context.Query("ids")
	if ids == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "ids不能为空"), nil)
		return
	}
	isdList := strings.Split(ids, ",")
	res, err := c.acqTransmitCchService.BatchDelete(context, isdList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (c TransmitCchController) FindByMrid(context *gin.Context) {
	mrid := context.Query("mrid")
	res, err := c.acqTransmitCchService.FindByMrid(context, mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)

}

func (c TransmitCchController) ListChannelView(context *gin.Context) {
	res, err := c.acqTransmitCchService.ListChannelView(context)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (c TransmitCchController) Count(context *gin.Context) {
	res, err := c.acqTransmitCchService.Count(context)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)

}

func (c TransmitCchController) UnConnectList(context *gin.Context) {
	transmitRtuMrid := context.Query("transmitRtuMrid")
	keyword := context.Query("keyword")
	res, err := c.acqTransmitCchService.UnConnectList(context, transmitRtuMrid, keyword)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (c TransmitCchController) Page(context *gin.Context) {
	var dto acq.AcqCchPageDTO
	if err := context.ShouldBindQuery(&dto); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.acqTransmitCchService.Page(context, dto)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (c TransmitCchController) ExcelExport(context *gin.Context) {

}

func (c TransmitCchController) ExcelImport(context *gin.Context) {

}
