package scada

import (
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayxglossary"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayxtype"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
	"reflect"
	"strconv"
)

type scadaYxTypeController struct {
	//注入服务
	scadaYxTypeService srv_interface.ScadaYxTypeService
}

func newScadaYxTypeController(srv srv_interface.ScadaYxTypeService) *scadaYxTypeController {
	return &scadaYxTypeController{
		scadaYxTypeService: srv,
	}
}

func InstallScadaYxTypeRouter(router *gin.Engine) {
	g := router.Group("/config/param/scadaYxType")
	scadaYxTypeCtrl := newScadaYxTypeController(service.NewService().ScadaYxTypeService())
	g.POST("/add", scadaYxTypeCtrl.Add)
	g.POST("/addTypeAndGlossary", scadaYxTypeCtrl.AddTypeAndGlossary)
	g.PATCH("", scadaYxTypeCtrl.Update)
	g.POST("/updateTypeAndGlossary", scadaYxTypeCtrl.UpdateTypeAndGlossary)
	g.DELETE("/delete", scadaYxTypeCtrl.Delete)
	g.POST("/batchDelete", scadaYxTypeCtrl.BatchDelete)
	g.GET("/searchGlossary", scadaYxTypeCtrl.SearchGlossary)
	g.GET("/list", scadaYxTypeCtrl.List)
	g.GET("/page", scadaYxTypeCtrl.Page)
	g.GET("/excelExport", scadaYxTypeCtrl.ExcelExport)
	g.GET("/excelImport", scadaYxTypeCtrl.ExcelImport)
	g2 := router.Group("/config/scada/yxType")
	g2.GET("/list", scadaYxTypeCtrl.List)
}

// Add godoc
// @Summary      新增遥信点类型配置信息
// @Description  新增遥信点类型配置信息
// @Tags         遥信点类型管理
// @Accept       json
// @Produce      json
// @Param        acqYxType body tscadayxtype.TScadaYxType true "scadaYxType"
// @Success      200 {object}
// @Router       /config/param/scadaYxType/add [post]
func (ctrl scadaYxTypeController) Add(context *gin.Context) {
	var scadaYxType tscadayxtype.TScadaYxType
	if err := context.ShouldBindBodyWithJSON(&scadaYxType); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.scadaYxTypeService.Add(context, &scadaYxType)
	response.WriteYfkResponse(context, err, res)
}

// AddTypeAndGlossary godoc
// @Summary      新增遥信点类型配置信息及术语配置信息
// @Description  新增遥信点类型配置信息及术语配置信息
// @Tags         遥信点类型管理
// @Accept       json
// @Produce      json
// @Param        acqYxType body scada_api.ScadaYxTypeDto true "scadaYxTypeDto"
// @Success      200 {object}
// @Router       /config/param/scadaYxType/addTypeAndGlossary [post]
func (ctrl scadaYxTypeController) AddTypeAndGlossary(context *gin.Context) {
	var scadaYxTypeDTO scada_api.ScadaYxTypeDto
	if err := context.ShouldBindBodyWithJSON(&scadaYxTypeDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.scadaYxTypeService.AddTypeAndGlossary(context, &scadaYxTypeDTO)
	response.WriteYfkResponse(context, err, res)
}

// Update godoc
// @Summary      更新遥信点类型配置信息
// @Description  更新遥信点类型配置信息
// @Tags         遥信点类型管理
// @Accept       json
// @Produce      json
// @Param        acqYxType body tscadayxtype.TScadaYxType true "scadaYxType"
// @Success      200 {object}
// @Router       /config/param/scadaYxType/update [patch]
func (ctrl scadaYxTypeController) Update(context *gin.Context) {
	var scadaYxType tscadayxtype.TScadaYxType
	if err := context.ShouldBindBodyWithJSON(&scadaYxType); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.scadaYxTypeService.Update(context, &scadaYxType)
	response.WriteYfkResponse(context, err, res)
}

// UpdateTypeAndGlossary godoc
// @Summary      更新遥信点类型配置信息及术语配置信息
// @Description  更新遥信点类型配置信息及术语配置信息
// @Tags         遥信点类型管理
// @Accept       json
// @Produce      json
// @Param        acqYxType body scada_api.ScadaYxTypeDto true "scadaYxTypeDto"
// @Success      200 {object}
// @Router       /config/param/scadaYxType/updateTypeAndGlossary [post]
func (ctrl scadaYxTypeController) UpdateTypeAndGlossary(context *gin.Context) {
	var scadaYxTypeDTO scada_api.ScadaYxTypeDto
	if err := context.ShouldBindBodyWithJSON(&scadaYxTypeDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.scadaYxTypeService.UpdateTypeAndGlossary(context, &scadaYxTypeDTO)
	response.WriteYfkResponse(context, err, res)
}

// Delete godoc
// @Summary      删除遥信点类型配置信息
// @Description  删除遥信点类型配置信息
// @Tags         遥信点类型管理
// @Accept       json
// @Produce      json
// @Param        id query string true "id"
// @Success      200 {object}
// @Router       /config/param/scadaYxType/delete [delete]
func (ctrl scadaYxTypeController) Delete(context *gin.Context) {
	id := context.Query("id")
	if id == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrValidation, "参数错误"), nil)
		return
	}
	res, err := ctrl.scadaYxTypeService.Delete(context, id)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// BatchDelete godoc
