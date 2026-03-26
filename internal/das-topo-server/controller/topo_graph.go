package controller

import (
	"git.utapp.cn/das-go/internal/das-topo-server/api"
	"git.utapp.cn/das-go/internal/das-topo-server/service"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/core"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
)

func InstallTopoGraphRouter(router *gin.Engine) {
	g := router.Group("/topoGraph")
	topoGraphCtrl := newTopoGraphController(service.NewService().TopoGraphService())

	g.POST("/graphPageQuery", topoGraphCtrl.GraphPageQuery)
	g.POST("/delGraph", topoGraphCtrl.DelGraph)
	g.POST("/delGraphs", topoGraphCtrl.DelGraphs)
	g.POST("/batchImport", topoGraphCtrl.BatchImport)
	g.POST("/batchUploadCIMFile", topoGraphCtrl.BatchUploadCIMFile)
	g.POST("/uploadCIMFile", topoGraphCtrl.BatchUploadCIMFile)
	g.POST("/changeVersion", topoGraphCtrl.ChangeVersion)
	g.POST("/updateCIMFile", topoGraphCtrl.UpdateCIMFile)

	g.GET("/getModelGenQueueSize", topoGraphCtrl.GetModelGenQueueSize)
	g.GET("/cleanGraph", topoGraphCtrl.CleanGraph)
	g.GET("/uploadAndChangeVersion", topoGraphCtrl.UploadAndChangeVersion)
}

type TopoGraphController struct {
	topoGraphService service.TopoGraphService
}

func newTopoGraphController(srv service.TopoGraphService) *TopoGraphController {
	return &TopoGraphController{topoGraphService: srv}
}

// GraphPageQuery godoc
// @Summary      拓扑图分页查询
// @Description  根据图形名称、目录ID、图状态等条件分页查询拓扑图列表，支持模糊查询和状态筛选
// @Tags         拓扑图管理
// @Accept       json
// @Produce      json
// @Param        request body api.TopoGraphReq true "查询条件（所有字段均为可选）"
// @Success      200 {object} core.Response{data=[]api.TopoGraphVO,meta=v1.ListMeta} "查询成功"
// @Router       /topoGraph/graphPageQuery [post]
func (ctrl *TopoGraphController) GraphPageQuery(c *gin.Context) {
	var topoGraphReq api.TopoGraphReq
	if err := c.ShouldBindBodyWithJSON(&topoGraphReq); err != nil {
		core.WriteResponse(c, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	list, total, err := ctrl.topoGraphService.GraphPageQuery(c, &topoGraphReq)
	if err != nil {
		response.WriteDasResponse(c, err, nil)
		return
	}

	response.WriteDasResponse(c, nil, response.WrapDasResponsePage(list, topoGraphReq.PageIndex, topoGraphReq.PageSize, int(total)))
}

// DelGraph godoc
// @Summary      删除图形信息
// @Description  删除指定的拓扑图信息
// @Tags         拓扑图管理
// @Accept       json
// @Produce      json
// @Param        request body api.DelGraphDTO true "删除图形请求"
// @Success      200 {object} core.Response{data=bool}
// @Router       /topoGraph/delGraph [post]
func (ctrl *TopoGraphController) DelGraph(c *gin.Context) {
	var req api.TopoGraphVO
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}

	result, err := ctrl.topoGraphService.DelGraph(c, req)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}
	response.WriteYfkResponse(c, nil, result)
}

// DelGraphs godoc
// @Summary      批量删除图形信息
// @Description  批量删除指定的拓扑图信息
// @Tags         拓扑图管理
// @Accept       json
// @Produce      json
// @Param        request body []string true "图ID列表"
// @Success      200 {object} core.Response{data=bool}
// @Router       /topoGraph/delGraphs [post]
func (ctrl *TopoGraphController) DelGraphs(c *gin.Context) {
	var graphIds []string
	if err := c.ShouldBindBodyWithJSON(&graphIds); err != nil {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}

	result, err := ctrl.topoGraphService.DelGraphs(c, graphIds)
	if err != nil {
		response.WriteDasResponse(c, err, nil)
		return
	}
	response.WriteDasResponse(c, nil, result)
}

