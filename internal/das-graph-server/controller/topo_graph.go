package controller

import (
	"archive/zip"
	"context"
	"fmt"
	"git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/das-graph-server/enums"
	"git.utapp.cn/das-go/internal/das-graph-server/model/das-topo-hb/ttopofile"
	"git.utapp.cn/das-go/internal/das-graph-server/service"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/converter"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func InstallTopoGraphRouter(router *gin.Engine, srv *service.Service) {
	g := router.Group("/topoGraph")
	topoGraphCtrl := newTopoGraphController(srv)
	g.POST("/queryGraphInfoByFeeder", topoGraphCtrl.queryGraphInfoByFeeder)
	g.POST("/graphPageQuery", topoGraphCtrl.graphPageQuery)
	g.POST("/delGraph", topoGraphCtrl.delGraph)
	g.POST("/delGraphs", topoGraphCtrl.delGraphs)
	g.POST("/batchImport", topoGraphCtrl.batchImport)
	g.POST("/batchUploadCIMFile", topoGraphCtrl.batchUploadCIMFile)
	g.POST("/uploadCIMFile", topoGraphCtrl.updateModelWithCIMFile)
	g.POST("/uploadCIMNoFile", topoGraphCtrl.updateModelWithoutCIMFile)
	g.POST("/uploadCIMFileOnly", topoGraphCtrl.uploadCIMFileOnly)
	g.POST("/batchRegenerate", topoGraphCtrl.batchRegenerate)
	g.POST("/changeVersion", topoGraphCtrl.changeVersion)
	g.POST("/updateCIMFile", topoGraphCtrl.updateCIMFile)
	g.POST("/genModels", topoGraphCtrl.genModels)
	g.POST("/batchDownload", topoGraphCtrl.batchDownload)

	g.GET("/getModelGenQueueSize", topoGraphCtrl.getModelGenQueueSize)
	g.GET("/cleanGraph", topoGraphCtrl.cleanGraph)
	g.GET("/uploadAndChangeVersion", topoGraphCtrl.uploadAndChangeVersion)
	g.GET("/genModel", topoGraphCtrl.genModel)
	g.GET("/inlineGraphSvg", topoGraphCtrl.inlineGraphSvg)
	g.GET("/getGraphList", topoGraphCtrl.getGraphList)
	g.GET("/getGraphInfoByGraphId", topoGraphCtrl.getGraphInfoByGraphId)

	g.POST("/bindUsfFileToLedger", topoGraphCtrl.bindUsfFileToLedger)
	g.POST("/generateDedicatedAreaDiagram", topoGraphCtrl.generateDedicatedAreaDiagram)
	g.POST("/generateFeederBalanceDiagram", topoGraphCtrl.generateFeederBalanceDiagram)

}

type TopoGraphController struct {
	topoGraphService service.TopoGraphService
	srv              *service.Service
}

func newTopoGraphController(srv *service.Service) *TopoGraphController {
	return &TopoGraphController{topoGraphService: srv.TopoGraphService(), srv: srv}
}

// GraphPageQuery godoc
// @Summary      拓扑图分页查询
// @Description  根据图形名称、目录ID、图状态等条件分页查询拓扑图列表，支持模糊查询和状态筛选
// @Tags         拓扑图管理
// @Accept       json
// @Produce      json
// @Param        request body api.TopoGraphReq true "查询条件（所有字段均为可选）"
// @Success      200 {object} response.DasResponse{data=[]api.TopoGraphVO,meta=v1.ListMeta} "查询成功"
// @Router       /topoGraph/graphPageQuery [post]
func (ctrl *TopoGraphController) graphPageQuery(c *gin.Context) {
	var topoGraphReq api.TopoGraphReq
	if err := c.ShouldBindBodyWithJSON(&topoGraphReq); err != nil {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBind, "%s", err.Error()), nil)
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
// @Param        request body api.TopoGraphVO true "删除图形请求"
// @Success      200 {object} response.DasResponse{data=bool}
// @Router       /topoGraph/delGraph [post]
func (ctrl *TopoGraphController) delGraph(c *gin.Context) {
	var req api.TopoGraphVO
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBind, "%s", err.Error()), nil)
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
// @Success      200 {object} response.DasResponse{data=bool}
// @Router       /topoGraph/delGraphs [post]
func (ctrl *TopoGraphController) delGraphs(c *gin.Context) {
	var graphIds []string
	if err := c.ShouldBindBodyWithJSON(&graphIds); err != nil {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBind, "%s", err.Error()), nil)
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
// @Success      200 {object} response.DasResponse{data=[]string}
// @Router       /topoGraph/batchImport [post]
func (ctrl *TopoGraphController) batchImport(c *gin.Context) {
	start := time.Now()
	var req api.BatchImportReq
	if err := c.ShouldBind(&req); err != nil {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBind, "%s", err.Error()), nil)
		return
	}
	log.Infof("[文件导入] 开始 batchImport directoryId=%d drawType=%s updateBy=%s",
		req.DirectoryID, req.DrawType, req.UpdateBy)
	defer func() {
		log.Infof("[文件导入] 结束 batchImport directoryId=%d elapsed=%dms",
			req.DirectoryID, time.Since(start).Milliseconds())
	}()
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

