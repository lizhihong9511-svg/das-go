package scada

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type calculationController struct {
	//注入服务
	calculationService srv_interface.CalculationService
}

func newCalculationController(srv srv_interface.CalculationService) *calculationController {
	return &calculationController{
		calculationService: srv,
	}
}

func InstallScadaCalculationRouter(router *gin.Engine) {
	g := router.Group("/config/calculation")
	scadaCalculationCtrl := newCalculationController(service.NewService().CalculationService())
	g.GET("selectDigitalPage", scadaCalculationCtrl.SelectDigitalPage)
}

func (ctrl calculationController) SelectDigitalPage(context *gin.Context) {
	var selectDigitalPageDTO scada_api.CalculationPageDTO
	if err := context.ShouldBindQuery(&selectDigitalPageDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, total, err := ctrl.calculationService.SelectDigitalPage(context, selectDigitalPageDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res, response.WithYfkResponsePage(int(*selectDigitalPageDTO.Rows), total))
}
