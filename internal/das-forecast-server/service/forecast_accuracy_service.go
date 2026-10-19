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
	"github.com/gin-gonic/gin"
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
//  3. 对每组按 model_type 派生 deviceType，复用 ForecastDataService.ListHistoryLoad
//     从上游 yfk-common-dataquery 拉当日真实历史负荷（与预测任务 / 手工预测走同一条通道，
//     保证"预测/真实"两侧的设备类型语义一致，避免光伏模型误对负荷表）；
//  4. 把 ListHistoryLoad 返回的 []*api.TrainLoadPoint 转成 []httpclient.HistoryRealPoint
//     （毫秒时间戳 = parse(s).Unix() * 1000），复用 computeAccuracy；
//  5. 按最近时间戳对齐样本，计算 MAE/MAPE/RMSE/Accuracy；
//  6. 写入 forecast_accuracy_record。
//
// 失败语义：单组拉真实数据失败时跳过该组（不污染总体统计），与原 RealDataClient 行为一致。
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
		Mrid, ModelType, AlgorithmType string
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
			k := key{Mrid: r.Mrid, ModelType: r.ModelType, AlgorithmType: r.AlgorithmType}
			groups[k] = append(groups[k], r)
		}
	}

	now := time.Now()
	nowStamp := now.Unix()
	createTime := now.Format("2006-01-02 15:04:05")
	out := make([]*forecastaccuracyrecord.ForecastAccuracyRecord, 0, len(groups))

	// gin.Context 复用：与 ListHistoryLoad 接口签名一致（接受 *gin.Context 拿上游 HTTP 请求 context）。
	gc := newAccuracyGinContext(ctx)

	for k, preds := range groups {
		// 2) 拉当日真实历史：deviceType 直接传 model_type，ListHistoryLoad 内部
		//    会再调用 service 层的 resolveDeviceType 校验（Photovoltaic→PHOTOVOLTAIC / Load→NORMAL_LOAD），
		//    未知 / 空 model_type 会在底层直接抛业务错误，由本循环 skip 处理。
		loadPoints, lErr := s.srv.ForecastDataService().ListHistoryLoad(gc, k.Mrid, start, end, k.ModelType)
		if lErr != nil {
			// 真实接口 / 解析失败时跳过该组（不污染总体统计）。
			continue
		}
		realItems := convertLoadPointsToRealPoints(loadPoints)
		if len(realItems) == 0 {
			// 上游无可用真实点（mrid 设备 0 测点 / 全部超出 30min 阈值都会走到这里），
			// 跳过该组，不写入 0 样本的"假准确率"记录。
			continue
		}

		mae, mape, rmse, sample, acc := computeAccuracy(preds, realItems)
		rec := &forecastaccuracyrecord.ForecastAccuracyRecord{
			ID:              common.GenerateID(),
			StatDate:        statDate,
			Mrid:            k.Mrid,
			ModelType:       k.ModelType,
			AlgorithmType:   k.AlgorithmType,
			SampleCount:     sample,
			Mae:             mae,
			Mape:            mape,
			Rmse:            rmse,
			Accuracy:        acc,
			CreateTime:      createTime,
			CreateTimeStamp: nowStamp,
		}
		if err := s.srv.Store().GetGORMDB().WithContext(ctx).
			Create(rec).Error; err != nil {
			return nil, fmt.Errorf("写入准确率记录失败: %w", err)
		}
		out = append(out, rec)
	}
	return out, nil
}

// convertLoadPointsToRealPoints 把 ListHistoryLoad 返回的 TrainLoadPoint 转为
// computeAccuracy 期望的 HistoryRealPoint。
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
// 让 ListHistoryLoad（签名是 *gin.Context）可以从非 HTTP 入口被调用。
//
// 与 task/newTaskGinContext 实现一致；不复用是因为 service → task 跨包调用
// 会把分层倒过来，且 helper 本身很小（< 20 行）。
func newAccuracyGinContext(ctx context.Context) *gin.Context {
	engine := gin.New()
	c := gin.CreateTestContextOnly(nil, engine)
	if ctx == nil {
		ctx = context.Background()
	}
	c.Request = c.Request.WithContext(ctx)
	if c.Request == nil {
		c.Request, _ = http.NewRequest(http.MethodGet, "/accuracy", nil)
		c.Request = c.Request.WithContext(ctx)
	}
	return c
}

