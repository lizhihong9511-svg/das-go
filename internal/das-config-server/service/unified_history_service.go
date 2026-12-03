package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"sync"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/history"
	"git.utapp.cn/das-go/internal/das-config-server/biztext/business"
	"git.utapp.cn/das-go/internal/das-config-server/biztext/enums"
	thistoryoperate "git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_history_operate"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	faultapi "git.utapp.cn/das-go/internal/das-fault-server/api"
	faultenums "git.utapp.cn/das-go/internal/das-fault-server/enums"
	"git.utapp.cn/das-go/internal/pkg/businesslang"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/das-go/internal/pkg/messages"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	redisbase "git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"github.com/gin-gonic/gin"
	goredis "github.com/redis/go-redis/v9"
)

// soeTimeLayout SOE 时间格式，与 Java DateTimeFormatter "yyyy-MM-dd HH:mm:ss" 一致。
const soeTimeLayout = "2006-01-02 15:04:05"

type unifiedHistoryService struct {
	historyAlarmService   srv_interface.HistoryAlarmService
	historyOperateService srv_interface.HistoryOperateService
	faultClient           httpclient.FaultClient
	// redisCli 基础数据缓存（DB0），用于批量补齐操作记录的设备名称。
	redisCli *redisbase.Redis
}

// newUnifiedHistoryService 构造 SOE 统一历史服务。
func newUnifiedHistoryService(srv srv_interface.Service) srv_interface.UnifiedHistoryService {
	redisCli, _ := datasource.GetRedisManager().GetClient("DB0")
	return &unifiedHistoryService{
		historyAlarmService:   srv.HistoryAlarmService(),
		historyOperateService: srv.HistoryOperateService(),
		faultClient:           httpclient.NewFaultClient(),
		redisCli:              redisCli,
	}
}

