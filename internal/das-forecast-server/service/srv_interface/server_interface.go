package srv_interface

import (
	"context"
	"mime/multipart"

	"git.utapp.cn/das-go/internal/das-forecast-server/api"
	"git.utapp.cn/das-go/internal/das-forecast-server/httpclient"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/actualweatherdata"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/forecastaccuracyrecord"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/forecastdata"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/forecastweatherdata"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/historyrealdata"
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
	HistoryRealDataService() HistoryRealDataService
	ColdStartModelService() ColdStartModelService
}
type ForecastModelService interface {
	Add(context *gin.Context, t *tbaseforecastmodel.TBaseForecastModel) (bool, error)
	// UploadModel 把前端 multipart 上传的 ONNX 文件转发到
	// das-python-forecast 的 POST /api/upload_model，并由服务层负责拼装 params。
	// 不做持久化，结果由 controller 直接回传给前端。
	UploadModel(context *gin.Context, params *httpclient.UploadModelParams) (*httpclient.ModelUploadResult, error)
	// DownloadModelTemplate 下载模型模版：把入参转发到 das-python-forecast 的
	// POST /api/upload_model/download，并把上游响应原样带回（不落库、不改台账）。
	//
	// 语义：
	//  - params 为空 / mrid、model_type、algorithm_type 缺失 → 业务错误；
	//  - 上游返回二进制模板文件 → result.Content 承载字节、result.ContentDisposition
	//    承载文件名提示，controller 透传为浏览器下载；
	//  - 上游返回 JSON → result.IsJSON=true、result.Payload 承载原始响应体；
	//  - 上游非 2xx → 返回业务错误（附带上游 message）。
	DownloadModelTemplate(context *gin.Context, params *httpclient.ModelTemplateParams) (*httpclient.ModelTemplateResult, error)
	// Delete 按 ID 物理删除预测模型
	Delete(context *gin.Context, id string) (bool, error)
	// Update 按 ID 更新预测模型字段
	Update(context *gin.Context, t *tbaseforecastmodel.TBaseForecastModel) (bool, error)
	// UpdateWithExcel 更新预测模型 +（可选）保存上传的 Excel 文件。
	//
	// 流程：
	//  1. 校验 id 必填 + 模型存在；
	//  2. 若 file 非空：
	//       - 保存到 options.ForecastExcelUploadPath，命名 {id}_{YYYYMMDDHHMMSS}.xlsx；
	//       - 新路径写入 t.ExcelPath 字段；
	//       - 数据库 Save 失败时回滚删除刚保存的文件；
	//  3. 若 file 为空：仅按业务字段更新，excel_path 不变。
	//
	// 返回是否成功。
	UpdateWithExcel(context *gin.Context, t *tbaseforecastmodel.TBaseForecastModel, file *multipart.FileHeader) (bool, error)
	// Get 按 ID 查询单条预测模型
	Get(context *gin.Context, id string) (*tbaseforecastmodel.TBaseForecastModel, error)
	// GetByMrid 按 Mrid 查询预测模型（用于定时任务按业务标识匹配）。
	// 多条命中时取 status='Apply' 优先级最高，否则取最早一条。
	GetByMrid(context *gin.Context, mrid string) (*tbaseforecastmodel.TBaseForecastModel, error)
	// List 分页查询预测模型列表
	Page(context *gin.Context, dto api.ModelQueryPageDTO) ([]*tbaseforecastmodel.TBaseForecastModel, int64, error)
	// AddWithExcel 新增预测模型 + 保存上传 Excel 文件一步完成（合并原 Add + ImportExcel）。
	//
	// 流程：
	//  1. 由 controller 从 multipart form 解析业务字段后构造 t 传入；
	//  2. 服务端生成 id（utils.GenerateID）并写入 t.ID；
	//  3. 保存 Excel 文件到 options.ForecastExcelUploadPath，命名为 {id}_{YYYYMMDDHHMMSS}.xlsx；
	//  4. 完整路径回写到 t.ExcelPath 并 Create 到数据库（单事务，写库失败时文件回滚删除）；
	//  5. 不解析 Excel 内容、不赋值 training_data_size / training_data_quality。
	//
	// 返回：新创建的预测模型 id。
	AddWithExcel(context *gin.Context, t *tbaseforecastmodel.TBaseForecastModel, file *multipart.FileHeader) (string, error)
	// Train 触发模型训练：按 id 查找模型、解析已保存的 Excel、按 (model_type, algorithm_type)
	// 路由到上游训练服务、回写训练结果到数据库。
	//
	// 流程：
	//  1. 按 id 查 t_base_forecast_model；缺失 / 已删除 → 返回业务错误；
	//  2. excel_path 为空或文件不存在 → 返回业务错误；
	//  3. utils.ParseTrainingExcel 解析为 api.TrainLoadData；要求 ≥14天×96点=1344个采样点；
	//  4. 按 "{model_type}:{algorithm_type}" 去 options.ForecastTrainURLs 查训练 URL；
	//     命中失败 → 返回业务错误；
	//  5. httpclient.TrainingClient.POST {mrid, load_data} 到上游；
	//  6. 上游 200 后回写：
	//       - training_data_size = len(load_data)（解析点数）
	//       - status = "Train"
	//     Save 失败时仅 log，不冲销上游训练动作（训练本身已成功）。
	//
	// 返回：上游响应解析后的 TrainResult + 解析点数（用于前端展示）。
	Train(context *gin.Context, id string) (*httpclient.TrainResult, int, error)
	// GetExcelInfo 查询指定模型记录的训练 Excel 元信息（createTime / fileName / fileSize）。
	//
	// 语义：
	//  - id 为空 / 模型不存在 / 模型 excel_path 为空 → 业务错误；
	//  - 文件不存在 → 仍返回元信息，但 fileSize = 0（不报错，方便前端区分"还没上传" vs "已丢失"）；
	//  - 走 filepath.Base 从完整路径中提取文件名，不会泄露目录结构。
	GetExcelInfo(context *gin.Context, id string) (*api.ExcelInfoVO, error)
	// DownloadExcel 下载指定模型记录的训练 Excel 文件。
	//
	// 语义：
	//  - id 为空 / 模型不存在 / 模型 excel_path 为空 → 业务错误；
	//  - 文件不存在 → 业务错误（GET 404 给前端，而不是给 0 字节）；
	//  - 成功时回传 (fileName, absPath) 给 controller，controller 用
	//    c.FileAttachment 触发下载并注入 Content-Disposition。
	DownloadExcel(context *gin.Context, id string) (fileName, absPath string, err error)
	// Apply 启用模型：把 t_base_forecast_model.status 置为 "Apply" 并刷新 apply_time。
	//
	// 与 Update 的区别：Update 接受任意业务字段 + 可选 Excel；本接口：
	//   - 不动 model_name / description / mrid / excel_path 等其他字段；
	//   - 不接受 Excel 文件（应用与训练解耦，避免上传意外覆盖训练数据）；
	//   - 幂等：再次 Apply 仅刷新 apply_time，不引入新状态。
	//
	// 语义：
	//   - id 必填；
	//   - 记录不存在 → 业务错误；
	//   - 更新失败 → 原样抛错。
	Apply(context *gin.Context, id string) (bool, error)
	// ManualPredict 手动预测（测试接口）：按模型 id 取 (mrid, model_type, algorithm_type)，
	// 调用上游 PredictionClient.ForecastStrict 实时预测并把结果原样返回。
	//
	// 与定时任务的 Forecast(...) 区别：
	//   - 不做 Mock 降级：URL 未配置 / 上游失败 / 解析失败 / 上游未返回 load_data 一律返回 error，
	//     便于测试接口把错误透传到前端；
	//   - 入参 dto 完整接管 request body（包括 forecast_temp / forecast_irradiance），
	//     不再做 96 点数量校验（避免和前端约定不一致造成 400）；数量由上游检查。
	//
	// 业务校验：
	//   - id 必填；
	//   - 模型不存在 → 业务错误；
	//   - 模型 status != "Apply" → 业务错误（未就绪模型不应触发预测测试，避免误判）；
	//   - dto 校验（load_data 非空、forecast_temp / forecast_irradiance 非空）→ 业务错误。
	ManualPredict(context *gin.Context, dto api.ManualPredictRequest) (*httpclient.ForecastResult, error)
	// ManualPredictWithExcel 手动预测（测试接口）—— Excel 入参版。
	//
	// 与 ManualPredict 的区别：
	//   - 入参通过 multipart/form-data 上传的 Excel 文件提供，不要求前端手工拼接 672+96 个点；
	//   - Excel 结构：
	//       * Sheet1：过去 7 天历史负荷（672 行，每行 时间/功率/温度/辐照度）
	//       * Sheet2：未来 1 天输入（96 行，每行 时间/温度/辐照度）
	//   - service 端保存 Excel 到 options.ForecastExcelUploadPath，命名 {id}_{YYYYMMDDHHMMSS}.xlsx；
	//   - 解析失败时回滚删除刚保存的 Excel；
	//   - 解析成功后按 (mrid, model_type, algorithm_type) 调上游 ForecastStrict（同 ManualPredict 不降级）；
	//   - 不落库，结果原样返回给 controller。
	//
	// 业务校验（与 ManualPredict 保持一致）：
	//   - id 必填；
	//   - 模型不存在 → 业务错误；
	//   - 模型 status != "Apply" → 业务错误；
	//   - Excel 文件为空 / 解析失败 / 行数不为 672+96 → 业务错误。
	ManualPredictWithExcel(context *gin.Context, id string, file *multipart.FileHeader) (*httpclient.ForecastResult, error)

	// ManualPredictById 按模型 id 手动触发一次预测并落库，返回落库条数。
	//
	// 与 ManualPredictWithExcel 的差异：不依赖 Excel 入参，历史数据与气象
	// 全部由服务端从库中自行获取（与每日 00:30 定时任务链路一致），并落库结果。
	//
	// 业务校验：
	//   - id 必填；
	//   - 模型不存在 → 业务错误；
	//   - 模型 status != "Apply" → 业务错误（禁止对未训练完成的模型发起预测）；
	//   - 预测链路任一环节失败（历史数据不足 / 气象缺失 / 上游异常）→ 业务错误。
	ManualPredictById(context *gin.Context, id string) (int, error)

	// ManualPredictByRange 按时间段手动触发一次预测并落库，返回落库条数。
	//
	// 与 ManualPredictById 的差异：不按 id 选模型，而是通过
	// (mrid, modelType, algorithmType) 三元组定位预测模型台账行；
	// 预测时间窗口由 startTime / endTime 指定（而非固定为"今日"）。
	//
	// 行为链路：
	//  1. 按 (mrid, modelType, algorithmType) 查模型台账；
	//  2. 以 startTime 为锚点取过去 7 天历史功率 + 实测气象；
	//  3. 查 [startTime, endTime) 未来气候数据作为预测协变量；
	//  4. 调上游预测接口（ForecastStrict），预测点数 = 未来气象输入点数；
	//  5. 解析结果落库 forecast_data_YYYYMM。
	//
	// 预测时间段不要求整数天——输入多少个未来气象值就输出多少个预测值。
	ManualPredictByRange(context *gin.Context, dto api.ManualPredictByRangeRequest) (int, error)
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
	ListActiveMrids(context *gin.Context) ([]*tbaseforecastmodel.TBaseForecastModel, error)
	// ListHistoryLoad 按 mrid + 时间范围从上游 yfk-common-dataquery 拉取历史负荷数据，
	// 用于预测定时任务组装 7 天入参。
	//
	// deviceType 用于上游按设备类型分组过滤（"PHOTOVOLTAIC" / "NORMAL_LOAD" /
	// "TRANSFORMER" 等，含义见 upstream YfkDataQueryClient 注释）；
	// 由调用方按 model_type 派生，禁止 service 内部硬编码，便于后续扩展储能/变压器。
	ListHistoryLoad(context *gin.Context, mrid, startTime, endTime, deviceType string) ([]*api.TrainLoadPoint, error)
	// DecomposeLoadCurve 按时间范围 + 可选过滤条件拉取预测曲线，
	// 分解为"基础负荷 + 气象预测"两条曲线返回。
	//
	// 算法：典型日（同时刻中位数）
	//   - 拉取预测起点往前 7 天的历史预测（同 mrid）；
	//   - 对每个 15min 时刻取过去 7 天同时刻预测的中位数作为基础负荷；
	//   - 历史样本必须覆盖满 7 天 × 96 桶 = 672 个样本，否则直接返回业务错误，
	//     不进行任何降级 / 估算。
	//
	// 用途：对接前端"负荷预测构成"图表展示；不依赖外部气象源。
	DecomposeLoadCurve(context *gin.Context, dto api.DecomposeLoadCurveRequest) (*api.DecomposeLoadCurveVO, error)
}