// @Summary      批量删除遥信点类型配置信息
// @Description  批量删除遥信点类型配置信息
// @Tags         遥信点类型管理
// @Accept       json
// @Produce      json
// @Param        deleteDTO body api.BatchDeleteMridsDTO true "deleteDTO"
// @Success      200 {object}
// @Router       /config/param/scadaYxType/batchDelete [post]
func (ctrl scadaYxTypeController) BatchDelete(context *gin.Context) {
	var deleteDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&deleteDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.scadaYxTypeService.BatchDelete(context, deleteDTO.MridList)
	response.WriteYfkResponse(context, err, res)
}

// SearchGlossary godoc
// @Summary      查询遥信点类型配置信息的术语配置信息
// @Description  查询遥信点类型配置信息的术语配置信息
// @Tags         遥信点类型管理
// @Accept       json
// @Produce      json
// @Param        id query string true "id"
// @Success      200 {object}
// @Router       /config/param/scadaYxType/searchGlossary [get]
func (ctrl scadaYxTypeController) SearchGlossary(context *gin.Context) {
	id := context.Query("id")
	if id == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrValidation, "参数错误"), nil)
		return
	}
	var idInt int64
	idInt, _ = strconv.ParseInt(id, 10, 64)
	res, err := ctrl.scadaYxTypeService.SearchGlossary(context, idInt)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// List godoc
