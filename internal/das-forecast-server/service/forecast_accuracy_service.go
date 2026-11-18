package service

import (
	"context"
	"fmt"
	"git.utapp.cn/das-go/internal/pkg/common"
	"math"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"git.utapp.cn/das-go/internal/pkg/code"

	"git.utapp.cn/das-go/internal/das-forecast-server/api"
	"git.utapp.cn/das-go/internal/das-forecast-server/httpclient"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/forecastaccuracyrecord"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/forecastdata"
	"git.utapp.cn/das-go/internal/das-forecast-server/service/srv_interface"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type forecastAccuracyService struct {
	srv          srv_interface.Server
	realDataHTTP *httpclient.RealDataClient
}

// accuracyWriteMutex 准确率记录写入的进程级互斥锁。
//
// 背景：forecast_accuracy_record 上的 (stat_date, mrid, model_type, algorithm_type)
// 复合唯一索引已按需求移除，DB 侧不再对唯一性做兜底。写入侧是"先删后插"
// （同一事务内），若定时任务与手动触发并发跑同一 statDate，两条事务的
// DELETE 与 INSERT 一旦交错，就会各自插一条，留下重复行，
// 进而让台区聚合 SUM(sample_count) / AVG(mae) 被放大。
//
// 用法：把"删 + 插"整段事务放在锁内串行执行（见 writeAccuracyRecord），
// 使同一唯一键的覆盖写入在进程内不会交错。
//
// 说明：锁只覆盖毫秒级的写事务，不阻塞前面的指标计算与 HTTP 触发；
// 多副本部署时跨实例并发仍需靠确定性主键或锁表进一步加固。
var accuracyWriteMutex sync.Mutex

// NewForecastAccuracyService 工厂方法（带真实数据 HTTP 客户端）。
func newForecastAccuracyService(srv srv_interface.Server) srv_interface.ForecastAccuracyService {
	return &forecastAccuracyService{
		srv:          srv,
		realDataHTTP: httpclient.NewRealDataClient(""), // 占位：BaseURL 由配置注入
	}
}

// SetRealDataClient 注入真实数据 HTTP 客户端（由 App 启动时根据配置调用）。
func (s *forecastAccuracyService) SetRealDataClient(c *httpclient.RealDataClient) {
	if s == nil || c == nil {
		return
	}
	s.realDataHTTP = c
}

// CalculateDailyAccuracy 计算指定日期的预测准确率。
//
// 流程：
//  1. 跨月拉取 statDate 当日的全部 forecast_data；
//  2. 按 (mrid,model_type,algorithm_type) 分组；
//  3. 对每组按 mrid + 当日时间范围查本地历史实时库（history_real_data_YYYYMM 按月路由，
//     数据由每日 00:05 补数任务落库，不再调上游 yfk-common-dataquery）；
//  4. 把历史库返回的记录转成 []httpclient.HistoryRealPoint（毫秒时间戳 = parse(s).Unix() * 1000）；
//  5. 按最近时间戳对齐样本，计算 MAE/MAPE/RMSE/Accuracy；
//  6. 写入 forecast_accuracy_record。
//
// 失败语义：单组查真实数据失败时跳过该组（不污染总体统计），与原 RealDataClient 行为一致。
func (s *forecastAccuracyService) CalculateDailyAccuracy(ctx context.Context, statDate string) ([]*forecastaccuracyrecord.ForecastAccuracyRecord, error) {
	if statDate == "" {
		statDate = time.Now().Format("2006-01-02")
	}
	start, end := dayRange(statDate)

	// 1) 拉取当日全部预测数据（跨月只会命中一张子表；防御性枚举）。
	months, err := resolveQueryMonths(api.ForecastDataQueryDTO{
		StartTime: start,
		EndTime:   end,
	})
	if err != nil {
		return nil, err
	}

	type key struct {
		Mrid, RadioAreaMrid, ModelType, AlgorithmType string
	}
	groups := make(map[key][]*forecastdata.ForecastData)
	for _, m := range months {
		var rows []*forecastdata.ForecastData
		q := s.srv.Store().GetGORMDB().WithContext(ctx).
			Table(forecastdata.TableNameByMonth(m)).
			Where("create_time >= ? AND create_time <= ?", start, end)
		if err := q.Find(&rows).Error; err != nil {
			return nil, fmt.Errorf("拉取 %s 数据失败: %w", m, err)
		}
		for _, r := range rows {
			k := key{Mrid: r.Mrid, RadioAreaMrid: r.RadioAreaMrid, ModelType: r.ModelType, AlgorithmType: r.AlgorithmType}
			groups[k] = append(groups[k], r)
		}
	}

	now := time.Now()
	nowStamp := now.Unix()
	createTime := now.Format("2006-01-02 15:04:05")
	out := make([]*forecastaccuracyrecord.ForecastAccuracyRecord, 0, len(groups))

	// gin.Context 复用：与 HistoryRealDataService.List 接口签名一致（承载 ctx 查询取消/超时）。
	gc := newAccuracyGinContext(ctx)

	for k, preds := range groups {
		// 2) 查昨日（statDate）真实功率：直接走本地历史实时库，
		//    history_real_data_YYYYMM 按 record_time 落在 statDate 自动路由到对应子表；
		//    真实数据由每日 00:05 补数任务先行落库，本任务 00:20 执行。
		histRows, lErr := s.srv.HistoryRealDataService().List(gc, api.HistoryRealDataQueryDTO{
			Mrid:      k.Mrid,
			ModelType: k.ModelType,
			StartTime: start,
			EndTime:   end,
		})
		if lErr != nil {
			// 历史库查询失败时跳过该组（不污染总体统计）。
			continue
		}
		loadPoints := make([]*api.TrainLoadPoint, 0, len(histRows))
		for _, r := range histRows {
			if r == nil || r.RecordTime == "" {
				continue
			}
			loadPoints = append(loadPoints, &api.TrainLoadPoint{Time: r.RecordTime, Power: r.Value})
		}
		realItems := convertLoadPointsToRealPoints(loadPoints)
		if len(realItems) == 0 {
			// 历史库无可用真实点（该 mrid 当日未补到数），
			// 跳过该组，不写入 0 样本的"假准确率"记录。
			continue
		}

		mae, mape, rmse, sample, acc, r2 := computeAccuracyByModelType(preds, realItems, k.ModelType)
		rec := &forecastaccuracyrecord.ForecastAccuracyRecord{
			ID:              common.GenerateID(),
			StatDate:        statDate,
			Mrid:            k.Mrid,
			RadioAreaMrid:   k.RadioAreaMrid,
			ModelType:       k.ModelType,
			AlgorithmType:   k.AlgorithmType,
			SampleCount:     sample,
			Mae:             mae,
			Mape:            mape,
			Rmse:            rmse,
			Fit:             r2,
			Accuracy:        acc,
			CreateTime:      createTime,
			CreateTimeStamp: nowStamp,
		}
		// 覆盖写入：按 (stat_date, mrid, model_type, algorithm_type) 唯一键，
		// 先删除既有记录再插入本次计算结果，保证同一模型 + 台账 + 日期只有一条数据。
		//
		// 为什么不用 ON CONFLICT / UPSERT：该语法依赖方言支持与列匹配，
		// 在目标数据库上可能静默失效（表现为重复插入或报唯一键冲突），不易排查；
		// delete + insert 语义直白，跨 SQLite / 达梦 DM8 行为一致。
		//
		// 放在事务内保证原子性：若插入失败，已删除的旧记录会随事务回滚，
		// 不会因"删成功、插失败"导致历史统计数据丢失。
		//
		// DB 侧已移除同列复合唯一索引（唯一性不再由数据库兜底），
		// 故整段"删 + 插"临界区由 accuracyWriteMutex 串行化，
		// 避免定时任务与手动触发并发时交错插出两条重复行。
		if err := writeAccuracyRecord(ctx, s.srv.Store().GetGORMDB(), rec); err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, nil
}

// writeAccuracyRecord 覆盖写入单条准确率记录（"先删后插"，同一事务内）。
//
// 并发保护：整段事务在 accuracyWriteMutex 内串行执行。DB 侧的唯一索引已移除，
// 若不加锁，两条并发事务的 DELETE 与 INSERT 交错执行会各自插一条，
// 留下同一唯一键的重复行，导致台区聚合 SUM(sample_count) / AVG(mae) 被放大。
//
// 锁的粒度：只覆盖"删 + 插"这段毫秒级写事务，不阻塞指标计算与 HTTP 触发。
func writeAccuracyRecord(ctx context.Context, db *gorm.DB, rec *forecastaccuracyrecord.ForecastAccuracyRecord) error {
	if rec == nil {
		return nil
	}
	accuracyWriteMutex.Lock()
	defer accuracyWriteMutex.Unlock()

	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		deleted, err := forecastaccuracyrecord.DeleteByUniqueKey(
			tx, rec.StatDate, rec.Mrid, rec.ModelType, rec.AlgorithmType)
		if err != nil {
			return fmt.Errorf("删除旧的准确率记录失败: %w", err)
		}
		if deleted > 0 {
			log.Infof("准确率记录已存在并被覆盖: statDate=%s mrid=%s modelType=%s algorithmType=%s, 删除旧 %d 条",
				rec.StatDate, rec.Mrid, rec.ModelType, rec.AlgorithmType, deleted)
		}
		if err := tx.Create(rec).Error; err != nil {
			return fmt.Errorf("写入准确率记录失败: %w", err)
		}
		return nil
	})
}

