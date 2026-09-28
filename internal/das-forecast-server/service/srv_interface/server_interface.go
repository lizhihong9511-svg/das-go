package srv_interface

import (
	"context"

	"git.utapp.cn/das-go/internal/das-forecast-server/api"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/actualweatherdata"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/forecastaccuracyrecord"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/forecastdata"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/forecastweatherdata"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/tbaseforecastmodel"
	"git.utapp.cn/das-go/internal/das-forecast-server/store"
	"github.com/gin-gonic/gin"
)

type Server interface {
	Store() store.Factory
	ForecastModelService() ForecastModelService
	ForecastDataService() ForecastDataService
	ForecastAccuracyService() ForecastAccuracyService
	WeatherDataService() WeatherDataService
}
type ForecastModelService interface {
	Add(context *gin.Context, t *tbaseforecastmodel.TBaseForecastModel) (bool, error)
	// Delete 按 ID 物理删除预测模型
	Delete(context *gin.Context, id string) (bool, error)
	// Update 按 ID 更新预测模型字段
	Update(context *gin.Context, t *tbaseforecastmodel.TBaseForecastModel) (bool, error)
	// Get 按 ID 查询单条预测模型
	Get(context *gin.Context, id string) (*tbaseforecastmodel.TBaseForecastModel, error)
	// GetByMrid 按 Mrid 查询预测模型（用于定时任务按业务标识匹配）。
	// 多条命中时取 status='Apply' 优先级最高，否则取最早一条。
	GetByMrid(context *gin.Context, mrid string) (*tbaseforecastmodel.TBaseForecastModel, error)
	// List 分页查询预测模型列表
	Page(context *gin.Context, dto api.ModelQueryPageDTO) ([]*tbaseforecastmodel.TBaseForecastModel, int64, error)
}

// ForecastDataService 预测数据业务接口。
//
// 预测数据按月分表存储（forecast_data_YYYYMM），业务层根据 CreateTimeStamp
// 自动路由到对应子表，对外屏蔽分表细节。
type ForecastDataService interface {
	// Add 写入一条预测数据；按 CreateTimeStamp 路由到对应月表。
	Add(context *gin.Context, d *forecastdata.ForecastData) (bool, error)
	// BatchSave 批量写入预测数据；按 CreateTimeStamp 自动分组路由到月份子表，
	// 每个目标月份子表写入前先 AutoMigrate 兜底建表。
	// 命中条目全部成功才返回成功条数；任意分组失败立即返回已成功条数 + error。
	BatchSave(context *gin.Context, rows []*forecastdata.ForecastData) (int, error)
	// Delete 按 ID + 月份（YYYYMM）物理删除预测数据；
	// 之所以需要月份参数，是因为同 ID 可能横跨多月，定位子表必须依赖月份信息。
	Delete(context *gin.Context, id string, yyyymm string) (bool, error)
	// Update 按 ID + 月份更新预测数据。
	Update(context *gin.Context, d *forecastdata.ForecastData) (bool, error)
	// Get 按 ID + 月份查询单条预测数据。
	Get(context *gin.Context, id string, yyyymm string) (*forecastdata.ForecastData, error)
	// List 按时间范围查询预测数据列表，跨月合并所有命中的子表（不分页）。
	List(context *gin.Context, dto api.ForecastDataQueryDTO) ([]*forecastdata.ForecastData, error)
	// Statistics 按时间范围统计预测值最大/最小/平均/条数，
	// 并按 mrid/model_type/algorithm_type 在 t_base_forecast_model 中匹配训练数据量与质量。
	Statistics(context *gin.Context, dto api.ForecastDataStatisticsDTO) (*api.ForecastDataStatisticsVO, error)
	// ListActiveMrids 返回 status='Apply' 的全部预测模型 Mrid。
	// 当前实现从本地 t_base_forecast_model 拉取（后续可改为 HTTP 调用）。
	ListActiveMrids(context *gin.Context) ([]string, error)
	// ListHistoryLoad 按 mrid + 时间范围从本地 forecast_data 子表拉取历史负荷数据。
	// 用于预测定时任务组装 7 天入参（避免 HTTP 依赖）。
	ListHistoryLoad(context *gin.Context, mrid, startTime, endTime string) ([]*forecastdata.ForecastData, error)
}

// ForecastAccuracyService 预测准确率业务接口。
type ForecastAccuracyService interface {
	// CalculateDailyAccuracy 统计指定日期的预测准确率，按 (mrid,model_type,algorithm_type)
	// 维度落库到 forecast_accuracy_record 表。
	CalculateDailyAccuracy(ctx context.Context, statDate string) ([]*forecastaccuracyrecord.ForecastAccuracyRecord, error)
	// List 历史准确率查询，按入参字段过滤后返回命中记录（不分页）。
	List(context *gin.Context, dto api.ForecastAccuracyRecordQueryDTO) ([]*forecastaccuracyrecord.ForecastAccuracyRecord, error)
}

// WeatherDataService 气象数据业务接口（按月分表 forecast_weather_data_YYYYMM）。
//
// 数据按 15min 步长落盘（一天 96 点）；写入按 DataTimeStamp 自动路由到对应月份子表。
// 查询跨月枚举月份子表并合并返回。
type WeatherDataService interface {
	// FetchAndSaveTomorrow 调用 Open-Meteo 拉取明日 24h 小时级数据，
	// 在落库时扩展为 96 个 15min 采样点，写入 forecast_weather_data_YYYYMM（预测表）。
	FetchAndSaveTomorrow(ctx context.Context, regions []api.WeatherRegionDTO) ([]*forecastweatherdata.ForecastWeatherData, error)
	// FetchAndSaveYesterday 调用 Open-Meteo Archive API 拉取指定日期（默认昨日）的实测气象，
	// 扩展为 96 点后写入 actual_weather_data_YYYYMM（实测表，与预测表物理隔离）。
	// date 为空时取昨日（YYYY-MM-DD）。
	FetchAndSaveYesterday(ctx context.Context, regions []api.WeatherRegionDTO, date string) ([]*actualweatherdata.ActualWeatherData, error)
	// List 按时间范围 + region 查询气象数据列表（跨月合并）。
	// 根据 dto.Source 选择物理表：archive → 实测表，其他 → 预测表。
	List(context *gin.Context, dto api.WeatherDataQueryDTO) ([]*forecastweatherdata.ForecastWeatherData, error)
	// BatchSave 接收 controller 通过 utils.ExcelUtil.Import 解析后的结构化数据，
	// 按 DataTimeStamp 自动分表批量落库；返回成功条数。
	// 默认写入预测表 forecast_weather_data_YYYYMM。
	BatchSave(context *gin.Context, rows []*forecastweatherdata.ForecastWeatherData) (int, error)
}