// QuerySOERecord 查询统一历史记录（SOE），1:1 对齐 Java queryUnifiedHistory。
//
// 处理顺序：
//  1. 分页参数归一化（并把归一化结果写回 req，供 controller 拼分页元信息）
//  2. 按需预取量 = pageIndex*pageSize，与单源上限取 min
//  3. 三源并发查询（告警 / 操作 / 故障），总耗时 = max 而非 sum
//  4. 单源降级：任一源出错只打 warn 并按空集处理，保证"部分数据可用"而非整体 500
//  5. 三源转 DTO -> 内存全局排序 -> 按 available 切片（total 用三源 Count 之和）
func (s *unifiedHistoryService) QuerySOERecord(
	ctx *gin.Context,
	req *history.UnifiedHistoryReqDTO,
) (*history.IPageUnifiedHistoryRecordVO, error) {
	if req == nil {
		return nil, fmt.Errorf("unifiedHistory: req is nil")
	}
	startMs := time.Now().UnixMilli()

	// === 1. 分页参数归一化 ===
	pageIndex := req.PageIndex
	if pageIndex < 1 {
		pageIndex = 1
	}
	pageSize := req.PageSize
	if pageSize < 1 {
		pageSize = 10
	}
	// 写回归一化结果，controller 直接用 req 拼分页元信息，不必重复兜底
	req.PageIndex, req.PageSize = pageIndex, pageSize

	// === 2. 按需预取：每源只取"翻到当前页所需"的候选条数 ===
	// 合并序列的前 k 条中，任一源贡献的记录数不可能超过 k 条，因此每源取
	// k = pageIndex*pageSize 就足以保证第 pageIndex 页正确；再与单源安全上限取 min。
	// 效果：第 1 页每源只取 10 条，而不是恒定拉满 10000 条。
	need := int64(pageIndex) * int64(pageSize)
	alarmLimit := minInt64(need, SOEMergeLimitAlarm)
	operateLimit := minInt64(need, SOEMergeLimitOperate)
	faultLimit := minInt64(need, SOEMergeLimitFault)

	var (
		alarmVOs     []*api.HistoryAlarmVO
		alarmTotal   int64
		alarmErr     error
		operateRows  []*thistoryoperate.THistoryOperate
		operateTotal int64
		operateErr   error
		faultRows    []*faultapi.FaultRecoveryRecordDTO
		faultTotal   int64
		faultTrunc   bool
		faultErr     error
	)

	// === 3. 三源并发：总耗时 = max(告警, 操作, 故障)，而非三者之和 ===
	// gin.Context 的 Keys/Writer 有状态，不能跨 goroutine 共享，故每源各持一个 Copy；
	// Copy 在主 goroutine 内一次性生成，避免并发访问同一份 Keys。
	// Copy 保留底层 http.Request，客户端超时/取消仍能传播到故障源的 HTTP 调用。
	alarmCtx, operateCtx, faultCtx := ctx.Copy(), ctx.Copy(), ctx.Copy()

	var wg sync.WaitGroup
	wg.Add(3)
	go func() {
		defer wg.Done()
		alarmVOs, alarmTotal, alarmErr = s.historyAlarmService.GetByConditionForSOE(
			alarmCtx, s.buildAlarmRequest(req), alarmLimit)
	}()
	go func() {
		defer wg.Done()
		operateRows, operateTotal, operateErr = s.historyOperateService.GetByConditionForSOE(
			operateCtx, s.buildOperateRequest(req), operateLimit)
	}()
	go func() {
		defer wg.Done()
		faultRows, faultTotal, faultTrunc, faultErr = s.fetchFaults(faultCtx, req, faultLimit)
	}()
	wg.Wait()

	// === 4. 单源降级：任一源失败只打 warn 并按空集处理，接口仍返回 200 ===
	if alarmErr != nil {
		log.Warnf("unifiedHistory: 查询告警源失败（降级为空）: %v", alarmErr)
		alarmVOs, alarmTotal = nil, 0
	}
	if operateErr != nil {
		log.Warnf("unifiedHistory: 查询操作源失败（降级为空）: %v", operateErr)
		operateRows, operateTotal = nil, 0
	}
	if faultErr != nil {
		log.Warnf("unifiedHistory: 查询故障源失败（降级为空）: %v", faultErr)
		faultRows, faultTotal, faultTrunc = nil, 0, false
	}

	// 截断 = 本源命中数超过本次实际拉取条数（仅用于判断是否触及上限并打日志）
	alarmTruncated := alarmTotal > int64(len(alarmVOs))
	operateTruncated := operateTotal > int64(len(operateRows))

	// === 5. 三源转统一 DTO ===
	// 上游未带名称的记录（操作源只落 mrid；告警/故障源部分字段为空）从 Redis 批量补齐：
	// 设备 / 厂站 / 馈线各一次 pipeline，成本与记录条数无关。
	names := s.loadSoeNames(ctx.Request.Context(), alarmVOs, operateRows, faultRows)

	all := make([]*history.UnifiedHistoryRecordDTO, 0,
		len(alarmVOs)+len(operateRows)+len(faultRows))
	lang := businesslang.Current()
	alarms, err := s.convertAlarms(alarmVOs, names, lang)
	if err != nil {
		return nil, err
	}
	all = append(all, alarms...)
	operations, err := s.convertOperates(operateRows, names, lang)
	if err != nil {
		return nil, err
	}
	all = append(all, operations...)
	faults, err := s.convertFaults(faultRows, names, lang)
	if err != nil {
		return nil, err
	}
	all = append(all, faults...)

	// === 6. 内存按 time 全局归并排序（倒序，最新在前；null 排末尾）===
	sort.SliceStable(all, func(i, j int) bool {
		if all[i].Time == nil {
			return false
		}
		if all[j].Time == nil {
			return true
		}
		return *all[i].Time > *all[j].Time
	})

	// === 7. 真实分页 ===
	// realTotal = 三源 Count 之和，是数据库里符合条件的真实总数，但"翻不到"：
	// 每源最多只有 min(命中数, 单源预取上限) 条参与合并，超出的取不出来。
	//
	// total 取"可翻页上限"，即上面这个 min 求和：
	//   - 若 total 直接用 realTotal，分页器会按一个取不到的总数算页数，
	//     出现"有页码、点进去是空页"（例：realTotal=18247 算出 37 页，实际只能翻 27 页）。
	//   - 但 total 也不能取 len(all)：len(all) 随 need=pageIndex*pageSize 增长，
	//     第 1 页每源只有 10 条，会把页数算成 1 页。必须用与页码无关的上限。
	//
	// 切片边界仍用 available（= len(all)），它才是本次真正拿到的条数，否则会越界 panic。
	realTotal := alarmTotal + operateTotal + faultTotal
	total := minInt64(alarmTotal, SOEMergeLimitAlarm) +
		minInt64(operateTotal, SOEMergeLimitOperate) +
		minInt64(faultTotal, SOEMergeLimitFault)
	offset := int64(pageIndex-1) * int64(pageSize)
	available := int64(len(all))
	records := make([]*history.UnifiedHistoryRecordDTO, 0, pageSize)
	if offset >= available {
		// 越界页 -> 返回空列表（不抛错），与 Java subList 分支一致
	} else {
		end := offset + int64(pageSize)
		if end > available {
			end = available
		}
		records = all[offset:end]
	}

	// === 8. 数据量监控（任何一源被截断都 warn）===
	if alarmTruncated || operateTruncated || faultTrunc {
		log.Warnf(
			"queryUnifiedHistory 数据量超过单源上限被截断: alarm=%d/%d, operate=%d/%d, fault=%d/%d, need=%d, params=%+v",
			len(alarmVOs), alarmTotal, len(operateRows), operateTotal,
			len(faultRows), faultTotal, need, req,
		)
	}
	log.Debugf("queryUnifiedHistory 耗时 %dms, total=%d, realTotal=%d, available=%d, page=%d/%d",
		time.Now().UnixMilli()-startMs, total, realTotal, available, pageIndex, pageSize)

	// === 9. 返回 ===
	return &history.IPageUnifiedHistoryRecordVO{
		Records:   records,
		Total:     total,
		RealTotal: realTotal,
		Truncated: realTotal > total,
	}, nil
}