// BatchImport godoc
// @Summary      批量导入
// @Description  批量导入拓扑图文件
// @Tags         拓扑图管理
// @Accept       multipart/form-data
// @Produce      json
// @Param        files formData file true "批量文件"
// @Param        directoryId formData int64 true "目录id"
// @Param        drawType formData string true "图类型"
// @Param        toPreHandleSvg formData bool false "预处理svg"
// @Param        updateBy formData string false "更新人"
// @Param        isGetCim formData bool false "获取CIM"
// @Param        isGetSvg formData bool false "获取SVG"
// @Success      200 {object} core.Response{data=[]string}
// @Router       /topoGraph/batchImport [post]
func (ctrl *TopoGraphController) BatchImport(c *gin.Context) {
	var req api.BatchImportReq
	if err := c.ShouldBind(&req); err != nil {
		core.WriteResponse(c, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	// 设置默认值
	if req.UpdateBy == "" {
		req.UpdateBy = "System"
	}
	// 调用service
	result, err := ctrl.topoGraphService.BatchImport(c, &req)
	if err != nil {
		response.WriteDasResponse(c, err, nil)
		return
	}
	response.WriteDasResponse(c, nil, result)
}

// BatchUploadCIMFile godoc
// @Summary      批量上传CIM文件
// @Description  批量上传CIM文件到指定目录
// @Tags         拓扑图操作接口
// @Accept       multipart/form-data
// @Produce      json
// @Param        files formData file true "CIM文件" collectionFormat(multi)
// @Param        subregionId formData string true "子区域id"
// @Param        directoryId formData int64 true "目录id"
// @Param        drawType formData string true "图类型"
// @Param        updateBy formData string false "更新人"
// @Param        genUserGraphFlag formData bool false "是否自动生成用户图" default(false)
// @Param        algorithmType formData string false "算法类型"
// @Param        userGraphDirectoryId formData int64 false "用户图目录id" default(0)
// @Success      200 {object} core.Response{data=api.BatchUploadResultVO}
// @Router       /topoGraph/batchUploadCIMFile [post]
func (ctrl *TopoGraphController) BatchUploadCIMFile(c *gin.Context) {
	var req api.BatchUploadCIMFileReq
	if err := c.ShouldBind(&req); err != nil {
		core.WriteResponse(c, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	result, err := ctrl.topoGraphService.UploadCIMFiles(c, &req)
	if err != nil {
		response.WriteDasResponse(c, err, nil)
		return
	}

	response.WriteDasResponse(c, nil, result)
}

// GetModelGenQueueSize godoc
// @Summary      获取生成模型队列大小
// @Description  获取当前模型生成任务队列中的任务数量
// @Tags         拓扑图管理
// @Accept       json
// @Produce      json
// @Success      200 {object} core.Response{data=int} "队列大小"
// @Router       /topoGraph/getModelGenQueueSize [get]
func (ctrl *TopoGraphController) GetModelGenQueueSize(c *gin.Context) {
	size := ctrl.topoGraphService.GetModelGenQueueSize(c)
	response.WriteDasResponse(c, nil, size)
}

// CleanGraph godoc
// @Summary      清理图模型
// @Description  清理指定图形的模型数据
// @Tags         拓扑图管理
// @Accept       json
// @Produce      json
// @Param        graphId query string true "图ID"
// @Success      200 {object} core.Response{data=bool}
// @Router       /topoGraph/cleanGraph [get]
func (ctrl *TopoGraphController) CleanGraph(c *gin.Context) {
	graphId := c.Query("graphId")
	if graphId == "" {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBusinessCode, "图ID不能为空"), nil)
		return
	}

	// 调用service清理模型
	result, err := ctrl.topoGraphService.CleanGraphModel(c, graphId)
	if err != nil {
		response.WriteDasResponse(c, err, nil)
		return
	}

	response.WriteDasResponse(c, nil, result)
}

// ChangeVersion godoc
// @Summary      切换图形版本
// @Description  根据图ID切换到指定的历史版本，同时指定子区域ID
// @Tags         拓扑图管理
// @Accept       json
// @Produce      json
// @Param        request body object{graphId=int64,version=int,subRegionId=string} true "切换版本请求"
// @Success      200 {object} core.Response{data=bool} "切换成功"
// @Router       /topoGraph/changeVersion [post]
func (ctrl *TopoGraphController) ChangeVersion(c *gin.Context) {
	var req = struct {
		// 图id
		GraphID int64 `json:"graphId,string"`
		// 要切换的版本
		Version int `json:"version"`
		// 子区域ID
		SubRegionID string `json:"subRegionId"`
	}{}
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	if err := ctrl.topoGraphService.ChangeVersion(c, req.GraphID, req.SubRegionID, req.Version); err != nil {
		response.WriteDasResponse(c, err, false)
	}
	response.WriteDasResponse(c, nil, true)
}

// UploadAndChangeVersion godoc
// @Summary      上传并切换版本
// @Description  重新绑定模拟量后上传USF和SVG文件，并切换到新版本
// @Tags         拓扑图管理
// @Accept       multipart/form-data
// @Produce      json
// @Param        graphId formData int64 true "图id"
// @Param        subregionId formData string true "子区域ID"
// @Param        updateBy formData string false "更新人"
// @Success      200 {object} core.Response{data=bool} "操作成功"
// @Router       /topoGraph/uploadAndChangeVersion [post]
func (ctrl *TopoGraphController) UploadAndChangeVersion(c *gin.Context) {
	var req = struct {
		GraphID     int64  `form:"graphId,string"`
		SubregionId string `form:"subregionId"`
		UpdateBy    string `form:"updateBy"`
	}{}
	if err := c.ShouldBindQuery(&req); err != nil {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	if err := ctrl.topoGraphService.RebindAnalogsToUsf(c, req.GraphID, req.SubregionId, req.UpdateBy); err != nil {
		response.WriteDasResponse(c, err, false)
		return
	}
	response.WriteDasResponse(c, nil, true)
}

// UpdateCIMFile godoc
// @Summary      更新CIM文件
// @Description  上传新的CIM文件更新图形，支持新增或更新现有图形
// @Tags         拓扑图管理
// @Accept       multipart/form-data
// @Produce      json
// @Param        file formData file true "CIM文件"
// @Param        directoryId formData int64 true "目录id"
// @Param        subregionId formData string true "子区域id"
// @Param        graphId formData int64 false "图id（默认0表示新增）"
// @Param        updateBy formData string false "更新人"
// @Success      200 {object} core.Response{data=bool} "更新成功"
// @Router       /topoGraph/updateCIMFile [post]
func (ctrl *TopoGraphController) UpdateCIMFile(c *gin.Context) {
	// 解析表单参数
	var req = struct {
		SubregionId string `form:"subregionId"`
		GraphID     int64  `form:"graphId,string"`
		UpdateBy    string `form:"updateBy"`
	}{}
	if err := c.ShouldBind(&req); err != nil {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}

	// 获取上传的文件
	file, err := c.FormFile("file")
	if err != nil {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBind, "获取文件失败"), nil)
		return
	}

	// 调用service
	err = ctrl.topoGraphService.UpdateCIMFile(c, file, req.SubregionId, req.UpdateBy, req.GraphID)
	if err != nil {
		response.WriteDasResponse(c, err, false)
		return
	}
	response.WriteDasResponse(c, nil, true)
}