// convertLoadPointsToRealPoints 把历史点（TrainLoadPoint，来自本地历史实时库）
// 转为 computeAccuracy 期望的 HistoryRealPoint。
//
// 转换规则：
//   - Time 字符串 → 毫秒时间戳 = parse(LoadPoint.Time).Unix() * 1000；
//     与 RealDataClient.QueryRealData 返回的毫秒时间戳保持一致（Java 上游约定），
//     computeAccuracy 内部统一按毫秒解析后除以 1000 折成秒。
//   - Power → Value 直接拷贝。
//   - Time 解析失败的点直接丢弃（不污染对齐逻辑）。
func convertLoadPointsToRealPoints(pts []*api.TrainLoadPoint) []httpclient.HistoryRealPoint {
	if len(pts) == 0 {
		return nil
	}
	out := make([]httpclient.HistoryRealPoint, 0, len(pts))
	for _, p := range pts {
		if p == nil || p.Time == "" {
			continue
		}
		t, err := time.ParseInLocation("2006-01-02 15:04:05", p.Time, time.Local)
		if err != nil {
			continue
		}
		out = append(out, httpclient.HistoryRealPoint{
			Mrid:    "", // LoadPoint 不携带 mrid（按 mrid 单点查询时无歧义）
			Time:    t.Unix() * 1000,
			TimeStr: p.Time,
			Value:   p.Power,
		})
	}
	return out
}

