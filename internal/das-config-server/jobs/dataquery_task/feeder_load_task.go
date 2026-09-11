package dataquery_task

import (
	"context"
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/thistoryfeederqualified"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/converter"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/das-go/internal/pkg/httpclient/dasclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"strconv"
	"time"
)

type FeederLoadTask struct {
	dasConfigSrv srv_interface.Service
	redisCli     *redis.Redis
}

func NewFeederLoadTask(srv srv_interface.Service) *FeederLoadTask {
	redisCli, _ := datasource.GetRedisManager().GetClient("DB0")
	return &FeederLoadTask{
		dasConfigSrv: srv,
		redisCli:     redisCli,
	}
}

// SyncCXFTULoad 馈线负载类型的定时任务
// 每十分钟执行一次
func (s *FeederLoadTask) SyncCXFTULoad() {
	// 调用topo接口查询所有馈线出线开关
	switchList, err := dasclient.NewDasGraphHttpClient().TopoAnalysisService().QueryAllOutputSwitchList(context.TODO())
	if err != nil || len(switchList) == 0 {
		log.Debug("未查询到出线开关设备")
		return
	}

	// 提取mrid列表
	mrids := make([]string, 0, len(switchList))
	for _, switchDTO := range switchList {
		mrids = append(mrids, switchDTO.ID)
	}

	// 查询设备列表
	var equipmentList []*tbaseequipment.TBaseEquipment
	err = s.dasConfigSrv.Store().GetGORMDB().
		Where("mrid IN ?", mrids).
		Find(&equipmentList).Error

	if err != nil || len(equipmentList) == 0 {
		log.Debug("未查询到相关设备")
		return
	}

	tempTime := time.Now().UnixNano() / 1e6 // 毫秒时间戳

	for _, equipment := range equipmentList {
		var maxIn float64 = 0
		ratedCurrent := 1.0 // 默认额定电流防止分母为0
		var lineLoadingRate float64 = 0
		loadType := -1 // 过载类型0：空载，1：轻载，2：重载，4：过载
		equipmentKey := fmt.Sprintf("%s:%s:%s", "t_dt_load", equipment.Mrid, "Ia1")
		ycMap, _ := utils.HPipGetData2Map(context.Background(), s.redisCli.Client, []string{equipmentKey})
		if value, ok := utils.ParseYcFloatValue(ycMap, equipmentKey); ok {
			maxIn = value
			ratedCurrent = s.getRatedCurrent(equipment)      // 解析XML模板文件获取额定电流
			lineLoadingRate = (maxIn / ratedCurrent) * 100.0 // 计算负载率
		} else {
			// 如果电流数据无效则跳过
			continue
		}

		// 根据负载率确定负载类型
		if lineLoadingRate <= 0 {
			loadType = 0 // 空载
		} else if lineLoadingRate <= 30 {
			loadType = 1 // 轻载
		} else if lineLoadingRate >= 70 && lineLoadingRate < 100 {
			loadType = 2 // 重载
		} else if lineLoadingRate >= 100 {
			loadType = 4 // 过载
		}

		// 拼接记录负载率的键
		equipmentKey = fmt.Sprintf("%s:%s:%s", "t_dt_load", equipment.Mrid, "LoadRate")
		// 判断实时数据库是否有数据
		hasKey := utils.HasKey(context.Background(), s.redisCli.Client, equipmentKey)
		if hasKey {
			// 如果有效更新实时数据
			data, _ := utils.HGetAllData(context.Background(), s.redisCli.Client, equipmentKey)
			if data != nil {
				if data["loadType"] == strconv.Itoa(loadType) {
					data["loadRate"] = strconv.FormatFloat(lineLoadingRate, 'f', 2, 64)
				} else {
					data["loadType"] = strconv.Itoa(loadType)
					data["loadRate"] = strconv.FormatFloat(lineLoadingRate, 'f', 2, 64)
					data["lastUpdateTime"] = strconv.FormatInt(tempTime, 10)
				}
				// 更新到Redis
				dataMap := map[string]interface{}{
					"loadType":       data["loadType"],
					"loadRate":       data["loadRate"],
					"lastUpdateTime": data["lastUpdateTime"],
					"mrid":           data["mrid"],
				}
				utils.HSetData(context.Background(), s.redisCli.Client, equipmentKey, dataMap)
			}
		} else {
			// 如果无效则创建插入实时数据
			tdLoadStatus := &LoadStatus{
				LoadType:       loadType,
				LoadRate:       lineLoadingRate,
				LastUpdateTime: tempTime,
				Mrid:           equipment.Mrid,
			}
			dataMap := map[string]interface{}{
				"loadType":       tdLoadStatus.LoadType,
				"loadRate":       tdLoadStatus.LoadRate,
				"lastUpdateTime": tdLoadStatus.LastUpdateTime,
				"mrid":           tdLoadStatus.Mrid,
			}
			utils.HSetData(context.Background(), s.redisCli.Client, equipmentKey, dataMap)
		}
	}
}

