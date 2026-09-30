package controller

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/black_strat"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
)

func InstallBlackStartRouter(router *gin.Engine) {
	g := router.Group("/black/start")
	blackStartSvc, err := service.NewService().BlackStartService()
	if err != nil {
		// 关键依赖（Redis/ControlService 等）初始化失败时拒绝启动路由，
		// 避免后续运行中第一次进入流程就出现 nil 解引用 panic。
		log.Panicf("黑启动服务初始化失败: %v", err)
	}
	blackStartCtrl := newBlackStartController(blackStartSvc)
	g.GET("/queryBigPowerAndPv", blackStartCtrl.QueryBigPowerAndPv)
	g.GET("/queryInitial", blackStartCtrl.QueryInitial)
	g.POST("/queryHistory", blackStartCtrl.QueryHistory)
	g.POST("/offlineProcess", blackStartCtrl.OfflineProcess)
	g.GET("/onlineProcess", blackStartCtrl.OnlineProcess)
	g.GET("/queryHistoryPage", blackStartCtrl.QueryHistoryPage)
	g.GET("/queryProcessNow", blackStartCtrl.QueryProcessNow)
	g.GET("/queryProcessPage", blackStartCtrl.QueryProcessPage)
	g.GET("/queryHistoryByProcess", blackStartCtrl.queryHistoryByProcess)
	g.GET("/downProcess", blackStartCtrl.DownProcess)
}

type BlackStartController struct {
	blackStartService srv_interface.BlackStartService
}

func newBlackStartController(srv srv_interface.BlackStartService) *BlackStartController {
	return &BlackStartController{blackStartService: srv}
}

// QueryInitial godoc
// @Summary      初始化监视界面接口
// @Description  初始化监视界面接口
// @Tags         黑启动监视
// @Accept       json
// @Produce      json
// @Param        microgridMrid query string true "微电网ID"
// @Success      200 {object} "新增成功"
// @Router       /black/start/queryInitial [get]
func (c BlackStartController) QueryInitial(context *gin.Context) {
	microgridMrid := context.Query("microgridMrid")
	res, err := c.blackStartService.QueryInitial(context, microgridMrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// QueryBigPowerAndPv godoc
// @Summary      获取微电网的大负荷与分布式光伏信息
// @Description  获取微电网的大负荷与分布式光伏信息
// @Tags         黑启动监视
// @Accept       json
// @Produce      json
// @Param        microgridMrid query string true "微电网ID"
// @Success      200 {object} "新增成功"
// @Router       /black/start/queryBigPowerAndPv [get]
func (c BlackStartController) QueryBigPowerAndPv(context *gin.Context) {
	microgridMrid := context.Query("microgridMrid")
	ctx := context.Request.Context()
	res, err := c.blackStartService.QueryBigPowerAndPv(ctx, microgridMrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// QueryHistory godoc
// @Summary      获取微电网黑启动历史信息
// @Description  获取微电网黑启动历史信息
// @Tags         黑启动监视
// @Accept       json
// @Produce      json
// @Param        blackHistoryDTO body black_strat.BlackHistoryDTO true "黑启动历史DTO"
// @Success      200 {object} "新增成功"
// @Router       /black/start/queryHistory [post]
func (c BlackStartController) QueryHistory(context *gin.Context) {
	var blackHistoryDTO black_strat.BlackHistoryDTO
	if err := context.ShouldBindBodyWithJSON(&blackHistoryDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.blackStartService.QueryHistory(context, blackHistoryDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// QueryHistoryPage godoc
// @Summary      获取微电网黑启动历史信息分页
// @Description  获取微电网黑启动历史信息分页
// @Tags         黑启动监视
// @Accept       json
// @Produce      json
// @Param        blackHistoryDTO body black_strat.BlackHistoryDTO true "黑启动历史DTO"
// @Success      200 {object} "新增成功"
// @Router       /black/start/queryHistoryPage [post]
func (c BlackStartController) QueryHistoryPage(context *gin.Context) {
	var blackHistoryDTO black_strat.BlackHistoryDTO
	if err := context.ShouldBindQuery(&blackHistoryDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, total, err := c.blackStartService.QueryHistoryPage(context, blackHistoryDTO)
	var pageVO common.PageVO
	pageVO.Total = total
	pageVO.Records = res
	pageVO.Current = *blackHistoryDTO.Page
	pageVO.Size = *blackHistoryDTO.Rows
	pageVO.Pages = int64(int(total) / int(*blackHistoryDTO.Rows))
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, pageVO, response.WithYfkResponsePage(int(*blackHistoryDTO.Rows), int(total)))
}

// 方便测试手动触发接口，具体实现不是http请求
func (c BlackStartController) OfflineProcess(context *gin.Context) {
	var s struct {
		SwitchList string `json:"switchList"`
	}
	if err := context.ShouldBindBodyWithJSON(&s); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	switchList := s.SwitchList
	ctx := context.Request.Context()
	c.blackStartService.OfflineProcess(ctx, switchList)
	response.WriteYfkResponse(context, nil, nil)
}

// 方便测试手动触发接口，具体实现不是http请求
func (c BlackStartController) OnlineProcess(context *gin.Context) {
	switchList := context.Query("switchList")
	c.blackStartService.OnlineProcess(context, switchList)
	response.WriteYfkResponse(context, nil, nil)
}

func (c BlackStartController) QueryProcessNow(context *gin.Context) {
	microgridMrid := context.Query("microgridMrid")
	res, err := c.blackStartService.QueryProcessNow(context, microgridMrid)
	if err != nil {
		response.WriteYfkResponse(context, err, res)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (c BlackStartController) QueryProcessPage(context *gin.Context) {
	var blackHistoryDTO black_strat.BlackHistoryDTO
	if err := context.ShouldBindQuery(&blackHistoryDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, total, err := c.blackStartService.QueryProcessPage(context, blackHistoryDTO)
	var pageVO common.PageVO
	pageVO.Total = total
	pageVO.Records = res
	pageVO.Current = *blackHistoryDTO.Page
	pageVO.Size = *blackHistoryDTO.Rows
	pageVO.Pages = int64(int(total) / int(*blackHistoryDTO.Rows))
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, pageVO, response.WithYfkResponsePage(int(*blackHistoryDTO.Rows), int(total)))
}

func (c BlackStartController) queryHistoryByProcess(context *gin.Context) {

}

func (c BlackStartController) DownProcess(context *gin.Context) {
	mrid := context.Query("mrid")
	res, err := c.blackStartService.DownProcess(context, mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, res)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}