// ForecastAccuracyService 预测准确率业务接口。
type ForecastAccuracyService interface {
	// CalculateDailyAccuracy 统计指定日期的预测准确率，按 (mrid,model_type,algorithm_type)
	// 维度落库到 forecast_accuracy_record 表。
	CalculateDailyAccuracy(ctx context.Context, statDate string) ([]*forecastaccuracyrecord.ForecastAccuracyRecord, error)
	// List 历史准确率查询，按入参字段过滤后返回命中记录（不分页）。
	//
	// 负荷 / 光伏按 model_type 分流（与预测数据 List 同语义）：
	//   - 光伏 + 传 mrid → 直查设备明细；
	//   - 光伏 + 只传 radio_area_mrid（mrid 为空）→ 按 stat_date 聚合，
	//     mae/mape/rmse/accuracy 取平均值作为台区当天的预测准确度；
	//   - 负荷 / 其他 → 按 mrid/radio_area_mrid 直查明细（mrid 优先）。
	List(context *gin.Context, dto api.ForecastAccuracyRecordQueryDTO) ([]*forecastaccuracyrecord.ForecastAccuracyRecord, error)
	// SetRealDataClient 注入对接 config-server 的真实数据 HTTP 客户端（启动期由 app.go 调用）。
	SetRealDataClient(c *httpclient.RealDataClient)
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
	// BatchSaveActual 接收 controller 通过 utils.ExcelUtil.Import 解析后的结构化数据，
	// 按 DataTimeStamp 自动分表批量落库到实测表 actual_weather_data_YYYYMM。
	//
	// 与 BatchSave 的区别仅物理表与 Source 默认值（实测 → archive）。
	// 用于 Excel 兜底导入"实测气象数据"场景，避免覆盖预测数据；返回成功条数。
	BatchSaveActual(context *gin.Context, rows []*actualweatherdata.ActualWeatherData) (int, error)
	Page(c *gin.Context, dto api.WeatherDataQueryDTO) ([]*forecastweatherdata.ForecastWeatherData, int64, error)
}

