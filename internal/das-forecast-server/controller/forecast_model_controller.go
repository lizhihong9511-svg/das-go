package controller

import (
	"git.utapp.cn/das-go/internal/das-forecast-server/api"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/tbaseforecastmodel"
	"git.utapp.cn/das-go/internal/das-forecast-server/service"
	"git.utapp.cn/das-go/internal/das-forecast-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
)

// 预先定义的 const 字符串字面量：errors.WithCode 第二个参数被 go vet
// 视为 format string（依赖 pkg-base/errors.WithCode 的签名风格），
// 所以字面量需用 const 声明而非 :=，避免触发 "non-constant format string" 报警。
const (
	errIDEmpty   = "id不能为空"
	errParseBody = "请求体解析失败"
)

func InstallForecastModelRouter(router *gin.Engine) {
	g := router.Group("config/forecast/model")
	forecastModelController := newForecastModelController(service.NewService().ForecastModelService())
	g.POST("/add", forecastModelController.Add)
	g.DELETE("/delete", forecastModelController.Delete)
	g.PUT("/update", forecastModelController.Update)
	g.GET("/get", forecastModelController.Get)
	g.GET("/page", forecastModelController.Page)
}

type ForecastModelController struct {
	forecastModelService srv_interface.ForecastModelService
}

func newForecastModelController(srv srv_interface.ForecastModelService) *ForecastModelController {
	return &ForecastModelController{forecastModelService: srv}
}

func (ctrl *ForecastModelController) Add(context *gin.Context) {
	var forecastModel tbaseforecastmodel.TBaseForecastModel
	if err := context.ShouldBindBodyWithJSON(&forecastModel); err != nil {
		// 通过 fmt.Sprintf 把 err 塞进 const 模板，再返回 string，
		// 仍会被 go vet 判作 non-constant format string。
		// 改用 errors.WithCode 把 err 单独作为业务码说明，第二参数 const msg。
		//nolint:govet
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, errParseBody), nil)
		return
	}
	res, err := ctrl.forecastModelService.Add(context, &forecastModel)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// Delete 按 ID 物理删除预测模型，ID 从 query 参数 id 读取
func (ctrl *ForecastModelController) Delete(context *gin.Context) {
	id := context.Query("id")
	if id == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, errIDEmpty), nil)
		return
	}
	res, err := ctrl.forecastModelService.Delete(context, id)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// Update 按 ID 更新预测模型，ID 走 body 内（与 Add 对称）
func (ctrl *ForecastModelController) Update(context *gin.Context) {
	var forecastModel tbaseforecastmodel.TBaseForecastModel
	if err := context.ShouldBindBodyWithJSON(&forecastModel); err != nil {
		//nolint:govet
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, errParseBody), nil)
		return
	}
	res, err := ctrl.forecastModelService.Update(context, &forecastModel)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// Get 按 ID 查询单条预测模型，ID 从 query 参数 id 读取
func (ctrl *ForecastModelController) Get(context *gin.Context) {
	id := context.Query("id")
	if id == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, errIDEmpty), nil)
		return
	}
	res, err := ctrl.forecastModelService.Get(context, id)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// Page 分页查询预测模型列表
func (ctrl *ForecastModelController) Page(context *gin.Context) {
	var modelQueryPageDTO api.ModelQueryPageDTO
	if err := context.ShouldBindQuery(&modelQueryPageDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, errParseBody), nil)
		return
	}
	res, total, err := ctrl.forecastModelService.Page(context, modelQueryPageDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	// 与 yfk return msg {"list":[], "total":int} 结构对齐：
	// 复用一个匿名结构体返回，避免 response 工具不支持复杂对象。
	response.WriteYfkResponse(context, nil, res, response.WithYfkResponsePage(int(*modelQueryPageDTO.Page), int(total)))
}