// @Summary      查询遥信点类型配置信息列表
// @Description  查询遥信点类型配置信息列表
// @Tags         遥信点类型管理
// @Accept       json
// @Produce      json
// @Param        keyword query string true "keyword"
// @Success      200 {object}
// @Router       /config/param/scadaYxType/list [get]
func (ctrl scadaYxTypeController) List(context *gin.Context) {
	keyword := context.Query("keyword")
	res, err := ctrl.scadaYxTypeService.List(context, keyword)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// Page godoc
// @Summary      查询遥信点类型配置信息分页列表
// @Description  查询遥信点类型配置信息分页列表
// @Tags         遥信点类型管理
// @Accept       json
// @Produce      json
// @Param        page query int true "page"
// @Param        size query int true "size"
// @Param        keyword query string true "keyword"
// @Success      200 {object}
// @Router       /config/param/scadaYxType/page [get]
func (ctrl scadaYxTypeController) Page(context *gin.Context) {
	var scadaYcTypePageDTO scada_api.ScadaYcTypePageDTO
	if err := context.ShouldBindQuery(&scadaYcTypePageDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, total, err := ctrl.scadaYxTypeService.Page(context, scadaYcTypePageDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res, response.WithYfkResponsePage(int(*scadaYcTypePageDTO.Rows), total))
}

// ExcelExport godoc
// @Summary      导出遥信点类型配置信息Excel
// @Description  导出遥信点类型配置信息Excel
// @Tags         遥信点类型管理
// @Accept       json
// @Produce      json
// @Param        fileName query string true "fileName"
// @Param        fileType query string true "fileType"
// @Success      200 {object}
// @Router       /config/param/scadaYxType/excelExport [get]
func (ctrl scadaYxTypeController) ExcelExport(context *gin.Context) {
	fileName := context.Query("fileName")
	fileType := context.Query("fileType") // csv, xls, xlsx

	// 1. 查询类型表数据（ID > 10000）
	scadaYxTypeList, _ := ctrl.scadaYxTypeService.List(context, "")

	// 2. 查询术语配置表数据
	var scadaYxGlossaryList []*tscadayxglossary.TScadaYxGlossary
	if len(scadaYxTypeList) > 0 {
		// 提取所有类型ID
		var typeIds []int64
		for _, t := range scadaYxTypeList {
			typeIds = append(typeIds, t.ID)
		}
		scadaYxGlossaryList, _ = ctrl.scadaYxTypeService.SearchGlossaryList(context, typeIds)
	}
	// 4. 生成文件名
	if fileName == "" {
		fileName = utils.DatedExportFileName(context, "遥测类型及术语配置", "TelemetryTypeAndTermConfig")
	} else if fileType != "" {
		fileName = fileName + "." + fileType
	} else {
		fileName = fileName + ".xlsx"
	}

	// 5. 配置多 Sheet 导出
	configs := []utils.MultiSheetExportConfig{
		{
			SheetName: "遥测类型",
			Headers:   []string{"ID", "Name", "Description"},
			Titles:    []string{"唯一标识", "类型名称", "类型说明"},
			Data:      scadaYxTypeList,
		},
		{
			SheetName: "术语配置",
			Headers:   []string{"ID", "Type", "Value", "Term"},
			Titles:    []string{"唯一标识", "类型ID", "点值", "术语"},
			Data:      scadaYxGlossaryList,
		},
	}

	// 6. 执行导出
	if err := utils.ExportMultiSheetWithConfig(context, configs, fileName); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
}

// ExcelImport godoc
// @Summary      导入遥信点类型配置信息Excel
// @Description  导入遥信点类型配置信息Excel
// @Tags         遥信点类型管理
// @Accept       json
// @Produce      json
// @Param        file query string true "file"
// @Success      200 {object}
// @Router       /config/param/scadaYxType/excelImport [post]
func (ctrl scadaYxTypeController) ExcelImport(context *gin.Context) {
	// 1. 获取上传文件
	file, err := context.FormFile("file")
	if err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "文件上传失败"), nil)
		return
	}

	// 3. 验证文件类型
	if err := utils.ValidateFileType(file); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}

	// 4. 定义导入配置
	configs := []utils.MultiSheetImportConfig{
		{
			SheetName:  "遥测类型",
			Headers:    []string{"ID", "Name", "Description"},
			Titles:     []string{"唯一标识", "类型名称", "类型说明"},
			TargetType: reflect.TypeOf(tscadayxtype.TScadaYxType{}),
			IsLeader:   true, // 主表
		},
		{
			SheetName:  "术语配置",
			Headers:    []string{"ID", "Type", "Value", "Term"},
			Titles:     []string{"唯一标识", "类型ID", "点值", "术语"},
			TargetType: reflect.TypeOf(tscadayxglossary.TScadaYxGlossary{}),
			IsLeader:   false, // 从表
		},
	}

	// 5. 多 Sheet 导入解析
	results, err := utils.ImportMultiSheetWithValidation(file, configs)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}

	// 6. 获取解析结果
	var typeList []*tscadayxtype.TScadaYxType
	var glossaryList []*tscadayxglossary.TScadaYxGlossary

	if len(results) > 0 && results[0].Data != nil {
		typeList = results[0].Data.([]*tscadayxtype.TScadaYxType)
	}
	if len(results) > 1 && results[1].Data != nil {
		glossaryList = results[1].Data.([]*tscadayxglossary.TScadaYxGlossary)
	}

	// 7. 检查是否有数据
	if len(typeList) == 0 && len(glossaryList) == 0 {
		response.WriteYfkResponse(context, nil, "没有需要新增或者更新的数据")
		return
	}

	// 8. 获取数据库现有数据用于校验
	existingTypes, _ := ctrl.scadaYxTypeService.List(context, "")
	existingTypeIds := make(map[int64]bool)
	existingTypeNames := make(map[string]bool)
	for _, t := range existingTypes {
		existingTypeIds[t.ID] = true
		existingTypeNames[t.Name] = true
	}

	// 9. 校验并处理遥测类型数据
	if len(typeList) > 0 {
		// 校验数据
		for _, item := range typeList {
			if item.ID <= 10000 {
				response.WriteYfkResponse(context, errors.New("导入失败：类型ID必须大于10000"), nil)
				return
			}
			if existingTypeNames[item.Name] {
				response.WriteYfkResponse(context, errors.New("导入失败：类型名称已存在"), nil)
				return
			}
		}
		// 根据导入模式处理
		// 增量更新：更新存在的，插入不存在的
		_, err := ctrl.scadaYxTypeService.ImportAndUpdate(context, typeList)
		if err != nil {
			response.WriteYfkResponse(context, err, nil)
			return
		}
	}

	// 10. 校验术语配置的类型ID是否存在
	if len(glossaryList) > 0 {
		for _, g := range glossaryList {
			if !existingTypeIds[int64(g.Type)] && g.Type > 0 {
				// 检查是否是本次导入的新类型
				found := false
				for _, t := range typeList {
					if t.ID == int64(g.Type) {
						found = true
						break
					}
				}
				if !found {
					response.WriteYfkResponse(context, errors.New("导入失败：术语配置中引用了不存在的量测类型"), nil)
					return
				}
			}
		}
	}

	// 11. 处理术语配置数据
	if len(glossaryList) > 0 {
		_, err := ctrl.scadaYxTypeService.ImportAndUpdateGlossary(context, glossaryList)
		if err != nil {
			response.WriteYfkResponse(context, err, nil)
			return
		}
	}
	// 12. 返回结果
	response.WriteYfkResponse(context, nil, "导入成功")
}