// dayRange 给定 YYYY-MM-DD，返回 [00:00:00, 23:59:59]。
func dayRange(statDate string) (string, string) {
	return statDate + " 00:00:00", statDate + " 23:59:59"
}

// computeAccuracy 按"预测时间戳"与真实数据时间戳一一对齐计算误差指标。
//
// 对齐策略：每个预测样本取真实数据中时间戳最接近的样本；
// 若真实数据缺失，则该样本不计入统计。
//
// 时间单位：
//   - preds[i].CreateTimeStamp 是秒（与 forecast_data 表一致）；
//   - reals[i].Time 是毫秒（上游 config-server 返回的时间戳），
//     此处除以 1000 折成秒后与 preds 对齐；
//   - 30 分钟（1800s）偏差阈值按秒比较，与原逻辑一致。
//
// 返回：MAE/MAPE/RMSE/sampleCount/accuracy（accuracy = 1 - mape）。
func computeAccuracy(preds []*forecastdata.ForecastData, reals []httpclient.HistoryRealPoint) (mae, mape, rmse float64, sample int64, accuracy float64) {
	if len(preds) == 0 || len(reals) == 0 {
		return 0, 0, 0, 0, 0
	}
	// 真实数据按时间戳排序便于二分（毫秒→秒）。
	realTS := make([]int64, len(reals))
	realVals := make([]float64, len(reals))
	for i, r := range reals {
		realTS[i] = r.Time / 1000
		realVals[i] = r.Value
	}
	sort.Slice(realTS, func(i, j int) bool { return realTS[i] < realTS[j] })

	var absSum, pctSum, sqSum float64
	for _, p := range preds {
		idx := nearestIndex(realTS, p.CreateTimeStamp)
		if idx < 0 {
			continue
		}
		// 时间戳偏差 > 30 分钟视为不对齐，跳过。
		if abs(realTS[idx]-p.CreateTimeStamp) > 1800 {
			continue
		}
		v := realVals[idx]
		if v == 0 {
			continue
		}
		diff := p.Value - v
		absDiff := math.Abs(diff)
		absSum += absDiff
		pctSum += absDiff / math.Abs(v)
		sqSum += diff * diff
		sample++
	}
	if sample == 0 {
		return 0, 0, 0, 0, 0
	}
	n := float64(sample)
	mae = absSum / n
	mape = pctSum / n
	rmse = math.Sqrt(sqSum / n)
	accuracy = 1 - mape
	if accuracy < 0 {
		accuracy = 0
	}
	return mae, mape, rmse, sample, accuracy
}

// nearestIndex 二分查找最接近 target 的下标。
func nearestIndex(arr []int64, target int64) int {
	if len(arr) == 0 {
		return -1
	}
	lo, hi := 0, len(arr)-1
	for lo < hi {
		mid := (lo + hi) / 2
		if arr[mid] < target {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	// 比较 lo 与 lo-1 谁更接近。
	if lo > 0 && math.Abs(float64(arr[lo-1]-target)) < math.Abs(float64(arr[lo]-target)) {
		return lo - 1
	}
	return lo
}

func abs(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}

// List 历史预测准确率查询。
//
// 入参字段：mrid/model_type/algorithm_type/start_time/end_time。
// 行为：
//   - 至少传一个时间范围（start_time/end_time），否则返回业务错误；
//   - 过滤字段为空时跳过对应 SQL 条件；
//   - 时间字段对 stat_date 字符串进行 between 比对。
func (s *forecastAccuracyService) List(context *gin.Context, dto api.ForecastAccuracyRecordQueryDTO) ([]*forecastaccuracyrecord.ForecastAccuracyRecord, error) {
	if dto.StartTime == "" && dto.EndTime == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "请传入 start_time/end_time")
	}
	q := s.srv.Store().GetGORMDB().WithContext(context).
		Table(forecastaccuracyrecord.TableNameForecastAccuracyRecord)

	if dto.Mrid != "" {
		q = q.Where("mrid = ?", dto.Mrid)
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
	return rows, nil
}
