package service

import (
	"fmt"
	"sort"
	"strconv"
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
// 三源各自失败不阻塞整体：任一源出错只打 warn 并按空集处理，
// 优先保证"部分数据可用"而非整体 500。
func (s *unifiedHistoryService) QuerySOERecord(
	ctx *gin.Context,
	req *history.UnifiedHistoryReqDTO,
) (*history.IPageUnifiedHistoryRecordVO, error) {
	if req == nil {
		return nil, fmt.Errorf("unifiedHistory: req is nil")
	}
	startMs := time.Now().UnixMilli()

	pageIndex := req.PageIndex
	if pageIndex < 1 {
		pageIndex = 1
	}
	pageSize := req.PageSize
	if pageSize < 1 {
		pageSize = 10
	}

	// === 2.1 告警（DB 一次拉，单条 SQL 带 LIMIT）===
	alarmVOs, _, alarmErr := s.historyAlarmService.GetByConditionForSOE(ctx, s.buildAlarmRequest(req))
	if alarmErr != nil {
		log.Warnf("unifiedHistory: 查询告警源失败（降级为空）: %v", alarmErr)
		alarmVOs = nil
	}
	alarmTruncated := int64(len(alarmVOs)) >= SOEMergeLimitAlarm

	// === 2.2 操作（DB 一次拉，单条 SQL 带 LIMIT）===
	operateRows, _, operateErr := s.historyOperateService.GetByConditionForSOE(ctx, s.buildOperateRequest(req))
	if operateErr != nil {
		log.Warnf("unifiedHistory: 查询操作源失败（降级为空）: %v", operateErr)
		operateRows = nil
	}
	operateTruncated := int64(len(operateRows)) >= SOEMergeLimitOperate

	// === 2.3 故障（HTTP 物理分页，循环直到拉完或达上限）===
	faultRows, faultTruncated, faultErr := s.fetchAllFaults(ctx, req)
	if faultErr != nil {
		log.Warnf("unifiedHistory: 查询故障源失败（降级为空）: %v", faultErr)
		faultRows = nil
		faultTruncated = false
	}

	// === 3. 三源转统一 DTO ===
	all := make([]*history.UnifiedHistoryRecordDTO, 0,
		len(alarmVOs)+len(operateRows)+len(faultRows))
	all = append(all, s.convertAlarms(alarmVOs)...)
	all = append(all, s.convertOperates(operateRows)...)
	all = append(all, s.convertFaults(faultRows)...)

	// === 4. 内存按 time 全局归并排序（倒序，最新在前；null 排末尾）===
	sort.SliceStable(all, func(i, j int) bool {
		if all[i].Time == nil {
			return false
		}
		if all[j].Time == nil {
			return true
		}
		return *all[i].Time > *all[j].Time
	})

	// === 5. 真实分页 ===
	total := int64(len(all))
	offset := int64(pageIndex-1) * int64(pageSize)
	records := make([]*history.UnifiedHistoryRecordDTO, 0, pageSize)
	if offset >= total {
		// 越界页 -> 返回空列表（不抛错），与 Java subList 分支一致
	} else {
		end := offset + int64(pageSize)
		if end > total {
			end = total
		}
		records = all[offset:end]
	}

	// === 6. 数据量监控（任何一源被截断都 warn）===
	if alarmTruncated || operateTruncated || faultTruncated {
		log.Warnf(
			"queryUnifiedHistory 数据量过大被截断: alarm=%d, operate=%d, fault=%d, limit=%d, params=%+v",
			len(alarmVOs), len(operateRows), len(faultRows), SOEMergeLimitAlarm, req,
		)
	}
	log.Debugf("queryUnifiedHistory 耗时 %dms, total=%d, page=%d/%d",
		time.Now().UnixMilli()-startMs, total, pageIndex, pageSize)

	// === 7. 返回 ===
	return &history.IPageUnifiedHistoryRecordVO{
		Records: records,
		Total:   total,
	}, nil
}

// fetchAllFaults 故障源循环翻页全量预取（对应 Java while 循环）。
//
// 终止条件（与 Java 一一对应）：
//   - 本页 rows 为空 -> break
//   - 本页超出剩余额度 -> 截断并标记 truncated
//   - 本页返回条数 < faultPageSize -> 说明已是最后一页，break
func (s *unifiedHistoryService) fetchAllFaults(
	ctx *gin.Context,
	req *history.UnifiedHistoryReqDTO,
) ([]*faultapi.FaultRecoveryRecordDTO, bool, error) {
	faultDto := s.buildFaultRequest(req)

	var rows []*faultapi.FaultRecoveryRecordDTO
	faultPageIndex := 1
	truncated := false

	for int64(len(rows)) < SOEMergeLimitFault {
		faultDto.PageIndex = faultPageIndex
		faultDto.PageSize = faultLoopPageSize

		// 复用 gin 请求上下文，保留客户端超时与取消传播
		pageRows, _, err := s.faultClient.FaultRecoveryRecordService().
			QueryFaultRecoveryRecordPage(ctx.Request.Context(), faultDto, req.Region)
		if err != nil {
			return rows, truncated, err
		}
		if len(pageRows) == 0 {
			break
		}

		remain := SOEMergeLimitFault - int64(len(rows))
		if int64(len(pageRows)) > remain {
			rows = append(rows, pageRows[:remain]...)
			truncated = true
			break
		}
		rows = append(rows, pageRows...)

		if len(pageRows) < faultLoopPageSize {
			break
		}
		faultPageIndex++
	}
	return rows, truncated, nil
}

// buildAlarmRequest 构造 1.1 告警条件（不带 caller 分页，内部固定拉满上限）。
func (s *unifiedHistoryService) buildAlarmRequest(req *history.UnifiedHistoryReqDTO) *api.AlarmRequest {
	ar := &api.AlarmRequest{
		EquipmentMrids: nil,
		SubregionMrid:  req.Subregion,
		FeederMrid:     req.Feeder,
		StationMrid:    req.Station,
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