// fetchFaults 故障源循环翻页预取（HTTP 物理分页 + 额度控制）。
//
// 只取到 limit 条为止；pageSize 与剩余额度取较小值，不会出现"为取 10 条要求对方
// 返回 1000 条"。终止条件：
//   - 本页 rows 为空 -> break
//   - 本页返回条数 < 请求条数 -> 说明已是最后一页，break（少发一次空请求）
//   - 累计达到 limit -> 退出循环
//
// total 只在第一页取一次（服务端返回的是条件命中总数，与分页无关），避免重复 Count。
// 返回的 truncated 表示"命中数 > 实际拉取条数"。
func (s *unifiedHistoryService) fetchFaults(
	ctx *gin.Context,
	req *history.UnifiedHistoryReqDTO,
	limit int64,
) ([]*faultapi.FaultRecoveryRecordDTO, int64, bool, error) {
	if limit <= 0 {
		return nil, 0, false, nil
	}

	faultDto := s.buildFaultRequest(req)

	var (
		rows          []*faultapi.FaultRecoveryRecordDTO
		total         int64
		faultPageIdx  = 1
		requestedSize int64
	)

	for int64(len(rows)) < limit {
		requestedSize = int64(faultPageSize)
		if remain := limit - int64(len(rows)); remain < requestedSize {
			requestedSize = remain
		}
		faultDto.PageIndex = faultPageIdx
		faultDto.PageSize = int(requestedSize)

		// 复用 gin 请求上下文，保留客户端超时与取消传播
		pageRows, pageTotal, err := s.faultClient.FaultRecoveryRecordService().
			QueryFaultRecoveryRecordPage(ctx.Request.Context(), faultDto, req.Region)
		if err != nil {
			return rows, total, false, err
		}
		if faultPageIdx == 1 {
			total = int64(pageTotal)
		}
		if len(pageRows) == 0 {
			break
		}

		rows = append(rows, pageRows...)
		if int64(len(pageRows)) < requestedSize {
			break
		}
		faultPageIdx++
	}

	return rows, total, total > int64(len(rows)), nil
}

