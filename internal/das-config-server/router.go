// @File router.go
// @Description 用于管理路由和中间件
// @Author  wuhanqin
// @Create  2023/2/9 16:58

package das_config_server

import (
	_ "git.utapp.cn/das-go/api-doc/swagger/das-config-server"
	"git.utapp.cn/das-go/internal/das-config-server/controller"
	"git.utapp.cn/das-go/internal/das-config-server/controller/acq"
	"git.utapp.cn/das-go/internal/das-config-server/controller/baseType"
	"git.utapp.cn/das-go/internal/das-config-server/controller/common_config"
	"git.utapp.cn/das-go/internal/das-config-server/controller/control"
	"git.utapp.cn/das-go/internal/das-config-server/controller/dataquery"
	"git.utapp.cn/das-go/internal/das-config-server/controller/scada"
	"git.utapp.cn/das-go/internal/pkg/auth"
	"git.utapp.cn/das-go/internal/pkg/i18n"
	"git.utapp.cn/das-go/internal/pkg/locale"
	"git.utapp.cn/das-go/internal/pkg/response"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/middleware"
	"github.com/SkyAPM/go2sky"
	v3 "github.com/SkyAPM/go2sky-plugins/gin/v3"
	"github.com/gin-gonic/gin"
)

// initRouter 初始化路由和中间件
func initRouter(g *gin.Engine, translations ...*i18n.Foundation) {
	installMiddleware(g)
	if len(translations) > 0 {
		translations[0].Bind(g)
	}
	var textTranslations *i18n.Foundation
	if len(translations) > 0 {
		textTranslations = translations[0]
	}
	controller.InstallTextTranslationRouter(g, textTranslations)
	installController(g)
	// 健康检查（MQTT 连接状态），独立于业务路由，便于探针/监控直接采集
	controller.InstallHealthRouter(g)
	//配置相关
	controller.InstallEquipmentRouter(g)
	controller.InstallStationRouter(g)
	controller.InstallRegionRouter(g)
	controller.InstallSubregionRouter(g)
	controller.InstallFeederRouter(g)
	controller.InstallBaseTagRouter(g)
	controller.InstallRadioAreaRouter(g)
	controller.InstallElectricityUserRouter(g)
	controller.InstallPowerAreaRouter(g)
	controller.InstallGraphConfigRouter(g)
	controller.InstallMicrogridConfigRouter(g)
	controller.InstallFeederInstallPlanRouter(g)
	controller.InstallBlackStartRouter(g)
	scada.InstallScadaYcTypeRouter(g)
	scada.InstallScadaYxTypeRouter(g)
	scada.InstallScadaYkTypeRouter(g)
	scada.InstallScadaYcGlossaryRouter(g)
	scada.InstallScadaYxRouter(g)
	scada.InstallScadaYxAlarmRouter(g)
	scada.InstallScadaYcRouter(g)
	scada.InstallScadaYcAlarmRouter(g)
	scada.InstallScadaYkRouter(g)
	scada.InstallScadaSetRouter(g)
	scada.InstallScadaDdRouter(g)
	scada.InstallScadaCalculationRouter(g)
	scada.InstallCalculationYxAlarmRouter(g)
	scada.InstallCalculationYcAlarmRouter(g)
	baseType.InstallSubregionTypeRouter(g)
	baseType.InstallStationTypeRouter(g)
	baseType.InstallFeederTypeRouter(g)
	baseType.InstallRadioAreaTypeRouter(g)
	baseType.InstallElectricityUserTypeRouter(g)
	baseType.InstallPowerAreaTypeRouter(g)
	baseType.InstallEquipmentClassRouter(g)
	baseType.InstallEquipmentTypeRouter(g)
	baseType.InstallEquipmentSmallTypeRouter(g)
	common_config.InstallAlarmLevelConfigRouter(g)
	common_config.InstallAlarmCategoryConfigRouter(g)
	common_config.InstallSysSettingConfigRouter(g)
	common_config.InstallMapInfoRouter(g)
	common_config.InstallRoleSubregionRouter(g)
	common_config.InstallAlarmTypeConfigRouter(g)
	common_config.InstallMridTypeRouter(g)
	common_config.InstallSysTableConfigRouter(g)
	common_config.InstallVoltageBaseRouter(g)
	common_config.InstallBuiltInRouter(g)
	controller.InstallBasicAlarmRouter(g)
	controller.InstallFrequentAlarmRouter(g)
	controller.InstallHistoryAlarmRouter(g)
	controller.InstallRingAlarmRouter(g)
	controller.InstallIntelligentAlarmRuleRouter(g)
	controller.InstallStatisticAlarmRouter(g)
	controller.InstallEquipmentImportRouter(g)
	controller.InstallQueryEquipmentRouter(g)
	controller.InstallIotLedgerRouter(g)
	// 通用查询服务路由
	dataquery.InstallRealtimeDataQueryRouter(g)
	dataquery.InstallStatisticsRouter(g)
	dataquery.InstallConventionLoadRouter(g)
	dataquery.InstallExportDataRouter(g)
	dataquery.InstallRadioAreaMonitorRouter(g)
	dataquery.InstallFeederMonitoringRouter(g)
	dataquery.InstallMicroNetworkRouter(g)
	dataquery.InstallOperationMonitoringRouter(g)
	dataquery.InstallHistoryDataRouter(g)
	controller.InstallHistoryOperationRouter(g)
	// 控制测试路由
	control.InstallControlTestRouter(g)
	control.InstallRemoteControlRouter(g)
	// 自平衡服务路由
	controller.InstallAutoBalanceRouter(g)
	//acq服务路由
	acq.InstallAcqYxRouter(g)
	acq.InstallAcqYcRouter(g)
	acq.InstallAcqRtuRouter(g)
	acq.InstallAcqYkRouter(g)
	acq.InstallAcqSetRouter(g)
	acq.InstallAcqDdRouter(g)
	acq.InstallAcqChannelRouter(g)
	acq.InstallAcqNodeRouter(g)
	acq.InstallAcqProtocolRouter(g)
	acq.InstallAcqSysTableRouter(g)
	acq.InstallAcqTransmitRtuRouter(g)
	acq.InstallAcqTransmitCchRouter(g)
	acq.InstallAcqTransmitProtocolRouter(g)
	acq.InstallAcqTransmitYxRouter(g)
	acq.InstallAcqTransmitYcRouter(g)
	acq.InstallAcqTransmitYkRouter(g)
	acq.InstallAcqTransmitSetRouter(g)
	acq.InstallAcqTransmitDdRouter(g)

}

func installMiddleware(g *gin.Engine) {
	g.Use(locale.Middleware("das-config-server"))

	// 链路追踪中间件
	g.Use(v3.Middleware(g, go2sky.GetGlobalTracer()))

	// 请求前后链路追踪
	g.Use(middleware.WrapSpanForHttp())
	// 设置tokenId
	g.Use(middleware.SetTokenId())

	// 静态 token 鉴权校验（登录入口由 das-basic-server 提供）
	g.Use(auth.Middleware())
}

func installController(g *gin.Engine) *gin.Engine {
	g.NoRoute(response.WriteNoRoute)

	g.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	return g
}
