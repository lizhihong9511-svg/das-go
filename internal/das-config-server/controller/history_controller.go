package controller

import (
	"context"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/api/history"
	thistoryoperate "git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_history_operate"
	"git.utapp.cn/das-go/internal/das-config-server/mqtthandler"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/core"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
)

// InstallHistoryOperationRouter 注册操作记录历史数据路由
func InstallHistoryOperationRouter(router *gin.Engine) {
	g := router.Group("/history/operation")
	historyOperationCtrl := newHistoryOperationController(service.NewService().HistoryOperateService())
	g.POST("/getByCondition", historyOperationCtrl.getByCondition)
	g.GET("/getHisOperateData", historyOperationCtrl.getHisOperateData)

	g.POST("/test-mqtt", historyOperationCtrl.testMQTT)
}

// HistoryOperationController 操作记录历史数据控制器
type HistoryOperationController struct {
	historyOperateService srv_interface.HistoryOperateService
}

// newHistoryOperationController 创建控制器实例
func newHistoryOperationController(srv srv_interface.HistoryOperateService) *HistoryOperationController {
	return &HistoryOperationController{historyOperateService: srv}
}

// getByCondition godoc
// @Summary      根据条件查询操作记录
// @Description  根据设备 ID 和任务 UUID 等条件查询操作记录历史
// @Tags         操作记录管理
// @Accept       json
// @Produce      json
// @Param        request body history.OperationReqDTO true "查询条件"
// @Success      200 {object} core.Response{data=[]thistoryoperate.THistoryOperate} "查询成功"
// @Router       /history/operation/getByCondition [post]
func (ctrl *HistoryOperationController) getByCondition(c *gin.Context) {
	var req history.OperationReqDTO
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		response.WriteCoreResponse(c, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}

	list, err := ctrl.historyOperateService.GetByCondition(c, &req)
	if err != nil {
		response.WriteCoreResponse(c, err, nil)
		return
	}

	response.WriteCoreResponse(c, nil, list)
}

func (ctrl *HistoryOperationController) testMQTT(c *gin.Context) {
	log.Info("=== 🧪 收到 MQTT 测试请求 ===")

	// 准备测试数据（简化版，只填必要字段）
	testOperates := []*thistoryoperate.THistoryOperate{
		{
			Mrid:     "api_test_001",
			Name:     "API 测试 - 遥控操作",
			Type:     1, // 操作类型：选控预置
			TypeText: "遥控",
			Result:   1, // 结果：成功
			Time:     time.Now().Unix(),
		},
	}

	testSOE := []*thistoryoperate.THistoryOperate{
		{
			Mrid:     "api_test_soe_001",
			Name:     "API 测试 - SOE 告警",
			Type:     6, // 操作类型：人工置数/SOE
			TypeText: "SOE",
			Result:   1, // 结果：成功
			Time:     time.Now().Unix(),
		},
	}

	// 创建发送器
	sender := &mqtthandler.HistoryMQTTSender{}
	ctx := context.Background()

	// 发送操作记录
	log.Info("准备发送操作记录测试消息...")
	err1 := sender.SendHistoryOperate(ctx, testOperates)

	// 发送 SOE 告警
	log.Info(" 准备发送 SOE 告警测试消息...")
	err2 := sender.SendSoeAlarm(ctx, testSOE)

	// 构建响应数据
	response := map[string]interface{}{
		"status":  "completed",
		"message": "测试完成，请检查日志和 MQTTX",
		"topics": map[string]string{
			"operate": "/UIOT/HB/T40/RECORD",
			"soe":     "/UIOT/HB/DEVICE/SOE",
		},
	}

	// 检查结果
	if err1 != nil && err2 != nil {
		// 两条都失败
		log.Errorf(" MQTT 测试完全失败：operate=%v, soe=%v", err1, err2)
		response["success"] = false
		response["error"] = "两条消息都发送失败"
		response["details"] = map[string]string{
			"operate_error": err1.Error(),
			"soe_error":     err2.Error(),
		}

		core.WriteResponse(c, errors.Wrapf(err1, "MQTT 测试失败"), response)
		return
	}

	// 至少有一条成功
	response["success"] = true

	if err1 == nil && err2 == nil {
		// 两条都成功
		log.Info(" MQTT 测试成功：两条消息都发送成功")
		response["message"] = "测试成功！请在 MQTTX 中查看消息"
		response["details"] = map[string]string{
			"operate_status": "✓ 发送成功",
			"soe_status":     "✓ 发送成功",
		}
	} else if err1 == nil {
		// 只有操作记录成功
		log.Warnf("⚠ MQTT 测试部分成功：操作记录✓，SOE✗ (%v)", err2)
		response["message"] = "操作记录发送成功，SOE 发送失败"
		response["details"] = map[string]string{
			"operate_status": "✓ 发送成功",
			"soe_status":     "✗ 发送失败：" + err2.Error(),
		}
	} else {
		// 只有 SOE 成功
		log.Warnf("⚠MQTT 测试部分成功：操作记录✗ (%v)，SOE✓", err1)
		response["message"] = "操作记录发送失败，SOE 发送成功"
		response["details"] = map[string]string{
			"operate_status": "✗ 发送失败：" + err1.Error(),
			"soe_status":     "✓ 发送成功",
		}
	}

	log.Info("=== MQTT 测试完成 ===")
	core.WriteResponse(c, nil, response)
}

// getHisOperateData godoc
// @Summary      获取历史操作数据
// @Description  根据条件获取历史操作数据
// @Tags         操作记录管理
// @Accept       json
// @Produce      json
// @Param        request query history.OperationHistoryDTO true "查询条件"
// @Success      200 {object} core.Response{data=[]thistoryoperate.THistoryOperate} "查询成功"
// @Router       /history/operation/getHisOperateData [Get]
func (ctrl *HistoryOperationController) getHisOperateData(c *gin.Context) {
	var resDTO history.OperationHistoryDTO
	if err := c.ShouldBindQuery(&resDTO); err != nil {
		response.WriteCoreResponse(c, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	list, err := ctrl.historyOperateService.GetHisOperateData(c, resDTO)
	if err != nil {
		response.WriteCoreResponse(c, err, nil)
		return
	}

	response.WriteCoreResponse(c, nil, list)
}
