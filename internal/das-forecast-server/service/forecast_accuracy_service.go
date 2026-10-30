package service

import (
	"context"
	"fmt"
	"git.utapp.cn/das-go/internal/pkg/common"
	"math"
	"net/http"
	"sort"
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
	"github.com/spf13/viper"
	"gorm.io/gorm"
)

type forecastAccuracyService struct {
	srv          srv_interface.Server
	realDataHTTP *httpclient.RealDataClient
}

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

		mae, mape, rmse, sample, acc, r2 := computeAccuracy(preds, realItems)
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
		// delete + insert 语义直白，跨 SQLite / MySQL 行为一致。
		//
		// 放在事务内保证原子性：若插入失败，已删除的旧记录会随事务回滚，
		// 不会因"删成功、插失败"导致历史统计数据丢失。
		// 数据库侧另有 forecast_accuracy_record 上的唯一索引兜底，
		// 防止应用层判断被绕过时产生重复脏数据。
		if err := s.srv.Store().GetGORMDB().WithContext(ctx).
			Transaction(func(tx *gorm.DB) error {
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
			}); err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, nil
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

// mapeMinRealValue 真实值分母下限（单位与功率一致，如 kW / MW，需按台账量纲确认）。
//
// 背景：MAPE = |p-v| / |v|，当真实值 v 趋近 0 时分母塌缩，比值被放大到任意大。
// 典型触发场景（A 类根因）：
//   - 光伏：夜间出力≈0，白天/夜间交替，夜间点若 pred 有微正偏差即贡献数百个百分点；
//   - 负荷：深夜低谷负荷≈0，若与白天量级混算同理。
//
// 单个 v=0.5、p=3 的样本就能贡献 5.0（500%），把整日 MAPE 推到 >1，
// 进而使 accuracy = 1 - mape 被 clamp 到 0，指标彻底失去区分度。
//
// 处置：真实值低于该阈值的样本视为"无统计意义"，整点剔除（MAE/MAPE/RMSE 同口径剔除），
// 保证三个指标基于同一批有效样本、可横向比较。
// 注意：不能用"仅 MAPE 跳过、MAE 仍计入"的方式，否则三个指标分母不同，
// 会出现 MAE 正常而 MAPE 爆炸的失真对比。
//
// 阈值取值原则：取远大于浮点噪声、且远小于正常运行段最小出力；
// 若台账量纲为 MW 而非 kW，需同步下调该阈值。
const mapeMinRealValue = 1.0

// 准确率（accuracy）口径常量。
//
// 准确率 = 命中点数 / 当日 96 个标准时点 × 100。
//
// 命中判定采用"混合阈值"（稳健口径）：
//
//	命中条件：|预测值 - 实际值| <= max(absFloor, hitRatio × |实际值|)
//	  其中 absFloor = 当日真实值峰值 × floorRatio
//
// 为什么用混合阈值而不是纯相对误差：
//   - 纯相对误差（|Δ|/|real| <= hitRatio）在真实值趋近 0 时（夜间光伏/低谷负荷）
//     分母塌缩，比值爆炸，判定失去意义；
//   - 纯绝对误差（固定 kW 阈值）跨容量无法横向比较，
//     同一 10kW 阈值对 5000kW 台区过松、对 50kW 台区过严；
//   - 混合阈值取两者较大值：低出力段走 absFloor（随容量伸缩），
//     高出力段走 relRatio×|real|（相对误差约束），既稳健又可横比。
//
// 说明：
//   - 相对误差分母为实际值的绝对值（负值设备按绝对值参与计算）；
//   - 实际值为 0 且预测值也为 0 → absFloor 起作用 → 命中；
//     实际值为 0 但预测值 ≠ 0 → 只要 |Δ| <= absFloor 仍命中（夜间小波动容差）。
//
// 为什么分母固定为 96：
//
//	一天 15min 粒度共 96 个时点，准确率分母固定为该值，
//	缺失时点计为未命中，语义 = "当日 96 个时点中预测落在误差带内的占比"，
//	不同台区 / 不同模型之间可直接比较。
const (
	// accuracyDayPoints 当日标准预测点数：15min 粒度 × 96 = 一天 96 个点。
	// 准确率的分母固定为该值，不随有效样本数变化。
	accuracyDayPoints = 96

	// defaultAccuracyHitRatio 命中判定的相对误差阈值默认值（5%）。
	// 命中条件：|预测值-实际值| <= max(absFloor, hitRatio × |实际值|)。
	defaultAccuracyHitRatio = 0.05

	// defaultAccuracyFloorRatio 绝对误差地板 absFloor 占当日真实值峰值的比例默认值（5%）。
	// absFloor = peakReal × floorRatio，随台区容量自动伸缩，无需按台区单独调参。
	// 取 0 表示不启用地板（退化为纯相对误差，夜间易失真）。
	defaultAccuracyFloorRatio = 0.05

	// accuracyMinPeakReal 真实值峰值的下限。
	// 防止当日真实值全为 0（补数异常 / 设备停运）时 absFloor 被压成 0，
	// 导致本该算命中的点（预测值同为 0）反而被判为未命中。
	accuracyMinPeakReal = 1.0
)