// newAccuracyGinContext 把 context.Context 包装成 *gin.Context，
// 让 HistoryRealDataService.List（签名是 *gin.Context）可以从非 HTTP 入口被调用。
//
// 与 task/newTaskGinContext 实现一致；不复用是因为 service → task 跨包调用
// 会把分层倒过来，且 helper 本身很小（< 20 行）。
func newAccuracyGinContext(ctx context.Context) *gin.Context {
	engine := gin.New()
	c := gin.CreateTestContextOnly(nil, engine)
	if ctx == nil {
		ctx = context.Background()
	}
	// 注意：必须先判空再调用 WithContext。
	// gin.CreateTestContextOnly 传入 nil writer 时，c.Request 初始就是 nil，
	// 直接 c.Request.WithContext(ctx) 会 nil 解引用 panic。
	if c.Request == nil {
		c.Request, _ = http.NewRequest(http.MethodGet, "/accuracy", nil)
	}
	c.Request = c.Request.WithContext(ctx)
	return c
}

// dayRange 给定 YYYY-MM-DD，返回 [00:00:00, 23:59:59]。
func dayRange(statDate string) (string, string) {
	return statDate + " 00:00:00", statDate + " 23:59:59"
}

// mapeMinRealValue 真实值分母下限（单位与功率一致，如 kW / MW）。
//
// 仅 computeAccuracyLoad（负荷口径）使用：MAPE/RMSE 的分母为逐点 |real|，
// 当真实值 v 趋近 0 时分母塌缩，比值被放大到任意大，因此整点剔除低值样本。
// 光伏口径（computeAccuracy）已改用 realMax 全局归一化，不需要此阈值。
const mapeMinRealValue = 1.0

