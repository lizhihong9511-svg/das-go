package common_config

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/common_config"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type roleSubregionController struct {
	//注入服务
	roleSubregionService srv_interface.RoleSubregionService
}

func newRoleSubregionController(srv srv_interface.RoleSubregionService) *roleSubregionController {
	return &roleSubregionController{
		roleSubregionService: srv,
	}
}

func InstallRoleSubregionRouter(router *gin.Engine) {
	g := router.Group("/roleSubregion")
	roleSubregionCtrl := newRoleSubregionController(service.NewService().RoleSubregionService())
	g.POST("add", roleSubregionCtrl.Add)
	g.GET("list", roleSubregionCtrl.List)
	g.POST("subregionByRoleIds", roleSubregionCtrl.SubregionByRoleIds)
	g.POST("getRoleList", roleSubregionCtrl.GetRoleList)
	g.POST("addRoleMap", roleSubregionCtrl.AddRoleMap)
	g.POST("getRoleMapList", roleSubregionCtrl.GetRoleMapList)
}

// Add godoc
// @Summary      添加区域权限信息
// @Description  添加区域权限信息
// @Tags         区域权限管理
// @Accept       json
// @Produce      json
// @Param        dto body common_config.RoleSubregionDTO true "roleSubregionDTO"
// @Success      200 {object} int
// @Router       /config/roleSubregion/add [post]
func (ctrl roleSubregionController) Add(context *gin.Context) {
	var roleSubregionDTO common_config.RoleSubregionDTO
	if err := context.ShouldBindBodyWithJSON(&roleSubregionDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
	}
	res, err := ctrl.roleSubregionService.Add(context, roleSubregionDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// List godoc
// @Summary      获取区域权限信息列表
// @Description  获取区域权限信息列表
// @Tags         区域权限管理
// @Accept       json
// @Produce      json
// @Param        roleId query string true "roleId"
// @Success      200 {object}
// @Router       /config/roleSubregion/list [get]
func (ctrl roleSubregionController) List(context *gin.Context) {
	roleId := context.Query("roleId")
	res, err := ctrl.roleSubregionService.List(context, roleId)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// SubregionByRoleIds godoc
// @Summary      根据角色ID获取区域权限信息
// @Description  根据角色ID获取区域权限信息
// @Tags         区域权限管理
// @Accept       json
// @Produce      json
// @Param        dto body common_config.RolesDTO true "rolesDTO"
// @Success      200 {object}
// @Router       /config/roleSubregion/subregionByRoleIds [post]
func (ctrl roleSubregionController) SubregionByRoleIds(context *gin.Context) {
	var roleDTO common_config.RolesDTO
	if err := context.ShouldBindBodyWithJSON(&roleDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
	}
	res, err := ctrl.roleSubregionService.SubregionByRoleIds(context, roleDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// GetRoleList godoc
// @Summary      根据角色ID获取区域权限信息
// @Description  根据角色ID获取区域权限信息
// @Tags         区域权限管理
// @Accept       json
// @Produce      json
// @Param        dto body common_config.RolesDTO true "rolesDTO"
// @Success      200 {object}
// @Router       /config/roleSubregion/getRoleList [post]
func (ctrl roleSubregionController) GetRoleList(context *gin.Context) {
	var roleDTO common_config.RolesDTO
	if err := context.ShouldBindBodyWithJSON(&roleDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
	}
	res, err := ctrl.roleSubregionService.GetRoleList(context, roleDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// AddRoleMap godoc
// @Summary      添加角色区域权限信息
// @Description  添加角色区域权限信息
// @Tags         区域权限管理
// @Accept       json
// @Produce      json
// @Param        dto body common_config.RoleMapDTO true "roleMapDTO"
// @Success      200 {object} int
// @Router       /config/roleSubregion/addRoleMap [post]
func (ctrl roleSubregionController) AddRoleMap(context *gin.Context) {
	var roleMapDTO common_config.RoleMapDTO
	if err := context.ShouldBindBodyWithJSON(&roleMapDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
	}
	res, err := ctrl.roleSubregionService.AddRoleMap(context, roleMapDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// GetRoleMapList godoc
// @Summary      根据角色ID获取区域权限信息
// @Description  根据角色ID获取区域权限信息
// @Tags         区域权限管理
// @Accept       json
// @Produce      json
// @Param        dto body common_config.RolesDTO true "rolesDTO"
// @Success      200 {object}
// @Router       /config/roleSubregion/getRoleMapList [post]
func (ctrl roleSubregionController) GetRoleMapList(context *gin.Context) {
	var roleDTO common_config.RolesDTO
	if err := context.ShouldBindBodyWithJSON(&roleDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
	}
	res, err := ctrl.roleSubregionService.GetRoleMapList(context, roleDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)

}
