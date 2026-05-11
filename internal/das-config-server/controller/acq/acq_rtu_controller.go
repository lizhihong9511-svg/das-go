package acq

import (
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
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
func (c AcqRtuController) ListExcept12(context *gin.Context) {
	keyword := context.Query("keyword")
	res, err := c.acqRtuService.ListExcept12(context, keyword)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}