// isLoadModel 判断 model_type 是否为负荷场景（大小写不敏感）。
// 与 forecast_data_service.go 的 resolveDeviceType 中 NORMAL_LOAD 判定一致。
func isLoadModel(modelType string) bool {
	key := strings.ToUpper(strings.TrimSpace(modelType))
	return key == "LOAD" || key == "NORMAL_LOAD"
}

// computeAccuracyByModelType 按 model_type 分流误差指标计算口径：
//   - 负荷（Load / NORMAL_LOAD）→ computeAccuracyLoad（逐点相对误差 + 归一化 RMSE）
//   - 光伏 / 其他 → computeAccuracy（realMax 全局归一化 MAPE）
func computeAccuracyByModelType(preds []*forecastdata.ForecastData, reals []httpclient.HistoryRealPoint, modelType string) (mae, mape, rmse float64, sample int64, accuracy float64, r2 float64) {
	if isLoadModel(modelType) {
		return computeAccuracyLoad(preds, reals)
	}
	return computeAccuracy(preds, reals)
}

// alignedSample 预测-真实配对样本（内部结构）。
type alignedSample struct {
	pred float64
	real float64
}

// alignPredReal 把预测行与真实数据按 TimeStr 精确对齐，返回去重后的配对样本。
//
// 对齐口径：直接用 TimeStr 与预测行的 CreateTime 字符串做**精确匹配**，
// 同一时间字符串视为同一时刻配对，避免解析/时区/精度误差导致的错位。
//
// 去重规则：同一 (mrid, radio_area_mrid, model_type, algorithm_type) 分组下
// 可能存在多个 model_name 的预测行（不同模型台账行写入了同一时刻）。
// 不去重会让指标被重复计权。按 (create_time, id) 升序取第一条，保证结果确定可复现。
//
// 重复记录数通过 dupCount 返回，由调用方决定是否告警。
func alignPredReal(preds []*forecastdata.ForecastData, reals []httpclient.HistoryRealPoint) (aligned []alignedSample, dupCount int) {
	// 真实数据按 TimeStr 建立"时间字符串 → 真实值"精确索引。
	realByTimeStr := make(map[string]float64, len(reals))
	invalidRealCount := 0
	for _, r := range reals {
		if r.TimeStr == "" {
			invalidRealCount++
			continue
		}
		// 同时间重复时保留后一条（与上游"最后一条胜出"语义一致）。
		realByTimeStr[r.TimeStr] = r.Value
	}
	if invalidRealCount > 0 {
		log.Warnf("alignPredReal: 真实数据 %d 条 TimeStr 为空，已跳过", invalidRealCount)
	}
	if len(realByTimeStr) == 0 {
		return nil, 0
	}

	ordered := make([]*forecastdata.ForecastData, 0, len(preds))
	for _, p := range preds {
		if p != nil {
			ordered = append(ordered, p)
		}
	}
	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].CreateTime != ordered[j].CreateTime {
			return ordered[i].CreateTime < ordered[j].CreateTime
		}
		return ordered[i].ID < ordered[j].ID
	})

	aligned = make([]alignedSample, 0, len(ordered))
	seenTimeStr := make(map[string]struct{}, len(ordered))
	for _, p := range ordered {
		if _, ok := seenTimeStr[p.CreateTime]; ok {
			dupCount++
			continue
		}
		seenTimeStr[p.CreateTime] = struct{}{}
		// 按时间字符串精确匹配（同一时刻配对），不做"就近取值"。
		realVal, ok := realByTimeStr[p.CreateTime]
		if !ok {
			continue
		}
		aligned = append(aligned, alignedSample{pred: p.Value, real: realVal})
	}
	return aligned, dupCount
}

