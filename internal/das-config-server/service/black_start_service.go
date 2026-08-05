package service

import (
	"encoding/json"
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/black_strat"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/model"
	controlService "git.utapp.cn/das-go/internal/das-config-server/go-control/service"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseelectricityuser"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasepowerarea"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseradioarea"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tblackstarthistory"
	"git.utapp.cn/das-go/internal/das-config-server/service/common_config"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store/mqttclient"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/das-go/internal/pkg/message"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"strings"
	"time"
)

type blackStartService struct {
	srv               srv_interface.Service
	xmlUtil           common.XmlModelUtil
	redisCli          *redis.Redis
	mqttCli           *mqttclient.Client
	controllerService *controlService.ControlService
	natsCli           *message.NATSClient
}

func newBlackStartService(srv srv_interface.Service) srv_interface.BlackStartService {
	redisCli, _ := datasource.GetRedisManager().GetClient("DB0")
	natsClient, _ := message.GetNATSClient()
	return &blackStartService{
		srv:               srv,
		xmlUtil:           common.XmlModelUtil{},
		redisCli:          redisCli,
		mqttCli:           mqttclient.Cli,
		controllerService: controlService.GetControlService(),
		natsCli:           natsClient,
	}
}

const (
	//开关位置，用于判断设备是否闭合
	SwitchPos = "SwitchPos"
	// 开关电压
	SwitchVoltage = "Ua/Uab1"
	//10kv系统侧电压
	Ux = "Ux"
	//10千伏微网侧电压
	Um = "Um"
	//储能母线电压
	Ug          = "Ug"
	BreakerTotw = "TotW" // 塑壳总功率

	BreakerOffCmd = "OffCmd" //塑壳分闸遥控点
	BreakerOnCmd  = "OnCmd"  //塑壳合闸遥控点

	PvShutdownCmd = "SE_Sw" //光伏关机遥控点

	BioShutdownCmd = "BioShutdownCmd" //沼气开关机遥控点

	StorageConstructCmd = "StorageConstructCmd" //储能构网遥控点

	StorageTiaoYaCmd = "StorageTiaoYaCmd" //储能调压点

	YkCode   = "YkCode"       //遥控操作码
	Operator = "@@DISPATCH@@" //遥控操作人

	PvTotw  = "TotW" // 光伏总功率
	BioTotw = "TotW" // 光伏总功率

	UBLACKSTART_OFFGRID   = "/UIOT/UBLACKSTART_OFFGRID"   //离网给前端发主题
	UBLACKSTART_Removal   = "/UIOT/UBLACKSTART_Removal"   //切除给前端发主题
	UBLACKSTART_Construct = "/UIOT/UBLACKSTART_Construct" //构网给前端发主题
	UBLACKSTART_Recover   = "/UIOT/UBLACKSTART_Recover"   //恢复给前端发主题
	UBLACKSTART_ONGRID    = "/UIOT/UBLACKSTART_ONGRID"    //并网给前端发主题

	//主步骤枚举
	FaultBegins = "FaultBegins"
	//黑启动步骤1切除
	BlackStartCutOff = "CutOff"
	//黑启动步骤2构网
	BlackStartConstruct = "Construct"
	//黑启动步骤3恢复
	BlackStartRecover = "Recover"

	//黑启动步骤调压
	BlackStartTiaoYa = "TiaoYa"
	//黑启动步骤延时5秒
	BlackStartDelay = "Delay"
	//黑启动步骤判断并网是否成功
	BlackStartJudge = "Judge"
	//黑启动步骤上报并网失败指令
	BlackStartReport = "Report"
	//黑启动离网
	BlackStartOffGrid = "BlackStartOffGrid"
	//黑启动并网
	BlackStartOnGrid = "BlackStartOnGrid"

	//切除大负荷
	BlackStartCutOffHeavyLoads = "BlackStartCutOffHeavyLoads"
	//切除分布式电源
	BlackStartCutOffDistributedPower = "BlackStartCutOffDistributedPower"
	//恢复大负荷
	BlackStartRestoreHeavyLoads = "BlackStartRestoreHeavyLoads"
	//恢复分布式电源
	BlackStartRestoreDistributedPower = "BlackStartRestoreDistributedPower"
	//构网详情
	BlackStartConstructDetail = "BlackStartConstructDetail"
)

func (b blackStartService) QueryHistoryPage(c *gin.Context, dto black_strat.BlackHistoryDTO) ([]*tblackstarthistory.TBlackStartHistory, int64, error) {
	var blackStratList []*tblackstarthistory.TBlackStartHistory
	query := b.srv.Store().GetGORMDB().WithContext(c).Model(&tblackstarthistory.TBlackStartHistory{})
	beginTime := dto.BeginTime
	endTime := dto.EndTime
	if beginTime != "" {
		beginTimeUnix := utils.DateToDayTimestamp(beginTime)
		query = query.Where("record_time_unix >= ?", beginTimeUnix)
	}
	if endTime != "" {
		endTimeUnix := utils.DateToDayTimestamp(endTime)
		query = query.Where("record_time_unix <= ?", endTimeUnix)
	}
	if dto.MicrogridMrid != "" {
		b.srv.Store().GetGORMDB().WithContext(c).Model(&tblackstarthistory.TBlackStartHistory{}).Where("microgrid_mrid = ?", dto.MicrogridMrid).Find(&blackStratList)
	}
	if dto.TaskType != "" {
		query = query.Where("task_type = ?", dto.TaskType)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}
	//查询数据
	pageConf := gormutil.GetLimitAndOffset(dto.Page, dto.Rows)
	if err := query.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("record_time_unix desc").
		Find(&blackStratList).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}
	return blackStratList, total, nil
}

func (b blackStartService) QueryInitial(c *gin.Context, mrid string) (*black_strat.InitialDataVO, error) {
	microgridMrid := mrid
	if microgridMrid == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "参数不能为空")
	}
	var equipmentEntity *tbaseequipment.TBaseEquipment
	result := b.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).Where("power_area_mrid = ?", microgridMrid).Where("equipment_type = ?", 10007).Where("aggregate", 1).First(&equipmentEntity)
	if result.Error != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "未查询到设备")
	}
	return &black_strat.InitialDataVO{
		EquipmentMrid: equipmentEntity.Mrid,
		EquipmentName: equipmentEntity.Name,
		OutTime:       int(Timeout()),
	}, nil
}

func (b blackStartService) QueryHistory(c *gin.Context, dto black_strat.BlackHistoryDTO) (*tblackstarthistory.TBlackStartHistory, error) {
	microgridMrid := dto.MicrogridMrid
	taskType := dto.TaskType
	if microgridMrid == "" || taskType == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "参数不能为空")
	}
	var blackStrat *tblackstarthistory.TBlackStartHistory
	b.srv.Store().GetGORMDB().WithContext(c).Model(&tblackstarthistory.TBlackStartHistory{}).Where("microgrid_mrid = ? AND task_type = ?", microgridMrid, taskType).Order("record_time_unix desc").Limit(1).Find(&blackStrat)
	return blackStrat, nil
}

var Timeout = func() int64 {
	// 尝试从配置中获取 microgrid.blackStart.time
	timeout := viper.GetInt64("microgrid.blackStart.time")
	if timeout == 0 {
		// 如果配置不存在或为0，使用默认值
		timeout = 5
	}
	return timeout
}

