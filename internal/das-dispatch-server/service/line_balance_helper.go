package service

import (
	"context"
	"fmt"
	"log"
	"sync"
	"sync/atomic"
	"time"

	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/enums"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store"
	"git.utapp.cn/das-go/internal/das-dispatch-server/utils"
)

// lineBalanceHelperImpl 线路平衡辅助实现
// 对应Java的LineBalanceHelper
type lineBalanceHelperImpl struct {
	balanceConfigService BalanceConfigService
	iYfkAdapterService   IYfkAdapterService
	balanceManagerRepo   store.BalanceManagerRepository

	// managerId2LogCount 管理器ID到日志计数的映射（并发安全）
	managerId2LogCount sync.Map
}

// newLineBalanceHelper 创建线路平衡辅助实例
func newLineBalanceHelper(
	balanceConfigService BalanceConfigService,
	iYfkAdapterService IYfkAdapterService,
	balanceManagerRepo store.BalanceManagerRepository,
) LineBalanceHelper {
	return &lineBalanceHelperImpl{
		balanceConfigService: balanceConfigService,
		iYfkAdapterService:   iYfkAdapterService,
		balanceManagerRepo:   balanceManagerRepo,
	}
}

// PutLogCount 设置日志计数
func (h *lineBalanceHelperImpl) PutLogCount(managerId string, logCount int) {
	h.managerId2LogCount.Store(managerId, &atomic.Int32{})
	v, _ := h.managerId2LogCount.Load(managerId)
	v.(*atomic.Int32).Store(int32(logCount))
}

// ClearLogCount 清除日志计数
func (h *lineBalanceHelperImpl) ClearLogCount(managerId string) {
	h.managerId2LogCount.Delete(managerId)
}

// GetNeedToHandleCount 获取待处理计数
func (h *lineBalanceHelperImpl) GetNeedToHandleCount(managerId string) *atomic.Int32 {
	v, ok := h.managerId2LogCount.Load(managerId)
	if !ok {
		return nil
	}
	return v.(*atomic.Int32)
}

// StorageDischarge 夜间储能放电
func (h *lineBalanceHelperImpl) StorageDischarge() {
	ctx := context.Background()
	lineIds, err := h.balanceConfigService.ListRunConfigLineIds(ctx)
	if err != nil {
		log.Printf("执行夜间储能放电，获取运行线路失败: %v", err)
		return
	}

	log.Printf("执行夜间任务，智能调度储能放电。台区ids:%v", lineIds)
	for _, lineId := range lineIds {
		zoneInfos, err := h.iYfkAdapterService.GetControlZoneByLine(ctx, "", lineId)
		if err != nil {
			log.Printf("获取线路%s可控台区失败: %v", lineId, err)
			continue
		}
		for _, zoneInfo := range zoneInfos {
			rangeData, err := h.iYfkAdapterService.GetRangeData(ctx, "", lineId, zoneInfo.Mrid)
			if err != nil {
				log.Printf("获取台区%s范围数据失败: %v", zoneInfo.Mrid, err)
				continue
			}
			if rangeData == nil {
				continue
			}
			rangeVO := api.RangeVOFromStorage(rangeData)
			if rangeVO == nil {
				continue
			}
			if !utils.IsZeroFloat64(rangeVO.UpValue, 2) {
				log.Printf("执行夜间任务，智能调度储能放电,执行台区：%s,功率：100", zoneInfo.Mrid)
				err := h.iYfkAdapterService.SendSetParamCmd(ctx, zoneInfo.Mrid, "@@DISPATCH@@", "", "TotW_Set_StorageD",
					fmt.Sprintf("%.2f", 100.0), 1, utils.GenerateUUID())
				if err != nil {
					log.Printf("发送储能放电命令失败: %v", err)
				}
			}
		}
	}
	log.Println("执行夜间任务，智能调度储能放电执行完成。")
}

// StorageCharge 白天储能充电
func (h *lineBalanceHelperImpl) StorageCharge() {
	ctx := context.Background()
	lineIds, err := h.balanceConfigService.ListRunConfigLineIds(ctx)
	if err != nil {
		log.Printf("执行白天储能充电，获取运行线路失败: %v", err)
		return
	}

	log.Printf("执行白天任务，智能调度储能充电。台区ids:%v", lineIds)
	for _, lineId := range lineIds {
		zoneInfos, err := h.iYfkAdapterService.GetControlZoneByLine(ctx, "", lineId)
		if err != nil {
			log.Printf("获取线路%s可控台区失败: %v", lineId, err)
			continue
		}
		for _, zoneInfo := range zoneInfos {
			rangeData, err := h.iYfkAdapterService.GetRangeData(ctx, "", lineId, zoneInfo.Mrid)
			if err != nil {
				log.Printf("获取台区%s范围数据失败: %v", zoneInfo.Mrid, err)
				continue
			}
			if rangeData == nil {
				continue
			}
			rangeVO := api.RangeVOFromStorage(rangeData)
			if rangeVO == nil {
				continue
			}
			if !utils.IsZeroFloat64(rangeVO.DownValue, 2) {
				log.Printf("执行白天任务，智能调度储能充电,执行台区：%s,功率：-100", zoneInfo.Mrid)
				err := h.iYfkAdapterService.SendSetParamCmd(ctx, zoneInfo.Mrid, "@@DISPATCH@@", "", "TotW_Set_StorageD",
					fmt.Sprintf("%.2f", -100.0), 1, utils.GenerateUUID())
				if err != nil {
					log.Printf("发送储能充电命令失败: %v", err)
				}
			}
		}
	}
	log.Println("执行白天任务，智能调度储能充电执行完成。")
}

// Clear 清除本地缓存
func (h *lineBalanceHelperImpl) Clear() {
	now := time.Now()
	count := 0
	h.managerId2LogCount.Range(func(key, value interface{}) bool {
		count++
		return true
	})

	if count > 500 {
		h.managerId2LogCount.Range(func(key, value interface{}) bool {
			managerId := key.(string)
			if managerId == "" {
				return true
			}
			manager, err := h.balanceManagerRepo.GetByID(context.Background(), managerId)
			if err != nil || manager == nil {
				return true
			}
			hours := now.Sub(manager.CreateTime).Hours()
			if hours > 24 {
				h.ClearLogCount(managerId)
			}
			return true
		})
	}
}

// CompleteManager 完成管理器
func (h *lineBalanceHelperImpl) CompleteManager(controlManageId string) {
	ctx := context.Background()
	manager, err := h.balanceManagerRepo.GetByID(ctx, controlManageId)
	if err != nil || manager == nil {
		log.Printf("完成管理器失败，管理器不存在: %s", controlManageId)
		return
	}
	manager.ManagerProcessStatus = enums.ManagerStatusCompleted
	manager.BalanceStatus = enums.BalanceStatusHasBalance
	err = h.balanceManagerRepo.UpdateBalanceManager(ctx, manager)
	if err != nil {
		log.Printf("完成管理器更新失败: %v", err)
	}
	// 下发反馈已经完成，处理本地保存状态
	h.ClearLogCount(controlManageId)
}
