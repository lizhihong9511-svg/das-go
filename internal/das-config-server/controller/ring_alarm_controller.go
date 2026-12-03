package controller

import (
	"strings"

	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"

	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
)

type RingAlarmController struct {
	ringAlarmService srv_interface.RingAlarmService
}

func newRingAlarmController(srv srv_interface.RingAlarmService) *RingAlarmController {
	return &RingAlarmController{
		ringAlarmService: srv,
	}
}

func InstallRingAlarmRouter(router *gin.Engine) {
	g := router.Group("/alarm/ringAlarm")
	ringAlarmCtrl := newRingAlarmController(service.NewService().RingAlarmService())

	// 分页查询合环告警
	g.POST("/page", ringAlarmCtrl.Page)
}

// Page 根据条件分页查询合环告警
// @Summary 根据条件分页查询合环告警
// @Description 根据子区域、厂站、馈线、关键字、时间范围等条件分页查询合环告警信息
// @Tags 合环告警
// @Accept json
// @Produce json
// @Param queryRingAlarmDTO body api.QueryRingAlarmDTO true "合环告警查询参数"
// @Success 200 {object} response.YfkResponse{data=[]t_ring_alarm.TRingAlarm} "成功"
// @Failure 400 {object} response.YfkResponse "请求参数错误"
// @Failure 500 {object} response.YfkResponse "服务器内部错误"
// @Router /alarm/ring/page [post]
// 对应Java方法: @PostMapping("/page") public ResultData<Page<RingAlarm>> page(@RequestBody QueryRingAlarmDTO queryRingAlarmDTO)
func (ctrl RingAlarmController) Page(c *gin.Context) {
	var req api.QueryRingAlarmDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}

	// 处理关键字，添加模糊搜索的 % 符号
	keyword := req.Keyword
	if keyword != "" && strings.TrimSpace(keyword) != "" {
		keyword = "%" + keyword + "%"
	} else {
		keyword = ""
	}

	page, rows := int64(1), int64(10)
	if req.PageNo != nil {
		page = *req.PageNo
	}
	if req.PageSize != nil {
		rows = *req.PageSize
	}

	// 调用service进行分页查询
	res, total, err := ctrl.ringAlarmService.Page(
		c,
		req.SubregionMrid,
		req.StationMrid,
		req.FeederMrid,
		keyword,
		req.StartTime,
		req.EndTime,
		page,
		rows,
	)
	if err != nil {
		response.WriteDasResponse(c, err, nil)
		return
	}

	response.WriteDasResponse(c, nil, response.WrapDasResponsePage2(res, int(page), int(rows), int(total)))
}