// batchUploadCIMFile godoc
// @Summary      批量上传CIM文件
// @Description  批量上传CIM文件到指定目录
// @Tags         拓扑图操作接口
// @Accept       multipart/form-data
// @Produce      json
// @Param        files[] formData file true "CIM文件"
// @Param        subregionId formData string true "子区域id"
// @Param        directoryId formData int64 true "目录id"
// @Param        drawType formData string true "图类型"
// @Param        updateBy formData string false "更新人"
// @Param        genUserGraphFlag formData bool false "是否自动生成用户图" default(false)
// @Param        algorithmType formData string false "算法类型"
// @Param        userGraphDirectoryId formData int64 false "用户图目录id" default(0)
// @Success      200 {object} response.DasResponse{data=api.BatchUploadResultVO}
// @Router       /topoGraph/batchUploadCIMFile [post]
func (ctrl *TopoGraphController) batchUploadCIMFile(c *gin.Context) {
	var req api.BatchUploadCIMFileReq
	if err := c.ShouldBind(&req); err != nil {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBind, "%s", err.Error()), nil)
		return
	}
	result, err := ctrl.topoGraphService.UploadCIMFiles(c, &req)
	if err != nil {
		response.WriteDasResponse(c, err, nil)
		return
	}
	response.WriteDasResponse(c, nil, result)
}

// UpdateModelWithoutCIMFile godoc
// @Summary      不更新CIM文件的情况下更新模型
// @Description  使用现有CIM文件重新生成模型，不更换CIM文件
// @Tags         拓扑图管理
// @Accept       multipart/form-data
// @Produce      json
// @Param        request body api.BatchUploadCIMFileReq true "请求参数"
// @Success      200 {object} response.DasResponse{data=bool} "更新成功"
// @Router       /topoGraph/updateModelWithoutCIMFile [post]
func (ctrl *TopoGraphController) updateModelWithoutCIMFile(c *gin.Context) {
	var req api.BatchUploadCIMFileReq
	if err := c.ShouldBind(&req); err != nil {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBind, "%s", err.Error()), nil)
		return
	}
	err := ctrl.topoGraphService.UpdateModelWithoutCIMFile(c, &req)
	if err != nil {
		response.WriteDasResponse(c, err, nil)
		return
	}

	response.WriteDasResponse(c, nil, true)
}

// BatchRegenerate godoc
// @Summary      批量重新生成模型
// @Description  根据图形ID集合批量重新生成模型
// @Tags         拓扑图管理
// @Accept       json
// @Produce      json
// @Param        request body object{graphIds=[]string,subRegionId=string} true "批量重新生成请求"
// @Success      200 {object} response.DasResponse{data=map[string]string}
// @Router       /topoGraph/batchRegenerate [post]
func (ctrl *TopoGraphController) batchRegenerate(c *gin.Context) {
	var req struct {
		// 图形ID集合
		GraphIds []string `json:"graphIds"`
		// 子区域ID
		SubRegionId string `json:"subRegionId"`
	}
	if err := c.ShouldBind(&req); err != nil {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBind, "%s", err.Error()), nil)
		return
	}
	graphs, err := ctrl.topoGraphService.GetByIds(c, req.GraphIds)
	if err != nil {
		response.WriteDasResponse(c, err, nil)
		return
	}
	// P0 整改：async goroutine 必须有独立的 ctx（WithoutCancel）+ recover 防 panic 拉崩进程
	asyncCtx := context.WithoutCancel(c.Request.Context())
	go func() {
		defer func() {
			if r := recover(); r != nil {
				log.Errorf("UpdateModelWithoutCIMFile async panic recovered: %v", r)
			}
		}()
		for _, graph := range graphs {
			graphId, _ := strconv.ParseInt(graph.ID, 10, 64)
			_ = ctrl.topoGraphService.UpdateModelWithoutCIMFile(asyncCtx, &api.BatchUploadCIMFileReq{
				GraphId:     graphId,
				DrawType:    enums.DrawTypeEnum(graph.DrawType),
				SubregionId: req.SubRegionId,
			})
		}

	}()
	response.WriteDasResponse(c, nil, map[string]string{"description": "任务正在处理中..."})
}

