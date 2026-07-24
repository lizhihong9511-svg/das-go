package acq

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type AcqSysTableController struct {
	acqSysTableService srv_interface.AcqSysTableService
}

func newAcqSysTableController(srv srv_interface.AcqSysTableService) *AcqSysTableController {
	return &AcqSysTableController{
		acqSysTableService: srv,
	}
}

func InstallAcqSysTableRouter(router *gin.Engine) {
	g := router.Group("/acq/sysTable")
	acqSysTableCtrl := newAcqSysTableController(service.NewService().AcqService().AcqSysTableService())
	g.POST("/publish", acqSysTableCtrl.Publish)
	g.GET("/page", acqSysTableCtrl.Page)
	g.POST("/assignRelease", acqSysTableCtrl.AssignRelease)
	g2 := router.Group("/acq/common")
	g2.GET("/id", acqSysTableCtrl.NextId)
}

// Publish godoc
// @Summary 发布
// @Description 发布
// @Tags acq
// @Accept json
// @Produce json
// @Success 200 {object}
// @Router /acq/sysTable/publish [post]
func (ctrl AcqSysTableController) Publish(context *gin.Context) {
	//res, err := ctrl.acqSysTableService.Publish(context)
	//if err != nil {
	//	response.WriteYfkResponse(context, err, nil)
	//	return
	//}
	//禁止全局发布
	response.WriteYfkResponse(context, nil, true)
}

// Page godoc
// @Summary 分页查询
// @Description 分页查询
// @Tags acq
// @Accept json
// @Produce json
// @Success 200 {object}
// @Router /acq/sysTable/page [get]
func (ctrl AcqSysTableController) Page(context *gin.Context) {
	var pageDTO acq.AcqCchPageDTO
	if err := context.ShouldBind(&pageDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, total, err := ctrl.acqSysTableService.Page(context, pageDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res, response.WithYfkResponsePage(int(*pageDTO.Rows), int(total)))
}

// AssignRelease godoc
// @Summary 分配发布
// @Description 分配发布
// @Tags acq
// @Accept json
// @Produce json
// @Success 200 {object}
// @Router /acq/sysTable/assignRelease [post]
func (ctrl AcqSysTableController) AssignRelease(context *gin.Context) {
	var assignReleaseDTO acq.UpdateSysTableDTO
	if err := context.ShouldBindBodyWithJSON(&assignReleaseDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqSysTableService.AssignRelease(context, assignReleaseDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// NextId godoc
// @Summary 获取下一个ID
// @Description 获取下一个ID
// @Tags acq
// @Accept json
// @Produce json
// @Success 200 {object}
// @Router /acq/common/id [get]
func (ctrl AcqSysTableController) NextId(context *gin.Context) {
	res := utils.GenerateRandomID()
	response.WriteYfkResponse(context, nil, res)
}