// buildAlarmRequest 构造告警源查询条件（分页由 GetByConditionForSOE 内部按 limit 设定）。
func (s *unifiedHistoryService) buildAlarmRequest(req *history.UnifiedHistoryReqDTO) *api.AlarmRequest {
	ar := &api.AlarmRequest{
		EquipmentMrids: nil,
		SubregionMrid:  req.Subregion,
		FeederMrid:     req.Feeder,
		StationMrid:    req.Station,
		// 时间条件必须下推到 SQL：漏传会导致全表 COUNT + 全表 ORDER BY time DESC，
		// 是 SOE 查询慢的主因，同时会让告警源忽略前端选定的时间窗口。
		StartTime: req.BeginTime,
		EndTime:   req.EndTime,
	}
	if req.DeviceId != "" {
		ar.EquipmentMrids = []string{req.DeviceId}
	}
	return ar
}

// buildOperateRequest 构造 1.2 操作条件（时间精确到秒，由 repo 层 parseSOETimeMs 解析）。
func (s *unifiedHistoryService) buildOperateRequest(req *history.UnifiedHistoryReqDTO) history.OperationHistoryDTO {
	return history.OperationHistoryDTO{
		BeginTime:      req.BeginTime,
		EndTime:        req.EndTime,
		EquipmentMrids: req.DeviceId,
		SubregionMrid:  req.Subregion,
		FeederMrid:     req.Feeder,
		StationMrid:    req.Station,
	}
}

// buildFaultRequest 构造 1.3 故障条件（HTTP 模板，循环翻页时只改 PageIndex/PageSize）。
//
// RegionId 取 subregion：t_fault_recovery_record.region_id 落库写的就是 subregion mrid
// （fault-server 侧 FaultInfoDTO.RegionId = subregionMrid），属同语义直传，
// 不依赖 header region 透传。
func (s *unifiedHistoryService) buildFaultRequest(req *history.UnifiedHistoryReqDTO) *faultapi.FaultRecoveryRecordPageReqDTO {
	return &faultapi.FaultRecoveryRecordPageReqDTO{
		BeginTime:             req.BeginTime,
		EndTime:               req.EndTime,
		RegionId:              req.Subregion,
		FeederId:              req.Feeder,
		StationId:             req.Station,
		FaultDeviceId:         req.DeviceId,
		FaultRecoveryTypeEnum: faultenums.FaultRecoveryTypeReal,
	}
}

func soeSourceLabel(source enumtext.SOESource, lang string) (string, error) {
	label, found, err := enumtext.SOESources.Label(source, lang)
	if err != nil {
		return "", err
	}
	if !found {
		return "", fmt.Errorf("missing SOE source label: %s", source)
	}
	return label, nil
}

// convertAlarms 告警 -> 统一 DTO。
//
// 注意：api.HistoryAlarmVO 字段全为指针类型（*int64 / *string），
// 此处统一做 nil 安全解引用，任一字段为空降级为零值。
func (s *unifiedHistoryService) convertAlarms(
	vos []*api.HistoryAlarmVO,
	names soeNameIndex,
	lang string,
) ([]*history.UnifiedHistoryRecordDTO, error) {
	source, err := soeSourceLabel(enumtext.SOEAlarm, lang)
	if err != nil {
		return nil, err
	}
	out := make([]*history.UnifiedHistoryRecordDTO, 0, len(vos))
	for _, v := range vos {
		if v == nil {
			continue
		}
		rec := &history.UnifiedHistoryRecordDTO{
			SourceTypeName: source,
			EquipmentName:  derefStr(v.EquipmentName),
			// 告警源本身带厂站/馈线名称，为空时再用 mrid 回查 Redis 兜底
			StationName: firstNonEmptyStr(derefStr(v.StationName), names.station[derefStr(v.StationMrid)]),
			FeederName:  firstNonEmptyStr(derefStr(v.FeederName), names.feeder[derefStr(v.FeederMrid)]),
			Content:     derefStr(v.Content),
		}
		if v.Id != nil {
			rec.Id = strconv.FormatInt(*v.Id, 10)
		}
		if v.Time != nil {
			t := *v.Time
			rec.Time = &t
			rec.TimeStr = formatSOETimeMs(t)
		}
		out = append(out, rec)
	}
	return out, nil
}

// soeNameIndex SOE 记录展示名称索引（mrid -> name）。
type soeNameIndex struct {
	equipment map[string]string
	station   map[string]string
	feeder    map[string]string
}

