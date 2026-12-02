package service

import (
	"context"
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"strconv"
	"strings"

	"git.utapp.cn/das-go/internal/das-config-server/api/history"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_history_operate"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/locale"
	"github.com/gin-gonic/gin"
)

type historyOperateService struct {
	srv  srv_interface.Service
	repo store.HistoryOperateRepository
}

func NewHistoryOperateService(srv srv_interface.Service) srv_interface.HistoryOperateService {
	return &historyOperateService{
		srv:  srv,
		repo: srv.Store().HistoryOperateRepository(),
	}
}

func (s *historyOperateService) GetHisOperateData(c *gin.Context, dto history.OperationHistoryDTO) (*history.IPageTHistoryOperateVO, error) {
	beginTimeStr := dto.BeginTime
	endTimeStr := dto.EndTime
	query := s.srv.Store().GetGORMDB().Model(&t_history_operate.THistoryOperate{})
	if beginTimeStr != "" && endTimeStr != "" {
		// 3. 时间转换为时间戳
		startOfDayTimestamp := utils.DateToDayTimestamp(beginTimeStr)
		endOfDayTimestamp := utils.DateToDayTimestamp(endTimeStr)
		query = query.Where("time >= ? AND time <= ?", startOfDayTimestamp, endOfDayTimestamp)
	}
	if dto.Mrids != "" {
		mrids := strings.Split(dto.Mrids, ",")
		query = query.Where("mrids IN ?", mrids)
	}
	if dto.EquipmentMrids != "" {
		equipmentMrids := strings.Split(dto.EquipmentMrids, ",")
		query = query.Where("equipment_mrid IN ?", equipmentMrids)
	}
	if dto.TypeListStr != "" {
		typeList := strings.Split(dto.TypeListStr, ",")
		var typesList []int64
		for _, typeStr := range typeList {
			typeInt, _ := strconv.ParseInt(typeStr, 10, 64)
			typesList = append(typesList, typeInt)
		}
		query = query.Where("type IN ?", typeList)
	}
	if dto.SubregionMrid != "" {
		subregionMrids := strings.Split(dto.SubregionMrid, ",")
		query = query.Where("subregion_mrid IN ?", subregionMrids)
	}
	if dto.FeederMrid != "" {
		feederMrids := strings.Split(dto.FeederMrid, ",")
		query = query.Where("feeder_mrid IN ?", feederMrids)
	}
	if dto.StationMrid != "" {
		stationMrids := strings.Split(dto.StationMrid, ",")
		query = query.Where("station_mrid IN ?", stationMrids)
	}
	if dto.Operator != "" {
		// 库里可能同时存在存量中文名（"智能调度服务"）与收敛后的系统标识（"@@DISPATCH@@"），
		// 关键词能对应到系统身份时用 OR 同时覆盖两种存法；真实用户名仍走纯 LIKE。
		cond, args := operatorFilter(dto.Operator)
		query = query.Where(cond, args...)
	}
	if dto.AreaMrid != "" {
		AreaMrids := strings.Split(dto.AreaMrid, ",")
		query = query.Where("power_area_mrid IN ?", AreaMrids)
	}
	if dto.RadioAreaMrid != "" {
		radioAreaMrids := strings.Split(dto.RadioAreaMrid, ",")
		query = query.Where("radio_area_mrid IN ?", radioAreaMrids)
	}
	if dto.ElectricityUserMrid != "" {
		electricityUserMrids := strings.Split(dto.ElectricityUserMrid, ",")
		query = query.Where("electricity_user_mrid IN ?", electricityUserMrids)
	}
	if dto.EquipmentType != 0 {
		query = query.Where("equipment_type = ?", dto.EquipmentType)
	}
	if dto.EquipmentSmallType != 0 {
		query = query.Where("equipment_small_type = ?", dto.EquipmentSmallType)
	}
	if dto.Keyword != "" {
		query = query.Where("name like ? or equipment_mrid like ?", "%"+dto.Keyword+"%", "%"+dto.Keyword+"%")
	}
	var total int64
	var resultPage []*t_history_operate.THistoryOperate
	if err := query.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("查询总数失败: %w", err)
	}
	//查询数据
	pageConf := gormutil.GetLimitAndOffset(dto.Page, dto.Rows)
	if err := query.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("time desc").
		Find(&resultPage).Error; err != nil {
		return nil, fmt.Errorf("查询数据失败: %w", err)
	}
	//总页码
	totalPages := (total + int64(pageConf.Limit) - 1) / int64(pageConf.Limit)
	var recordPage *history.IPageTHistoryOperateVO
	var voList []*history.THistoryOperateVO
	lang := locale.FromContext(c)
	for _, record := range resultPage {
		vo := &history.THistoryOperateVO{}
		vo.Id = &record.Id
		vo.Mrid = record.Mrid
		vo.Time = strconv.FormatInt(record.Time, 10)
		// 类型/结果/操作详情按请求语言输出（英文界面不再出现中文枚举与 "直控预置-失败" 这类拼接串）
		vo.Type = operateTypeDesc(lang, record.Type)
		vo.Result = operateResultDesc(lang, record.Result)
		// 操作人与类型/结果同口径：系统身份（智能调度服务等）按请求语言输出英文
		vo.Operator = localizeOperator(lang, record.Operator)
		vo.Value = record.Value
		vo.Content = localizeOperateContent(lang, record.Content, record.Type, record.Result)
		vo.EquipmentMrid = record.EquipmentMrid
		vo.SubregionMrid = record.SubregionMrid
		vo.FeederMrid = record.FeederMrid
		vo.StationMrid = record.StationMrid
		vo.AreaMrid = record.PowerAreaMrid
		vo.RadioAreaMrid = record.RadioAreaMrid
		vo.ElectricityUserMrid = record.ElectricityUserMrid
		vo.GraphId = record.GraphId
		vo.GraphName = record.GraphName
		vo.Reason = record.Reason
		vo.Params = record.Params
		vo.EquipmentType = record.EquipmentType
		vo.EquipmentSmallType = record.EquipmentSmallType
		vo.Name = record.Name
		actionTime := record.Time
		actionTimeFormatter := utils.GetDateByStamp(actionTime)
		vo.Time = actionTimeFormatter
		voList = append(voList, vo)
	}
	recordPage = &history.IPageTHistoryOperateVO{
		Total:   total,
		Pages:   totalPages,
		Records: voList,
	}
	return recordPage, nil
}