// HistoryRealDataService 历史实时数据业务接口（按月分表 history_real_data_YYYYMM，手动维护为主）。
//
// 分表路由：写入按 RecordTimeStamp 自动路由月份子表，查询按 StartTime/EndTime
// 枚举覆盖月份合并（同 forecast_data 一月一表模式）。
// 唯一性：子表内唯一索引 uk_history_real_data_mrid_time_YYYYMM (mrid, record_time)
// 保证"一个设备台账 mrid + 一个记录时间"只允许一条数据；
// 手动新增/更新冲突时报业务错误，Excel 导入冲突时 UPSERT 覆盖（后导入者为准）。
type HistoryRealDataService interface {
	// Add 手动新增一条（按 record_time 自动路由子表，子表不存在时兜底建表）；
	// (mrid, record_time) 冲突时报业务错误。
	Add(context *gin.Context, d *historyrealdata.HistoryRealData) (bool, error)
	// BatchSave 批量导入：按月份分组，子表内去重 + UPSERT（冲突覆盖旧值）；
	// 返回成功条数（跨月部分失败时返回已成功条数与首个错误）。
	BatchSave(context *gin.Context, rows []*historyrealdata.HistoryRealData) (int, error)
	// Delete 按 ID 物理删除（yyyymm = 记录所在月份子表后缀，如 "202610"）。
	Delete(context *gin.Context, id, yyyymm string) (bool, error)
	// Update 按 ID 更新（按新 record_time 定位子表；不支持跨月改记录时间，需删除重建）。
	Update(context *gin.Context, d *historyrealdata.HistoryRealData) (bool, error)
	// Get 按 ID 查询单条（yyyymm = 记录所在月份子表后缀）。
	Get(context *gin.Context, id, yyyymm string) (*historyrealdata.HistoryRealData, error)
	// List 按时间范围查询全部命中记录，跨月子表合并（不分页，record_time asc）。
	List(context *gin.Context, dto api.HistoryRealDataQueryDTO) ([]*historyrealdata.HistoryRealData, error)
	// Page 跨月分页查询；Page/Rows 为空时按 1/20 兜底。
	Page(context *gin.Context, dto api.HistoryRealDataQueryDTO) ([]*historyrealdata.HistoryRealData, int64, error)
	// HasAnyData 判断台账 mrid 在给定月份子表列表中是否已有历史数据
	// （供定时任务决定"首次回补 7 天 / 非首次只拉 1 天"）。
	// 子表不存在视为无数据（冷启动场景），其他 DB 错误返回 error。
	HasAnyData(context *gin.Context, yyyymmList []string, mrid string) (bool, error)
}