// computeAccuracy 光伏/通用场景误差指标计算。
//
// 公式：
//
//	MAE  = Σ|pred-real|/n
//	MAPE = Σ(|pred-real|/|realMax|)/n（分母为当日真实值最大绝对值，全局归一化）
//	RMSE = sqrt(Σ((pred-real)/real)²/n)（归一化 RMSE，与负荷口径一致）
//	Acc  = (1 - MAPE) × 100
//	R²   = 1 - SS_res/SS_tot
//
// 样本过滤：真实值 |real| < mapeMinRealValue 时整点剔除（避免 RMSE 分母塌缩）。
//
// 返回：MAE/MAPE/RMSE/sampleCount/accuracy/R2。
func computeAccuracy(preds []*forecastdata.ForecastData, reals []httpclient.HistoryRealPoint) (mae, mape, rmse float64, sample int64, accuracy float64, r2 float64) {
	if len(preds) == 0 || len(reals) == 0 {
		return 0, 0, 0, 0, 0, 0
	}
	aligned, dupCount := alignPredReal(preds, reals)
	if len(aligned) == 0 {
		return 0, 0, 0, 0, 0, 0
	}
	if dupCount > 0 {
		log.Warnf("computeAccuracy: 预测数据存在 %d 条同时间戳重复记录（已按时间戳去重），请检查多模型台账写入", dupCount)
	}

	// absDiffSum 累计 |Δ| 供 MAPE（realMax 归一化）；nrmseSum 累计 (Δ/real)² 供归一化 RMSE；
	// sqSum 累计原始 Δ² 供 R²。
	var absSum, absDiffSum, nrmseSum, sqSum float64
	// realSum/realSumSq 用于 R² 分母 SS_tot = Σ(real-mean)² = Σreal² - n×mean²。
	var realSum, realSumSq float64
	realMax := 0.0
	skippedLowReal := 0
	for _, s := range aligned {
		diff := s.pred - s.real
		absDiff := math.Abs(diff)

		// 真实值为 0 或低于分母下限时归一化 RMSE 分母塌缩，整点剔除。
		if math.Abs(s.real) < mapeMinRealValue {
			skippedLowReal++
			continue
		}
		relSq := diff / s.real // (pred-real) / real（可为负，平方后无影响）

		absSum += absDiff
		absDiffSum += absDiff
		nrmseSum += relSq * relSq
		sqSum += diff * diff
		realSum += s.real
		realSumSq += s.real * s.real
		if a := math.Abs(s.real); a > realMax {
			realMax = a
		}
		sample++
	}

	if sample > 0 {
		n := float64(sample)
		mae = absSum / n
		rmse = math.Sqrt(nrmseSum / n) // 归一化 RMSE = sqrt(Σ((pred-real)/real)²/n)
		// MAPE = Σ(|pred-real|/|realMax|)/n = Σ|pred-real| / (n × |realMax|)。
		// realMax = 0（真实值全为 0）时分母塌缩，MAPE 置 0 并告警。
		if realMax > 0 {
			mape = absDiffSum / (n * realMax)
		} else {
			log.Warnf("computeAccuracy: 真实值最大值为 0（n=%d），MAPE 分母塌缩，置 0", sample)
		}
		// R² = 1 - SS_res/SS_tot，SS_tot = Σ(real-mean)² = Σreal² - n×mean²。
		// SS_tot = 0（所有真实值相同）时 R² 无定义，保持 0 并告警。
		mean := realSum / n
		ssTot := realSumSq - n*mean*mean
		if ssTot > 0 {
			r2 = 1 - sqSum/ssTot
		} else {
			log.Warnf("computeAccuracy: 真实值方差为 0（n=%d, mean=%.4f），R² 无定义，置 0", sample, mean)
		}
	}
	// 准确率 = (1 - MAPE) × 100，与 MAPE 共用同一批有效样本。
	// MAPE 越小准确率越高：完美预测 MAPE=0 → 准确率=100%。
	if sample > 0 {
		accuracy = (1 - mape) * 100
		if accuracy < 0 {
			accuracy = 0
		}
	}
	if sample > 0 && mape > 1 {
		log.Warnf(
			"computeAccuracy: MAPE=%.4f 超过 1（realMax=%.2f，低值样本已剔除 %d/%d），"+
				"请核查模型效果或预测/真实数据是否错位",
			mape, realMax, skippedLowReal, sample)
	}
	if sample > 0 && r2 < 0 {
		log.Warnf("computeAccuracy: R²=%.4f < 0（n=%d），模型拟合劣于直接预测均值，请核查模型效果", r2, sample)
	}
	return mae, mape, rmse, sample, accuracy, r2
}