func (b blackStartService) OfflineProcess(c *gin.Context, switchList []string) {
	//离网流程发起
	if switchList == nil || len(switchList) == 0 {
		return
	}
	for _, switchMrid := range switchList {
		var equipmentEntity *tbaseequipment.TBaseEquipment
		b.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).Where("mrid = ?", switchMrid).Find(&equipmentEntity)
		if equipmentEntity == nil || equipmentEntity.Mrid == "" {
			log.Infof("%s设备不存在", switchMrid)
			continue
		}

		// 等待TimeOut
		log.Infof("等待%ds", Timeout())
		time.Sleep(time.Duration(Timeout()) * time.Second)
		// 再次判断设备是否已经闭合
		var keys []string
		keySwitchPos := common_config.T_DT_YX + switchMrid + ":" + SwitchPos
		keySwitchVoltage := common_config.T_DT_YC + switchMrid + ":" + SwitchVoltage
		keys = append(keys, keySwitchPos)
		keys = append(keys, keySwitchVoltage)
		valueMap, _ := utils.HPipGetData2Map(c, b.redisCli.Client, keys)
		switchPos, _ := utils.ParseYxIntValue(valueMap, keySwitchPos)
		switchVoltage, _ := utils.ParseYcFloatValue(valueMap, keySwitchVoltage)
		if switchPos == 1 {
			log.Infof("%s设备已闭合,故障已恢复", switchMrid)
			continue
		}
		if switchVoltage > 0 {
			log.Infof("%s设备电压正常,请检查故障是否恢复", switchMrid)
			continue
		}
		//调控历史
		blackStrat := tblackstarthistory.TBlackStartHistory{
			Mrid:          utils.GenerateSnowflakeIDStr(),
			FeederMrid:    *equipmentEntity.FeederMrid,
			MicrogridMrid: *equipmentEntity.PowerAreaMrid,
			TaskType:      "OFFGRID",
		}
		//推送MQ消息提示前端故障开始
		//故障发生步骤推送
		startReq := &black_strat.OffGridMQReq{
			Code:          UBLACKSTART_OFFGRID,
			MicrogridMrid: *equipmentEntity.PowerAreaMrid,
			EquipmentMrid: switchMrid,
			EquipmentName: equipmentEntity.Name,
			MainStep:      FaultBegins,
			Step:          FaultBegins,
			NextStep:      BlackStartCutOff,
			Success:       true,
			TimeOut:       Timeout(),
			TimeStr:       time.Now().Format("2006-01-02 15:04:05"),
			TimeUnix:      time.Now().UnixMilli(),
		}
		err := utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_OFFGRID, 0, false, startReq)
		if !err {
			log.Errorf("推送MQ消息提示前端故障开始失败: %v", err)
		}
		time.Sleep(5 * time.Second)
		//转json传入
		dataOne, _ := json.Marshal(startReq)
		blackStrat.StepOne = string(dataOne)
		//开始切除大负荷
		cutOffInfo, resCutOff := b.CutOffHeavyLoads(c, *equipmentEntity.PowerAreaMrid, BlackStartOffGrid)
		time.Sleep(5 * time.Second)
		//推送MQ消息提示前端故障开始
		//故障发生步骤推送
		cutOffReq := &black_strat.OffGridMQReq{
			Code:          UBLACKSTART_OFFGRID,
			MicrogridMrid: *equipmentEntity.PowerAreaMrid,
			EquipmentMrid: switchMrid,
			EquipmentName: equipmentEntity.Name,
			MainStep:      BlackStartOffGrid,
			Step:          BlackStartCutOff,
			NextStep:      BlackStartConstruct,
			Success:       false,
			TimeOut:       Timeout(),
			TimeStr:       time.Now().Format("2006-01-02 15:04:05"),
			TimeUnix:      time.Now().UnixMilli(),
		}
		dataCutInfo, _ := json.MarshalIndent(cutOffInfo, "", "  ")
		blackStrat.CutOffInfo = string(dataCutInfo)
		if resCutOff {
			log.Infof("切除大负荷成功")
			cutOffReq.Success = true
			cutOffReqData, _ := json.Marshal(cutOffReq)
			blackStrat.SmallStepOne = string(cutOffReqData)
			_ = utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_OFFGRID, 0, false, cutOffReq)
		} else {
			cutOffReq.Success = false
			cutOffReqData, _ := json.Marshal(cutOffReq)
			blackStrat.SmallStepOne = string(cutOffReqData)
			_ = utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_OFFGRID, 0, false, cutOffReq)
			log.Infof("切除大负荷失败")
			//保存历史记录
			blackStrat.RecordTime = time.Now().Format("2006-01-02 15:04:05")
			blackStrat.RecordTimeUnix = time.Now().UnixMilli()
			b.srv.Store().GetGORMDB().WithContext(c).Model(&tblackstarthistory.TBlackStartHistory{}).Create(&blackStrat)
			continue
		}
		time.Sleep(10 * time.Second)
		//开始调用储能构网控制指令
		log.Infof("开始调用储能构网控制指令")
		cngwReq := &black_strat.OffGridMQReq{
			Code:          UBLACKSTART_OFFGRID,
			MicrogridMrid: *equipmentEntity.PowerAreaMrid,
			EquipmentMrid: switchMrid,
			EquipmentName: equipmentEntity.Name,
			MainStep:      BlackStartOffGrid,
			Step:          BlackStartConstruct,
			NextStep:      BlackStartRecover,
			Success:       false,
			TimeOut:       Timeout(),
			TimeStr:       time.Now().Format("2006-01-02 15:04:05"),
			TimeUnix:      time.Now().UnixMilli(),
		}
		var cngwReqInfo []*black_strat.CngwReq
		resCngw, infoCngw := b.CngwControl(c, *equipmentEntity.PowerAreaMrid, 1, cngwReqInfo)
		infoCngwData, _ := json.Marshal(infoCngw)
		blackStrat.GwInfo = string(infoCngwData)
		if resCngw {
			log.Infof("调用储能构网控制指令成功")
			cngwReq.Success = true
			cngwReqData, _ := json.Marshal(cngwReq)
			blackStrat.SmallStepTwo = string(cngwReqData)
			_ = utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_OFFGRID, 0, false, cngwReq)
		} else {
			cngwReq.Success = true
			cngwReqData, _ := json.Marshal(cngwReq)
			blackStrat.SmallStepTwo = string(cngwReqData)
			_ = utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_OFFGRID, 0, false, cngwReq)
			log.Infof("调用储能构网控制指令失败")
			//保存历史记录
			blackStrat.RecordTime = time.Now().Format("2006-01-02 15:04:05")
			blackStrat.RecordTimeUnix = time.Now().UnixMilli()
			b.srv.Store().GetGORMDB().WithContext(c).Model(&tblackstarthistory.TBlackStartHistory{}).Create(&blackStrat)
			continue
		}
		time.Sleep(10 * time.Second)
		//开始恢复大负荷与电源
		log.Infof("开始恢复大负荷与电源")
		restoreReq := &black_strat.OffGridMQReq{
			Code:          UBLACKSTART_OFFGRID,
			MicrogridMrid: *equipmentEntity.PowerAreaMrid,
			EquipmentMrid: switchMrid,
			EquipmentName: equipmentEntity.Name,
			MainStep:      BlackStartOffGrid,
			Step:          BlackStartRecover,
			Success:       false,
			TimeOut:       Timeout(),
			TimeStr:       time.Now().Format("2006-01-02 15:04:05"),
			TimeUnix:      time.Now().UnixMilli(),
		}
		restoreInfo, resRestore := b.RestorePowerAndPv(c, *equipmentEntity.PowerAreaMrid, BlackStartOffGrid)
		time.Sleep(5 * time.Second)
		if resRestore {
			log.Infof("恢复大负荷与电源成功")
			restoreReq.Success = true
			restoreReqData, _ := json.Marshal(restoreReq)
			restoreInfoData, _ := json.MarshalIndent(restoreInfo, "", "  ")
			blackStrat.SmallStepThree = string(restoreReqData)
			blackStrat.RestoreInfo = string(restoreInfoData)
			blackStrat.RecordTime = time.Now().Format("2006-01-02 15:04:05")
			blackStrat.RecordTimeUnix = time.Now().UnixMilli()
			//保存历史记录
			b.srv.Store().GetGORMDB().WithContext(c).Model(&tblackstarthistory.TBlackStartHistory{}).Create(&blackStrat)
			_ = utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_OFFGRID, 0, false, restoreReq)
		} else {
			log.Infof("恢复大负荷与电源失败")
			restoreReq.Success = false
			restoreReqData, _ := json.Marshal(restoreReq)
			blackStrat.SmallStepThree = string(restoreReqData)
			restoreInfoData, _ := json.MarshalIndent(restoreInfo, "", "  ")
			blackStrat.RestoreInfo = string(restoreInfoData)
			_ = utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_OFFGRID, 0, false, restoreReq)
			blackStrat.RecordTime = time.Now().Format("2006-01-02 15:04:05")
			blackStrat.RecordTimeUnix = time.Now().UnixMilli()
			//保存历史记录
			b.srv.Store().GetGORMDB().WithContext(c).Model(&tblackstarthistory.TBlackStartHistory{}).Create(&blackStrat)
			continue
		}
		log.Infof("单个微网离网流程判断结束")
		// 黑启动完成，即离网成功,通知自平衡开启
		b.PublishBlackStartState(*equipmentEntity.PowerAreaMrid, api.StepFinish, BlackStartOffGrid)
	}
	log.Infof("离网流程判断结束")
}
func (b blackStartService) OnlineProcessDieDai(c *gin.Context, equipmentEntity *tbaseequipment.TBaseEquipment, i int, rate float64, blackStrat *tblackstarthistory.TBlackStartHistory) {
	switchMrid := equipmentEntity.Mrid
	cntyReq := &black_strat.OnGridMQReq{
		Code:          UBLACKSTART_ONGRID,
		MicrogridMrid: *equipmentEntity.PowerAreaMrid,
		EquipmentMrid: switchMrid,
		EquipmentName: equipmentEntity.Name,
		MainStep:      BlackStartOnGrid,
		Step:          BlackStartTiaoYa,
		NextStep:      BlackStartDelay,
		Success:       false,
		TimeOut:       Timeout(),
		TimeStr:       time.Now().Format("2006-01-02 15:04:05"),
		TimeUnix:      time.Now().UnixMilli(),
	}
	if rate > 0.03 && rate < 0.05 {
		log.Infof("压差未超过允许范围")
		//走延时流程
		//延迟5s
		time.Sleep(7 * time.Second)
		yanchiReq := &black_strat.OnGridMQReq{
			Code:          UBLACKSTART_ONGRID,
			MicrogridMrid: *equipmentEntity.PowerAreaMrid,
			EquipmentMrid: switchMrid,
			EquipmentName: equipmentEntity.Name,
			MainStep:      BlackStartOnGrid,
			Step:          BlackStartDelay,
			NextStep:      BlackStartJudge,
			Success:       true,
			TimeOut:       Timeout(),
			TimeStr:       time.Now().Format("2006-01-02 15:04:05"),
			TimeUnix:      time.Now().UnixMilli(),
		}
		yanchiReqData, _ := json.Marshal(yanchiReq)
		blackStrat.SmallStepThree = string(yanchiReqData)
		_ = utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_ONGRID, 0, false, yanchiReq)
		//判断并网是否成功
		var swKeys = []string{common_config.T_DT_YX + switchMrid + ":" + SwitchPos}
		swValue, _ := utils.HPipGetData2Map(c, b.redisCli.Client, swKeys)
		swV, _ := utils.ParseYxIntValue(swValue, common_config.T_DT_YX+switchMrid+":"+SwitchPos)
		BwReq := black_strat.OnGridMQReq{
			Code:          UBLACKSTART_ONGRID,
			MicrogridMrid: *equipmentEntity.PowerAreaMrid,
			EquipmentMrid: switchMrid,
			EquipmentName: equipmentEntity.Name,
			MainStep:      BlackStartOnGrid,
			Step:          BlackStartJudge,
			TimeOut:       Timeout(),
			TimeStr:       time.Now().Format("2006-01-02 15:04:05"),
			TimeUnix:      time.Now().UnixMilli(),
		}
		if swV == 1 {
			log.Infof("并网成功")
			BwReq.Success = true
			BwReq.NextStep = BlackStartRecover
			BwReq.ResultI = i
			BwReq.ResultYc = rate
			BwReqData, _ := json.Marshal(BwReq)
			blackStrat.SmallStepFour = string(BwReqData)
			_ = utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_ONGRID, 0, false, BwReq)
			//开始恢复大负荷与电源
			log.Infof("开始恢复大负荷与电源")
			restoreReq := &black_strat.OffGridMQReq{
				Code:          UBLACKSTART_ONGRID,
				MicrogridMrid: *equipmentEntity.PowerAreaMrid,
				EquipmentMrid: switchMrid,
				EquipmentName: equipmentEntity.Name,
				MainStep:      BlackStartOnGrid,
				Step:          BlackStartRecover,
				Success:       false,
				TimeOut:       Timeout(),
				TimeStr:       time.Now().Format("2006-01-02 15:04:05"),
				TimeUnix:      time.Now().UnixMilli(),
			}
			restoreInfo, resRestore := b.RestorePowerAndPv(c, *equipmentEntity.PowerAreaMrid, BlackStartOnGrid)
			if resRestore {
				log.Infof("恢复大负荷与电源成功")
				restoreReq.Success = true
				restoreReqData, _ := json.Marshal(restoreReq)
				restoreInfoData, _ := json.MarshalIndent(restoreInfo, "", "  ")
				blackStrat.SmallStepFive = string(restoreReqData)
				blackStrat.RestoreInfo = string(restoreInfoData)
				_ = utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_ONGRID, 0, false, restoreReq)
			} else {
				log.Infof("恢复大负荷与电源失败")
				restoreReq.Success = false
				restoreReqData, _ := json.Marshal(restoreReq)
				restoreInfoData, _ := json.MarshalIndent(restoreInfo, "", "  ")
				blackStrat.SmallStepFive = string(restoreReqData)
				blackStrat.RestoreInfo = string(restoreInfoData)
				_ = utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_ONGRID, 0, false, restoreReq)
				return
			}
			log.Infof("并网流程判断结束")
			return
		} else {
			log.Infof("并网失败, 继续流程")
			BwReq.Success = false
			if i > 3 {
				BwReq.NextStep = BlackStartReport
				BwReq.ResultI = i
				BwReqData, _ := json.Marshal(BwReq)
				blackStrat.SmallStepFour = string(BwReqData)
				_ = utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_ONGRID, 0, false, BwReq)
				log.Infof("并网失败, 重试达到最大次数3, 发送并网失败请求")
				//todo 给主站发送并网失败请求
				SbbwReq := &black_strat.OnGridMQReq{
					Code:          UBLACKSTART_ONGRID,
					MicrogridMrid: *equipmentEntity.PowerAreaMrid,
					EquipmentMrid: switchMrid,
					EquipmentName: equipmentEntity.Name,
					MainStep:      BlackStartOnGrid,
					Step:          BlackStartReport,
					Success:       false,
					TimeOut:       Timeout(),
					TimeStr:       time.Now().Format("2006-01-02 15:04:05"),
					TimeUnix:      time.Now().UnixMilli(),
				}
				SbbwReqData, _ := json.Marshal(SbbwReq)
				blackStrat.SmallStepSix = string(SbbwReqData)
				_ = utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_ONGRID, 0, false, SbbwReq)
				return
			} else {
				//计算压差是否在允许范围
				var setkeys []string
				//系统侧电压Ux
				//10kV系统侧电压：Ux
				//10kV微网侧电压：Um(可能是低电压V)
				//变压器变比：10/0.4=25
				//400V储能母线电压：Ug
				//则折算到400V储能母线电压的压差dU=（Ux-Um）/25
				//发给储能电站的电压调整目标值为Ug’=Ug+dU
				ux := common_config.T_DT_YC + equipmentEntity.Mrid + ":" + Ux
				um := common_config.T_DT_YC + equipmentEntity.Mrid + ":" + Um
				setkeys = append(setkeys, ux)
				setkeys = append(setkeys, um)
				valueMap, _ := utils.HPipGetData2Map(c, b.redisCli.Client, setkeys)
				uxValue, _ := utils.ParseYcFloatValue(valueMap, ux)
				umValue, _ := utils.ParseYcFloatValue(valueMap, um)
				dU := (uxValue - umValue/1000) / 25
				rate := dU / uxValue
				//if i == 3 {
				//	rate = 0.04
				//}
				if rate > 0.03 && rate < 0.05 {
					log.Infof("压差未超过允许范围")
					//走延时流程
					BwReq.NextStep = BlackStartDelay
				} else {
					log.Infof("压差超过允许范围")
					//走调压流程
					BwReq.NextStep = BlackStartTiaoYa
				}
				BwReq.ResultI = i
				BwReq.ResultYc = dU
				BwReqData, _ := json.Marshal(BwReq)
				blackStrat.SmallStepFour = string(BwReqData)
				_ = utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_ONGRID, 0, false, BwReq)
				i++
				b.OnlineProcessDieDai(c, equipmentEntity, i, rate, blackStrat)
			}
		}
	}
	resCnty := b.CntyControl(c, equipmentEntity)
	if resCnty {
		log.Infof("调用储能调压控制指令成功")
		cntyReq.Success = true
		cntyReq.ResultI = i
		cntyReqData, _ := json.Marshal(cntyReq)
		blackStrat.SmallStepTwo = string(cntyReqData)
		_ = utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_ONGRID, 0, false, cntyReq)
	} else {
		cntyReq.Success = false
		cntyReqData, _ := json.Marshal(cntyReq)
		blackStrat.SmallStepTwo = string(cntyReqData)
		_ = utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_ONGRID, 0, false, cntyReq)
		log.Infof("调用储能调压控制指令失败")
		return
	}
	//延迟5s
	time.Sleep(7 * time.Second)
	yanchiReq := &black_strat.OnGridMQReq{
		Code:          UBLACKSTART_ONGRID,
		MicrogridMrid: *equipmentEntity.PowerAreaMrid,
		EquipmentMrid: switchMrid,
		EquipmentName: equipmentEntity.Name,
		MainStep:      BlackStartOnGrid,
		Step:          BlackStartDelay,
		NextStep:      BlackStartJudge,
		Success:       true,
		TimeOut:       Timeout(),
		TimeStr:       time.Now().Format("2006-01-02 15:04:05"),
		TimeUnix:      time.Now().UnixMilli(),
	}
	yanchiReqData, _ := json.Marshal(yanchiReq)
	blackStrat.SmallStepThree = string(yanchiReqData)
	_ = utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_ONGRID, 0, false, yanchiReq)
	//判断并网是否成功
	var swKeys = []string{common_config.T_DT_YX + switchMrid + ":" + SwitchPos}
	swValue, _ := utils.HPipGetData2Map(c, b.redisCli.Client, swKeys)
	swV, _ := utils.ParseYxIntValue(swValue, common_config.T_DT_YX+switchMrid+":"+SwitchPos)
	BwReq := black_strat.OnGridMQReq{
		Code:          UBLACKSTART_ONGRID,
		MicrogridMrid: *equipmentEntity.PowerAreaMrid,
		EquipmentMrid: switchMrid,
		EquipmentName: equipmentEntity.Name,
		ResultI:       i,
		MainStep:      BlackStartOnGrid,
		Step:          BlackStartJudge,
		TimeOut:       Timeout(),
		TimeStr:       time.Now().Format("2006-01-02 15:04:05"),
		TimeUnix:      time.Now().UnixMilli(),
	}
	//临时设置swV为1，表示并网成功
	//swV = 1
	if swV == 1 {
		log.Infof("并网成功")
		BwReq.Success = true
		BwReq.NextStep = BlackStartRecover
		BwReqData, _ := json.Marshal(BwReq)
		blackStrat.SmallStepFour = string(BwReqData)
		_ = utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_ONGRID, 0, false, BwReq)
		//开始恢复大负荷与电源
		log.Infof("开始恢复大负荷与电源")
		restoreReq := &black_strat.OffGridMQReq{
			Code:          UBLACKSTART_ONGRID,
			MicrogridMrid: *equipmentEntity.PowerAreaMrid,
			EquipmentMrid: switchMrid,
			EquipmentName: equipmentEntity.Name,
			MainStep:      BlackStartOnGrid,
			Step:          BlackStartRecover,
			Success:       false,
			TimeOut:       Timeout(),
			TimeStr:       time.Now().Format("2006-01-02 15:04:05"),
			TimeUnix:      time.Now().UnixMilli(),
		}
		restoreInfo, resRestore := b.RestorePowerAndPv(c, *equipmentEntity.PowerAreaMrid, BlackStartOnGrid)
		time.Sleep(5 * time.Second)
		if resRestore {
			log.Infof("恢复大负荷与电源成功")
			restoreReq.Success = true
			restoreReqData, _ := json.Marshal(restoreReq)
			restoreInfoData, _ := json.MarshalIndent(restoreInfo, "", "  ")
			blackStrat.SmallStepFive = string(restoreReqData)
			blackStrat.RestoreInfo = string(restoreInfoData)
			_ = utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_ONGRID, 0, false, restoreReq)
		} else {
			log.Infof("恢复大负荷与电源失败")
			restoreReq.Success = false
			restoreReqData, _ := json.Marshal(restoreReq)
			restoreInfoData, _ := json.MarshalIndent(restoreInfo, "", "  ")
			blackStrat.SmallStepFive = string(restoreReqData)
			blackStrat.RestoreInfo = string(restoreInfoData)
			_ = utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_ONGRID, 0, false, restoreReq)
			return
		}
		log.Infof("离网流程判断结束")
		return
	} else {
		log.Infof("并网失败, 继续流程")
		BwReq.Success = false
		if i > 3 {
			BwReq.NextStep = BlackStartReport
			BwReqData, _ := json.Marshal(BwReq)
			blackStrat.SmallStepFour = string(BwReqData)
			_ = utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_ONGRID, 0, false, BwReq)
			log.Infof("并网失败, 重试达到最大次数3, 发送并网失败请求")
			//todo 给主站发送并网失败请求
			SbbwReq := &black_strat.OnGridMQReq{
				Code:          UBLACKSTART_ONGRID,
				MicrogridMrid: *equipmentEntity.PowerAreaMrid,
				EquipmentMrid: switchMrid,
				EquipmentName: equipmentEntity.Name,
				MainStep:      BlackStartOnGrid,
				Step:          BlackStartReport,
				Success:       false,
				TimeOut:       Timeout(),
				TimeStr:       time.Now().Format("2006-01-02 15:04:05"),
				TimeUnix:      time.Now().UnixMilli(),
			}
			SbbwReqData, _ := json.Marshal(SbbwReq)
			blackStrat.SmallStepSix = string(SbbwReqData)
			//todo类待定义
			//_ = b.natsCli.PublishData(c,UBLACKSTART_ONGRID, SbbwReq)
			_ = utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_ONGRID, 0, false, SbbwReq)
			return
		} else {
			//计算压差是否在允许范围
			var setkeys []string
			//系统侧电压Ux
			//10kV系统侧电压：Ux
			//10kV微网侧电压：Um(可能是低电压V)
			//变压器变比：10/0.4=25
			//400V储能母线电压：Ug
			//则折算到400V储能母线电压的压差dU=（Ux-Um）/25
			//发给储能电站的电压调整目标值为Ug’=Ug+dU
			ux := common_config.T_DT_YC + equipmentEntity.Mrid + ":" + Ux
			um := common_config.T_DT_YC + equipmentEntity.Mrid + ":" + Um
			setkeys = append(setkeys, ux)
			setkeys = append(setkeys, um)
			valueMap, _ := utils.HPipGetData2Map(c, b.redisCli.Client, setkeys)
			uxValue, _ := utils.ParseYcFloatValue(valueMap, ux)
			umValue, _ := utils.ParseYcFloatValue(valueMap, um)
			dU := (uxValue - umValue/1000) / 25
			rate := dU / uxValue
			//if i == 3 {
			//	rate = 0.04
			//}
			if rate > 0.03 && rate < 0.05 {
				log.Infof("压差未超过允许范围")
				//走延时流程
				BwReq.NextStep = BlackStartDelay
			} else {
				log.Infof("压差超过允许范围")
				//走调压流程
				BwReq.NextStep = BlackStartTiaoYa
			}
			BwReq.ResultYc = dU
			BwReqData, _ := json.Marshal(BwReq)
			blackStrat.SmallStepFour = string(BwReqData)
			_ = utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_ONGRID, 0, false, BwReq)
			i++
			time.Sleep(5 * time.Second)
			b.OnlineProcessDieDai(c, equipmentEntity, i, rate, blackStrat)
		}
	}
}
func (b blackStartService) OnlineProcess(c *gin.Context, switchMrid string) {
	//并网流程发起
	if switchMrid == "" {
		return
	}
	var equipmentEntity *tbaseequipment.TBaseEquipment
	b.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).Where("mrid = ?", switchMrid).Find(&equipmentEntity)
	if equipmentEntity == nil {
		log.Infof("%s设备不存在", switchMrid)
		return
	}

	// 发送黑启动(并网)开始消息,通知自平衡服务停止调控
	b.PublishBlackStartState(*equipmentEntity.PowerAreaMrid, api.StepStart, BlackStartOnGrid)

	//推送MQ消息提示前端故障开始
	//故障发生步骤推送
	startReq := &black_strat.OnGridMQReq{
		Code:          UBLACKSTART_ONGRID,
		MicrogridMrid: *equipmentEntity.PowerAreaMrid,
		EquipmentMrid: switchMrid,
		EquipmentName: equipmentEntity.Name,
		MainStep:      FaultBegins,
		Step:          FaultBegins,
		NextStep:      BlackStartCutOff,
		Success:       true,
		TimeOut:       Timeout(),
		TimeStr:       time.Now().Format("2006-01-02 15:04:05"),
		TimeUnix:      time.Now().UnixMilli(),
	}
	//调控历史
	blackStrat := tblackstarthistory.TBlackStartHistory{
		Mrid:          utils.GenerateSnowflakeIDStr(),
		FeederMrid:    *equipmentEntity.FeederMrid,
		MicrogridMrid: *equipmentEntity.PowerAreaMrid,
		TaskType:      "ONGRID",
	}
	startReqData, _ := json.Marshal(startReq)
	blackStrat.StepOne = string(startReqData)
	_ = utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_ONGRID, 0, false, startReq)
	time.Sleep(5 * time.Second)
	//开始切除大负荷
	cutOffInfo, resCutOff := b.CutOffHeavyLoads(c, *equipmentEntity.PowerAreaMrid, BlackStartOnGrid)
	time.Sleep(5 * time.Second)
	cutOffReq := &black_strat.OnGridMQReq{
		Code:          UBLACKSTART_ONGRID,
		MicrogridMrid: *equipmentEntity.PowerAreaMrid,
		EquipmentMrid: switchMrid,
		EquipmentName: equipmentEntity.Name,
		MainStep:      BlackStartOnGrid,
		Step:          BlackStartCutOff,
		NextStep:      BlackStartTiaoYa,
		Success:       false,
		TimeOut:       Timeout(),
		TimeStr:       time.Now().Format("2006-01-02 15:04:05"),
		TimeUnix:      time.Now().UnixMilli(),
	}
	if resCutOff {
		log.Infof("切除大负荷成功")
		cutOffReq.Success = true
		cutOffReqData, _ := json.Marshal(cutOffReq)
		cutOffInfoData, _ := json.MarshalIndent(cutOffInfo, "", "  ")
		blackStrat.CutOffInfo = string(cutOffInfoData)
		blackStrat.SmallStepOne = string(cutOffReqData)
		_ = utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_ONGRID, 0, false, cutOffReq)
	} else {
		cutOffReq.Success = false
		_ = utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_ONGRID, 0, false, cutOffReq)
		cutOffReqData, _ := json.Marshal(cutOffReq)
		cutOffInfoData, _ := json.MarshalIndent(cutOffInfo, "", "  ")
		blackStrat.CutOffInfo = string(cutOffInfoData)
		blackStrat.SmallStepOne = string(cutOffReqData)
		blackStrat.RecordTime = time.Now().Format("2006-01-02 15:04:05")
		blackStrat.RecordTimeUnix = time.Now().UnixMilli()
		//保存历史记录
		b.srv.Store().GetGORMDB().WithContext(c).Model(&tblackstarthistory.TBlackStartHistory{}).Create(&blackStrat)
		log.Infof("切除大负荷失败")
		// 并网流程异常终止,通知自平衡服务恢复调控
		b.PublishBlackStartState(*equipmentEntity.PowerAreaMrid, api.StepFailure, BlackStartOnGrid)
		return
	}
	//开始调用储能调压控制
	time.Sleep(5 * time.Second)
	log.Infof("开始调用储能调压控制")
	b.OnlineProcessDieDai(c, equipmentEntity, 1, 0, &blackStrat)
	blackStrat.RecordTime = time.Now().Format("2006-01-02 15:04:05")
	blackStrat.RecordTimeUnix = time.Now().UnixMilli()
	//保存历史记录
	b.srv.Store().GetGORMDB().WithContext(c).Model(&tblackstarthistory.TBlackStartHistory{}).Create(&blackStrat)

	// 并网成功,系统回到电网运行,不需要自平衡,不发送恢复消息
	log.Infof("微网%s并网成功,系统回到电网运行", *equipmentEntity.PowerAreaMrid)
}

