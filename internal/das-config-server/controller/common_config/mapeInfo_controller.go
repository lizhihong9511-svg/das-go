package common_config

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tmapinfo"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type mapInfoController struct {
	//注入服务
	mapInfoService srv_interface.MapInfoService
}

func newMapInfoController(srv srv_interface.MapInfoService) *mapInfoController {
	return &mapInfoController{
		mapInfoService: srv,
	}
}

func InstallMapInfoRouter(router *gin.Engine) {
	g := router.Group("/config/mapInfo")
	mapInfoCtrl := newMapInfoController(service.NewService().MapInfoService())
	g.POST("add", mapInfoCtrl.Add)
	g.POST("update", mapInfoCtrl.Update)
	g.GET("delete", mapInfoCtrl.Delete)
	g.GET("geoJson", mapInfoCtrl.GeoJson)
	g.GET("list", mapInfoCtrl.List)
}

func (c mapInfoController) Add(context *gin.Context) {
	var mapInfo tmapinfo.TMapInfo
	if err := context.ShouldBindBodyWithJSON(&mapInfo); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.mapInfoService.Add(context, mapInfo)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

func (c mapInfoController) Update(context *gin.Context) {
	var mapInfo tmapinfo.TMapInfo
	if err := context.ShouldBindBodyWithJSON(&mapInfo); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.mapInfoService.Update(context, mapInfo)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

func (c mapInfoController) Delete(context *gin.Context) {
	acode := context.Query("acode")
	res, err := c.mapInfoService.Delete(context, acode)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}
func (c mapInfoController) GeoJson(context *gin.Context) {
	code := context.Query("code")
	res, err := c.mapInfoService.GeoJson(context, code)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}
func (c mapInfoController) List(context *gin.Context) {
	res, err := c.mapInfoService.List(context)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}
