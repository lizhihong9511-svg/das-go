package acq

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqcch"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"github.com/gin-gonic/gin"
	"strconv"
)

type acqChannelService struct {
	dasConfigSrv srv_interface.Service
	repo         store.AcqCchRepository
	redisCli     *redis.Redis
}

func newAcqChannelService(srv srv_interface.Service) srv_interface.AcqChannelService {
	redisCli, _ := datasource.GetRedisManager().GetClient("DB4")
	return &acqChannelService{
		dasConfigSrv: srv,
		repo:         srv.AcqStore().AcqCchRepository(),
		redisCli:     redisCli,
	}
}

func (s acqChannelService) PointCount(context *gin.Context) (acq.PointCountVo, error) {
	countYx, _ := s.dasConfigSrv.AcqStore().AcqYxRepository().Count(context)
	countYk, _ := s.dasConfigSrv.AcqStore().AcqYkRepository().Count(context)
	countYc, _ := s.dasConfigSrv.AcqStore().AcqYcRepository().Count(context)
	countSet, _ := s.dasConfigSrv.AcqStore().AcqSetRepository().Count(context)
	countDd, _ := s.dasConfigSrv.AcqStore().AcqDdRepository().Count(context)
	return acq.PointCountVo{
		AcqYxNum:  countYx,
		AcqYkNum:  countYk,
		AcqYcNum:  countYc,
		AcqSetNum: countSet,
		AcqDdNum:  countDd,
	}, nil
}

func (s acqChannelService) GetCchStatusCount(context *gin.Context) (acq.StatusCount, error) {
	result := acq.StatusCount{
		OfflineCount: 0,
		OnlineCount:  0,
	}
	onlineCount := 0
	offlineCount := 0
	acqCchList, _ := s.repo.ListAll(context)
	var ids []string
	for _, v := range acqCchList {
		ids = append(ids, "t_acq_cch_status:"+v.Mrid)
	}
	data2Map, err := utils.HPipGetData2Map(context, s.redisCli.Client, ids)
	if err != nil {
		return result, err
	}
	// 统计在线数量
	for _, entry := range data2Map {
		statusVal := entry["status"]
		if statusVal == "1" {
			onlineCount++
		}
	}
	// 计算离线数量
	offlineCount = len(acqCchList) - onlineCount
	result.OnlineCount = int64(onlineCount)
	result.OfflineCount = int64(offlineCount)
	return result, nil
}

func (s acqChannelService) ListByDb(context *gin.Context, dto acq.AcqDTO) ([]*acq.AcqOnlineVO, error) {
	result, _ := s.repo.NoPageAcqInfo(context, dto)
	if result == nil {
		return nil, nil
	}
	if len(result) == 0 {
		return nil, nil
	}
	// 创建映射关系用于存储RTU和CCH的状态键
	rtuSet := make([]string, 0)
	cchOrRtuMap := make(map[string]string) // 初始化map
	for _, v := range result {
		if v.RtuId != "" {
			tempKey := "t_acq_rtu_status:" + v.RtuId
			rtuSet = append(rtuSet, tempKey)
			cchOrRtuMap[v.RtuId] = tempKey
		}
		if v.CchId != "" {
			tempKey := "t_acq_cch_status:" + v.CchId
			rtuSet = append(rtuSet, tempKey)
			cchOrRtuMap[v.CchId] = tempKey
		}
	}
	data2Map, err := utils.HPipGetData2Map(context, s.redisCli.Client, rtuSet)
	if err != nil {
		return nil, err
	}

	// 将AcqInfoVO转换为AcqOnlineVO
	onlineResults := make([]*acq.AcqOnlineVO, 0, len(result))
	for _, v := range result {
		vo := &acq.AcqOnlineVO{
			CchId:      v.CchId,
			CchName:    v.CchName,
			RtuId:      v.RtuId,
			RtuName:    v.RtuName,
			NodeMrid:   v.NodeMrid,
			NodeName:   v.NodeName,
			RemoteIp:   v.RemoteIp,
			RemotePort: v.RemotePort,
		}
		// 如果存在CCH状态信息，则更新相关字段
		if cchStatusKey, exists := cchOrRtuMap[v.CchId]; exists {
			// Redis 中不存在该 key 时，HPipGetData2Map 不会返回该项，取到的是 nil map，
			// 字段下标同样得到空串，状态按"离线(0)"处理（与 key 存在但无字段时行为一致）。
			statusMap := data2Map[cchStatusKey]
			statusStr := statusMap["status"]
			masterFlagStr := statusMap["master_flag"]
			connectTimesStr := statusMap["connect_times"]

			// 转换状态值
			status := 0
			if statusStr != "" {
				status, _ = strconv.Atoi(statusStr)
			}

			masterFlag := 0
			if masterFlagStr != "" {
				masterFlag, _ = strconv.Atoi(masterFlagStr)
			}

			connectTimes := int64(0)
			if connectTimesStr != "" {
				connectTimes, _ = strconv.ParseInt(connectTimesStr, 10, 64)
			}

			vo.MasterFlag = &masterFlag
			vo.Status = &status
			vo.ConnectTimes = &connectTimes
			if status > 0 {
				vo.StatusName = "在线"
			} else {
				vo.StatusName = "离线"
			}

			// 根据状态设置上线/下线时间
			if status == 1 {
				vo.RecentLinkTime = statusMap["recent_link_time"]
			} else {
				vo.RecentUnlinkTime = statusMap["recent_unlink_time"]
			}
		}
		// 如果存在RTU状态信息，则更新相关字段
		if rtuStatusKey, exists := cchOrRtuMap[v.RtuId]; exists {
			// 同上：key 不存在时按"未连接(0)"处理
			rtuStatusMap := data2Map[rtuStatusKey]
			rtuStatusStr := rtuStatusMap["status"]
			rtuStatus := 0
			if rtuStatusStr != "" {
				rtuStatus, _ = strconv.Atoi(rtuStatusStr)
			}

			vo.RtuStatus = &rtuStatus
			if rtuStatus == 1 {
				vo.RtuStatusName = "已连接"
			} else {
				vo.RtuStatusName = "未连接"
			}
		}
		// 检查是否需要根据状态过滤结果
		if dto.Status != nil {
			status := *dto.Status
			if status == 1 {
				// 只保留在线的记录
				if vo.Status != nil && *vo.Status != 1 {
					continue // 跳过这条记录
				}
			} else if status == 0 {
				// 只保留离线的记录
				if vo.Status != nil && *vo.Status != 0 {
					continue // 跳过这条记录
				}
			}
		}
		onlineResults = append(onlineResults, vo)
	}
	return onlineResults, nil
}

