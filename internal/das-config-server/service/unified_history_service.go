package service

import (
	"fmt"
	"sort"
	"strconv"
	"sync"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/history"
	thistoryoperate "git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_history_operate"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	faultapi "git.utapp.cn/das-go/internal/das-fault-server/api"
	faultenums "git.utapp.cn/das-go/internal/das-fault-server/enums"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
)

// soeTimeLayout SOE 时间格式，与 Java DateTimeFormatter "yyyy-MM-dd HH:mm:ss" 一致。
const soeTimeLayout = "2006-01-02 15:04:05"

type unifiedHistoryService struct {
	historyAlarmService   srv_interface.HistoryAlarmService
	historyOperateService srv_interface.HistoryOperateService
	faultClient           httpclient.FaultClient
}

// newUnifiedHistoryService 构造 SOE 统一历史服务。
func newUnifiedHistoryService(srv srv_interface.Service) srv_interface.UnifiedHistoryService {
	return &unifiedHistoryService{
		historyAlarmService:   srv.HistoryAlarmService(),
		historyOperateService: srv.HistoryOperateService(),
		faultClient:           httpclient.NewFaultClient(),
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

	// 截断 = 本源命中数超过实际拉取条数（total 恒为真实命中数，不受截断影响）
	alarmTruncated := alarmTotal > int64(len(alarmVOs))
	operateTruncated := operateTotal > int64(len(operateRows))

	// === 5. 三源转统一 DTO ===
	all := make([]*history.UnifiedHistoryRecordDTO, 0,
		len(alarmVOs)+len(operateRows)+len(faultRows))
	all = append(all, s.convertAlarms(alarmVOs)...)
	all = append(all, s.convertOperates(operateRows)...)
	all = append(all, s.convertFaults(faultRows)...)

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
	// total 取三源 Count 之和（真实命中数），与"候选集长度"解耦：
	// total 可以远大于候选集（例如第 1 页时 total=50 万、候选集只有 30 条），
	// 因此切片边界必须用 available，否则会越界 panic。
	total := alarmTotal + operateTotal + faultTotal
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
	log.Debugf("queryUnifiedHistory 耗时 %dms, total=%d, available=%d, page=%d/%d",
		time.Now().UnixMilli()-startMs, total, available, pageIndex, pageSize)

	// === 9. 返回 ===
	return &history.IPageUnifiedHistoryRecordVO{
		Records: records,
		Total:   total,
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

// convertAlarms 告警 -> 统一 DTO。
//
// 注意：api.HistoryAlarmVO 字段全为指针类型（*int64 / *string），
// 此处统一做 nil 安全解引用，任一字段为空降级为零值。
func (s *unifiedHistoryService) convertAlarms(
	vos []*api.HistoryAlarmVO,
) []*history.UnifiedHistoryRecordDTO {
	out := make([]*history.UnifiedHistoryRecordDTO, 0, len(vos))
	for _, v := range vos {
		if v == nil {
			continue
		}
		rec := &history.UnifiedHistoryRecordDTO{
			SourceTypeName: "告警",
			EquipmentName:  derefStr(v.EquipmentName),
			Content:        derefStr(v.Content),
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
	return out
}

// convertOperates 操作记录 -> 统一 DTO。
func (s *unifiedHistoryService) convertOperates(
	rows []*thistoryoperate.THistoryOperate,
) []*history.UnifiedHistoryRecordDTO {
	out := make([]*history.UnifiedHistoryRecordDTO, 0, len(rows))
	for _, r := range rows {
		if r == nil {
			continue
		}
		rec := &history.UnifiedHistoryRecordDTO{
			Id:             strconv.FormatInt(r.Id, 10),
			SourceTypeName: "操作",
			// Java 调 getEquipmentName(equipmentMrid)；Go 侧该表无名称列，
			// 回退用 MRID，避免逐行再查设备表（N+1）。
			EquipmentName: r.EquipmentMrid,
			Content: fmt.Sprintf("%s，操作人：%s，控制参数：%s，下发数值：%s",
				r.Content, r.Operator, r.Params, r.Value),
		}
		if r.Time != 0 {
			t := r.Time
			rec.Time = &t
			rec.TimeStr = formatSOETimeMs(t)
		}
		out = append(out, rec)
	}
	return out
}

// convertFaults 故障记录 -> 统一 DTO。
func (s *unifiedHistoryService) convertFaults(
	rows []*faultapi.FaultRecoveryRecordDTO,
) []*history.UnifiedHistoryRecordDTO {
	out := make([]*history.UnifiedHistoryRecordDTO, 0, len(rows))
	for _, f := range rows {
		if f == nil {
			continue
		}
		rec := &history.UnifiedHistoryRecordDTO{
			Id:             f.FaultId,
			SourceTypeName: "故障",
			// Java: getEquipmentName(fault.getTripGateId())；Go 侧 DTO 无跳闸开关名字段，
			// 按可用性优先级回退：线路名 -> 变电站名 -> 跳闸开关MRID。
			EquipmentName: firstNonEmptyStr(f.FeederName, f.StationName, f.TripGateId),
			Content:       f.StartCondition,
		}
		if ms, ok := parseFaultCreateTimeMs(f.CreateTime); ok {
			t := ms
			rec.Time = &t
			rec.TimeStr = time.UnixMilli(ms).Format(soeTimeLayout)
		}
		out = append(out, rec)
	}
	return out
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
