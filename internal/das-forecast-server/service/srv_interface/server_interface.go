package srv_interface

import (
	"git.utapp.cn/das-go/internal/das-forecast-server/api"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/tbaseforecastmodel"
	"git.utapp.cn/das-go/internal/das-forecast-server/store"
	"github.com/gin-gonic/gin"
)

type Server interface {
	Store() store.Factory
	ForecastModelService() ForecastModelService
}
type ForecastModelService interface {
	Add(context *gin.Context, t *tbaseforecastmodel.TBaseForecastModel) (bool, error)
	// Delete 按 ID 物理删除预测模型
	Delete(context *gin.Context, id string) (bool, error)
	// Update 按 ID 更新预测模型字段
	Update(context *gin.Context, t *tbaseforecastmodel.TBaseForecastModel) (bool, error)
	// Get 按 ID 查询单条预测模型
	Get(context *gin.Context, id string) (*tbaseforecastmodel.TBaseForecastModel, error)
	// List 分页查询预测模型列表
	Page(context *gin.Context, dto api.ModelQueryPageDTO) ([]*tbaseforecastmodel.TBaseForecastModel, int64, error)
}
