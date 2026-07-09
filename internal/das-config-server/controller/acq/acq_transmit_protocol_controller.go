package acq

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmitprotocol"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
	"strconv"
	"strings"
)

type TransmitProtocolController struct {
	acqTransmitProtocolService srv_interface.AcqTransmitProtocolService
}

func newAcqTransmitProtocolController(srv srv_interface.AcqTransmitProtocolService) *TransmitProtocolController {
	return &TransmitProtocolController{
		acqTransmitProtocolService: srv,
	}
}

func InstallAcqTransmitProtocolRouter(router *gin.Engine) {
	g := router.Group("/acq/transmit/protocol")
	acqTransmitProtocolCtrl := newAcqTransmitProtocolController(service.NewService().AcqService().AcqTransmitProtocolService())
	g.GET("/nextId", acqTransmitProtocolCtrl.NextId)
	g.POST("/add", acqTransmitProtocolCtrl.Add)
	g.PATCH("/update", acqTransmitProtocolCtrl.Update)
	g.DELETE("/delete", acqTransmitProtocolCtrl.Delete)
	g.DELETE("/batchDelete", acqTransmitProtocolCtrl.BatchDelete)
	g.GET("/queryById", acqTransmitProtocolCtrl.QueryById)
	g.GET("/list", acqTransmitProtocolCtrl.List)
	g.GET("/page", acqTransmitProtocolCtrl.Page)
}
func (c TransmitProtocolController) NextId(context *gin.Context) {
	res, err := c.acqTransmitProtocolService.NextId(context)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}
func (c TransmitProtocolController) Add(context *gin.Context) {
	var protocol tacqtransmitprotocol.TTransmitProtocol
	if err := context.ShouldBindBodyWithJSON(&protocol); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.acqTransmitProtocolService.Add(context, protocol)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (c TransmitProtocolController) Update(context *gin.Context) {
	var protocol tacqtransmitprotocol.TTransmitProtocol
	if err := context.ShouldBindBodyWithJSON(&protocol); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.acqTransmitProtocolService.Update(context, protocol)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (c TransmitProtocolController) Delete(context *gin.Context) {
	id := context.Query("id")
	//转数字
	idInt, _ := strconv.Atoi(id)
	if idInt <= 1000 {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "规约ID必须大于1000"), nil)
		return
	}
	res, err := c.acqTransmitProtocolService.Delete(context, idInt)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (c TransmitProtocolController) BatchDelete(context *gin.Context) {
	ids := context.Query("ids")
	if ids == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "ids不能为空"), nil)
		return
	}
	isdList := strings.Split(ids, ",")
	isdListInt := make([]int, 0)
	for _, id := range isdList {
		idInt, _ := strconv.Atoi(id)
		if idInt <= 1000 {
			response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "规约ID必须大于1000"), nil)
			return
		}
		isdListInt = append(isdListInt, idInt)
	}
	res, err := c.acqTransmitProtocolService.BatchDelete(context, isdListInt)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (c TransmitProtocolController) QueryById(context *gin.Context) {
	id := context.Query("id")
	idInt, _ := strconv.Atoi(id)
	res, err := c.acqTransmitProtocolService.QueryById(context, idInt)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)

}

func (c TransmitProtocolController) List(context *gin.Context) {
	res, err := c.acqTransmitProtocolService.List(context)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (c TransmitProtocolController) Page(context *gin.Context) {
	var dto acq.AcqPointPageQueryDTO
	if err := context.ShouldBindQuery(&dto); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.acqTransmitProtocolService.Page(context, dto)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}