// UpdateModelWithCIMFile godoc
// @Summary      更新CIM文件并重新生成模型
// @Description  上传新的CIM文件替换现有文件，并重新生成模型
// @Tags         拓扑图管理
// @Accept       multipart/form-data
// @Produce      json
// @Param        request body api.BatchUploadCIMFileReq true "请求参数（包含新的CIM文件）"
// @Success      200 {object} response.DasResponse{data=bool} "更新成功"
// @Router       /topoGraph/updateModelWithCIMFile [post]
func (ctrl *TopoGraphController) updateModelWithCIMFile(c *gin.Context) {
	var req api.BatchUploadCIMFileReq
	if err := c.ShouldBind(&req); err != nil {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBind, "%s", err.Error()), nil)
		return
	}
	err := ctrl.topoGraphService.UpdateModelWithCIMFile(c, &req)
	if err != nil {
		response.WriteDasResponse(c, err, nil)
		return
	}

	response.WriteDasResponse(c, nil, true)
}

func (ctrl *TopoGraphController) uploadCIMFileOnly(c *gin.Context) {
	var req api.BatchUploadCIMFileReq
	if err := c.ShouldBind(&req); err != nil {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBind, "%s", err.Error()), nil)
		return
	}
	err := ctrl.topoGraphService.UploadCIMFileOnly(c, &req)
	if err != nil {
		response.WriteDasResponse(c, err, nil)
		return
	}

	response.WriteDasResponse(c, nil, true)
}

// GetModelGenQueueSize godoc
// @Summary      获取生成模型队列大小
// @Description  获取当前模型生成任务队列中的任务数量
// @Tags         拓扑图管理
// @Accept       json
// @Produce      json
// @Success      200 {object} response.DasResponse{data=int} "队列大小"
// @Router       /topoGraph/getModelGenQueueSize [get]
func (ctrl *TopoGraphController) getModelGenQueueSize(c *gin.Context) {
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
// @Success      200 {object} response.DasResponse{data=bool}
// @Router       /topoGraph/cleanGraph [get]
func (ctrl *TopoGraphController) cleanGraph(c *gin.Context) {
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
// @Success      200 {object} response.DasResponse{data=bool} "切换成功"
// @Router       /topoGraph/changeVersion [post]
func (ctrl *TopoGraphController) changeVersion(c *gin.Context) {
	var req = struct {
		// 图id
		GraphID int64 `json:"graphId,string"`
		// 要切换的版本
		Version int `json:"version"`
		// 子区域ID
		SubRegionID string `json:"subRegionId"`
	}{}
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBind, "%s", err.Error()), nil)
		return
	}
	if err := ctrl.topoGraphService.ChangeVersionAndGenModel(c, req.GraphID, req.SubRegionID, req.Version, true); err != nil {
		response.WriteDasResponse(c, err, false)
		return
	}
	response.WriteDasResponse(c, nil, true)
}

// uploadAndChangeVersion godoc
// @Summary      上传并切换版本
// @Description  重新绑定模拟量后上传USF和SVG文件，并切换到新版本
// @Tags         拓扑图管理
// @Accept       multipart/form-data
// @Produce      json
// @Param        graphId formData int64 true "图id"
// @Param        subregionId formData string true "子区域ID"
// @Param        updateBy formData string false "更新人"
// @Success      200 {object} response.DasResponse{data=bool} "操作成功"
// @Router       /topoGraph/uploadAndChangeVersion [post]
func (ctrl *TopoGraphController) uploadAndChangeVersion(c *gin.Context) {
	var req = struct {
		GraphID     int64  `form:"graphId,string"`
		SubregionId string `form:"subregionId"`
		UpdateBy    string `form:"updateBy"`
	}{}
	if err := c.ShouldBindQuery(&req); err != nil {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBind, "%s", err.Error()), nil)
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
// @Success      200 {object} response.DasResponse{data=bool} "更新成功"
// @Router       /topoGraph/updateCIMFile [post]
func (ctrl *TopoGraphController) updateCIMFile(c *gin.Context) {
	// 解析表单参数
	var req = struct {
		SubregionId string `form:"subregionId"`
		GraphID     int64  `form:"graphId,string"`
		UpdateBy    string `form:"updateBy"`
	}{}
	if err := c.ShouldBind(&req); err != nil {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBind, "%s", err.Error()), nil)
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

