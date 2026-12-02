package controller

import (
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_intelligent_alarm_rule"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
)

/**
 * 智能告警规则
 */
type IntelligentAlarmRuleController struct {
	intelligentAlarmRuleService srv_interface.IntelligentAlarmRuleService
}

func newIntelligentAlarmRuleController(srv srv_interface.IntelligentAlarmRuleService) *IntelligentAlarmRuleController {
	return &IntelligentAlarmRuleController{
		intelligentAlarmRuleService: srv,
	}
}

// InstallIntelligentAlarmRuleRouter 安装智能告警规则路由
func InstallIntelligentAlarmRuleRouter(router *gin.Engine) {
	g := router.Group("/intelligentAlarmRule")
	intelligentAlarmRuleCtrl := newIntelligentAlarmRuleController(service.NewService().IntelligentAlarmRuleService())

	// 规则列表（分页查询）
	g.POST("/listRule", intelligentAlarmRuleCtrl.ListRule)
	// 新增或更新规则
	g.POST("/saveOrUpdate", intelligentAlarmRuleCtrl.SaveOrUpdate)
	// 删除规则
	g.POST("/delete", intelligentAlarmRuleCtrl.Delete)
	// 启用/禁用规则
	g.POST("/enabled", intelligentAlarmRuleCtrl.Enabled)
}

// ListRule 规则列表（分页查询）
// @Summary 规则列表
// @Description 分页查询智能告警规则列表
// @Tags 智能告警规则
// @Accept json
// @Produce json
// @Param query body api.IntelligentAlarmRuleQuery true "查询参数"
// @Success 200 {object} response.YfkResponse{data=[]t_intelligent_alarm_rule.TIntelligentAlarmRule} "成功"
// @Failure 400 {object} response.YfkResponse "请求参数错误"
// @Failure 500 {object} response.YfkResponse "服务器内部错误"
// @Router /intelligentAlarmRule/listRule [post]
func (ctrl *IntelligentAlarmRuleController) ListRule(c *gin.Context) {
	var req api.IntelligentAlarmRuleQuery
	if err := c.ShouldBindJSON(&req); err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}

	page, rows := int64(1), int64(10)
	if req.PageNo != nil && *req.PageNo > 0 {
		page = *req.PageNo
	}
	if req.PageSize != nil && *req.PageSize > 0 {
		rows = *req.PageSize
	}
	res, total, err := ctrl.intelligentAlarmRuleService.PageRule(c, page, rows)
	if err != nil {
		response.WriteDasResponse(c, err, nil)
		return
	}

	response.WriteDasResponse(c, nil, response.WrapDasResponsePage2(res, int(page), int(rows), int(total)))
}

// SaveOrUpdate 新增或更新规则
// @Summary 新增规则
// @Description 新增或更新智能告警规则，保证一个设备类型只有一个关联点告警类型的规则
// @Tags 智能告警规则
// @Accept json
// @Produce json
// @Param entity body t_intelligent_alarm_rule.TIntelligentAlarmRule true "规则实体"
// @Success 200 {object} response.YfkResponse{data=bool} "成功"
// @Failure 400 {object} response.YfkResponse "请求参数错误"
// @Failure 500 {object} response.YfkResponse "服务器内部错误"
// @Router /intelligentAlarmRule/saveOrUpdate [post]
func (ctrl *IntelligentAlarmRuleController) SaveOrUpdate(c *gin.Context) {
	var rule t_intelligent_alarm_rule.TIntelligentAlarmRule
	if err := c.ShouldBindJSON(&rule); err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}

	// 调用service保存或更新规则
	if err := ctrl.intelligentAlarmRuleService.SaveOrUpdateRule(c, &rule); err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, true)
}

// Delete 删除规则
// @Summary 删除规则
// @Description 批量删除智能告警规则
// @Tags 智能告警规则
// @Accept json
// @Produce json
// @Param ids body []string true "规则ID列表"
// @Success 200 {object} response.YfkResponse{data=bool} "成功"
// @Failure 400 {object} response.YfkResponse "请求参数错误"
// @Failure 500 {object} response.YfkResponse "服务器内部错误"
// @Router /intelligentAlarmRule/delete [post]
func (ctrl *IntelligentAlarmRuleController) Delete(c *gin.Context) {
	var ids []string
	if err := c.ShouldBindJSON(&ids); err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}

	// 调用service批量删除规则
	if err := ctrl.intelligentAlarmRuleService.BatchDelete(c, ids); err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, true)
}

// Enabled 启用/禁用规则
// @Summary 是否启用
// @Description 启用或禁用智能告警规则
// @Tags 智能告警规则
// @Accept json
// @Produce json
// @Param enableRuleDTO body api.EnableRuleDTO true "启用规则参数"
// @Success 200 {object} response.YfkResponse{data=bool} "成功"
// @Failure 400 {object} response.YfkResponse "请求参数错误"
// @Failure 500 {object} response.YfkResponse "服务器内部错误"
// @Router /intelligentAlarmRule/enabled [post]
func (ctrl *IntelligentAlarmRuleController) Enabled(c *gin.Context) {
	var dto api.EnableRuleDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}

	// 调用service启用/禁用规则
	if err := ctrl.intelligentAlarmRuleService.Enabled(c, &dto); err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, true)
}
