package service

import (
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/teconomicstrategy"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/teconomicstrategyinfo"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
	"time"
)

type microgridConfigService struct {
	srv srv_interface.Service
}

func newMicrogridConfigService(srv srv_interface.Service) srv_interface.MicrogridConfigService {
	return &microgridConfigService{
		srv: srv,
	}
}

func (m microgridConfigService) StrategyAdd(c *gin.Context, list []*api.EconomicStrategyVo) (bool, error) {
	if list == nil {
		return false, errors.WithCode(code.ErrBusinessCode, "策略列表不能为空")
	}
	microgridMrid := list[0].MicrogridMrid
	if microgridMrid == "" {
		return false, errors.WithCode(code.ErrBusinessCode, "微电网ID不能为空")
	}
	var strategyList []*teconomicstrategy.TEconomicStrategy
	m.srv.Store().GetGORMDB().Model(&teconomicstrategy.TEconomicStrategy{}).Where("microgrid_mrid = ?", microgridMrid).Find(&strategyList)
	var strategyIds []string
	for _, strategy := range strategyList {
		strategyIds = append(strategyIds, strategy.ID)
	}
	//删除已存在的策略
	if len(strategyIds) > 0 {
		m.srv.Store().GetGORMDB().Model(&teconomicstrategy.TEconomicStrategy{}).Where("microgrid_mrid = ?", microgridMrid).Delete(&teconomicstrategy.TEconomicStrategy{})
		m.srv.Store().GetGORMDB().Model(&teconomicstrategyinfo.TEconomicStrategyInfo{}).Where("strategy_id in ?", strategyIds).Delete(&teconomicstrategyinfo.TEconomicStrategyInfo{})
	}
	var economicStrategies []*teconomicstrategy.TEconomicStrategy
	var economicStrategyInfos []*teconomicstrategyinfo.TEconomicStrategyInfo
	now := time.Now()
	createTime := now
	updateTime := now
	for _, strategy := range list {
		strategyId := utils.GenerateSnowflakeIDStr()
		economicStrategies = append(economicStrategies, &teconomicstrategy.TEconomicStrategy{
			ID:               strategyId,
			MicrogridMrid:    &strategy.MicrogridMrid,
			StartTime:        &strategy.StartTime,
			EndTime:          &strategy.EndTime,
			RegulationTarget: &strategy.RegulationTarget,
			ElectricityPrice: &strategy.ElectricityPrice,
			CreateTime:       &createTime,
			UpdateTime:       &updateTime,
			CreateUser:       &strategy.OperationUser,
			UpdateUser:       &strategy.OperationUser,
		})
		for _, info := range strategy.EconomicStrategyInfos {
			economicStrategyInfos = append(economicStrategyInfos, &teconomicstrategyinfo.TEconomicStrategyInfo{
				ID:                 utils.GenerateSnowflakeIDStr(),
				StrategyID:         &strategyId, // 设置为外键ID
				RegulationResource: &info.RegulationResource,
				TargetStatus:       &info.TargetStatus,
				Priority:           &info.Priority,
				CreateTime:         &createTime,
				UpdateTime:         &updateTime,
				CreateUser:         &strategy.OperationUser,
				UpdateUser:         &strategy.OperationUser,
			})
		}
	}
	if len(economicStrategies) > 0 {
		m.srv.Store().GetGORMDB().Model(&teconomicstrategy.TEconomicStrategy{}).Create(&economicStrategies)
	}
	if len(economicStrategyInfos) > 0 {
		m.srv.Store().GetGORMDB().Model(&teconomicstrategyinfo.TEconomicStrategyInfo{}).Create(&economicStrategyInfos)
	}
	return true, nil
}

func (m microgridConfigService) StrategyList(c *gin.Context, microgridMrid string) ([]*api.EconomicStrategyVo, error) {
	if microgridMrid == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "微电网ID不能为空")
	}
	var list []*api.EconomicStrategyVo
	var economicStrategies []*teconomicstrategy.TEconomicStrategy
	m.srv.Store().GetGORMDB().Model(&teconomicstrategy.TEconomicStrategy{}).Where("microgrid_mrid = ?", microgridMrid).Find(&economicStrategies)
	if economicStrategies == nil || len(economicStrategies) == 0 {
		return list, nil
	}
	for _, strategy := range economicStrategies {
		var vo api.EconomicStrategyVo
		vo.Id = strategy.ID
		vo.MicrogridMrid = *strategy.MicrogridMrid
		vo.StartTime = *strategy.StartTime
		vo.StartTime = *strategy.StartTime
		vo.EndTime = *strategy.EndTime
		vo.RegulationTarget = *strategy.RegulationTarget
		vo.ElectricityPrice = *strategy.ElectricityPrice
		var strategyInfos []*teconomicstrategyinfo.TEconomicStrategyInfo
		m.srv.Store().GetGORMDB().Model(&teconomicstrategyinfo.TEconomicStrategyInfo{}).Where("strategy_id = ?", strategy.ID).Order("priority asc").Find(&strategyInfos)
		if strategyInfos != nil && len(strategyInfos) > 0 {
			var strategyInfoList []*api.EconomicStrategyInfoDTO
			for _, info := range strategyInfos {
				strategyInfoList = append(strategyInfoList, &api.EconomicStrategyInfoDTO{
					Id:                 info.ID,
					StrategyId:         *info.StrategyID,
					RegulationResource: *info.RegulationResource,
					TargetStatus:       *info.TargetStatus,
					Priority:           *info.Priority,
				})
			}
			vo.EconomicStrategyInfos = strategyInfoList
		}
		list = append(list, &vo)
	}
	return list, nil
}