// GetByCondition 根据条件查询历史操作记录（Controller 使用）
func (s *historyOperateService) GetByCondition(ctx *gin.Context, req *history.OperationReqDTO) ([]*t_history_operate.THistoryOperate, error) {
	return s.repo.GetByCondition(ctx, req)
}

// DeleteByTimeRange 根据时间范围删除历史操作记录（定时任务使用）
func (s *historyOperateService) DeleteByTimeRange(ctx context.Context, beginTime, endTime int64) (int64, error) {
	return s.repo.DeleteByTimeRange(ctx, beginTime, endTime)
}

// CountByTimeRange 根据时间范围统计历史操作记录数量（定时任务使用）
func (s *historyOperateService) CountByTimeRange(ctx context.Context, beginTime, endTime int64) (int64, error) {
	return s.repo.CountByTimeRange(ctx, beginTime, endTime)
}

// GetById 根据ID获取遥控历史记录
func (s *historyOperateService) GetById(c *gin.Context, id int64) (*t_history_operate.THistoryOperate, error) {
	return s.repo.GetById(c, id)
}

// SaveOrUpdate 保存或更新遥控历史记录
func (s *historyOperateService) SaveOrUpdate(c *gin.Context, historyOperate *t_history_operate.THistoryOperate) (bool, error) {
	return s.repo.SaveOrUpdate(c, historyOperate)
}

// SaveBatch 批量保存遥控历史记录
func (s *historyOperateService) SaveBatch(c *gin.Context, historyOperates []*t_history_operate.THistoryOperate) (bool, error) {
	return s.repo.SaveBatch(c, historyOperates)
}

// PageByCondition 按条件分页查询历史操作记录（SOE 统一历史用）
func (s *historyOperateService) PageByCondition(
	c *gin.Context,
	dto history.OperationHistoryDTO,
) ([]*t_history_operate.THistoryOperate, int64, error) {
	return s.repo.PageByCondition(c, dto)
}

// GetByConditionForSOE SOE 统一历史专用：内部固定 page=1，取前 limit 条。
//
// limit 由 unifiedHistoryService 按 need = pageIndex*pageSize 传入（已与
// SOEMergeLimitOperate 取 min），避免调用方误传超大 pageSize 打爆内存。
//
// 返回的 total 是过滤条件命中的真实总数（用于 SOE 汇总 total），不是拉取条数。
func (s *historyOperateService) GetByConditionForSOE(
	c *gin.Context,
	src history.OperationHistoryDTO,
	limit int64,
) ([]*t_history_operate.THistoryOperate, int64, error) {
	if limit <= 0 {
		return []*t_history_operate.THistoryOperate{}, 0, nil
	}
	if limit > SOEMergeLimitOperate {
		limit = SOEMergeLimitOperate
	}
	page := int64(1)
	dto := src
	dto.Page = &page
	dto.Rows = &limit
	return s.repo.PageByCondition(c, dto)
}
