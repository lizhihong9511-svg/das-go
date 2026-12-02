package scada

import (
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadaykglossary"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayktype"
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

type scadaYkTypeController struct {
	//注入服务
	scadaYkTypeService srv_interface.ScadaYkTypeService
}

func newScadaYkTypeController(srv srv_interface.ScadaYkTypeService) *scadaYkTypeController {
	return &scadaYkTypeController{
		scadaYkTypeService: srv,
	}
}

func InstallScadaYkTypeRouter(router *gin.Engine) {
	g := router.Group("/config/param/scadaYkType")
	scadaYkTypeCtrl := newScadaYkTypeController(service.NewService().ScadaYkTypeService())
	g.POST("", scadaYkTypeCtrl.Add)
	g.POST("/addTypeAndGlossary", scadaYkTypeCtrl.AddTypeAndGlossary)
	g.PATCH("", scadaYkTypeCtrl.Update)
	g.PATCH("/update", scadaYkTypeCtrl.UpdateAndGlossary)
	g.DELETE("/delete", scadaYkTypeCtrl.Delete)
	g.POST("/batchDelete", scadaYkTypeCtrl.BatchDelete)
	g.GET("/searchGlossary", scadaYkTypeCtrl.SearchGlossary)
	g.GET("/list", scadaYkTypeCtrl.List)
	g.GET("/page", scadaYkTypeCtrl.Page)
	g.GET("/excelExport", scadaYkTypeCtrl.ExcelExport)
	g.POST("/importExcel", scadaYkTypeCtrl.ImportExcel)
	g2 := router.Group("/config/scada/ykType")
	g2.GET("/list", scadaYkTypeCtrl.List)
}

// Add godoc
// @Summary      新增遥控点类型配置信息
// @Description  新增遥控点类型配置信息
// @Tags         yk点类型管理
// @Accept       json
// @Produce      json
// @Param        scadaYkType body tscadayktype.TScadaYkType true "scadaYkType"
// @Success      200 {object}
// @Router       /config/param/scadaYkType/add [post]
func (ctrl scadaYkTypeController) Add(context *gin.Context) {
	var scadaYkType tscadayktype.TScadaYkType
	if err := context.ShouldBindBodyWithJSON(&scadaYkType); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.scadaYkTypeService.Add(context, &scadaYkType)
	response.WriteYfkResponse(context, err, res)
}

// AddTypeAndGlossary godoc
// @Summary      新增遥控点类型配置信息及 glossary
// @Description  新增遥控点类型配置信息及 glossary
// @Tags         yk点类型管理
// @Accept       json
// @Produce      json
// @Param        scadaYkTypeDTO body scada_api.ScadaYkTypeDto true "scadaYkTypeDTO"
// @Success      200 {object}
// @Router       /config/param/scadaYkType/addTypeAndGlossary [post]
func (ctrl scadaYkTypeController) AddTypeAndGlossary(context *gin.Context) {
	var scadaYkTypeDTO scada_api.ScadaYkTypeDto
	if err := context.ShouldBindBodyWithJSON(&scadaYkTypeDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.scadaYkTypeService.AddTypeAndGlossary(context, &scadaYkTypeDTO)
	response.WriteYfkResponse(context, err, res)
}

// Update godoc
// @Summary      更新遥控点类型配置信息
// @Description  更新遥控点类型配置信息
// @Tags         yk点类型管理
// @Accept       json
// @Produce      json
// @Param        scadaYkType body tscadayktype.TScadaYkType true "scadaYkType"
// @Success      200 {object}
// @Router       /config/param/scadaYkType/update [patch]
func (ctrl scadaYkTypeController) Update(context *gin.Context) {
	var scadaYkType tscadayktype.TScadaYkType
	if err := context.ShouldBindBodyWithJSON(&scadaYkType); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.scadaYkTypeService.Update(context, &scadaYkType)
	response.WriteYfkResponse(context, err, res)
}

// UpdateAndGlossary godoc
// @Summary      更新遥控点类型配置信息及 glossary
// @Description  更新遥控点类型配置信息及 glossary
// @Tags         yk点类型管理
// @Accept       json
// @Produce      json
// @Param        scadaYkTypeDTO body scada_api.ScadaYkTypeDto true "scadaYkTypeDTO"
// @Success      200 {object}
// @Router       /config/param/scadaYkType/update [patch]
func (ctrl scadaYkTypeController) UpdateAndGlossary(context *gin.Context) {
	var scadaYkTypeDTO scada_api.ScadaYkTypeDto
	if err := context.ShouldBindBodyWithJSON(&scadaYkTypeDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.scadaYkTypeService.UpdateAndGlossary(context, &scadaYkTypeDTO)
	response.WriteYfkResponse(context, err, res)
}

// Delete godoc
// @Summary      删除遥控点类型配置信息
// @Description  删除遥控点类型配置信息
// @Tags         yk点类型管理
// @Accept       json
// @Produce      json
// @Param        id query string true "id"
// @Success      200 {object}
// @Router       /config/param/scadaYkType/delete [delete]
func (ctrl scadaYkTypeController) Delete(context *gin.Context) {
	id := context.Query("id")
	if id == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrValidation, "参数错误"), nil)
		return
	}
	res, err := ctrl.scadaYkTypeService.Delete(context, id)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// BatchDelete godoc
// @Summary      批量删除遥控点类型配置信息
// @Description  批量删除遥控点类型配置信息
// @Tags         yk点类型管理
// @Accept       json
// @Produce      json
// @Param        deleteDTO body api.BatchDeleteMridsDTO true "deleteDTO"
// @Success      200 {object}
// @Router       /config/param/scadaYkType/batchDelete [post]
func (ctrl scadaYkTypeController) BatchDelete(context *gin.Context) {
	var deleteDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&deleteDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.scadaYkTypeService.BatchDelete(context, deleteDTO.MridList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)

}

// SearchGlossary godoc
// @Summary      查询遥控点类型配置信息的 glossary
// @Description  查询遥控点类型配置信息的 glossary
// @Tags         yk点类型管理
// @Accept       json
// @Produce      json
// @Param        id query string true "id"
// @Success      200 {object}
// @Router       /config/param/scadaYkType/searchGlossary [get]
func (ctrl scadaYkTypeController) SearchGlossary(context *gin.Context) {
	id := context.Query("id")
	if id == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrValidation, "参数错误"), nil)
		return
	}
	var idInt int64
	idInt, _ = strconv.ParseInt(id, 10, 64)
	res, err := ctrl.scadaYkTypeService.SearchGlossary(context, idInt)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// List godoc
