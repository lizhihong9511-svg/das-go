package controller

import (
	"git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/das-graph-server/service"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
)

func InstallFileDirectoryRouter(router *gin.Engine, srv *service.Service) {
	fileDirectoryCtrl := newFileDirectoryController(srv.FileDirectoryService())

	g := router.Group("/fileDirectory")
	g.POST("/addDirectory", fileDirectoryCtrl.AddDirectory)
	g.POST("/delDirectory", fileDirectoryCtrl.DelDirectory)
	g.POST("/updateDirectory", fileDirectoryCtrl.UpdateDirectory)
	g.GET("/tree", fileDirectoryCtrl.Tree)
}

type FileDirectoryController struct {
	fileDirectoryService service.FileDirectoryService
}

func newFileDirectoryController(srv service.FileDirectoryService) *FileDirectoryController {
	return &FileDirectoryController{fileDirectoryService: srv}
}

// AddDirectory godoc
// @Summary      新增文件夹
// @Description  新增文件夹
// @Tags         文件目录树操作接口
// @Accept       json
// @Produce      json
// @Param        request body api.AddDirectoryDTO true "新增文件夹请求"
// @Success      200 {object} response.DasResponse{data=bool}
// @Router       /fileDirectory/addDirectory [post]
func (ctrl *FileDirectoryController) AddDirectory(c *gin.Context) {
	var req api.AddDirectoryDTO
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBind, "%s", err.Error()), nil)
		return
	}
	result, err := ctrl.fileDirectoryService.AddDirectory(c, req)
	if err != nil {
		response.WriteDasResponse(c, err, nil)
		return
	}
	response.WriteDasResponse(c, nil, result)
}

// DelDirectory godoc
// @Summary      删除文件夹
// @Description  删除文件夹
// @Tags         文件目录树操作接口
// @Accept       json
// @Produce      json
// @Param        request body api.DelDirectoryDTO true "删除文件夹请求"
// @Success      200 {object} response.DasResponse{data=bool}
// @Router       /fileDirectory/delDirectory [post]
func (ctrl *FileDirectoryController) DelDirectory(c *gin.Context) {
	var req api.DelDirectoryDTO
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBind, "%s", err.Error()), nil)
		return
	}
	result, err := ctrl.fileDirectoryService.DelDirectory(c, req)
	if err != nil {
		response.WriteDasResponse(c, err, nil)
		return
	}
	response.WriteDasResponse(c, nil, result)
}

// UpdateDirectory godoc
// @Summary      更新文件夹名
// @Description  更新文件夹名
// @Tags         文件目录树操作接口
// @Accept       json
// @Produce      json
// @Param        request body api.UpdateDirectoryDTO true "更新文件夹请求"
// @Success      200 {object} response.DasResponse{data=bool}
// @Router       /fileDirectory/updateDirectory [post]
func (ctrl *FileDirectoryController) UpdateDirectory(c *gin.Context) {
	var req api.UpdateDirectoryDTO
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBind, "%s", err.Error()), nil)
		return
	}
	_, err := ctrl.fileDirectoryService.UpdateDirectory(c, req)
	if err != nil {
		response.WriteDasResponse(c, err, nil)
		return
	}
	response.WriteDasResponse(c, nil, true)
}

// Tree godoc
// @Summary      文件树
// @Description  获取文件目录树
// @Tags         文件目录树操作接口
// @Accept       json
// @Produce      json
// @Success      200 {object} response.DasResponse{data=[]api.FileDirectoryTreeVO}
// @Router       /fileDirectory/tree [get]
func (ctrl *FileDirectoryController) Tree(c *gin.Context) {
	result, err := ctrl.fileDirectoryService.Tree(c)
	if err != nil {
		response.WriteDasResponse(c, err, nil)
		return
	}
	response.WriteDasResponse(c, nil, result)
}