// computeAccuracyLoad 负荷预测场景误差指标计算。
//
// 与 computeAccuracy（光伏/通用）的差异：负荷预测用**逐点相对误差**归一化，
// 不使用 realMax 全局归一化（负荷通常不趋近 0，逐点相对误差更精确）。
//
// 公式（负荷专用）：
//
//	MAE  = Σ|pred-real|/n
//	MAPE = Σ(|pred-real|/|real|)/n     ← 逐点相对误差，分母为各点 |real|
//	RMSE = sqrt(Σ((pred-real)/real)²/n) ← 归一化 RMSE，分母为各点 real
//	Acc  = (1 - RMSE) × 100             ← 准确率基于归一化 RMSE
//	R²   = 1 - SS_res/SS_tot
//
// 样本过滤：真实值 |real| < mapeMinRealValue 时整点剔除（避免 MAPE/RMSE 分母塌缩）。
//
// 返回：MAE/MAPE/RMSE/sampleCount/accuracy/R2。
func computeAccuracyLoad(preds []*forecastdata.ForecastData, reals []httpclient.HistoryRealPoint) (mae, mape, rmse float64, sample int64, accuracy float64, r2 float64) {
	if len(preds) == 0 || len(reals) == 0 {
		return 0, 0, 0, 0, 0, 0
	}
	aligned, dupCount := alignPredReal(preds, reals)
	if len(aligned) == 0 {
		return 0, 0, 0, 0, 0, 0
	}
	if dupCount > 0 {
		log.Warnf("computeAccuracyLoad: 预测数据存在 %d 条同时间戳重复记录（已按时间戳去重），请检查多模型台账写入", dupCount)
	}

	// 逐点相对误差累加（负荷口径）。
	// pctSum 累计 |Δ|/|real|，nrmseSum 累计 (Δ/real)²，sqSum 累计原始 Δ²（供 R²）。
	var absSum, pctSum, nrmseSum, sqSum float64
	// realSum/realSumSq 用于 R² 分母 SS_tot = Σ(real-mean)² = Σreal² - n×mean²。
	var realSum, realSumSq float64
	skippedLowReal := 0
	for _, s := range aligned {
		diff := s.pred - s.real
		absDiff := math.Abs(diff)

		// 真实值为 0 或低于分母下限时 MAPE/RMSE 分母塌缩，整点剔除。
		// 用 math.Abs 同时覆盖负值（个别设备存在负功率，如反送电 / 计量负值）。
		if math.Abs(s.real) < mapeMinRealValue {
			skippedLowReal++
			continue
		}
		rel := absDiff / math.Abs(s.real) // |pred-real| / |real|
		relSq := diff / s.real            // (pred-real) / real（可为负，平方后无影响）

		absSum += absDiff
		pctSum += rel
		nrmseSum += relSq * relSq
		sqSum += diff * diff
		realSum += s.real
		realSumSq += s.real * s.real
		sample++
	}

	if sample > 0 {
		n := float64(sample)
		mae = absSum / n
		mape = pctSum / n
		rmse = math.Sqrt(nrmseSum / n) // 归一化 RMSE = sqrt(Σ((pred-real)/real)²/n)
		// R² = 1 - SS_res/SS_tot，SS_tot = Σ(real-mean)² = Σreal² - n×mean²。
		// SS_res 用原始残差平方和（非归一化），与 R² 标准定义一致。
		mean := realSum / n
		ssTot := realSumSq - n*mean*mean
		if ssTot > 0 {
			r2 = 1 - sqSum/ssTot
		} else {
			log.Warnf("computeAccuracyLoad: 真实值方差为 0（n=%d, mean=%.4f），R² 无定义，置 0", sample, mean)
		}
	}
	// 准确率 = (1 - RMSE) × 100（负荷口径，基于归一化 RMSE）。
	// RMSE 越小准确率越高：完美预测 RMSE=0 → 准确率=100%。
	if sample > 0 {
		accuracy = (1 - rmse) * 100
		if accuracy < 0 {
			accuracy = 0
		}
	}
	if sample > 0 && rmse > 1 {
		log.Warnf(
			"computeAccuracyLoad: 归一化 RMSE=%.4f 超过 1（低值样本已剔除 %d/%d），"+
				"请核查模型效果或预测/真实数据是否错位",
			rmse, skippedLowReal, sample)
	}
	if sample > 0 && r2 < 0 {
		log.Warnf("computeAccuracyLoad: R²=%.4f < 0（n=%d），模型拟合劣于直接预测均值，请核查模型效果", r2, sample)
	}
	return mae, mape, rmse, sample, accuracy, r2
}