// ClearFeederQualifiedData 每天0点执行一次
// 清除两个月前的馈线合格率数据
func (s *FeederLoadTask) ClearFeederQualifiedData() {
	log.Info("开始执行清除两个月前馈线合格率数据")

	// 计算两个月前的时间戳
	now := time.Now()
	twoMonthAgo := now.AddDate(0, -2, 0)         // 两个月前
	twoMonthTime := twoMonthAgo.UnixNano() / 1e6 // 转换为毫秒时间戳

	// 开始事务
	tx := s.dasConfigSrv.Store().GetGORMDB().Begin()

	var deleteCount int64
	err := tx.Model(&thistoryfeederqualified.THistoryFeederQualified{}).
		Where("sample_time < ?", twoMonthTime).
		Delete(&thistoryfeederqualified.THistoryFeederQualified{}).
		Error

	if err != nil {
		tx.Rollback()
		log.Errorf("清除两个月前馈线合格率数据失败: %v", err)
		return
	}

	// 获取删除的记录数
	deleteCount = tx.RowsAffected

	err = tx.Commit().Error
	if err != nil {
		log.Errorf("提交事务失败: %v", err)
		return
	}

	log.Infof("清除两个月前馈线合格率数据完成，共删除%d条数据", deleteCount)
}

// SyncFeederQualified 馈线合格率的定时任务
// 每2小时执行一次
func (s *FeederLoadTask) SyncFeederQualified() {
	standardV := 10.0
	tempTime := time.Now().UnixNano() / 1e6 // 毫秒时间戳

	// 调用topo接口查询所有出线开关以及对应的母线键值对
	switchMap, err := dasclient.NewDasGraphHttpClient().TopoAnalysisService().QueryAllOutputSwitchBusbarSectionPairMap(context.TODO())
	if err != nil || len(switchMap.Relationship) == 0 {
		return
	}

	for switchId, busbarSectionId := range switchMap.Relationship {
		var qualifiedRate = 0.0
		var qualifiedFlag = 0
		keys := []string{"t_dt_yc:" + busbarSectionId + ":Uab",
			"t_dt_yc:" + busbarSectionId + ":Ubc",
			"t_dt_yc:" + busbarSectionId + ":Uca",
		}
		ycMap, _ := utils.HPipGetData2Map(context.Background(), s.redisCli.Client, keys)
		// 获取AB线电压
		tDtYcAB, ok1 := utils.ParseYcFloatValue(ycMap, "t_dt_yc:"+busbarSectionId+":Uab")
		// 获取BC线电压
		tDtYcBC, ok2 := utils.ParseYcFloatValue(ycMap, "t_dt_yc:"+busbarSectionId+":Ubc")
		// 获取CA线电压
		tDtYcCA, ok3 := utils.ParseYcFloatValue(ycMap, "t_dt_yc:"+busbarSectionId+":Uca")
		if !ok1 || !ok2 || !ok3 {
			continue

		}

		// 获取最大电压
		maxV := tDtYcAB
		if tDtYcBC > maxV {
			maxV = tDtYcBC
		}
		if tDtYcCA > maxV {
			maxV = tDtYcCA
		}

		if maxV < standardV && maxV > 0.03 {
			qualifiedRate = (standardV - maxV) / standardV * 100
			if qualifiedRate > 10 {
				qualifiedFlag = -1 // 低压状态低于10%
			}
		} else if maxV > standardV {
			qualifiedRate = (maxV - standardV) / standardV * 100
			if qualifiedRate > 7 {
				qualifiedFlag = 1 // 过压状态高于7%
			}
		} else if maxV < 0.03 {
			qualifiedFlag = -2 // 主线停电
		}

		// 记录此时的电压状态
		historyFeederQualified := &thistoryfeederqualified.THistoryFeederQualified{
			SampleTime:    converter.Int64Ptr(tempTime),
			QualifiedFlag: converter.Int64Ptr(int64(qualifiedFlag)),
			EquipmentMrid: converter.StringPtr(switchId),
		}

		// 插入数据库
		err := s.dasConfigSrv.Store().GetGORMDB().Create(historyFeederQualified).Error
		if err != nil {
			log.Errorf("插入馈线合格率数据失败: %v", err)
		}
	}
}

// LoadStatus 负载状态结构体，对应Java的TDLoadStatus
type LoadStatus struct {
	LoadType       int     `json:"loadType"`       // 线路负载类型
	LoadRate       float64 `json:"loadRate"`       // 线路负载率
	LastUpdateTime int64   `json:"lastUpdateTime"` // 线路负载时间戳
	Mrid           string  `json:"mrid"`           // 线路唯一标识
}

func (s *FeederLoadTask) getRatedCurrent(equipment *tbaseequipment.TBaseEquipment) float64 {
	// 台账，额定功率
	if equipment.LedgerCase == nil || *equipment.LedgerCase == "" {
		return 1
	}

	xmlModelUtil := common.NewXmlModelUtil()
	baseEquipmentSmalltypeDto := &common.XmlTypeDto{}
	err := xmlModelUtil.ParseXMLToModel(*equipment.LedgerCase, baseEquipmentSmalltypeDto)
	if err != nil {
		log.Errorf("解析设备台账XML失败: %v", err)
		return 1
	}

	if baseEquipmentSmalltypeDto.ObjectModelLedger == nil {
		return 1
	}

	for _, modelXML := range baseEquipmentSmalltypeDto.ObjectModelLedger {
		if modelXML.Name == "RatedCurrent" {
			if val, err := strconv.ParseFloat(modelXML.Mrid, 64); err == nil {
				return val
			}
		}
	}

	return 1
}