// loadSoeNames 批量补齐三源记录展示所需的设备 / 厂站 / 馈线名称。
//
// 只收集"上游确实没有名称"的 mrid（操作源恒无名称，告警/故障源部分字段可能为空），
// 三类名称各走一次 pipeline（共 3 次往返），不随记录条数线性增长。
func (s *unifiedHistoryService) loadSoeNames(
	ctx context.Context,
	alarmVOs []*api.HistoryAlarmVO,
	operateRows []*thistoryoperate.THistoryOperate,
	faultRows []*faultapi.FaultRecoveryRecordDTO,
) soeNameIndex {
	equipmentMrids := make([]string, 0, len(operateRows))
	stationMrids := make([]string, 0, len(alarmVOs)+len(operateRows)+len(faultRows))
	feederMrids := make([]string, 0, len(alarmVOs)+len(operateRows)+len(faultRows))

	for _, v := range alarmVOs {
		if v == nil {
			continue
		}
		if derefStr(v.StationName) == "" {
			stationMrids = append(stationMrids, derefStr(v.StationMrid))
		}
		if derefStr(v.FeederName) == "" {
			feederMrids = append(feederMrids, derefStr(v.FeederMrid))
		}
	}
	for _, r := range operateRows {
		if r == nil {
			continue
		}
		equipmentMrids = append(equipmentMrids, r.EquipmentMrid)
		stationMrids = append(stationMrids, r.StationMrid)
		feederMrids = append(feederMrids, r.FeederMrid)
	}
	for _, f := range faultRows {
		if f == nil {
			continue
		}
		if f.StationName == "" {
			stationMrids = append(stationMrids, f.StationId)
		}
		if f.FeederName == "" {
			feederMrids = append(feederMrids, f.FeederId)
		}
	}

	return soeNameIndex{
		equipment: s.loadHashNames(ctx, "t_base_equipment:", equipmentMrids),
		station:   s.loadHashNames(ctx, "t_base_station:", stationMrids),
		feeder:    s.loadHashNames(ctx, "t_base_feeder:", feederMrids),
	}
}

// loadHashNames 批量读 Redis Hash 的 name 字段（key = keyPrefix + mrid）。
//
// 所有 mrid 合成一次 pipeline，避免逐行查库的 N+1；
// Redis 未初始化 / key 不存在 / 字段为空 一律降级（该 mrid 不出现在返回 map 中），
// 由调用方回退为 mrid，保证接口不因缓存缺失而失败。
func (s *unifiedHistoryService) loadHashNames(
	ctx context.Context,
	keyPrefix string,
	mrids []string,
) map[string]string {
	names := make(map[string]string, len(mrids))
	if s.redisCli == nil {
		return names
	}
	targets := dedupNonEmpty(mrids)
	if len(targets) == 0 {
		return names
	}

	pipe := s.redisCli.Client.Pipeline()
	cmds := make([]*goredis.StringCmd, len(targets))
	for i, mrid := range targets {
		cmds[i] = pipe.HGet(ctx, keyPrefix+mrid, "name")
	}
	// key/field 不存在时 Exec 返回 redis.Nil，属预期情况，逐条取结果即可
	if _, err := pipe.Exec(ctx); err != nil && !errors.Is(err, goredis.Nil) {
		log.Warnf("unifiedHistory: 批量获取名称失败（key 前缀 %s），名称降级为 MRID: %v", keyPrefix, err)
		return names
	}
	for i, mrid := range targets {
		if name, err := cmds[i].Result(); err == nil && name != "" {
			names[mrid] = name
		}
	}
	return names
}