// 准确率阈值配置 key（viper）。集中常量便于跨文件引用 + 单测 mock。
const (
	forecastAccuracyHitRatioKey   = "forecast_accuracy.rel_error_ratio"
	forecastAccuracyFloorRatioKey = "forecast_accuracy.floor_ratio"
)

// accuracyHitThresholds 读准确率命中判定阈值配置，缺省回落到内置默认值。
//
// 语义：
//   - rel_error_ratio：命中判定的相对误差上限，取值 (0,1]。
//     超出范围时按默认值处理并告警，避免误配置把准确率压成 0 或放大到无意义。
//   - floor_ratio：绝对误差地板 absFloor 占当日真实值峰值的比例，取值 [0,1]。
//     0 表示不启用地板（退化为纯相对误差）。
//
// 未配置时保持与升级前一致的默认行为，保证平滑上线。
func accuracyHitThresholds() (hitRatio, floorRatio float64) {
	hitRatio = defaultAccuracyHitRatio
	floorRatio = defaultAccuracyFloorRatio

	if viper.IsSet(forecastAccuracyHitRatioKey) {
		v := viper.GetFloat64(forecastAccuracyHitRatioKey)
		if v > 0 && v <= 1 {
			hitRatio = v
		} else {
			log.Warnf("%s=%v 非法（应在 (0,1] 内），回退默认值 %.2f",
				forecastAccuracyHitRatioKey, v, defaultAccuracyHitRatio)
		}
	}
	if viper.IsSet(forecastAccuracyFloorRatioKey) {
		v := viper.GetFloat64(forecastAccuracyFloorRatioKey)
		if v >= 0 && v <= 1 {
			floorRatio = v
		} else {
			log.Warnf("%s=%v 非法（应在 [0,1] 内），回退默认值 %.2f",
				forecastAccuracyFloorRatioKey, v, defaultAccuracyFloorRatio)
		}
	}
	return hitRatio, floorRatio
}