// GenModel godoc
// @Summary      生成模型
// @Description  根据图ID生成图模型，可选择是否生成台账
// @Tags         拓扑图管理
// @Accept       json
// @Produce      json
// @Param        graphId query int64 true "图id"
// @Param        subRegionId query string true "子区域id"
// @Param        generateLedgerFlag query bool false "是否生成台账" default(false)
// @Success      200 {object} response.DasResponse{data=bool} "生成成功"
// @Router       /topoGraph/genModel [get]
func (ctrl *TopoGraphController) genModel(c *gin.Context) {
	var req struct {
		// 图id
		GraphId int64 `form:"graphId,string" binding:"required"`
		// 子区域id
		SubRegionId string `form:"subRegionId" binding:"required"`
		// 是否生成台账
		GenerateLedgerFlag bool `form:"generateLedgerFlag"`
	}

	if err := c.ShouldBindQuery(&req); err != nil {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBind, "%s", err.Error()), nil)
		return
	}

	if err := ctrl.topoGraphService.ChangeVersionAndGenModel(c, req.GraphId, req.SubRegionId, -1, true); err != nil {
		response.WriteDasResponse(c, err, false)
		return
	}

	response.WriteDasResponse(c, nil, true)
}

// GenModels godoc
// @Summary      批量生成模型
// @Description  根据图形ID集合批量生成图模型，可选择是否生成台账
// @Tags         拓扑图管理
// @Accept       json
// @Produce      json
// @Param        request body object{graphIds=[]string,generateLedgerFlag=bool,subRegionId=string} true "批量生成模型请求"
// @Success      200 {object} response.DasResponse{data=bool} "操作成功"
// @Router       /topoGraph/genModels [post]
func (ctrl *TopoGraphController) genModels(c *gin.Context) {
	var req struct {
		// 图形ID集合
		GraphIds []string `json:"graphIds"`
		// 是否生成台账
		GenerateLedgerFlag bool `json:"generateLedgerFlag"`
		// 子区域ID
		SubRegionId string `json:"subRegionId"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBind, "%s", err.Error()), nil)
		return
	}
	for _, graphId := range req.GraphIds {
		id, _ := strconv.ParseInt(graphId, 10, 64)
		_ = ctrl.topoGraphService.ChangeVersionAndGenModel(c, id, req.SubRegionId, -1, req.GenerateLedgerFlag)
	}
	response.WriteDasResponse(c, nil, true)
}

// batchDownload godoc
// @Summary      批量下载文件
// @Description  根据图形ID列表批量下载指定类型的文件，打包为ZIP格式返回
// @Tags         拓扑图文件管理
// @Accept       json
// @Produce      application/zip
// @Param        request body object{graphIds=[]string,type=string} true "批量下载参数"
// @Success      200 {file} binary "ZIP文件流"
// @Router       /topoFile/batchDownload [post]
func (ctrl *TopoGraphController) batchDownload(c *gin.Context) {
	var req struct {
		// 图id列表
		GraphIds []string `json:"graphIds"`
		// 图类型
		Type enums.TopoFileTypeEnum `json:"type"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBind, "%s", err.Error()), nil)
		return
	}
	graphs, err := ctrl.topoGraphService.GetByIds(c, req.GraphIds)
	if err != nil {
		response.WriteDasResponse(c, err, nil)
		return
	}
	var graphModelEntities = make([]*ttopofile.TTopoFile, 0)
	for _, graph := range graphs {
		graphId, _ := strconv.ParseInt(graph.ID, 10, 64)
		fileVoList, err := ctrl.srv.TopoFileService().GetByGraphIdAndVersion(c, graphId, graph.CurrentVersion)
		if err != nil {
			log.Error("当前图形没有相关文件")
			continue
		}
		graphModelEntities = append(graphModelEntities, fileVoList...)
	}
	// 收集有效的文件
	fileMap := make(map[string]string)
	for _, topoFileEntity := range graphModelEntities {
		if topoFileEntity == nil {
			log.Errorf("文件实体为空")
			continue
		}

		filePath := converter.StringValue(topoFileEntity.FilePath)
		if filePath == "" {
			log.Errorf("文件路径不存在: %+v", topoFileEntity)
			continue
		}
		_, err := os.Stat(filePath)
		if err != nil {
			continue
		}
		key := fmt.Sprintf("%d_%d", topoFileEntity.ID, topoFileEntity.GraphID)
		fileMap[key] = filePath
	}
	// 设置响应头
	c.Header("Content-Type", "application/zip")
	c.Header("Content-Disposition", "attachment; filename=files.zip")

	// 创建 ZIP 写入器
	zw := zip.NewWriter(c.Writer)
	defer zw.Close()
	for key, filePath := range fileMap {
		func() {
			file, err := os.Open(filePath)
			defer file.Close()
			if err != nil {
				log.Errorf("打开文件失败: %s, error: %v", filePath, err)
				return
			}
			// 获取文件名和后缀
			fileName := filepath.Base(filePath)
			ext := filepath.Ext(fileName)
			name := fileName[:len(fileName)-len(ext)]

			// 构建新的文件名: name_graphId.ext
			underscoreIdx := strings.Index(key, "_")
			if underscoreIdx != -1 {
				fileName = name + key[underscoreIdx:] + ext
			}

			// 创建 ZIP 条目
			w, err := zw.Create(fileName)
			if err != nil {
				log.Errorf("创建 ZIP 条目失败: %s, error: %v", fileName, err)
				return
			}

			// 复制文件内容
			_, err = io.Copy(w, file)
			if err != nil {
				log.Errorf("写入 ZIP 失败: %s, error: %v", fileName, err)
				return
			}
			log.Infof("文件已添加到 ZIP: %s", fileName)
		}()
	}

}

