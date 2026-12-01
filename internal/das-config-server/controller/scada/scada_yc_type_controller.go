package scada

import (
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadaycglossary"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayctype"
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

type scadaYcTypeController struct {
	//注入服务
	scadaYcTypeService srv_interface.ScadaYcTypeService
}

func newScadaYcTypeController(srv srv_interface.ScadaYcTypeService) *scadaYcTypeController {
	return &scadaYcTypeController{
		scadaYcTypeService: srv,
	}
}

func InstallScadaYcTypeRouter(router *gin.Engine) {
	g := router.Group("/config/param/scadaYcType")
	scadaYcTypeCtrl := newScadaYcTypeController(service.NewService().ScadaYcTypeService())
	g.POST("/add", scadaYcTypeCtrl.Add)
	g.POST("/addTypeAndGlossary", scadaYcTypeCtrl.AddTypeAndGlossary)
	g.PATCH("", scadaYcTypeCtrl.Update)
	g.PATCH("update", scadaYcTypeCtrl.UpdateTypeAndGlossary)
	g.DELETE("delete", scadaYcTypeCtrl.Delete)
	g.POST("batchDelete", scadaYcTypeCtrl.BatchDelete)
	g.GET("searchGlossary", scadaYcTypeCtrl.SearchGlossary)
	g.GET("list", scadaYcTypeCtrl.List)
	g.GET("page", scadaYcTypeCtrl.Page)
	g.GET("excelExport", scadaYcTypeCtrl.ExcelExport)
	g.POST("excelImport", scadaYcTypeCtrl.ExcelImport)
	g2 := router.Group("/config/scada/ycType")
	g2.GET("/list", scadaYcTypeCtrl.List)
}

// Add godoc
// @Summary      新增遥测类型配置信息
// @Description  新增遥测类型配置信息
// @Tags         yc点类型管理
// @Accept       json
// @Produce      json
// @Param        acqYc body tscadayctype.TScadaYcType true "yc"
// @Success      200 {object}
// @Router       /config/param/scadaYcType/add [post]
func (ctrl scadaYcTypeController) Add(context *gin.Context) {
	var scadaYcType tscadayctype.TScadaYcType
	if err := context.ShouldBindBodyWithJSON(&scadaYcType); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.scadaYcTypeService.Add(context, &scadaYcType)
	response.WriteYfkResponse(context, err, res)
}

// AddTypeAndGlossary godoc
// @Summary      新增遥测类型配置信息及 glossary
// @Description  新增遥测类型配置信息及 glossary
// @Tags         yc点类型管理
// @Accept       json
// @Produce      json
// @Param        acqYc body scada_api.ScadaYcTypeDTO true "yc"
// @Success      200 {object}
// @Router       /config/param/scadaYcType/addTypeAndGlossary [post]
func (ctrl scadaYcTypeController) AddTypeAndGlossary(context *gin.Context) {
	var scadaYcTypeDTO scada_api.ScadaYcTypeDTO
	if err := context.ShouldBindBodyWithJSON(&scadaYcTypeDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.scadaYcTypeService.AddTypeAndGlossary(context, &scadaYcTypeDTO)
	response.WriteYfkResponse(context, err, res)
}

// Update godoc
// @Summary      更新遥测类型配置信息
// @Description  更新遥测类型配置信息
// @Tags         yc点类型管理
// @Accept       json
// @Produce      json
// @Param        acqYc body tscadayctype.TScadaYcType true "yc"
// @Success      200 {object}
// @Router       /config/param/scadaYcType/update [patch]
func (ctrl scadaYcTypeController) Update(context *gin.Context) {
	var scadaYcType tscadayctype.TScadaYcType
	if err := context.ShouldBindBodyWithJSON(&scadaYcType); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.scadaYcTypeService.Update(context, &scadaYcType)
	response.WriteYfkResponse(context, err, res)
}

// UpdateTypeAndGlossary godoc
// @Summary      更新遥测类型配置信息及 glossary
// @Description  更新遥测类型配置信息及 glossary
// @Tags         yc点类型管理
// @Accept       json
// @Produce      json
// @Param        acqYc body scada_api.ScadaYcTypeDTO true "yc"
// @Success      200 {object}
// @Router       /config/param/scadaYcType/update [patch]
func (ctrl scadaYcTypeController) UpdateTypeAndGlossary(context *gin.Context) {
	var scadaYcTypeDTO scada_api.ScadaYcTypeDTO
	if err := context.ShouldBindBodyWithJSON(&scadaYcTypeDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.scadaYcTypeService.UpdateTypeAndGlossary(context, &scadaYcTypeDTO)
	response.WriteYfkResponse(context, err, res)
}

// Delete godoc
// @Summary      删除遥测类型配置信息
// @Description  删除遥测类型配置信息
// @Tags         yc点类型管理
// @Accept       json
// @Produce      json
// @Param        id query string true "id"
// @Success      200 {object}
// @Router       /config/param/scadaYcType/delete [delete]
func (ctrl scadaYcTypeController) Delete(context *gin.Context) {
	id := context.Query("id")
	if id == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrValidation, "参数错误"), nil)
		return
	}
	res, err := ctrl.scadaYcTypeService.Delete(context, id)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// BatchDelete godoc
// @Summary      批量删除遥测类型配置信息
// @Description  批量删除遥测类型配置信息
// @Tags         yc点类型管理
// @Accept       json
// @Produce      json
// @Param        deleteDTO body api.BatchDeleteMridsDTO true "deleteDTO"
// @Success      200 {object}
// @Router       /config/param/scadaYcType/batchDelete [post]
func (ctrl scadaYcTypeController) BatchDelete(context *gin.Context) {
	var deleteDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&deleteDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.scadaYcTypeService.BatchDelete(context, deleteDTO.MridList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// SearchGlossary godoc
// @Summary      查询遥测类型配置信息的术语配置
// @Description  查询遥测类型配置信息的术语配置
// @Tags         yc点类型管理
// @Accept       json
// @Produce      json
// @Param        id query string true "id"
// @Success      200 {object}
// @Router       /config/param/scadaYcType/searchGlossary [get]
func (ctrl scadaYcTypeController) SearchGlossary(context *gin.Context) {
	id := context.Query("id")
	if id == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrValidation, "参数错误"), nil)
		return
	}
	var idInt int64
	idInt, _ = strconv.ParseInt(id, 10, 64)
	res, err := ctrl.scadaYcTypeService.SearchGlossary(context, idInt)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// List godoc
// @Summary      查询遥测类型配置信息列表
// @Description  查询遥测类型配置信息列表
// @Tags         yc点类型管理
// @Accept       json
// @Produce      json
// @Param        keyword query string true "keyword"
// @Success      200 {object}
// @Router       /config/param/scadaYcType/list [get]
func (ctrl scadaYcTypeController) List(context *gin.Context) {
	keyword := context.Query("keyword")
	res, err := ctrl.scadaYcTypeService.List(context, keyword)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// Page godoc
// @Summary      查询遥测类型配置信息分页列表
// @Description  查询遥测类型配置信息分页列表
// @Tags         yc点类型管理
// @Accept       json
// @Produce      json
// @Param        page query int true "page"
// @Param        size query int true "size"
// @Param        keyword query string true "keyword"
// @Success      200 {object}
// @Router       /config/param/scadaYcType/page [get]
func (ctrl scadaYcTypeController) Page(context *gin.Context) {
	var scadaYcTypePageDTO scada_api.ScadaYcTypePageDTO
	if err := context.ShouldBindQuery(&scadaYcTypePageDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, total, err := ctrl.scadaYcTypeService.Page(context, scadaYcTypePageDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res, response.WithYfkResponsePage(int(*scadaYcTypePageDTO.Rows), total))
}

// ExcelExport godoc
// @Summary      导出遥测类型配置信息
// @Description  导出遥测类型配置信息
// @Tags         yc点类型管理
// @Accept       json
// @Produce      json
// @Param        fileName query string true "fileName"
// @Param        fileType query string true "fileType"
// @Success      200 {object}
// @Router       /config/param/scadaYcType/excelExport [get]
func (ctrl scadaYcTypeController) ExcelExport(context *gin.Context) {
	fileName := context.Query("fileName")
	fileType := context.Query("fileType") // csv, xls, xlsx

	// 1. 查询类型表数据（ID > 10000）
	scadaYcTypeList, _ := ctrl.scadaYcTypeService.List(context, "")

	// 2. 查询术语配置表数据
	var scadaYcGlossaryList []*tscadaycglossary.TScadaYcGlossary
	if len(scadaYcTypeList) > 0 {
		// 提取所有类型ID
		var typeIds []int64
		for _, t := range scadaYcTypeList {
			typeIds = append(typeIds, t.ID)
		}
		scadaYcGlossaryList, _ = ctrl.scadaYcTypeService.SearchGlossaryList(context, typeIds)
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
			Data:      scadaYcTypeList,
		},
		{
			SheetName: "术语配置",
			Headers:   []string{"ID", "Type", "Almtype", "Term"},
			Titles:    []string{"唯一标识", "类型ID", "告警类型", "术语"},
			Data:      scadaYcGlossaryList,
		},
	}

	// 6. 执行导出
	if err := utils.ExportMultiSheetWithConfig(context, configs, fileName); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
}

func (ctrl *scadaYcTypeController) ExcelImport(context *gin.Context) {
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
			TargetType: reflect.TypeOf(tscadayctype.TScadaYcType{}),
			IsLeader:   true, // 主表
		},
		{
			SheetName:  "术语配置",
			Headers:    []string{"ID", "Type", "Almtype", "Term"},
			Titles:     []string{"唯一标识", "类型ID", "告警类型", "术语"},
			TargetType: reflect.TypeOf(tscadaycglossary.TScadaYcGlossary{}),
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
	var typeList []*tscadayctype.TScadaYcType
	var glossaryList []*tscadaycglossary.TScadaYcGlossary

	if len(results) > 0 && results[0].Data != nil {
		typeList = results[0].Data.([]*tscadayctype.TScadaYcType)
	}
	if len(results) > 1 && results[1].Data != nil {
		glossaryList = results[1].Data.([]*tscadaycglossary.TScadaYcGlossary)
	}

	// 7. 检查是否有数据
	if len(typeList) == 0 && len(glossaryList) == 0 {
		response.WriteYfkResponse(context, nil, "没有需要新增或者更新的数据")
		return
	}

	// 8. 获取数据库现有数据用于校验
	existingTypes, _ := ctrl.scadaYcTypeService.List(context, "")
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
		_, err := ctrl.scadaYcTypeService.ImportAndUpdate(context, typeList)
		if err != nil {
			response.WriteYfkResponse(context, err, nil)
			return
		}
	}

	// 10. 校验术语配置的类型ID是否存在
	if len(glossaryList) > 0 {
		for _, g := range glossaryList {
			if !existingTypeIds[g.Type] && g.Type > 0 {
				// 检查是否是本次导入的新类型
				found := false
				for _, t := range typeList {
					if t.ID == g.Type {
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
		_, err := ctrl.scadaYcTypeService.ImportAndUpdateGlossary(context, glossaryList)
		if err != nil {
			response.WriteYfkResponse(context, err, nil)
			return
		}
	}
	// 12. 返回结果
	response.WriteYfkResponse(context, nil, "导入成功")
}
