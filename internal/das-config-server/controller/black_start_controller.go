package controller

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/black_strat"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/constant"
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
	g.GET("/queryHistoryPage", blackStartCtrl.QueryHistoryPage)
	g.GET("/queryProcessNow", blackStartCtrl.QueryProcessNow)
	g.GET("/queryProcessPage", blackStartCtrl.QueryProcessPage)
	g.GET("/queryHistoryByProcess", blackStartCtrl.queryHistoryByProcess)
	g.GET("/downProcess", blackStartCtrl.DownProcess)
	//手动开启黑启动流程避免出现通讯异常
	g.GET("/startBlackStart", blackStartCtrl.StartBlackStart)
	//手动开启并网流程
	g.GET("/startGridConnection", blackStartCtrl.StartGridConnection)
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

	// 防御：分页参数 Page / Rows 为 *int64 指针，客户端不传时会得到 nil，
	//      直接解引用会 panic。默认 page=1, rows=20。
	page := int64(1)
	if blackHistoryDTO.Page != nil && *blackHistoryDTO.Page > 0 {
		page = *blackHistoryDTO.Page
	}
	rows := int64(20)
	if blackHistoryDTO.Rows != nil && *blackHistoryDTO.Rows > 0 {
		rows = *blackHistoryDTO.Rows
	}

	res, total, err := c.blackStartService.QueryHistoryPage(context, blackHistoryDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	// 计算总页数：(total + rows - 1) / rows 向上取整，避免 total=0 时出现 -0 页 / 0 页
	pages := int64(0)
	if rows > 0 {
		pages = (total + rows - 1) / rows
	}
	pageVO := common.PageVO{
		Total:   total,
		Records: res,
		Current: page,
		Size:    rows,
		Pages:   pages,
	}
	response.WriteYfkResponse(context, nil, pageVO, response.WithYfkResponsePage(int(rows), int(total)))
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
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}

	// 防御(#13)：Page / Rows 为 *int64 指针,缺参时为 nil,直接解引用会 panic(HTTP 500);
	// 与 QueryHistoryPage 同样处理:默认 page=1, rows=20,并避免 Rows=0 时除零。
	page := int64(1)
	if blackHistoryDTO.Page != nil && *blackHistoryDTO.Page > 0 {
		page = *blackHistoryDTO.Page
	}
	rows := int64(20)
	if blackHistoryDTO.Rows != nil && *blackHistoryDTO.Rows > 0 {
		rows = *blackHistoryDTO.Rows
	}

	// 计算总页数：(total + rows - 1) / rows 向上取整
	pages := int64(0)
	if rows > 0 {
		pages = (total + rows - 1) / rows
	}

	var pageVO common.PageVO
	pageVO.Total = total
	pageVO.Records = res
	pageVO.Current = page
	pageVO.Size = rows
	pageVO.Pages = pages
	response.WriteYfkResponse(context, nil, pageVO, response.WithYfkResponsePage(int(rows), int(total)))
}

func (c BlackStartController) queryHistoryByProcess(context *gin.Context) {
	// BUG 修复：路由是 GET，请求参数全部走 query string，DTO 字段带 `form:"..."` tag，
	// 必须用 ShouldBindQuery；之前误用 ShouldBindBodyWithJSON 读空 body，直接返回 EOF 错误。
	// BUG 二次确认：日志 "EOF&errors.errorString{s:"EOF"}" 即此根因。
	var blackHistoryDTO black_strat.BlackHistoryDTO
	if err := context.ShouldBindQuery(&blackHistoryDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.blackStartService.QueryByProcess(context, blackHistoryDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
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

// StartBlackStart 手动触发黑启动流程。
// 流程本身耗时较长（分钟级），接口只做"受理 + 立即返回"，实际执行在后台进行。
func (c BlackStartController) StartBlackStart(context *gin.Context) {
	microgridMrid := context.Query("microgridMrid")
	err := c.blackStartService.StartBlackStart(context.Request.Context(), microgridMrid)
	if err != nil {
		response.WriteYfkResponse(context, err, false)
		return
	}
	response.WriteYfkResponse(context, nil, &black_strat.AsyncProcessResultVO{
		MicrogridMrid: microgridMrid,
		ProcessType:   constant.TaskTypeOffGrid,
		Accepted:      true,
		Message:       "黑启动流程已受理，正在后台执行",
	})
}

// StartGridConnection 手动触发并网流程。
// 流程本身耗时较长（分钟级），接口只做"受理 + 立即返回"，实际执行在后台进行。
func (c BlackStartController) StartGridConnection(context *gin.Context) {
	microgridMrid := context.Query("microgridMrid")
	err := c.blackStartService.StartGridConnection(context.Request.Context(), microgridMrid)
	if err != nil {
		response.WriteYfkResponse(context, err, false)
		return
	}
	response.WriteYfkResponse(context, nil, &black_strat.AsyncProcessResultVO{
		MicrogridMrid: microgridMrid,
		ProcessType:   constant.TaskTypeOnGrid,
		Accepted:      true,
		Message:       "并网流程已受理，正在后台执行",
	})
}