// dedupNonEmpty 去重并剔除空串，保持首次出现顺序。
func dedupNonEmpty(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, v := range values {
		if v == "" {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}

// convertOperates 操作记录 -> 统一 DTO。
func (s *unifiedHistoryService) convertOperates(
	rows []*thistoryoperate.THistoryOperate,
	names soeNameIndex,
	lang string,
) ([]*history.UnifiedHistoryRecordDTO, error) {
	source, err := soeSourceLabel(enumtext.SOEOperation, lang)
	if err != nil {
		return nil, err
	}
	out := make([]*history.UnifiedHistoryRecordDTO, 0, len(rows))
	for _, r := range rows {
		if r == nil {
			continue
		}
		content, found, err := messages.RenderBusiness(businesstext.SOEOperationSummary, lang, map[string]any{
			"Content":  localizeOperateContent(lang, r.Content, r.Type, r.Result),
			"Operator": localizeOperator(lang, r.Operator),
			"Params":   r.Params,
			"Value":    r.Value,
		})
		if err != nil {
			return nil, err
		}
		if !found {
			return nil, fmt.Errorf("missing SOE operation summary template")
		}
		rec := &history.UnifiedHistoryRecordDTO{
			Id:             strconv.FormatInt(r.Id, 10),
			SourceTypeName: source,
			// t_history_operate 只存 mrid；设备/厂站/馈线名称由 Redis 批量补齐，
			// 缓存缺失时回退 mrid（对齐 Java getEquipmentName 的降级行为）。
			EquipmentName: firstNonEmptyStr(names.equipment[r.EquipmentMrid], r.EquipmentMrid),
			StationName:   firstNonEmptyStr(names.station[r.StationMrid], r.StationMrid),
			FeederName:    firstNonEmptyStr(names.feeder[r.FeederMrid], r.FeederMrid),
			Content:       content,
		}
		if r.Time != 0 {
			t := r.Time
			rec.Time = &t
			rec.TimeStr = formatSOETimeMs(t)
		}
		out = append(out, rec)
	}
	return out, nil
}

// convertFaults 故障记录 -> 统一 DTO。
func (s *unifiedHistoryService) convertFaults(
	rows []*faultapi.FaultRecoveryRecordDTO,
	names soeNameIndex,
	lang string,
) ([]*history.UnifiedHistoryRecordDTO, error) {
	source, err := soeSourceLabel(enumtext.SOEFault, lang)
	if err != nil {
		return nil, err
	}
	out := make([]*history.UnifiedHistoryRecordDTO, 0, len(rows))
	for _, f := range rows {
		if f == nil {
			continue
		}
		rec := &history.UnifiedHistoryRecordDTO{
			Id:             f.FaultId,
			SourceTypeName: source,
			// Java: getEquipmentName(fault.getTripGateId())；Go 侧 DTO 无跳闸开关名字段，
			// 按可用性优先级回退：线路名 -> 变电站名 -> 跳闸开关MRID。
			EquipmentName: firstNonEmptyStr(f.FeederName, f.StationName, f.TripGateId),
			// 故障记录自带厂站/馈线名称，为空时再用 id 回查 Redis 兜底
			StationName: firstNonEmptyStr(f.StationName, names.station[f.StationId]),
			FeederName:  firstNonEmptyStr(f.FeederName, names.feeder[f.FeederId]),
			Content:     f.StartCondition,
		}
		if ms, ok := parseFaultCreateTimeMs(f.CreateTime); ok {
			t := ms
			rec.Time = &t
			rec.TimeStr = time.UnixMilli(ms).Format(soeTimeLayout)
		}
		out = append(out, rec)
	}
	return out, nil
}

// parseFaultCreateTimeMs 解析故障创建时间。
//
// createTime 是字符串，格式随驱动可能是 "2026-10-21 09:42:58" 或 RFC3339，
// 故逐个尝试；都失败返回 ok=false（该条 time 为 nil，排到列表末尾）。
func parseFaultCreateTimeMs(v string) (int64, bool) {
	if v == "" {
		return 0, false
	}
	for _, layout := range []string{
		soeTimeLayout,
		time.RFC3339,
		"2006-01-02T15:04:05",
	} {
		if t, err := time.ParseInLocation(layout, v, time.Local); err == nil {
			return t.UnixMilli(), true
		}
	}
	return 0, false
}

// formatSOETimeMs 毫秒时间戳 -> "yyyy-MM-dd HH:mm:ss"（对应 Java getTimeStrMs）。
func formatSOETimeMs(ms int64) string {
	if ms == 0 {
		return ""
	}
	return time.UnixMilli(ms).Format(soeTimeLayout)
}

// derefStr 解引用 *string，nil 返回空串。
func derefStr(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// firstNonEmptyStr 返回第一个非空字符串。
func firstNonEmptyStr(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

// minInt64 返回两个 int64 中的较小值。
func minInt64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}