// inlineGraphSvg godoc
// @Summary      内联显示图形SVG
// @Description  根据图形ID获取当前版本的SVG文件内容，直接内联显示在浏览器中
// @Tags         拓扑图文件管理
// @Accept       json
// @Produce      image/svg+xml
// @Param        graphId query int64 true "图id"
// @Success      200 {string} string "SVG文件内容"
// @Router       /topoFile/inlineGraphSvg [get]
func (ctrl *TopoGraphController) inlineGraphSvg(ctx *gin.Context) {
	graphId := ctx.Query("graphId")
	graph, err := ctrl.topoGraphService.GetByIds(ctx, []string{graphId})
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	if len(graph) == 0 {
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBusinessCode, "图形不存在"), nil)
		return
	}
	gId, _ := strconv.ParseInt(graph[0].ID, 10, 64)
	file, err := ctrl.srv.TopoFileService().GetByVersionAndType(ctx, gId, graph[0].CurrentVersion, enums.TopoFileTypeSVG)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	if file == nil {
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBusinessCode, "当前版本没有SVG文件"), nil)
		return
	}
	_, err = os.Stat(converter.StringValue(file.FilePath))
	if err != nil {
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBusinessCode, "文件不存在"), nil)
		return
	}
	ctx.File(converter.StringValue(file.FilePath))
}

func (ctrl *TopoGraphController) getGraphList(ctx *gin.Context) {
	drawType := ctx.Query("drawType")
	list, err := ctrl.srv.TopoGraphService().GetGraphList(ctx, drawType)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, list)
}

// 查询馈线下的图形信息
// @Summary 查询馈线下的图形信息
// @Description 根据馈线ID和图形名称查询馈线下的图形树
// @Tags 拓扑图管理
// @Accept json
// @Produce json
// @Param request body object{feederId=string,name=string} true "查询条件"
// @Success 200 {object} response.DasResponse{data=api.TopoGraphVOTree} "查询成功"
// @Failure 400 {object} response.DasResponse "请求错误"
// @Failure 500 {object} response.DasResponse "内部服务器错误"
// @Router /topoGraph/queryGraphInfoByFeeder [post]
func (ctrl *TopoGraphController) queryGraphInfoByFeeder(c *gin.Context) {
	var req struct {
		// GraphName 图形名称，支持模糊查询
		Name string `json:"name"`
		// FeederId 目录ID，用于筛选指定目录下的拓扑图
		FeederId string `json:"feederId"`
	}
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBind, "%s", err.Error()), nil)
		return
	}
	tree, err := ctrl.topoGraphService.QueryGraphInfoByFeeder(c, req.FeederId, req.Name)
	if err != nil {
		response.WriteDasResponse(c, err, nil)
		return
	}

	response.WriteDasResponse(c, nil, tree)
}