func (b blackStartService) CutOffHeavyLoads(c *gin.Context, microgridMrid string, s string) (*black_strat.BigPowerAndPv, bool) {
	bigPowerAndPv, _ := b.QueryBigPowerAndPv(c, microgridMrid)
	if bigPowerAndPv == nil {
		log.Infof("查询大负荷和光伏为空")
		return nil, false
	}
	log.Infof("开始切除大负荷")
	power := bigPowerAndPv.BigPower
	pv := bigPowerAndPv.Pv
	if power != nil && len(power) > 0 {
		log.Infof("切除大负荷")
		for _, bigPower := range power {
			user := bigPower.ElectricityUser
			var breakKes []string
			ykRes := true
			var totw float64
			for _, electricityUser := range user {
				breakMrid := electricityUser.BreakerMrid
				breakerTotw := common_config.T_DT_YC + breakMrid + ":" + BreakerTotw
				breakKes = append(breakKes, breakerTotw)
			}
			breakValue, _ := utils.HPipGetData2Map(c, b.redisCli.Client, breakKes)
			var sendPwYkBreak model.CtrlReqInfo
			var ctrlDatas []model.CtrlReqData
			var ykMrids string
			for _, electricityUser := range user {
				log.Infof("切除大负荷用户: %s", electricityUser.ElectricityUserName)
				if electricityUser.BreakerMrid == "" {
					log.Infof("切除大负荷用户: %s 断路器MRID为空", electricityUser.ElectricityUserName)
					continue
				}
				breakerTotw := common_config.T_DT_YC + electricityUser.BreakerMrid + ":" + BreakerTotw
				ycTotW, _ := utils.ParseYcFloatValue(breakValue, breakerTotw)
				totw += ycTotW
				//组装遥控点用逗号分开
				if ykMrids == "" {
					ykMrids = electricityUser.BreakerMrid + ":" + BreakerOffCmd
				} else {
					ykMrids = ykMrids + "," + electricityUser.BreakerMrid + ":" + BreakerOffCmd
				}
				ctrlData := model.CtrlReqData{
					MRID:  electricityUser.BreakerMrid + ":" + BreakerOffCmd,
					Value: 1,
					Type:  3,
				}
				ctrlDatas = append(ctrlDatas, ctrlData)
			}
			sendPwYkBreak.Data = ctrlDatas
			sendPwYkBreak.Code = YkCode
			sendPwYkBreak.Operator = Operator
			sendPwYkBreak.UUID = utils.GenerateSnowflakeIDStr()
			sendPwYkBreak.Time = time.Now().UnixMilli()
			//发送遥控请求
			//err := b.controllerService.SendPwYkCmd(c, sendPwYkBreak)
			//if err != nil {
			//	log.Errorf("发送遥控请求失败: %v", err)
			//	return bigPowerAndPv, false
			//}
			////等待2s查询控制结果
			//time.Sleep(2 * time.Second)
			////检查遥控结果
			//result, err := b.controllerService.GetYkCmdResult(sendPwYkBreak.UUID, ykMrids)
			//if err != nil || result == nil || len(result) == 0 {
			//	log.Infof("检查遥控结果失败: %v", err)
			//	ykRes = false
			//}
			//for _, res := range result {
			//	if res.Result != 1 {
			//		ykRes = false
			//		break
			//	}
			//}
			//通知前端切断负荷成功
			cutOffReq := &black_strat.OffGridMQReq{
				Code:          UBLACKSTART_Removal,
				MainStep:      s + "_" + BlackStartCutOffHeavyLoads,
				MicrogridMrid: bigPowerAndPv.MicrogridMrid,
				RadioAreaMrid: bigPower.RadioAreaMrid,
				RadioAreaName: bigPower.RadioAreaName,
				Success:       ykRes,
				TimeOut:       Timeout(),
				TotalPower:    totw,
				TimeStr:       time.Now().Format("2006-01-02 15:04:05"),
				TimeUnix:      time.Now().UnixMilli(),
			}
			bigPower.TotalPower = totw
			bigPower.Success = ykRes
			if ykRes {
				bigPower.Status = "success"
			} else {
				bigPower.Status = "fail"
			}
			bigPower.OperateTime = cutOffReq.TimeStr
			_ = utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_Removal, 0, false, cutOffReq)
			if !ykRes {
				log.Infof("切除大负荷失败")
				return bigPowerAndPv, false
			}
		}
	}
	if pv != nil && len(pv) > 0 {
		log.Infof("切除分布式电源")
		for _, pvTemp := range pv {
			user := pvTemp.ElectricityUser
			var totw float64
			var ykRes = true
			var sendPwYkPv model.CtrlReqInfo
			var ctrlDatas []model.CtrlReqData
			var pvShutdownMrids string
			for _, electricityUser := range user {
				log.Infof("切除分布式电源: %s", electricityUser.ElectricityUserName)
				var equipmentPvs []*tbaseequipment.TBaseEquipment
				var equipmentBioenergy []*tbaseequipment.TBaseEquipment
				b.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).Where("electricity_user_mrid = ?", electricityUser.ElectricityUserMrid).Where("equipment_type in ?", 10012).Find(&equipmentPvs)
				b.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).Where("electricity_user_mrid = ?", electricityUser.ElectricityUserMrid).Where("equipment_type in ?", 10013).Find(&equipmentBioenergy)
				var totwKeys []string
				if len(equipmentPvs) > 0 {
					for _, equipmentPv := range equipmentPvs {
						pvTotw := common_config.T_DT_YC + equipmentPv.Mrid + ":" + PvTotw
						totwKeys = append(totwKeys, pvTotw)
					}
					pvValue, _ := utils.HPipGetData2Map(c, b.redisCli.Client, totwKeys)
					for _, equipmentPv := range equipmentPvs {
						pvTotw := common_config.T_DT_YC + equipmentPv.Mrid + ":" + PvTotw
						ycTotW, _ := utils.ParseYcFloatValue(pvValue, pvTotw)
						totw += ycTotW
						if pvShutdownMrids == "" {
							pvShutdownMrids = equipmentPv.Mrid + ":" + PvShutdownCmd
						} else {
							pvShutdownMrids = pvShutdownMrids + "," + equipmentPv.Mrid + ":" + PvShutdownCmd
						}
						ctrlData := model.CtrlReqData{
							MRID:  equipmentPv.Mrid + ":" + PvShutdownCmd,
							Value: 1,
							Type:  3,
						}
						ctrlDatas = append(ctrlDatas, ctrlData)
					}
				}
				if len(equipmentBioenergy) > 0 {
					for _, equipmentBio := range equipmentBioenergy {
						bioTotw := common_config.T_DT_YC + equipmentBio.Mrid + ":" + BioTotw
						totwKeys = append(totwKeys, bioTotw)
					}
					bioValue, _ := utils.HPipGetData2Map(c, b.redisCli.Client, totwKeys)
					for _, equipmentBio := range equipmentBioenergy {
						bioTotw := common_config.T_DT_YC + equipmentBio.Mrid + ":" + BioTotw
						ycTotW, _ := utils.ParseYcFloatValue(bioValue, bioTotw)
						totw += ycTotW
						if pvShutdownMrids == "" {
							pvShutdownMrids = equipmentBio.Mrid + ":" + BioShutdownCmd
						} else {
							pvShutdownMrids = pvShutdownMrids + "," + equipmentBio.Mrid + ":" + BioShutdownCmd
						}
						ctrlData := model.CtrlReqData{
							MRID:  equipmentBio.Mrid + ":" + BioShutdownCmd,
							Value: 1,
							Type:  3,
						}
						ctrlDatas = append(ctrlDatas, ctrlData)
					}
				}
			}
			sendPwYkPv.Data = ctrlDatas
			sendPwYkPv.Code = YkCode
			sendPwYkPv.Operator = Operator
			sendPwYkPv.UUID = utils.GenerateSnowflakeIDStr()
			sendPwYkPv.Time = time.Now().UnixMilli()
			//发送遥控请求
			//err := b.controllerService.SendPwYkCmd(c, sendPwYkPv)
			//if err != nil {
			//	log.Errorf("发送遥控请求失败: %v", err)
			//	return bigPowerAndPv, false
			//}
			////等待2s查询控制结果
			//time.Sleep(2 * time.Second)
			////检查遥控结果
			//result, err := b.controllerService.GetYkCmdResult(sendPwYkPv.UUID, pvShutdownMrids)
			//if err != nil || result == nil || len(result) == 0 {
			//	log.Infof("检查遥控结果失败: %v", err)
			//	ykRes = false
			//}
			//for _, res := range result {
			//	if res.Result != 1 {
			//		ykRes = false
			//		break
			//	}
			//}
			cutOffReq := &black_strat.OffGridMQReq{
				Code:          UBLACKSTART_Removal,
				MainStep:      s + "_" + BlackStartCutOffDistributedPower,
				MicrogridMrid: bigPowerAndPv.MicrogridMrid,
				RadioAreaMrid: pvTemp.RadioAreaMrid,
				RadioAreaName: pvTemp.RadioAreaName,
				Success:       ykRes,
				TimeOut:       Timeout(),
				TotalPower:    totw,
				TimeStr:       time.Now().Format("2006-01-02 15:04:05"),
				TimeUnix:      time.Now().UnixMilli(),
			}
			pvTemp.TotalPower = totw
			pvTemp.Success = ykRes
			if ykRes {
				pvTemp.Status = "success"
			} else {
				pvTemp.Status = "fail"
			}
			pvTemp.OperateTime = cutOffReq.TimeStr
			_ = utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_Removal, 0, false, cutOffReq)
			if !ykRes {
				log.Infof("切除分布式电源失败")
				return bigPowerAndPv, false
			}
		}
	}
	return bigPowerAndPv, true
}
func (b blackStartService) RestorePowerAndPv(c *gin.Context, feederMrid string, s string) (*black_strat.BigPowerAndPv, bool) {
	bigPowerAndPv, _ := b.QueryBigPowerAndPv(c, feederMrid)
	if bigPowerAndPv == nil {
		log.Infof("查询大负荷和光伏为空")
		return nil, false
	}
	log.Infof("开始恢复大负荷")
	power := bigPowerAndPv.BigPower
	pv := bigPowerAndPv.Pv
	if power != nil && len(power) > 0 {
		log.Infof("恢复大负荷")
		for _, bigPower := range power {
			user := bigPower.ElectricityUser
			var breakKes []string
			var ykRes = true
			var totw float64
			for _, electricityUser := range user {
				breakMrid := electricityUser.BreakerMrid
				breakerTotw := common_config.T_DT_YC + breakMrid + ":" + BreakerTotw
				breakKes = append(breakKes, breakerTotw)

			}
			breakValue, _ := utils.HPipGetData2Map(c, b.redisCli.Client, breakKes)
			var sendPwYkBreak model.CtrlReqInfo
			var ctrlDatas []model.CtrlReqData
			var ykMrids string
			for _, electricityUser := range user {
				log.Infof("恢复大负荷用户: %s", electricityUser.ElectricityUserName)
				breakerTotw := common_config.T_DT_YC + electricityUser.BreakerMrid + ":" + BreakerTotw
				ycTotW, _ := utils.ParseYcFloatValue(breakValue, breakerTotw)
				totw += ycTotW
				//TODO 遥控
				//组装遥控点用逗号分开
				if ykMrids == "" {
					ykMrids = electricityUser.BreakerMrid + ":" + BreakerOnCmd
				} else {
					ykMrids = ykMrids + "," + electricityUser.BreakerMrid + ":" + BreakerOnCmd
				}
				ctrlData := model.CtrlReqData{
					MRID:  electricityUser.BreakerMrid + ":" + BreakerOnCmd,
					Value: 1,
					Type:  3,
				}
				ctrlDatas = append(ctrlDatas, ctrlData)
			}
			sendPwYkBreak.Data = ctrlDatas
			sendPwYkBreak.Code = YkCode
			sendPwYkBreak.Operator = Operator
			sendPwYkBreak.UUID = utils.GenerateSnowflakeIDStr()
			sendPwYkBreak.Time = time.Now().UnixMilli()
			//发送遥控请求
			//err := b.controllerService.SendPwYkCmd(c, sendPwYkBreak)
			//if err != nil {
			//	log.Errorf("发送遥控请求失败: %v", err)
			//	return bigPowerAndPv, false
			//}
			////等待2s查询控制结果
			//time.Sleep(2 * time.Second)
			////检查遥控结果
			//result, err := b.controllerService.GetYkCmdResult(sendPwYkBreak.UUID, ykMrids)
			//if err != nil || result == nil || len(result) == 0 {
			//	log.Infof("检查遥控结果失败: %v", err)
			//	ykRes = false
			//}
			//for _, res := range result {
			//	if res.Result != 1 {
			//		ykRes = false
			//		break
			//	}
			//}
			//通知前端切断负荷结果
			cutOffReq := &black_strat.OffGridMQReq{
				Code:          UBLACKSTART_Recover,
				MainStep:      s + "_" + BlackStartRestoreHeavyLoads,
				MicrogridMrid: bigPowerAndPv.MicrogridMrid,
				RadioAreaMrid: bigPower.RadioAreaMrid,
				RadioAreaName: bigPower.RadioAreaName,
				Success:       ykRes,
				TotalPower:    totw,
				TimeOut:       Timeout(),
				TimeStr:       time.Now().Format("2006-01-02 15:04:05"),
				TimeUnix:      time.Now().UnixMilli(),
			}
			bigPower.TotalPower = totw
			bigPower.Success = ykRes
			if ykRes {
				bigPower.Status = "success"
			} else {
				bigPower.Status = "fail"
			}
			bigPower.OperateTime = cutOffReq.TimeStr
			_ = utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_Recover, 0, false, cutOffReq)
			if !ykRes {
				log.Infof("恢复大负荷失败")
				return bigPowerAndPv, false
			}
		}
	}
	if pv != nil && len(pv) > 0 {
		log.Infof("恢复光伏")
		for _, pvTemp := range pv {
			user := pvTemp.ElectricityUser
			var totw float64
			var ykRes = true
			var sendPwYkPv model.CtrlReqInfo
			var ctrlDatas []model.CtrlReqData
			var pvShutdownMrids string
			for _, electricityUser := range user {
				log.Infof("恢复光伏用户: %s", electricityUser.ElectricityUserName)
				var equipmentPvs []*tbaseequipment.TBaseEquipment
				var equipmentBioenergy []*tbaseequipment.TBaseEquipment
				b.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).Where("electricity_user_mrid = ?", electricityUser.ElectricityUserMrid).Where("equipment_type in ?", 10012).Find(&equipmentPvs)
				b.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).Where("electricity_user_mrid = ?", electricityUser.ElectricityUserMrid).Where("equipment_type in ?", 10013).Find(&equipmentBioenergy)
				var totwKeys []string
				if len(equipmentPvs) > 0 {
					for _, equipmentPv := range equipmentPvs {
						pvTotw := common_config.T_DT_YC + equipmentPv.Mrid + ":" + PvTotw
						totwKeys = append(totwKeys, pvTotw)
					}
					pvValue, _ := utils.HPipGetData2Map(c, b.redisCli.Client, totwKeys)
					for _, equipmentPv := range equipmentPvs {
						pvTotw := common_config.T_DT_YC + equipmentPv.Mrid + ":" + PvTotw
						ycTotW, _ := utils.ParseYcFloatValue(pvValue, pvTotw)
						totw += ycTotW
						//TODO 遥控
						if pvShutdownMrids == "" {
							pvShutdownMrids = equipmentPv.Mrid + ":" + PvShutdownCmd
						} else {
							pvShutdownMrids = pvShutdownMrids + "," + equipmentPv.Mrid + ":" + PvShutdownCmd
						}
						ctrlData := model.CtrlReqData{
							MRID:  equipmentPv.Mrid + ":" + PvShutdownCmd,
							Value: 1,
							Type:  3,
						}
						ctrlDatas = append(ctrlDatas, ctrlData)
					}
				}
				if len(equipmentBioenergy) > 0 {
					for _, equipmentBio := range equipmentBioenergy {
						bioTotw := common_config.T_DT_YC + equipmentBio.Mrid + ":" + BioTotw
						totwKeys = append(totwKeys, bioTotw)
					}
					bioValue, _ := utils.HPipGetData2Map(c, b.redisCli.Client, totwKeys)
					for _, equipmentBio := range equipmentBioenergy {
						bioTotw := common_config.T_DT_YC + equipmentBio.Mrid + ":" + BioTotw
						ycTotW, _ := utils.ParseYcFloatValue(bioValue, bioTotw)
						totw += ycTotW
						//TODO 遥控
						if pvShutdownMrids == "" {
							pvShutdownMrids = equipmentBio.Mrid + ":" + BioShutdownCmd
						} else {
							pvShutdownMrids = pvShutdownMrids + "," + equipmentBio.Mrid + ":" + BioShutdownCmd
						}
						ctrlData := model.CtrlReqData{
							MRID:  equipmentBio.Mrid + ":" + BioShutdownCmd,
							Value: 1,
							Type:  3,
						}
						ctrlDatas = append(ctrlDatas, ctrlData)
					}
				}
			}
			sendPwYkPv.Data = ctrlDatas
			sendPwYkPv.Code = YkCode
			sendPwYkPv.Operator = Operator
			sendPwYkPv.UUID = utils.GenerateSnowflakeIDStr()
			sendPwYkPv.Time = time.Now().UnixMilli()
			//发送遥控请求
			//err := b.controllerService.SendPwYkCmd(c, sendPwYkPv)
			//if err != nil {
			//	log.Errorf("发送遥控请求失败: %v", err)
			//	return bigPowerAndPv, false
			//}
			////等待2s查询控制结果
			//time.Sleep(2 * time.Second)
			////检查遥控结果
			//result, err := b.controllerService.GetYkCmdResult(sendPwYkPv.UUID, pvShutdownMrids)
			//if err != nil || result == nil || len(result) == 0 {
			//	log.Infof("检查遥控结果失败: %v", err)
			//	ykRes = false
			//}
			//for _, res := range result {
			//	if res.Result != 1 {
			//		ykRes = false
			//		break
			//	}
			//}
			//通知前端切断光伏成功
			cutOffReq := &black_strat.OffGridMQReq{
				Code:          UBLACKSTART_Recover,
				MainStep:      s + "_" + BlackStartRestoreDistributedPower,
				MicrogridMrid: bigPowerAndPv.MicrogridMrid,
				RadioAreaMrid: pvTemp.RadioAreaMrid,
				RadioAreaName: pvTemp.RadioAreaName,
				Success:       ykRes,
				TotalPower:    totw,
				TimeOut:       Timeout(),
				TimeStr:       time.Now().Format("2006-01-02 15:04:05"),
				TimeUnix:      time.Now().UnixMilli(),
			}
			pvTemp.TotalPower = totw
			pvTemp.Success = ykRes
			if ykRes {
				pvTemp.Status = "success"
			} else {
				pvTemp.Status = "fail"
			}
			pvTemp.OperateTime = cutOffReq.TimeStr
			_ = utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_Recover, 0, false, cutOffReq)
			if !ykRes {
				log.Infof("恢复光伏失败")
				return bigPowerAndPv, false
			}
		}
	}
	return bigPowerAndPv, true
}
func (b blackStartService) CngwControl(c *gin.Context, microgridMrid string, i int, cngwReq []*black_strat.CngwReq) (bool, []*black_strat.CngwReq) {
	//查询馈线下所有储能10014设备类型
	//最多重试三次
	if i > 3 {
		return false, cngwReq
	}
	var storageEquipments []*tbaseequipment.TBaseEquipment
	b.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).Where("power_area_mrid = ?", microgridMrid).Where("equipment_type = ?", 10014).Find(&storageEquipments)
	if storageEquipments == nil || len(storageEquipments) == 0 {
		log.Infof("查询馈线下所有储能设备类型为空")
		return false, cngwReq
	}
	var sendPwYkStorage model.CtrlReqInfo
	var ctrlDatas []model.CtrlReqData
	var storageMrids string
	for _, storageEquipment := range storageEquipments {
		log.Infof("开始调用储能构网控制指令，设备: %s", storageEquipment.Name)
		//TODO 调用储能构网控制指令
		if storageMrids == "" {
			storageMrids = storageEquipment.Mrid + ":" + StorageConstructCmd
		} else {
			storageMrids = storageMrids + "," + storageEquipment.Mrid + ":" + StorageConstructCmd
		}
		ctrlData := model.CtrlReqData{
			MRID:  storageEquipment.Mrid + ":" + StorageConstructCmd,
			Value: 1,
			Type:  3,
		}
		ctrlDatas = append(ctrlDatas, ctrlData)
	}
	sendPwYkStorage.Data = ctrlDatas
	sendPwYkStorage.Code = YkCode
	sendPwYkStorage.Operator = Operator
	sendPwYkStorage.UUID = utils.GenerateSnowflakeIDStr()
	sendPwYkStorage.Time = time.Now().UnixMilli()
	//发送遥控请求
	err := b.controllerService.SendPwYkCmd(c, sendPwYkStorage)
	if err != nil {
		log.Errorf("发送遥控请求失败: %v", err)
		return false, cngwReq
	}
	//等待2s查询控制结果
	time.Sleep(2 * time.Second)
	//检查遥控结果
	result, err := b.controllerService.GetYkCmdResult(sendPwYkStorage.UUID, storageMrids)
	//通知前端切断光伏成功
	var ykRes = true
	gwReq := &black_strat.CngwReq{
		Code:          UBLACKSTART_Construct,
		MicrogridMrid: microgridMrid,
		Step:          BlackStartConstructDetail,
		ResultI:       i,
		TimeStr:       time.Now().Format("2006-01-02 15:04:05"),
		TimeUnix:      time.Now().UnixMilli(),
	}
	if err != nil || result == nil || len(result) == 0 {
		log.Infof("检查遥控结果失败: %v", err)
		ykRes = false
	}
	for _, res := range result {
		if res.Result != 1 {
			log.Infof("检查遥控结果失败: %v", res)
			ykRes = false
			break
		}
	}
	gwReq.Success = ykRes
	cngwReq = append(cngwReq, gwReq)
	_ = utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_Construct, 0, false, gwReq)
	//如果失败重试
	if !ykRes {
		i++
		return b.CngwControl(c, microgridMrid, i, cngwReq)
	}
	return ykRes, cngwReq
}
func (b blackStartService) CntyControl(c *gin.Context, equipmentEntity *tbaseequipment.TBaseEquipment) bool {
	//查询馈线下所有储能10014设备类型
	var storageEquipments []*tbaseequipment.TBaseEquipment
	b.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).Where("power_area_mrid = ?", equipmentEntity.PowerAreaMrid).Where("equipment_type = ?", 10014).Find(&storageEquipments)
	if storageEquipments == nil || len(storageEquipments) == 0 {
		log.Infof("查询馈线下所有储能设备类型为空")
		return false
	}
	var setkeys []string
	//系统侧电压Ux
	//10kV系统侧电压：Ux
	//10kV微网侧电压：Um
	//变压器变比：10/0.4=25
	//400V储能母线电压：Ug
	//则折算到400V储能母线电压的压差dU=（Ux-Um）/25
	//发给储能电站的电压调整目标值为Ug’=Ug+dU
	ux := common_config.T_DT_YC + equipmentEntity.Mrid + ":" + Ux
	um := common_config.T_DT_YC + equipmentEntity.Mrid + ":" + Um
	setkeys = append(setkeys, ux)
	setkeys = append(setkeys, um)
	for _, storageEquipment := range storageEquipments {
		ug := common_config.T_DT_YC + storageEquipment.Mrid + ":" + Ug
		setkeys = append(setkeys, ug)
	}
	value, _ := utils.HPipGetData2Map(c, b.redisCli.Client, setkeys)
	uxValue, _ := utils.ParseYcFloatValue(value, ux)
	umValue, _ := utils.ParseYcFloatValue(value, um)
	for _, storageEquipment := range storageEquipments {
		ug := common_config.T_DT_YC + storageEquipment.Mrid + ":" + Ug
		ugValue, _ := utils.ParseYcFloatValue(value, ug)
		du := (uxValue - umValue/1000) / 25
		//kv转换为v
		ugRes := ugValue + du*1000
		//todo下发调压指令
		log.Infof("下发调压指令，设备: %s, 电压: %v", storageEquipment.Name, ugRes)
		var tyInfo model.PWParamReqInfo
		reqInfo := model.ReqInfo{
			Operator: Operator,
			UUID:     utils.GenerateSnowflakeIDStr(),
			Time:     time.Now().UnixMilli(),
		}
		tyData := model.PWParamReqData{
			Type: 1,
		}
		tyData.DeviceId = storageEquipment.Mrid
		tyParas := make(map[string]string)
		tyParas[StorageTiaoYaCmd] = fmt.Sprintf("%.2f", ugRes)
		tyData.Paras = tyParas
		tyInfo.ReqInfo = reqInfo
		tyInfo.Data = tyData
		//发送遥控请求
		_, err := b.controllerService.SendPWParamCmd(tyInfo)
		if err != nil {
			log.Errorf("发送遥控请求失败: %v", err)
			return false
		}
	}
	return true
}
func (b blackStartService) QueryBigPowerAndPv(c *gin.Context, mrid string) (*black_strat.BigPowerAndPv, error) {
	//查询馈线下所有充电桩光伏沼气塑壳设备
	var equipmentList []*tbaseequipment.TBaseEquipment
	//查询馈线下所有塑壳设备10007断路器 10012 光伏 10017 充电枪 10013 沼气
	b.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).Where("power_area_mrid = ?", mrid).Where("equipment_type = ?", 10007).Find(&equipmentList)
	if equipmentList == nil || len(equipmentList) == 0 {
		return nil, errors.WithCode(code.ErrBusinessCode, "查询微网下所有塑壳设备为空！")
	}
	electricityUserEquipmentMap := make(map[string][]*tbaseequipment.TBaseEquipment)
	for _, equipmentT := range equipmentList {
		if equipmentT.ElectricityUserMrid != nil && *equipmentT.ElectricityUserMrid != "" {
			electricityUserEquipmentMap[*equipmentT.ElectricityUserMrid] = append(electricityUserEquipmentMap[*equipmentT.ElectricityUserMrid], equipmentT)
		}
	}
	var powerArea *tbasepowerarea.TBasePowerArea
	b.srv.Store().GetGORMDB().WithContext(c).Model(&tbasepowerarea.TBasePowerArea{}).Where("mrid = ?", mrid).Find(&powerArea)
	if powerArea == nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "该馈线下未配置微网！")
	}
	temp := powerArea.RadioAreaMrid
	var areas []string
	if temp != "" {
		areas = strings.Split(temp, ",")
	}
	var radioArea []*tbaseradioarea.TBaseRadioArea
	b.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseradioarea.TBaseRadioArea{}).Where("mrid in (?)", areas).Find(&radioArea)
	if radioArea == nil || len(radioArea) == 0 {
		return nil, errors.WithCode(code.ErrBusinessCode, "该馈线下未配置台区！")
	}
	bigPowerAndPv := &black_strat.BigPowerAndPv{}
	bigPowerAndPv.FeederMrid = powerArea.FeederMrid
	bigPowerAndPv.MicrogridMrid = mrid
	bigPowerList := make([]*black_strat.BigPowerVO, 0)
	pvList := make([]*black_strat.PvVO, 0)
	for _, value := range radioArea {
		//查询所有大负荷用户（用户级别为7）
		var bigPowerUser []*tbaseelectricityuser.TBaseElectricityUser
		b.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseelectricityuser.TBaseElectricityUser{}).Where("radio_area_mrid = ?", value.Mrid).Where("grade = ?", 7).Find(&bigPowerUser)
		if bigPowerUser != nil && len(bigPowerUser) > 0 {
			bigPower := &black_strat.BigPowerVO{
				RadioAreaMrid: value.Mrid,
				RadioAreaName: value.Name,
				Status:        "pending",
			}
			var bigElectricityUserList []*black_strat.BigElectricityUserVO
			for _, user := range bigPowerUser {
				var bigElectricityUser *black_strat.BigElectricityUserVO
				bigElectricityUser = &black_strat.BigElectricityUserVO{
					ElectricityUserMrid: user.Mrid,
					ElectricityUserName: user.Name,
				}
				euipmentBreaks := electricityUserEquipmentMap[user.Mrid]
				if euipmentBreaks != nil && len(euipmentBreaks) > 0 {
					bigElectricityUser.BreakerMrid = euipmentBreaks[0].Mrid
					bigElectricityUser.BreakerName = euipmentBreaks[0].Name
				}
				bigElectricityUserList = append(bigElectricityUserList, bigElectricityUser)
			}
			bigPower.ElectricityUser = bigElectricityUserList
			bigPowerList = append(bigPowerList, bigPower)
		}
		var pvZqUser []*tbaseelectricityuser.TBaseElectricityUser
		b.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseelectricityuser.TBaseElectricityUser{}).Where("radio_area_mrid = ?", value.Mrid).Where("type in (?)", []int64{2, 5, 6}).Find(&pvZqUser)
		if pvZqUser != nil && len(pvZqUser) > 0 {
			pv := &black_strat.PvVO{
				RadioAreaMrid: value.Mrid,
				RadioAreaName: value.Name,
				Status:        "pending",
			}
			var bigElectricityUserList []*black_strat.BigElectricityUserVO
			for _, user := range pvZqUser {
				var bigElectricityUser *black_strat.BigElectricityUserVO
				bigElectricityUser = &black_strat.BigElectricityUserVO{
					ElectricityUserMrid: user.Mrid,
					ElectricityUserName: user.Name,
				}
				bigElectricityUserList = append(bigElectricityUserList, bigElectricityUser)
			}
			pv.ElectricityUser = bigElectricityUserList
			pvList = append(pvList, pv)
		}
	}
	bigPowerAndPv.BigPower = bigPowerList
	bigPowerAndPv.Pv = pvList
	return bigPowerAndPv, nil
}

// PublishBlackStartState 发布黑启动状态消息到MQTT,通知自平衡服务
func (b blackStartService) PublishBlackStartState(microgridMrid, action, step string) {
	stateMsg := api.BlackStartStateMessage{
		Code:          "BLACK_START_STATE",
		MicrogridMrid: microgridMrid,
		Action:        action,
		Step:          step,
		Timestamp:     time.Now().UnixMilli(),
		Source:        api.MessageSourceBlackStart,
	}

	// 使用MQTT发布消息
	topic := common.AUTO_BALANCE_BLACK_START_STATE
	success := utils.MqttPublishJSON(b.mqttCli, topic, 1, false, stateMsg)
	if !success {
		log.Errorf("[黑启动-自平衡协同] 发布黑启动状态消息失败 - 微网:%s, 动作:%s",
			microgridMrid, action)
		return
	}

	log.Infof("[黑启动-自平衡协同] 已发布状态消息 - 微网:%s, 动作:%s, 步骤:%s",
		microgridMrid, action, step)
}
