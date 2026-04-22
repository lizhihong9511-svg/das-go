package controller

import (
	"encoding/json"
	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/service"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store/mqttclient"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
	"time"
)

// RunSchemeController 线路运行方案控制器
type RunSchemeController struct {
	runSchemeService service.RunSchemeService
}

// InstallRunSchemeRouter 注册线路运行方案路由
func InstallRunSchemeRouter(router *gin.Engine) {
	ctrl := newRunSchemeController(service.NewService().RunSchemeService())

	// 临时放到此处
	router.POST("/pw-operation/yx/manualSetYx", ctrl.manualSetYx)
	g := router.Group("/runScheme")
	g.GET("/getRunScheme", ctrl.GetRunScheme)
}

// newRunSchemeController 创建控制器
func newRunSchemeController(svc service.RunSchemeService) *RunSchemeController {
	return &RunSchemeController{runSchemeService: svc}
}

// GetRunScheme godoc
// @Summary     获取线路运行方案
// @Description 根据图形ID获取线路运行方案
// @Tags        线路运行方案
// @Accept      json
// @Produce     json
// @Param       graphId query string true "图形ID"
// @Success     200 {object} response.ApiResult "查询成功"
// @Router      /runScheme/getRunScheme [get]
func (c *RunSchemeController) GetRunScheme(ctx *gin.Context) {
	graphId := ctx.Query("graphId")
	if graphId == "" {
		response.FailWithMessage(ctx, 400, "图形ID不能为空")
		return
	}

	// 从请求头获取 token
	token := ctx.GetHeader("Authorization")

	result, err := c.runSchemeService.GetRunScheme(ctx, token, graphId)
	if err != nil {
		response.Fail(ctx, err)
		return
	}

	response.OkWithData(ctx, result)
}

func (c *RunSchemeController) manualSetYx(ctx *gin.Context) {
	var req = struct {
		PointId string `json:"pointId"`
		Value   int    `json:"value"`
	}{}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(ctx, 400, "参数错误")
		return
	}
	var msg = api.YxChangeMessage{Code: "YXCHG", Time: time.Now().Unix(), Data: []api.YxChangeItem{{Mrid: req.PointId, Quality: 1, Value: req.Value}}}
	data, _ := json.Marshal(msg)
	if mqttclient.Cli != nil {
		mqttclient.Cli.Publish("ZNYFK_ACQ_YX/1", 0, false, data)
		response.OkWithData(ctx, nil)
		return
	}
	response.Fail(ctx, errors.WithCode(code.ErrBusinessCode, "服务加载中，请稍后重试"))
	return
}