// ColdStartModelService 冷启动模型参数业务接口。
//
// 冷启动场景（缺少历史样本）下，预测改用物理 / 统计基线模型：
//   - 光伏（Photovoltaic）：PVWatts 物理模型，参数含经纬度、装机容量、组件倾角、
//     方位角、大气透过率、功率温度系数、系统损耗率、基线峰值出力比；
//   - 负荷（Load）：负荷基线模型，参数含负荷总额定功率、同时系数、工作日系数、
//     温度敏感系数、温度基线。
//
// 两类参数同表存储（t_cold_start_model），按 model_type 分流，专有列互斥。
type ColdStartModelService interface {
	// Add 新增冷启动模型参数。
	//
	// 行为：
	//  - 按 modelType 分流校验必填项与取值范围（光伏 / 负荷各一套规则）；
	//  - 服务端生成雪花 ID 与审计时间；
	//  - 与另一类型互斥的专有列写 NULL；
	//  - 返回新记录的 id。
	Add(context *gin.Context, dto *api.ColdStartModelSaveDTO) (string, error)
	// Update 修改冷启动模型参数（按 id）。
	//
	// 语义：
	//  - id 必填，且记录必须存在；
	//  - 以库中原记录为底稿合并入参：入参未传的字段保留原值（部分更新）；
	//  - 按 modelType 分流构造更新列清单，主键与创建审计列不参与更新。
	Update(context *gin.Context, dto *api.ColdStartModelSaveDTO) (bool, error)
	// Delete 按 id 物理删除冷启动模型参数。
	Delete(context *gin.Context, id string) (bool, error)
	// Get 按 id 查询单条冷启动模型参数。
	Get(context *gin.Context, id string) (*api.ColdStartModelVO, error)
	// List 查询冷启动模型参数列表（不分页）。
	List(context *gin.Context, dto api.ColdStartModelQueryDTO) ([]*api.ColdStartModelVO, error)
	// Page 分页查询冷启动模型参数；Page/Rows 为空时按 1/20 兜底。
	Page(context *gin.Context, dto api.ColdStartModelQueryDTO) ([]*api.ColdStartModelVO, int64, error)
}