// computeAccuracy 按"预测时间戳"与真实数据时间戳一一对齐计算误差指标。
//
// 对齐策略：每个预测样本取真实数据中时间戳最接近的样本；
// 时间戳偏差超过 30 分钟视为不对齐，该样本不计入统计。
//
// 两套口径并存（分母不同，各自清晰）：
//
//  1. 误差指标 MAE / MAPE / RMSE：沿用原口径 —— 真实值低于 mapeMinRealValue
//     （MAPE 分母塌缩）的样本整点剔除，三个指标共用同一批有效样本，可横向比较。
//
//  2. 准确率 Accuracy：命中点数 / 96 × 100。
//     命中判定为混合阈值：|预测值-实际值| <= max(absFloor, hitRatio×|实际值|)，
//     其中 absFloor = 当日真实值峰值 × floorRatio（默认 5%），
//     **不剔除夜间样本**，因此分母恒为当日 96 个标准时点，
//     语义 = "当日 96 个时点中预测落在误差带内的占比"。
//
//  3. 拟合优度 R² = 1 - SS_res/SS_tot（SS_tot = Σ(real-mean)²）。
//     与 MAE/MAPE/RMSE 共用同一批有效样本（剔除真实值过低样本），
//     无量纲，跨台账可比；R²=1 完美拟合，R²<0 说明不如"直接预测均值"。
//
// 时间单位：
//   - preds[i].CreateTimeStamp 是秒（与 forecast_data 表一致）；
//   - reals[i].Time 是毫秒（上游 config-server 返回的时间戳），
//     此处除以 1000 折成秒后与 preds 对齐；
//   - 30 分钟（1800s）偏差阈值按秒比较，与原逻辑一致。
//
// 指标量纲（重要，避免误读）：
//   - MAE / RMSE 的量纲 = 功率绝对值（与预测值同单位，典型为 kW/MW）。
//     因此数值大于 1 是正常现象，不代表"精度差"，必须结合设备额定容量解读；
//     例如 5000kW 台账的 MAE=300 意为平均偏差 300kW（6%）。
//   - MAPE 为无量纲相对误差，正常落在 [0,1]（0.2 = 20%）。
//   - Accuracy 为命中率百分比，落在 [0,100]（85 表示 96 个时点中 81.6 个命中）。
//   - R² 为无量纲拟合优度，正常落在 (-∞, 1]。
//
// 返回：MAE/MAPE/RMSE/sampleCount/accuracy/R2。
//   - sampleCount = MAE/MAPE/RMSE/R2 的有效样本数（剔除真实值过低样本后的数量），
//     **不是**准确率的分母（准确率分母固定为 accuracyDayPoints = 96）。
func computeAccuracy(preds []*forecastdata.ForecastData, reals []httpclient.HistoryRealPoint) (mae, mape, rmse float64, sample int64, accuracy float64, r2 float64) {
	if len(preds) == 0 || len(reals) == 0 {
		return 0, 0, 0, 0, 0, 0
	}
	// 真实数据按 TimeStr 建立"时间字符串 → 真实值"精确索引。
	//
	// 对齐口径：直接用 TimeStr 与预测行的 CreateTime 字符串做**精确匹配**，
	// 同一时间字符串视为同一时刻配对，避免解析/时区/精度误差导致的错位。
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
		log.Warnf("computeAccuracy: 真实数据 %d 条 TimeStr 为空，已跳过", invalidRealCount)
	}
	if len(realByTimeStr) == 0 {
		return 0, 0, 0, 0, 0, 0
	}

	// 按时间字符串去重：同一 (mrid, radio_area_mrid, model_type, algorithm_type) 分组下
	// 可能存在多个 model_name 的预测行（不同模型台账行写入了同一时刻）。
	// 不去重会让命中点数超过 96，准确率可能 >100%，误差指标也会被重复计权。
	// 去重规则：按 (create_time, id) 升序取第一条，保证结果确定可复现。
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

	// 第一轮：按 TimeStr 精确对齐真实数据，收集可对比样本并统计当日真实值峰值。
	// 峰值用于推导绝对误差地板 absFloor（混合阈值的低值段容差），需先扫全量再判命中。
	type alignedSample struct {
		pred float64
		real float64
	}
	aligned := make([]alignedSample, 0, len(ordered))
	peakReal := 0.0
	dupCount := 0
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
		if a := math.Abs(realVal); a > peakReal {
			peakReal = a
		}
	}
	if len(aligned) == 0 {
		return 0, 0, 0, 0, 0, 0
	}
	if dupCount > 0 {
		log.Warnf("computeAccuracy: 预测数据存在 %d 条同时间戳重复记录（已按时间戳去重），请检查多模型台账写入", dupCount)
	}
	if len(aligned) < accuracyDayPoints {
		// 准确率分母固定为 96，可对比样本不足时缺失部分计为未命中；
		// 这会拉低准确率，但属于"数据缺失"而非"模型不准"，必须显式告警便于区分。
		log.Warnf("computeAccuracy: 当日可对比样本仅 %d 个（标准 %d 个），准确率分母固定为 %d，缺失部分计为未命中；"+
			"请核查预测数据完整性或历史实时数据补数情况",
			len(aligned), accuracyDayPoints, accuracyDayPoints)
	}
	if peakReal < accuracyMinPeakReal {
		peakReal = accuracyMinPeakReal
	}
	hitRatio, floorRatio := accuracyHitThresholds()
	absFloor := peakReal * floorRatio

	// 第二轮：分别按两套口径累加。
	// R² 与 MAE/MAPE/RMSE 共用同一批有效样本，便于横向对比。
	var absSum, pctSum, sqSum float64
	// realSum/realSumSq 用于 R² 分母 SS_tot = Σ(real-mean)² = Σreal² - n×mean²。
	var realSum, realSumSq float64
	// skippedLowReal 统计因真实值低于分母下限被剔除的样本数，仅用于日志观测。
	skippedLowReal := 0
	hitCount := 0
	for _, s := range aligned {
		diff := s.pred - s.real
		absDiff := math.Abs(diff)

		// (1) 准确率口径：混合阈值判定命中，不剔除夜间样本。
		//     命中条件：|预测值-实际值| <= max(absFloor, hitRatio × |实际值|)。
		//     absFloor = 当日真实值峰值 × floorRatio，低出力段（夜间/低谷）走 absFloor
		//     避免相对误差分母塌缩，高出力段走相对误差保证精度要求。
		//     实际值为 0 且预测值也为 0 时 absFloor >= 0 → 自然命中（误差=0）。
		threshold := hitRatio * math.Abs(s.real)
		if absFloor > threshold {
			threshold = absFloor
		}
		if absDiff <= threshold {
			hitCount++
		}

		// (2) 误差指标口径：真实值为 0 或低于分母下限时 MAPE 分母塌缩，整点剔除。
		// 用 math.Abs 同时覆盖负值（个别设备存在负功率，如反送电 / 计量负值）。
		if math.Abs(s.real) < mapeMinRealValue {
			skippedLowReal++
			continue
		}
		absSum += absDiff
		pctSum += absDiff / math.Abs(s.real)
		sqSum += diff * diff
		realSum += s.real
		realSumSq += s.real * s.real
		sample++
	}

	if sample > 0 {
		n := float64(sample)
		mae = absSum / n
		mape = pctSum / n
		rmse = math.Sqrt(sqSum / n)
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
	// 准确率 = 命中点数 / 96 × 100（分母固定，不随有效样本数变化）。
	accuracy = float64(hitCount) / float64(accuracyDayPoints) * 100
	if accuracy > 100 {
		// 理论上不会出现（去重后每时刻至多一条），兜底防止脏数据导致 >100%。
		accuracy = 100
	}
	// MAPE > 1 说明剔除低值样本后模型偏差依然过大（模型退化 / 数据错位）。
	// 准确率已与 MAPE 解耦，此处只告警、不再 clamp。
	if sample > 0 && mape > 1 {
		log.Warnf(
			"computeAccuracy: MAPE=%.4f 超过 1（mapeMinRealValue=%.2f，低值样本已剔除 %d/%d），"+
				"请核查模型效果或预测/真实数据是否错位",
			mape, mapeMinRealValue, skippedLowReal, sample)
	}
	// R² < 0 说明模型拟合劣于"直接预测均值"，必须显式告警。
	if sample > 0 && r2 < 0 {
		log.Warnf("computeAccuracy: R²=%.4f < 0（n=%d），模型拟合劣于直接预测均值，请核查模型效果", r2, sample)
	}
	return mae, mape, rmse, int64(hitCount), accuracy, r2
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
