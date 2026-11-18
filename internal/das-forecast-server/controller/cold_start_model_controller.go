package controller

import (
	"git.utapp.cn/das-go/internal/das-forecast-server/api"
	"git.utapp.cn/das-go/internal/das-forecast-server/service"
	"git.utapp.cn/das-go/internal/das-forecast-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
)

// 冷启动模型参数接口的常量错误信息。
//
// errors.WithCode 的第二个参数被 go vet 视为 format string，
// 因此这里用 const 声明字面量，避免 "non-constant format string" 报警。
const (
	errColdStartIDEmpty  = "id不能为空"
	errColdStartBindFail = "请求参数解析失败"
)

// InstallColdStartModelRouter 注册冷启动模型参数管理路由。
//
// 路由前缀：config/forecast/cold-start-model
//
//	POST /add      新增（光伏 / 负荷参数）
//	POST /update   修改（部分更新，未传字段保留原值）
//	GET  /delete   删除（按 id）
//	GET  /get      查询单条（按 id）
//	GET  /list     列表（不分页）
//	GET  /page     分页
func InstallColdStartModelRouter(router *gin.Engine) {
	g := router.Group("config/forecast/cold-start-model")
	coldStartModelController := newColdStartModelController(service.NewService().ColdStartModelService())
	g.POST("/add", coldStartModelController.Add)
	g.POST("/update", coldStartModelController.Update)
	g.GET("/delete", coldStartModelController.Delete)
	g.GET("/get", coldStartModelController.Get)
	g.GET("/list", coldStartModelController.List)
	g.GET("/page", coldStartModelController.Page)
}

// ColdStartModelController 冷启动模型参数控制器。
type ColdStartModelController struct {
	coldStartModelService srv_interface.ColdStartModelService
}

func newColdStartModelController(srv srv_interface.ColdStartModelService) *ColdStartModelController {
	return &ColdStartModelController{coldStartModelService: srv}
}

// Add 新增冷启动模型参数。
//
// 入参（JSON body，api.ColdStartModelSaveDTO）：
//
//	通用：id（新增忽略）、name、modelType、mrid、radioAreaMrid、description、available
//	光伏（modelType=Photovoltaic）：longitude、latitude、installCapacity、tiltAngle、
//	      azimuthAngle、atmosphericTransmittance、powerTempCoefficient、systemLossRate、
//	      baselinePeakRatio
//	负荷（modelType=Load）：ratedPower、coincidenceFactor、workdayFactor、
//	      tempSensitivity、tempBaseline
//
// 行为：
//  1. service 层按 modelType 分流校验必填项与取值范围；
//  2. 服务端生成雪花 ID 与审计时间后落库；
//  3. 与另一类型互斥的专有列写 NULL。
//
// 响应：{"data": {"id": "新记录id"}}
func (ctrl *ColdStartModelController) Add(context *gin.Context) {
	var dto api.ColdStartModelSaveDTO
	if err := context.ShouldBindJSON(&dto); err != nil {
		response.WriteYfkResponse(context,
			errors.WithCode(code.ErrBusinessCode, errColdStartBindFail), nil)
		return
	}
	id, err := ctrl.coldStartModelService.Add(context, &dto)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, map[string]string{"id": id})
}

// Update 修改冷启动模型参数。
//
// 入参（JSON body，api.ColdStartModelSaveDTO）：
//   - id 必填，其余字段语义同 Add；
//   - 数值字段为"未传则不更新"（指针为 nil 表示不更新，传 0 则写入 0）。
//
// 行为：
//  1. service 层先按 id 取原记录，以原记录为底稿合并入参；
//  2. 按 modelType 分流构造更新列清单，主键与创建审计列不参与更新。
func (ctrl *ColdStartModelController) Update(context *gin.Context) {
	var dto api.ColdStartModelSaveDTO
	if err := context.ShouldBindJSON(&dto); err != nil {
		response.WriteYfkResponse(context,
			errors.WithCode(code.ErrBusinessCode, errColdStartBindFail), nil)
		return
	}
	if dto.ID == "" {
		response.WriteYfkResponse(context,
			errors.WithCode(code.ErrBusinessCode, errColdStartIDEmpty), nil)
		return
	}
	ok, err := ctrl.coldStartModelService.Update(context, &dto)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, map[string]any{"updated": ok})
}

// Delete 按 id 物理删除冷启动模型参数。
func (ctrl *ColdStartModelController) Delete(context *gin.Context) {
	id := context.Query("id")
	if id == "" {
		response.WriteYfkResponse(context,
			errors.WithCode(code.ErrBusinessCode, errColdStartIDEmpty), nil)
		return
	}
	ok, err := ctrl.coldStartModelService.Delete(context, id)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, map[string]any{"deleted": ok})
}

// Get 按 id 查询单条冷启动模型参数。
func (ctrl *ColdStartModelController) Get(context *gin.Context) {
	id := context.Query("id")
	if id == "" {
		response.WriteYfkResponse(context,
			errors.WithCode(code.ErrBusinessCode, errColdStartIDEmpty), nil)
		return
	}
	res, err := ctrl.coldStartModelService.Get(context, id)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// List 查询冷启动模型参数列表（不分页）。
//
// 入参（query）：name、modelType、mrid、radioAreaMrid、available。
func (ctrl *ColdStartModelController) List(context *gin.Context) {
	var dto api.ColdStartModelQueryDTO
	if err := context.ShouldBindQuery(&dto); err != nil {
		response.WriteYfkResponse(context,
			errors.WithCode(code.ErrBusinessCode, errColdStartBindFail), nil)
		return
	}
	res, err := ctrl.coldStartModelService.List(context, dto)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// Page 分页查询冷启动模型参数。
//
// 入参（query）：page、rows、name、modelType、mrid、radioAreaMrid、available。
// page / rows 为空时 service 层按 1 / 20 兜底。
func (ctrl *ColdStartModelController) Page(context *gin.Context) {
	var dto api.ColdStartModelQueryDTO
	if err := context.ShouldBindQuery(&dto); err != nil {
		response.WriteYfkResponse(context,
			errors.WithCode(code.ErrBusinessCode, errColdStartBindFail), nil)
		return
	}
	res, total, err := ctrl.coldStartModelService.Page(context, dto)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res, response.WithYfkResponsePage(int(dto.Rows), int(total)))
}
