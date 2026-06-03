package service

import (
	"context"
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/alarm_statistic"
	"git.utapp.cn/das-go/internal/das-config-server/enums/error_type_enum"
	"git.utapp.cn/das-go/internal/das-config-server/enums/unit_enum"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_radio_area_error"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	"strconv"
	"time"
)

// RadioAreaErrorServiceImpl 台区错误信息服务实现
type RadioAreaErrorService struct {
	repository store.RadioAreaErrorRepository
}

// NewRadioAreaErrorService 创建台区错误信息服务实例
func NewRadioAreaErrorService(srv srv_interface.Service) srv_interface.RadioAreaErrorService {
	return &RadioAreaErrorService{
		repository: srv.Store().RadioAreaErrorRepository(),
	}
}

// GetZoneAreaErrors 获取台区错误信息
func (s *RadioAreaErrorService) GetZoneAreaErrors(c *gin.Context, zoneAreaId string) ([]*alarm_statistic.ZoneAreaErrorVO, error) {
	dto := &api.ZoneErrorDTO{
		ZoneList: []string{zoneAreaId},
	}
	return s.GetZoneErrorStaticsByTime(c, dto)
}

// GetZoneErrorStaticsByTime 根据时间范围获取台区错误统计
func (s *RadioAreaErrorService) GetZoneErrorStaticsByTime(c *gin.Context, dto *api.ZoneErrorDTO) ([]*alarm_statistic.ZoneAreaErrorVO, error) {
	var zoneAreaErrorVos []*alarm_statistic.ZoneAreaErrorVO

	if len(dto.ZoneList) == 0 {
		return zoneAreaErrorVos, nil
	}

	// 根据时间范围和台区ID列表获取错误信息
	zoneAreaErrors, err := s.repository.GetByZoneIdsAndTime(c, dto.StartTime, dto.EndTime, dto.ZoneList)
	if err != nil {
		return nil, fmt.Errorf("获取台区错误信息失败: %w", err)
	}

	// 按照台区ID分组
	listMap := make(map[string][]*t_radio_area_error.TRadioAreaError)
	for _, zoneAreaError := range zoneAreaErrors {
		key := zoneAreaError.RadioAreaMrid
		listMap[key] = append(listMap[key], zoneAreaError)
	}

	for key, list := range listMap {
		// 三相不平衡持续时间
		var threePhaseUnbalanceTotalTime int64
		// 三相不平衡发生次数
		var threePhaseUnbalanceTotalTimes int

		// 低电压持续时间
		var lowVoltageTotalTime int64
		// 低电压发生次数
		var lowVoltageTotalTimes int

		// 过电压持续时间
		var overVoltageTotalTime int64
		// 过电压发生次数
		var overVoltageTotalTimes int

		// 停电持续时间
		var powerCutTotalTime int64
		// 停电发生次数
		var powerCutTotalTimes int

		for _, zoneAreaError := range list {
			// 没有结束时间 持续时间为当前时间-开始时间；有结束时间，持续时间为value
			var timeValue int64
			if zoneAreaError.EndTime == "" {
				// 解析开始时间
				startTime, err := time.Parse("2006-01-02 15:04:05", zoneAreaError.StartTime)
				if err != nil {
					// 如果解析失败，跳过此条记录
					continue
				}
				// 计算当前时间与开始时间的差值（分钟）
				timeValue = int64(time.Since(startTime).Minutes())
			} else {
				timeValue = zoneAreaError.ErrorValue
			}

			// 根据错误类型统计
			if error_type_enum.IMBNGA_ALM.Label == zoneAreaError.ErrorType {
				threePhaseUnbalanceTotalTime += timeValue
				threePhaseUnbalanceTotalTimes++
			} else if error_type_enum.PTUV_ALM.Label == zoneAreaError.ErrorType {
				lowVoltageTotalTime += timeValue
				lowVoltageTotalTimes++
			} else if error_type_enum.PTOV_ALM.Label == zoneAreaError.ErrorType {
				overVoltageTotalTime += timeValue
				overVoltageTotalTimes++
			} else if error_type_enum.POWEROFF_ALM.Label == zoneAreaError.ErrorType {
				powerCutTotalTime += timeValue
				powerCutTotalTimes++
			}
		}

		// 停电
		powerCut := &alarm_statistic.ZoneAreaErrorVO{
			ID:              error_type_enum.POWEROFF_ALM.Label,
			Desc:            error_type_enum.POWEROFF_ALM.Name,
			OccurrenceTimes: strconv.Itoa(powerCutTotalTimes) + unit_enum.TIMES.Desc(),
			ContinuousTime:  strconv.FormatInt(powerCutTotalTime, 10) + unit_enum.MINUTES.Desc(),
			RadioAreaMrid:   key,
		}
		zoneAreaErrorVos = append(zoneAreaErrorVos, powerCut)

		// 三相不平衡
		threePhaseUnbalance := &alarm_statistic.ZoneAreaErrorVO{
			ID:              error_type_enum.IMBNGA_ALM.Label,
			Desc:            error_type_enum.IMBNGA_ALM.Name,
			OccurrenceTimes: strconv.Itoa(threePhaseUnbalanceTotalTimes) + unit_enum.TIMES.Desc(),
			ContinuousTime:  strconv.FormatInt(threePhaseUnbalanceTotalTime, 10) + unit_enum.MINUTES.Desc(),
			RadioAreaMrid:   key,
		}
		zoneAreaErrorVos = append(zoneAreaErrorVos, threePhaseUnbalance)

		// 低电压
		lowVoltage := &alarm_statistic.ZoneAreaErrorVO{
			ID:              error_type_enum.PTUV_ALM.Label,
			Desc:            error_type_enum.PTUV_ALM.Name,
			OccurrenceTimes: strconv.Itoa(lowVoltageTotalTimes) + unit_enum.TIMES.Desc(),
			ContinuousTime:  strconv.FormatInt(lowVoltageTotalTime, 10) + unit_enum.MINUTES.Desc(),
			RadioAreaMrid:   key,
		}
		zoneAreaErrorVos = append(zoneAreaErrorVos, lowVoltage)

		// 过电压
		overVoltage := &alarm_statistic.ZoneAreaErrorVO{
			ID:              error_type_enum.PTOV_ALM.Label,
			Desc:            error_type_enum.PTOV_ALM.Name,
			OccurrenceTimes: strconv.Itoa(overVoltageTotalTimes) + unit_enum.TIMES.Desc(),
			ContinuousTime:  strconv.FormatInt(overVoltageTotalTime, 10) + unit_enum.MINUTES.Desc(),
			RadioAreaMrid:   key,
		}
		zoneAreaErrorVos = append(zoneAreaErrorVos, overVoltage)
	}

	return zoneAreaErrorVos, nil
}

