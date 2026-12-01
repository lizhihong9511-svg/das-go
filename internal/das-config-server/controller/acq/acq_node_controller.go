package acq

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqnode"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
	"reflect"
	"time"
)

type AcqNodeController struct {
	acqNodeService srv_interface.AcqNodeService
}

func newAcqNodeController(srv srv_interface.AcqNodeService) *AcqNodeController {
	return &AcqNodeController{
		acqNodeService: srv,
	}
}

func InstallAcqNodeRouter(router *gin.Engine) {
	g := router.Group("/acq/node")
	acqNodeCtrl := newAcqNodeController(service.NewService().AcqService().AcqNodeService())
	g.POST("/add", acqNodeCtrl.Add)
	g.PATCH("/update", acqNodeCtrl.Update)
	g.DELETE("/delete", acqNodeCtrl.Delete)
	g.POST("/batchDelete", acqNodeCtrl.BatchDelete)
	g.GET("/list", acqNodeCtrl.List)
	g.GET("/page", acqNodeCtrl.Page)
	g.GET("/excelExport", acqNodeCtrl.ExcelExport)
	g.POST("/excelImport", acqNodeCtrl.ExcelImport)

}

// Add godoc
// @Summary      添加节点
// @Description  添加节点
// @Tags         acq-节点管理
// @Accept       json
// @Produce      json
// @Param        node body tacqnode.TacqNode true "Node"
// @Success      200 {object}
// @Router       /acq/node/add [post]
func (ctrl AcqNodeController) Add(context *gin.Context) {
	var node tacqnode.TacqNode
	if err := context.ShouldBindBodyWithJSON(&node); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqNodeService.Add(context, node)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// Update godoc
// @Summary      更新节点
// @Description  更新节点
// @Tags         acq-节点管理
// @Accept       json
// @Produce      json
// @Param        node body tacqnode.TacqNode true "Node"
// @Success      200 {object}
// @Router       /acq/node/update [patch]
func (ctrl AcqNodeController) Update(context *gin.Context) {
	var node tacqnode.TacqNode
	if err := context.ShouldBindBodyWithJSON(&node); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqNodeService.Update(context, node)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// Delete godoc
// @Summary      删除节点
// @Description  删除节点
// @Tags         acq-节点管理
// @Accept       json
// @Produce      json
// @Param        id query string true "Id"
// @Success      200 {object}
// @Router       /acq/node/delete [delete]
func (ctrl AcqNodeController) Delete(context *gin.Context) {
	id := context.Query("id")
	res, err := ctrl.acqNodeService.Delete(context, id)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)

}

// BatchDelete godoc
// @Summary      批量删除节点
// @Description  批量删除节点
// @Tags         acq-节点管理
// @Accept       json
// @Produce      json
// @Param        idList body api.BatchDeleteMridsDTO true "IdList"
// @Success      200 {object}
// @Router       /acq/node/batchDelete [post]
func (ctrl AcqNodeController) BatchDelete(context *gin.Context) {
	var batchDeleteIdListDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&batchDeleteIdListDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.acqNodeService.BatchDelete(context, batchDeleteIdListDTO.IdList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)

}

// List godoc
// @Summary      节点列表
// @Description  节点列表
// @Tags         acq-节点管理
// @Accept       json
// @Produce      json
// @Success      200 {object}
// @Router       /acq/node/list [get]
func (ctrl AcqNodeController) List(context *gin.Context) {
	res, err := ctrl.acqNodeService.List(context)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)

}

// Page godoc
// @Summary      节点分页列表
// @Description  节点分页列表
// @Tags         acq-节点管理
// @Accept       json
// @Produce      json
// @Success      200 {object}
// @Router       /acq/node/page [get]
func (ctrl AcqNodeController) Page(context *gin.Context) {
	var pageDto acq.AcqPointPageQueryDTO
	if err := context.ShouldBindQuery(&pageDto); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, total, err := ctrl.acqNodeService.Page(context, pageDto)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	var pageVo common.PageVO
	pageVo.Total = total
	pageVo.Records = res
	pageVo.Current = *pageDto.Page
	pageVo.Size = *pageDto.Rows
	pageVo.Pages = int64(int(total) / int(*pageDto.Rows))
	response.WriteYfkResponse(context, err, pageVo, response.WithYfkResponsePage(int(*pageDto.Rows), int(total)))
}

// ExcelExport godoc
// @Summary      节点数据导出
// @Description  节点数据导出
// @Tags         acq-节点管理
// @Accept       json
// @Produce      json
// @Success      200 {object}
// @Router       /acq/node/excelExport [get]
func (ctrl AcqNodeController) ExcelExport(context *gin.Context) {
	list, err := ctrl.acqNodeService.List(context)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	log.Infof("导出acqNode数据%d条", len(list))
	// 配置 Excel
	config := &utils.ExcelConfig{
		SheetName:  "acqNode数据",
		AutoFilter: true,
		FreezePane: "A2",
		Headers: []utils.ExcelHeader{
			{Field: "Mrid", Title: "唯一编号", Width: 25},
			{Field: "Name", Title: "节点名", Width: 20},
			{Field: "Ip", Title: "节点IP地址", Width: 20},
			{Field: "OnlineFlag", Title: "是否在线", Width: 30},
			{Field: "CjsrvCounts", Title: "采集服务个数", Width: 20},
		},
	}
	// 导出
	excelUtil := utils.NewExcelUtil(config)
	fileName := utils.ResolveExportFileName(
		context,
		fmt.Sprintf("acqNode_%s.xlsx", time.Now().Format("20060102")),
		fmt.Sprintf("AcqNode_%s.xlsx", time.Now().Format("20060102")),
	)
	if err := excelUtil.Export(context, list, fileName); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(500, err.Error()), nil)
		return
	}
	response.WriteYfkResponse(context, nil, true)
}

// ExcelImport godoc
// @Summary      节点数据导入
// @Description  节点数据导入
// @Tags         acq-节点管理
// @Accept       json
// @Produce      json
// @Success      200 {object}
// @Router       /acq/node/excelImport [post]
func (ctrl AcqNodeController) ExcelImport(context *gin.Context) {
	// 获取上传的文件
	file, err := context.FormFile("file")
	if err != nil {
		response.WriteYfkResponse(context, errors.WithCode(400, "请上传文件"), nil)
		return
	}
	// 配置导入规则
	config := &utils.ExcelConfig{
		SheetName:    "acqNode数据",
		DataStartRow: 2,
		Headers: []utils.ExcelHeader{
			{Field: "Mrid", Title: "唯一编号", Required: true, Width: 25},
			{Field: "Name", Title: "RTU名称", Required: true, Width: 20},
			{Field: "Ip", Title: "节点IP地址", Width: 20},
			{Field: "OnlineFlag", Title: "是否在线", Width: 30},
			{Field: "CjsrvCounts", Title: "采集服务个数", Width: 20},
		},
	}
	// 导入
	excelUtil := utils.NewExcelUtil(config)
	result, err := excelUtil.Import(file, reflect.TypeOf(tacqnode.TacqNode{}))
	if err != nil {
		if importErr, ok := err.(*utils.ImportError); ok {
			context.JSON(400, gin.H{
				"code":    400,
				"message": importErr.Error(),
				"errors":  importErr.Errors,
			})
			return
		}
		response.WriteYfkResponse(context, errors.WithCode(500, err.Error()), nil)
		return
	}
	acqNodeList := result.([]tacqnode.TacqNode)
	res, err := ctrl.acqNodeService.BatchCreateOrUpdate(context, acqNodeList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}
