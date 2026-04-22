package baseType

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasestationtype"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
	"reflect"
	"strconv"
	"time"
)

type stationTypeController struct {
	//注入服务
	stationTypeService srv_interface.StationTypeService
}

func newStationTypeController(srv srv_interface.StationTypeService) *stationTypeController {
	return &stationTypeController{
		stationTypeService: srv,
	}
}

func InstallStationTypeRouter(router *gin.Engine) {
	g := router.Group("/config/param/base/station/type")
	stationTypeCtrl := newStationTypeController(service.NewService().StationTypeService())
	g.POST("/add", stationTypeCtrl.Add)
	g.PATCH("/update", stationTypeCtrl.Update)
	g.DELETE("/delete", stationTypeCtrl.Delete)
	g.POST("/batchDelete", stationTypeCtrl.BatchDelete)
	g.GET("/list", stationTypeCtrl.List)
	g.GET("/page", stationTypeCtrl.Page)
	g.GET("/excelExport", stationTypeCtrl.ExcelExport)
	g.POST("/excelImport", stationTypeCtrl.ExcelImport)
}

func (ctrl *stationTypeController) Add(context *gin.Context) {
	var baseStationType tbasestationtype.TBaseStationType
	if err := context.ShouldBindBodyWithJSON(&baseStationType); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.stationTypeService.Add(context, &baseStationType)
	response.WriteYfkResponse(context, err, res)
}
func (ctrl *stationTypeController) Update(context *gin.Context) {
	var baseStationType tbasestationtype.TBaseStationType
	if err := context.ShouldBindBodyWithJSON(&baseStationType); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.stationTypeService.Update(context, &baseStationType)
	response.WriteYfkResponse(context, err, res)
}

func (ctrl *stationTypeController) Delete(context *gin.Context) {
	id := context.Query("id")
	if id == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.stationTypeService.Delete(context, id)
	response.WriteYfkResponse(context, err, res)
}

func (ctrl *stationTypeController) BatchDelete(context *gin.Context) {
	var deleteDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&deleteDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.stationTypeService.BatchDelete(context, deleteDTO.MridList)
	response.WriteYfkResponse(context, err, res)
}

func (ctrl *stationTypeController) List(context *gin.Context) {
	keyword := context.Query("keyword")
	res, err := ctrl.stationTypeService.List(context, keyword)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

func (ctrl *stationTypeController) Page(context *gin.Context) {
	page := context.Query("page")
	size := context.Query("rows")
	keyword := context.Query("keyword")
	if page == "" || size == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	var rows int64
	rows, _ = strconv.ParseInt(size, 10, 64)
	res, total, err := ctrl.stationTypeService.Page(context, page, rows, keyword)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res, response.WithYfkResponsePage(int(rows), total))
}

func (ctrl *stationTypeController) ExcelExport(context *gin.Context) {
	fileName := context.Query("fileName")
	fileType := context.Query("fileType")
	list, err := ctrl.stationTypeService.List(context, "")
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	log.Infof("导出变电站类型数据%d条", len(list))
	// 配置 Excel
	config := &utils.ExcelConfig{
		SheetName:  "变电站类型数据",
		AutoFilter: true,
		FreezePane: "A2",
		Headers: []utils.ExcelHeader{
			{Field: "ID", Title: "唯一标识", Width: 25},
			{Field: "Name", Title: "名称", Width: 20},
			{Field: "Description", Title: "描述", Width: 30},
		},
	}

	// 导出
	excelUtil := utils.NewExcelUtil(config)
	if fileName == "" {
		fileName = fmt.Sprintf("变电站类型_%s.xlsx", time.Now().Format("20060102"))
	} else {
		if fileType != "" {
			fileName = fileName + "." + fileType
		} else {
			fileName = fileName + ".xlsx" // 默认使用 xlsx 格式
		}
	}
	if err := excelUtil.Export(context, list, fileName); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(500, err.Error()), nil)
		return
	}
	response.WriteYfkResponse(context, nil, true)
}

func (ctrl *stationTypeController) ExcelImport(context *gin.Context) {
	// 获取上传的文件
	file, err := context.FormFile("file")
	if err != nil {
		response.WriteYfkResponse(context, errors.WithCode(400, "请上传文件"), nil)
		return
	}
	// 配置导入规则
	config := &utils.ExcelConfig{
		SheetName:    "变电站类型数据",
		DataStartRow: 2,
		Headers: []utils.ExcelHeader{
			{Field: "ID", Title: "唯一标识", Required: true, Width: 25},
			{Field: "Name", Title: "名称", Required: true, Width: 20},
			{Field: "Description", Title: "描述", Required: true, Width: 30},
		},
	}
	// 导入
	excelUtil := utils.NewExcelUtil(config)
	result, err := excelUtil.Import(file, reflect.TypeOf(tbasestationtype.TBaseStationType{}))
	if err != nil {
		response.WriteYfkResponse(context, errors.WithCode(500, err.Error()), nil)
		return
	}
	stationTypes := result.([]tbasestationtype.TBaseStationType)
	res, err := ctrl.stationTypeService.BatchCreateOrUpdate(context, stationTypes)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}
