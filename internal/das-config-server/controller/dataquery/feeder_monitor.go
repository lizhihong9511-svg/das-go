package dataquery

//// InstallFeederMonitorRouter 注册馈线监控路由
//func InstallFeederMonitorRouter(router *gin.Engine) {
//	feederMonitorCtrl := newFeederMonitorController(service.NewService().OperationMonitoringService())
//
//	g := router.Group("/feederMonitor")
//	g.GET("/powerLineOperationByMrid", feederMonitorCtrl.PowerLineOperationByMrid)
//}
//
//// FeederMonitorController 馈线监控控制器
//type FeederMonitorController struct {
//	operationMonitoringService service.OperationMonitoringService
//}
//
//func newFeederMonitorController(srv ) *FeederMonitorController {
//	return &FeederMonitorController{operationMonitoringService: srv}
//}
