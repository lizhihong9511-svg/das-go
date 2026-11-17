package controller

import (
	"net/http"

	"git.utapp.cn/das-go/internal/das-config-server/mqtthandler"
	"github.com/gin-gonic/gin"
)

// InstallHealthRouter 注册健康检查路由
//
// 健康检查端点不返回业务统一响应体（statusCode/message/data/success），
// 而是直接返回健康状态 JSON，便于 K8s 探针或监控采集端直接解析。
func InstallHealthRouter(router *gin.Engine) {
	g := router.Group("/health")
	g.GET("/mqtt", healthController.MQTT)
}

// HealthController 健康检查控制器
type HealthController struct{}

// healthController 健康检查控制器单例
var healthController = &HealthController{}

// MQTT MQTT 连接健康检查
//
// HTTP 状态码语义：
//   - 200：MQTT 连接正常
//   - 503：MQTT 连接断开或正在重连（degraded）
//
// 注意：适合作为 readiness 探针；不建议直接用作 liveness 探针，
// 因为 broker 故障时重启进程并不能解决问题，反而会中断正在执行的业务。
func (h *HealthController) MQTT(c *gin.Context) {
	health := mqtthandler.GetMQTTHealth()
	status := http.StatusOK
	if !health.Connected {
		status = http.StatusServiceUnavailable
	}
	c.JSON(status, health)
}