// @Summary      查询遥控点类型配置信息列表
// @Description  查询遥控点类型配置信息列表
// @Tags         yk点类型管理
// @Accept       json
// @Produce      json
// @Param        keyword query string true "keyword"
// @Success      200 {object}
// @Router       /config/param/scadaYkType/list [get]
func (ctrl scadaYkTypeController) List(context *gin.Context) {
	keyword := context.Query("keyword")
	res, err := ctrl.scadaYkTypeService.List(context, keyword)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// Page godoc
// @Summary      查询遥控点类型配置信息分页列表
// @Description  查询遥控点类型配置信息分页列表
// @Tags         yk点类型管理
// @Accept       json
// @Produce      json
// @Param        scadaYcTypePageDTO query scada_api.ScadaYcTypePageDTO true "scadaYcTypePageDTO"
// @Success      200 {object}
// @Router       /config/param/scadaYkType/page [get]
func (ctrl scadaYkTypeController) Page(context *gin.Context) {
	var scadaYcTypePageDTO scada_api.ScadaYcTypePageDTO
	if err := context.ShouldBindQuery(&scadaYcTypePageDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, total, err := ctrl.scadaYkTypeService.Page(context, scadaYcTypePageDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res, response.WithYfkResponsePage(int(*scadaYcTypePageDTO.Rows), total))
}

// ExcelExport godoc
// @Summary      导出遥控点类型配置信息Excel
// @Description  导出遥控点类型配置信息Excel
// @Tags         yk点类型管理
// @Accept       json
// @Produce      json
// @Param        fileName query string false "fileName"
// @Param        fileType query string false "fileType"Enums(csv, xls, xlsx)
// @Success      200 {object}
// @Router       /config/param/scadaYkType/excelExport [get]
func (ctrl scadaYkTypeController) ExcelExport(context *gin.Context) {
	fileName := context.Query("fileName")
	fileType := context.Query("fileType") // csv, xls, xlsx

	// 1. 查询类型表数据（ID > 10000）
	scadaYkTypeList, _ := ctrl.scadaYkTypeService.List(context, "")

	// 2. 查询术语配置表数据
	var scadaYkGlossaryList []*tscadaykglossary.TScadaYkGlossary
	if len(scadaYkTypeList) > 0 {
		// 提取所有类型ID
		var typeIds []int64
		for _, t := range scadaYkTypeList {
			typeIds = append(typeIds, int64(t.ID))
		}
		scadaYkGlossaryList, _ = ctrl.scadaYkTypeService.SearchGlossaryList(context, typeIds)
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
			Data:      scadaYkTypeList,
		},
		{
			SheetName: "术语配置",
			Headers:   []string{"ID", "Type", "Value", "Term"},
			Titles:    []string{"唯一标识", "类型ID", "点值", "术语"},
			Data:      scadaYkGlossaryList,
		},
	}

	// 6. 执行导出
	if err := utils.ExportMultiSheetWithConfig(context, configs, fileName); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
}

// ImportExcel godoc
// @Summary      导入遥控点类型配置信息Excel
// @Description  导入遥控点类型配置信息Excel
// @Tags         yk点类型管理
// @Accept       json
// @Produce      json
// @Param        file query string true "file"
// @Success      200 {object}
// @Router       /config/param/scadaYkType/importExcel [post]
func (ctrl scadaYkTypeController) ImportExcel(context *gin.Context) {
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
			TargetType: reflect.TypeOf(tscadayktype.TScadaYkType{}),
			IsLeader:   true, // 主表
		},
		{
			SheetName:  "术语配置",
			Headers:    []string{"ID", "Type", "Value", "Term"},
			Titles:     []string{"唯一标识", "类型ID", "点值", "术语"},
			TargetType: reflect.TypeOf(tscadaykglossary.TScadaYkGlossary{}),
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
	var typeList []*tscadayktype.TScadaYkType
	var glossaryList []*tscadaykglossary.TScadaYkGlossary

	if len(results) > 0 && results[0].Data != nil {
		typeList = results[0].Data.([]*tscadayktype.TScadaYkType)
	}
	if len(results) > 1 && results[1].Data != nil {
		glossaryList = results[1].Data.([]*tscadaykglossary.TScadaYkGlossary)
	}

	// 7. 检查是否有数据
	if len(typeList) == 0 && len(glossaryList) == 0 {
		response.WriteYfkResponse(context, nil, "没有需要新增或者更新的数据")
		return
	}

	// 8. 获取数据库现有数据用于校验
	existingTypes, _ := ctrl.scadaYkTypeService.List(context, "")
	existingTypeIds := make(map[int64]bool)
	existingTypeNames := make(map[string]bool)
	for _, t := range existingTypes {
		existingTypeIds[int64(t.ID)] = true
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
		_, err := ctrl.scadaYkTypeService.ImportAndUpdate(context, typeList)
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
		_, err := ctrl.scadaYkTypeService.ImportAndUpdateGlossary(context, glossaryList)
		if err != nil {
			response.WriteYfkResponse(context, err, nil)
			return
		}
	}
	// 12. 返回结果
	response.WriteYfkResponse(context, nil, "导入成功")
}
