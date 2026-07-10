package controller

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/black_strat"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

func InstallBlackStartRouter(router *gin.Engine) {
	g := router.Group("/black/start")
	blackStartCtrl := newBlackStartController(service.NewService().BlackStartService())
	g.GET("/queryBigPowerAndPv", blackStartCtrl.QueryBigPowerAndPv)
	g.GET("/queryInitial", blackStartCtrl.QueryInitial)
	g.POST("/queryHistory", blackStartCtrl.QueryHistory)
	g.POST("/offlineProcess", blackStartCtrl.OfflineProcess)
	g.GET("/onlineProcess", blackStartCtrl.OnlineProcess)
	g.GET("/queryHistoryPage", blackStartCtrl.QueryHistoryPage)
}

type BlackStartController struct {
	blackStartService srv_interface.BlackStartService
}

func newBlackStartController(srv srv_interface.BlackStartService) *BlackStartController {
	return &BlackStartController{blackStartService: srv}
}
func (c BlackStartController) QueryInitial(context *gin.Context) {
	microgridMrid := context.Query("microgridMrid")
	res, err := c.blackStartService.QueryInitial(context, microgridMrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}
func (c BlackStartController) QueryBigPowerAndPv(context *gin.Context) {
	microgridMrid := context.Query("microgridMrid")
	res, err := c.blackStartService.QueryBigPowerAndPv(context, microgridMrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (c BlackStartController) OfflineProcess(context *gin.Context) {
	var s struct {
		SwitchList []string `json:"switchList"`
	}
	if err := context.ShouldBindBodyWithJSON(&s); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	switchList := s.SwitchList
	c.blackStartService.OfflineProcess(context, switchList)
	response.WriteYfkResponse(context, nil, nil)
}

func (c BlackStartController) OnlineProcess(context *gin.Context) {
	switchList := context.Query("switchList")
	c.blackStartService.OnlineProcess(context, switchList)
	response.WriteYfkResponse(context, nil, nil)
}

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