// List 历史预测准确率查询。
//
// 入口分流（与预测数据 List / Statistics 同一套语义，按 model_type 区分负荷 / 光伏）：
//   - Photovoltaic（model_type = PV/Photovoltaic）：
//   - 传了 mrid（设备级）→ 直接按 mrid 查明细，与负荷分支同一条 SQL；
//   - 未传 mrid（通常只传 radio_area_mrid，台区聚合）→ 按 stat_date 分组聚合，
//     mae/mape/rmse/accuracy 取 AVG 作为该台区"当天的预测准确度"，
//     sample_count 求和，mrid/id 留空（聚合行无单台含义）；
//   - Load / 其他 → 按 mrid/radio_area_mrid 过滤直接返回明细（不聚合，
//     负荷的 forecast_accuracy_record.mrid 即台区 mrid，语义等价）。
//
// 通用行为：
//   - 至少传一个时间范围（start_time/end_time），否则返回业务错误；
//   - mrid 优先于 radio_area_mrid（与 forecastDataWhere 口径一致）；
//   - 时间字段对 stat_date 字符串进行 between 比对。
func (s *forecastAccuracyService) List(context *gin.Context, dto api.ForecastAccuracyRecordQueryDTO) ([]*forecastaccuracyrecord.ForecastAccuracyRecord, error) {
	if dto.StartTime == "" && dto.EndTime == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "请传入 start_time/end_time")
	}
	// 光伏 + 未指定 mrid → 台区（或全量）按天聚合取平均准确度。
	if isPhotovoltaicModel(dto.ModelType) && dto.Mrid == "" {
		return s.listPhotovoltaicAggregated(context, dto)
	}
	return s.listRaw(context, dto)
}

// listRaw 明细查询：负荷 / 光伏设备级共用（不做任何聚合）。
func (s *forecastAccuracyService) listRaw(context *gin.Context, dto api.ForecastAccuracyRecordQueryDTO) ([]*forecastaccuracyrecord.ForecastAccuracyRecord, error) {
	q := s.srv.Store().GetGORMDB().WithContext(context).
		Table(forecastaccuracyrecord.TableNameForecastAccuracyRecord)

	// mrid 优先：传了 mrid 就是设备/台区级直查，radio_area_mrid 不再叠加。
	if dto.Mrid != "" {
		q = q.Where("mrid = ?", dto.Mrid)
	} else if dto.RadioAreaMrid != "" {
		q = q.Where("radio_area_mrid = ?", dto.RadioAreaMrid)
	}
	if dto.ModelType != "" {
		q = q.Where("model_type = ?", dto.ModelType)
	}
	if dto.AlgorithmType != "" {
		q = q.Where("algorithm_type = ?", dto.AlgorithmType)
	}
	if dto.StartTime != "" {
		q = q.Where("stat_date >= ?", dto.StartTime[:10])
	}
	if dto.EndTime != "" {
		q = q.Where("stat_date <= ?", dto.EndTime[:10])
	}

	var rows []*forecastaccuracyrecord.ForecastAccuracyRecord
	if err := q.Order("stat_date desc, id desc").Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("查询历史准确率失败: %w", err)
	}
	for _, r := range rows {
		if r == nil {
			continue
		}
		r.Mae = roundToDecimals(r.Mae, 2)
		r.Mape = roundToDecimals(r.Mape, 2)
		r.Rmse = roundToDecimals(r.Rmse, 2)
		r.Fit = roundToDecimals(r.Fit, 2)
		r.Accuracy = roundToDecimals(r.Accuracy, 2)
	}
	return rows, nil
}