func (s acqChannelService) Add(context *gin.Context, channel tacqcch.TacqCch) (bool, error) {
	res, err := s.repo.Add(context, channel)
	if err != nil {
		return false, err
	}
	if res {
		//发布
		_ = s.dasConfigSrv.AcqStore().AcqSysTableRepository().Publish(context, "t_acq_cch")
	}
	return res, err
}

func (s acqChannelService) Update(context *gin.Context, channel tacqcch.TacqCch) (bool, error) {
	res, err := s.repo.Update(context, channel)
	if err != nil {
		return false, err
	}
	if res {
		//发布
		_ = s.dasConfigSrv.AcqStore().AcqSysTableRepository().Publish(context, "t_acq_cch")
	}
	return res, err
}

func (s acqChannelService) Delete(context *gin.Context, id string) (bool, error) {
	count, _ := s.dasConfigSrv.AcqStore().AcqRtuRepository().CountByMaster(context, id)
	if count > 0 {
		log.Info("此通道已关联RTU，不允许删除")
		return false, nil
	}
	res, err := s.repo.Delete(context, id)
	if res {
		//发布
		_ = s.dasConfigSrv.AcqStore().AcqSysTableRepository().Publish(context, "t_acq_cch")
	}
	return res, err
}

func (s acqChannelService) BatchDelete(context *gin.Context, list []string) (bool, error) {
	if len(list) == 0 {
		return false, nil
	}
	for _, id := range list {
		_, _ = s.repo.Delete(context, id)
	}
	return true, nil
}

func (s acqChannelService) ListChannelView(context *gin.Context) ([]*acq.ChannelExcelVo, error) {
	res, err := s.repo.ListChannelView(context)
	if err != nil {
		return nil, err
	}
	return res, err
}

func (s acqChannelService) Count(context *gin.Context) (int64, error) {
	return s.repo.Count(context)
}

func (s acqChannelService) Page(context *gin.Context, dto acq.AcqCchPageDTO) ([]*acq.ChannelPageVo, int64, error) {
	res, total, err := s.repo.Page(context, dto)
	if err != nil {
		return []*acq.ChannelPageVo{}, 0, err
	}
	return res, total, err
}

func (s acqChannelService) BatchCreateOrUpdate(context *gin.Context, list []tacqcch.TacqCch) (bool, error) {
	return s.repo.BatchCreateOrUpdate(context, list)
}

func (s acqChannelService) ListByIds(context *gin.Context, mrid []string) ([]*tacqcch.TacqCch, error) {
	return s.repo.ListByIds(context, mrid)
}
