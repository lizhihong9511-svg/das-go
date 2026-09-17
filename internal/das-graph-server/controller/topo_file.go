package controller

import (
	"git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/das-graph-server/service"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
	"mime/multipart"
	"os"
	"strconv"
)

func InstallTopoFileRouter(router *gin.Engine, srv *service.Service) {
	topoFileCtrl := newTopoFileController(srv)

	g := router.Group("/file")
	g.POST("/graphVersionPageQuery", topoFileCtrl.GraphVersionPageQuery)
	g.GET("/displaySVG", topoFileCtrl.DisplaySVG)
	g.POST("/delGraphFile", topoFileCtrl.DelGraphFile)
	g.GET("/getGraphFileDownloadFlag", topoFileCtrl.GetGraphFileDownloadFlag)
	g.GET("/getGraphFile", topoFileCtrl.GetGraphFile)

	g.POST("/uploadUSFFile", topoFileCtrl.uploadUSFFile)
}

type topoFileController struct {
	srv         *service.Service
	topoFileSrv service.TopoFileService
}

func newTopoFileController(srv *service.Service) *topoFileController {
	return &topoFileController{srv: srv, topoFileSrv: srv.TopoFileService()}
}

// GraphVersionPageQuery godoc
// @Summary      图形版本分页查询
// @Description  根据图形ID分页查询该图形的所有历史版本信息
// @Tags         拓扑图管理
// @Accept       json
// @Produce      json
// @Param        request body api.GraphVersionPageQuery true "查询条件（包含图形ID和分页参数）"
// @Success      200 {object} response.DasResponse{data=[]api.GraphVersionVO,meta=v1.ListMeta} "查询成功"
// @Router       /topoGraph/graphVersionPageQuery [post]
func (ctrl *topoFileController) GraphVersionPageQuery(c *gin.Context) {
	var req api.GraphVersionPageQuery
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBind, "%s", err.Error()), nil)
		return
	}
	list, total, err := ctrl.topoFileSrv.GraphVersionPageQuery(c, &req)
	if err != nil {
		response.WriteDasResponse(c, err, nil)
		return
	}
	response.WriteDasResponse(c, nil, response.WrapDasResponsePage(list, req.PageIndex, req.PageSize, int(total)))
}

// DisplaySVG godoc
// @Summary      展示SVG
// @Description  根据图ID和版本号展示对应的SVG文件内容
// @Tags         拓扑图文件管理
// @Accept       json
// @Produce      image/svg+xml
// @Param        graphId query int64 true "图id"
// @Param        version query int true "版本"
// @Success      200 {file} binary "SVG文件内容"
// @Router       /topoFile/displaySVG [get]
func (ctrl *topoFileController) DisplaySVG(c *gin.Context) {
	graphIdStr := c.Query("graphId")
	versionStr := c.Query("version")

	if graphIdStr == "" {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBusinessCode, "图ID不能为空"), nil)
		return
	}
	if versionStr == "" {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBusinessCode, "版本不能为空"), nil)
		return
	}
	graphId, err := strconv.ParseInt(graphIdStr, 10, 64)
	if err != nil {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBusinessCode, "图ID格式错误"), nil)
		return
	}
	version, err := strconv.Atoi(versionStr)
	if err != nil {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBusinessCode, "版本格式错误"), nil)
		return
	}

	filepath, err := ctrl.topoFileSrv.GetDisplaySVGPath(c, graphId, version)
	if err != nil || filepath == "" {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBusinessCode, "获取SVG路径失败"), nil)
		return
	}
	_, err = os.Stat(filepath)
	if err != nil {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBusinessCode, "文件不存在"), nil)
	}
	// 设置Content-Type
	c.Header("Content-Type", "image/svg+xml")
	c.Header("Content-Disposition", "inline")
	c.File(filepath)
}

// DelGraphFile godoc
// @Summary      删除图形文件
// @Description  根据图ID和版本删除指定的图形文件，如果删除的是当前版本，会清除图形并更新状态
// @Tags         拓扑图文件管理
// @Accept       json
// @Produce      json
// @Param        request body object{graphId=int64,version=int} true "删除请求（图ID和版本）"
// @Success      200 {object} response.DasResponse{data=bool} "删除成功"
// @Router       /topoFile/delGraphFile [post]
func (ctrl *topoFileController) DelGraphFile(c *gin.Context) {
	var req = struct {
		GraphId int64 `json:"graphId,string"`
		Version int   `json:"version"`
	}{}
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBind, "%s", err.Error()), nil)
		return
	}
	ok, err := ctrl.topoFileSrv.DeleteGraphFile(c, req.GraphId, req.Version)
	if err != nil {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBusinessCode, "删除失败"), false)
		return
	}
	response.WriteDasResponse(c, err, ok)
}

// GetGraphFileDownloadFlag godoc
// @Summary      获取图形文件下载标志
// @Description  检查指定版本和类型的图形文件是否存在且可下载
// @Tags         拓扑图文件管理
// @Accept       json
// @Produce      json
// @Param        topoFileType query string true "文件类型（如：SVG、CIM）"
// @Param        graphId query int64 true "图id"
// @Param        version query int true "版本"
// @Success      200 {object} response.DasResponse{data=bool} "文件可下载返回true"
// @Router       /topoFile/getGraphFileDownloadFlag [get]
func (ctrl *topoFileController) GetGraphFileDownloadFlag(c *gin.Context) {
	var req = struct {
		TopoFileType string `form:"topoFileType"`
		GraphId      int64  `form:"graphId,string"`
		Version      int    `form:"version"`
	}{}
	if err := c.ShouldBindQuery(&req); err != nil {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBind, "%s", err.Error()), nil)
		return
	}
	if _, err := ctrl.topoFileSrv.GetFileStoragePath(c, req.GraphId, req.Version, req.TopoFileType); err != nil {
		response.WriteDasResponse(c, err, false)
		return
	}
	response.WriteDasResponse(c, nil, true)
}
func (ctrl *topoFileController) GetGraphFile(c *gin.Context) {
	var req = struct {
		TopoFileType string `form:"topoFileType"`
		GraphId      int64  `form:"graphId,string"`
		Version      int    `form:"version"`
	}{}
	if err := c.ShouldBindQuery(&req); err != nil {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBind, "%s", err.Error()), nil)
		return
	}
	if filepath, err := ctrl.topoFileSrv.GetFileStoragePath(c, req.GraphId, req.Version, req.TopoFileType); err != nil {
		response.WriteDasResponse(c, err, false)
		return
	} else {
		c.File(filepath)
	}
}

// UploadUSFFile godoc
// @Summary      上传USF文件
// @Description  上传USF文件并更新指定图形和版本的文件信息
// @Tags         拓扑图文件管理
// @Accept       multipart/form-data
// @Produce      json
// @Param        file formData file true "USF文件"
// @Param        graphId formData int64 true "图ID"
// @Param        version formData int true "版本号"
// @Success      200 {object} response.DasResponse{data=bool} "上传成功"
// @Router       /topoFile/uploadUSFFile [post]
func (ctrl *topoFileController) uploadUSFFile(c *gin.Context) {
	var req = struct {
		File    *multipart.FileHeader `form:"file"`
		GraphId int64                 `form:"graphId,string"`
		Version int                   `form:"version"`
	}{}
	if err := c.ShouldBind(&req); err != nil {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBind, "%s", err.Error()), nil)
		return
	}
	if err := ctrl.srv.TopoGraphService().UpdateUSFFile(c, req.File, req.GraphId, req.Version); err != nil {
		response.WriteDasResponse(c, err, false)
		return
	}
	response.WriteDasResponse(c, nil, true)
}