// GetZoneAreaErrorsByTime 根据时间范围和类型获取台区错误信息
func (s *RadioAreaErrorService) GetZoneAreaErrorsByTime(c *gin.Context, zoneAreaIds []string, startTime, endTime, errorType string) ([]*t_radio_area_error.TRadioAreaError, error) {
	if len(zoneAreaIds) == 0 {
		return nil, fmt.Errorf("台区ID列表不能为空")
	}

	// 调用仓储层查询
	return s.repository.GetByZoneIdsAndTimeAndType(c, zoneAreaIds, startTime, endTime, errorType)
}

// List 获取所有台区错误信息列表
// 对应Java MyBatis-Plus: radioAreaErrorService.list()
func (s *RadioAreaErrorService) List(c *gin.Context) ([]*t_radio_area_error.TRadioAreaError, error) {
	return s.repository.List(c)
}

// SaveOrUpdateBatch 批量保存或更新台区错误信息
// 对应Java: radioAreaErrorService.saveOrUpdateBatch()
// 定时任务/MQ消费者使用，接收 context.Context
func (s *RadioAreaErrorService) SaveOrUpdateBatch(c context.Context, errors []*t_radio_area_error.TRadioAreaError) (bool, error) {
	return s.repository.SaveOrUpdateBatch(c, errors)
}