// listPhotovoltaicAggregated 光伏台区聚合查询。
//
// 语义：光伏 forecast_accuracy_record.mrid 是设备 mrid，同一台区同一天下有多台设备
// 各自一行准确率；台区级"当天的预测准确度" = 各设备指标的算术平均。
//
// 分组粒度：(stat_date, radio_area_mrid, model_type, algorithm_type)——
//   - 传了 radio_area_mrid 时天然收敛为"该台区每天"一行；
//   - 保留 algorithm_type 分组，避免不同算法的准确率被混算；
//     若需要每天单行，调用方带上 algorithm_type 过滤即可。
//
// 指标口径：
//   - mae / mape / rmse / accuracy → AVG（保留 6 位小数，收敛浮点尾巴）；
//   - sample_count → SUM（台区当天参与对比的样本总量）；
//   - id / mrid → 不输出（聚合行无单条记录 / 单台设备含义）；
//   - create_time / create_time_stamp → MAX（最近一次写入时间）。
func (s *forecastAccuracyService) listPhotovoltaicAggregated(context *gin.Context, dto api.ForecastAccuracyRecordQueryDTO) ([]*forecastaccuracyrecord.ForecastAccuracyRecord, error) {
	q := s.srv.Store().GetGORMDB().WithContext(context).
		Table(forecastaccuracyrecord.TableNameForecastAccuracyRecord).
		Select(
			"stat_date, " +
				"radio_area_mrid, " +
				"MAX(model_type) AS model_type, " +
				"MAX(algorithm_type) AS algorithm_type, " +
				"SUM(sample_count) AS sample_count, " +
				"AVG(mae) AS mae, " +
				"AVG(mape) AS mape, " +
				"AVG(rmse) AS rmse, " +
				"AVG(fit) AS fit, " +
				"AVG(accuracy) AS accuracy, " +
				"MAX(create_time) AS create_time, " +
				"MAX(create_time_stamp) AS create_time_stamp",
		).
		Group("stat_date, radio_area_mrid, model_type, algorithm_type")

	// mrid 优先的口径在聚合分支不生效（本分支仅在 mrid 为空时进入），
	// 直接按台区 / 模型 / 算法 / 时间过滤。
	if dto.RadioAreaMrid != "" {
		q = q.Where("radio_area_mrid = ?", dto.RadioAreaMrid)
	}
	if dto.ModelType != "" {
		q = q.Where("model_type = ?", dto.ModelType)
	}
	if dto.AlgorithmType != "" {
		q = q.Where("algorithm_type = ?", dto.AlgorithmType)
	}
	if dto.StartTime != "" {
		q = q.Where("stat_date >= ?", dto.StartTime[:10])
	}
	if dto.EndTime != "" {
		q = q.Where("stat_date <= ?", dto.EndTime[:10])
	}

	var rows []*forecastaccuracyrecord.ForecastAccuracyRecord
	if err := q.Order("stat_date desc, radio_area_mrid asc").
		Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("查询历史准确率(台区聚合)失败: %w", err)
	}
	// AVG 产生的浮点尾巴统一收敛，避免透出到前端。
	for _, r := range rows {
		if r == nil {
			continue
		}
		r.Mae = roundToDecimals(r.Mae, 2)
		r.Mape = roundToDecimals(r.Mape, 2)
		r.Rmse = roundToDecimals(r.Rmse, 2)
		r.Fit = roundToDecimals(r.Fit, 2)
		r.Accuracy = roundToDecimals(r.Accuracy, 2)
	}
	return rows, nil
}