// 绑定USF文件到台账
// @Summary 绑定USF文件到台账
// @Description 将指定USF文件绑定到台账
// @Tags 拓扑图管理
// @Accept json
// @Produce json
// @Param request body api.BindUsfFileToLedgerReq true "绑定请求参数"
// @Success 200 {object} response.DasResponse{data=bool} "绑定成功"
// @Failure 400 {object} response.DasResponse "请求错误"
// @Failure 500 {object} response.DasResponse "内部服务器错误"
// @Router /topoGraph/bindUsfFileToLedger [post]
func (ctrl *TopoGraphController) bindUsfFileToLedger(c *gin.Context) {
	var req api.BindUsfFileToLedgerReq
	if err := c.ShouldBind(&req); err != nil {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBind, "%s", err.Error()), nil)
		return
	}
	// 设置默认值
	if req.UpdateBy == "" {
		req.UpdateBy = "System"
	}

	// 调用service
	err := ctrl.topoGraphService.BindUsfFileToLedger(c, &req)
	if err != nil {
		response.WriteDasResponse(c, err, nil)
		return
	}
	response.WriteDasResponse(c, nil, true)
}

// 台账收资成图
// @Summary 台账收资成图
// @Description 基于台账数据生成专变区域拓扑图
// @Tags 拓扑图管理
// @Accept json
// @Produce json
// @Param request body api.GenerateDedicatedAreaDiagramReq true "生成请求参数"
// @Success 200 {object} response.DasResponse{data=bool} "生成成功"
// @Failure 400 {object} response.DasResponse "请求错误"
// @Failure 500 {object} response.DasResponse "内部服务器错误"
// @Router /topoGraph/generateDedicatedAreaDiagram [post]
func (ctrl *TopoGraphController) generateDedicatedAreaDiagram(c *gin.Context) {
	var req api.GenerateDedicatedAreaDiagramReq
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBind, "%s", err.Error()), nil)
		return
	}
	err := ctrl.topoGraphService.GenerateDedicatedAreaDiagram(c, &req)
	if err != nil {
		response.WriteDasResponse(c, err, false)
		return
	}

	response.WriteDasResponse(c, nil, true)
}

// 馈线平衡图生成
// @Summary 馈线平衡图生成
// @Description 基于馈线数据生成馈线平衡图
// @Tags 拓扑图管理
// @Accept json
// @Produce json
// @Param request body api.GenerateFeederBalanceDiagramReq true "生成请求参数"
// @Success 200 {object} response.DasResponse{data=bool} "生成成功"
// @Failure 400 {object} response.DasResponse "请求错误"
// @Failure 500 {object} response.DasResponse "内部服务器错误"
// @Router /topoGraph/generateFeederBalanceDiagram [post]
func (ctrl *TopoGraphController) generateFeederBalanceDiagram(c *gin.Context) {
	var req api.GenerateFeederBalanceDiagramReq
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBind, "%s", err.Error()), nil)
		return
	}
	err := ctrl.topoGraphService.GenerateFeederBalanceDiagram(c, &req)
	if err != nil {
		response.WriteDasResponse(c, err, false)
		return
	}

	response.WriteDasResponse(c, nil, true)
}

// 根据图形ID获取图形信息
// @Summary 根据图形ID获取图形信息
// @Description 根据图形ID查询单个图形详细信息
// @Tags 拓扑图管理
// @Accept json
// @Produce json
// @Param graphId query string true "图形ID"
// @Success 200 {object} response.DasResponse{data=api.TopoGraphVO} "查询成功"
// @Failure 400 {object} response.DasResponse "请求错误"
// @Failure 500 {object} response.DasResponse "内部服务器错误"
// @Router /topoGraph/getGraphInfoByGraphId [get]
func (ctrl *TopoGraphController) getGraphInfoByGraphId(c *gin.Context) {
	graphId := c.Query("graphId")
	if graphId == "" {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBusinessCode, "图形ID不能为空"), nil)
		return
	}
	graphs, err := ctrl.topoGraphService.GetByIds(c, []string{graphId})
	if err != nil {
		response.WriteDasResponse(c, err, nil)
		return
	}
	if len(graphs) == 0 {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBusinessCode, "图形不存在"), nil)
		return
	}
	response.WriteDasResponse(c, nil, graphs[0])
}
