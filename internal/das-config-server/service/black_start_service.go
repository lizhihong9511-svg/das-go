package service

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/black_strat"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseelectricityuser"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasepowerarea"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseradioarea"
	"git.utapp.cn/das-go/internal/das-config-server/service/common_config"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store/mqttclient"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"strings"
	"time"
)

type blackStartService struct {
	srv      srv_interface.Service
	xmlUtil  common.XmlModelUtil
	redisCli *redis.Redis
	mqttCli  *mqttclient.Client
}

func newBlackStartService(srv srv_interface.Service) srv_interface.BlackStartService {
	redisCli, _ := datasource.GetRedisManager().GetClient("DB0")
	return &blackStartService{
		srv:      srv,
		xmlUtil:  common.XmlModelUtil{},
		redisCli: redisCli,
		mqttCli:  mqttclient.Cli,
	}
}

const (
	//开关位置，用于判断设备是否闭合
	SwitchPos = "SwitchPos"
	// 开关电压
	SwitchVoltage = "Ua/Uab1"

	BreakerTotw = "TotW" // 塑壳总功率

	PvTotw  = "TotW" // 光伏总功率
	BioTotw = "TotW" // 光伏总功率

	UBLACKSTART_OFFGRID = "UBLACKSTART_OFFGRID" //离网给前端发主题
	UBLACKSTART_Removal = "UBLACKSTART_Removal" //切除给前端发主题
	UBLACKSTART_Recover = "UBLACKSTART_Recover" //恢复给前端发主题

	//主步骤枚举
	FaultBegins = "FaultBegins"
	//黑启动离网
	BlackStartOffGrid = "BlackStartOffGrid"
	//切除大负荷
	BlackStartCutOffHeavyLoads = "BlackStartCutOffHeavyLoads"
	//切除分布式电源
	BlackStartCutOffDistributedPower = "BlackStartCutOffDistributedPower"
	//恢复大负荷
	BlackStartRestoreHeavyLoads = "BlackStartRestoreHeavyLoads"
	//恢复分布式电源
	BlackStartRestoreDistributedPower = "BlackStartRestoreDistributedPower"
)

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
		if equipmentEntity == nil {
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
		//推送MQ消息提示前端故障开始
		//故障发生步骤推送
		startReq := &black_strat.OffGridMQReq{
			Code:          UBLACKSTART_OFFGRID,
			EquipmentMrid: switchMrid,
			EquipmentName: equipmentEntity.Name,
			MainStep:      FaultBegins,
			Step:          1,
			Success:       true,
			TimeOut:       Timeout(),
			TimeStr:       time.Now().Format("2006-01-02 15:04:05"),
			TimeUnix:      time.Now().UnixMilli(),
		}
		err := utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_OFFGRID, 0, false, startReq)
		if !err {
			log.Errorf("推送MQ消息提示前端故障开始失败: %v", err)
		}
		//开始切除大负荷
		resCutOff := b.CutOffHeavyLoads(c, *equipmentEntity.FeederMrid)
		//推送MQ消息提示前端故障开始
		//故障发生步骤推送
		cutOffReq := &black_strat.OffGridMQReq{
			Code:          UBLACKSTART_OFFGRID,
			EquipmentMrid: switchMrid,
			EquipmentName: equipmentEntity.Name,
			MainStep:      BlackStartOffGrid,
			Step:          1,
			Success:       false,
			TimeOut:       Timeout(),
			TimeStr:       time.Now().Format("2006-01-02 15:04:05"),
			TimeUnix:      time.Now().UnixMilli(),
		}
		if resCutOff {
			log.Infof("切除大负荷成功")
			cutOffReq.Success = true
			err := utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_OFFGRID, 0, false, cutOffReq)
			if !err {
				log.Errorf("推送MQ消息提示前端故障开始失败: %v", err)
			}
		} else {
			cutOffReq.Success = false
			err := utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_OFFGRID, 0, false, cutOffReq)
			if !err {
				log.Errorf("推送MQ消息提示前端故障开始失败: %v", err)
			}
			log.Infof("切除大负荷失败")
			continue
		}
		//开始调用储能构网控制指令
		log.Infof("开始调用储能构网控制指令")
		cngwReq := &black_strat.OffGridMQReq{
			Code:          UBLACKSTART_OFFGRID,
			EquipmentMrid: switchMrid,
			EquipmentName: equipmentEntity.Name,
			MainStep:      BlackStartOffGrid,
			Step:          2,
			Success:       false,
			TimeOut:       Timeout(),
			TimeStr:       time.Now().Format("2006-01-02 15:04:05"),
			TimeUnix:      time.Now().UnixMilli(),
		}
		resCngw := b.CngwControl(c, *equipmentEntity.FeederMrid)
		if resCngw {
			log.Infof("调用储能构网控制指令成功")
			cngwReq.Success = true
			err := utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_OFFGRID, 0, false, cngwReq)
			if !err {
				log.Errorf("推送MQ消息提示前端故障开始失败: %v", err)
			}
		} else {
			cngwReq.Success = false
			err := utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_OFFGRID, 0, false, cngwReq)
			if !err {
				log.Errorf("推送MQ消息提示前端故障开始失败: %v", err)
			}
			log.Infof("调用储能构网控制指令失败")
			continue
		}
		//开始恢复大负荷与电源
		log.Infof("开始恢复大负荷与电源")
		restoreReq := &black_strat.OffGridMQReq{
			Code:          UBLACKSTART_OFFGRID,
			EquipmentMrid: switchMrid,
			EquipmentName: equipmentEntity.Name,
			MainStep:      BlackStartOffGrid,
			Step:          3,
			Success:       false,
			TimeOut:       Timeout(),
			TimeStr:       time.Now().Format("2006-01-02 15:04:05"),
			TimeUnix:      time.Now().UnixMilli(),
		}
		resRestore := b.RestorePowerAndPv(c, *equipmentEntity.FeederMrid)
		if resRestore {
			log.Infof("恢复大负荷与电源成功")
			restoreReq.Success = true
			err := utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_OFFGRID, 0, false, restoreReq)
			if !err {
				log.Errorf("推送MQ消息提示前端故障开始失败: %v", err)
			}
		} else {
			log.Infof("恢复大负荷与电源失败")
			restoreReq.Success = false
			err := utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_OFFGRID, 0, false, restoreReq)
			if !err {
				log.Errorf("推送MQ消息提示前端故障开始失败: %v", err)
			}
			continue
		}
	}
	log.Infof("离网流程判断结束")
}

func (b blackStartService) CutOffHeavyLoads(c *gin.Context, feederMrid string) bool {
	bigPowerAndPv, _ := b.QueryBigPowerAndPv(c, feederMrid)
	if bigPowerAndPv == nil {
		log.Infof("查询大负荷和光伏为空")
		return false
	}
	log.Infof("开始切除大负荷")
	power := bigPowerAndPv.BigPower
	pv := bigPowerAndPv.Pv
	if power != nil && len(power) > 0 {
		log.Infof("切除大负荷")
		for _, bigPower := range power {
			user := bigPower.ElectricityUser
			var breakKes []string
			ykRes := false
			var totw float64
			for _, electricityUser := range user {
				breakMrid := electricityUser.BreakerMrid
				breakerTotw := common_config.T_DT_YC + breakMrid + ":" + BreakerTotw
				breakKes = append(breakKes, breakerTotw)

			}
			breakValue, _ := utils.HPipGetData2Map(c, b.redisCli.Client, breakKes)
			for _, electricityUser := range user {
				log.Infof("切除大负荷用户: %s", electricityUser.ElectricityUserName)
				breakerTotw := common_config.T_DT_YC + electricityUser.BreakerMrid + ":" + BreakerTotw
				ycTotW, _ := utils.ParseYcFloatValue(breakValue, breakerTotw)
				totw += ycTotW
				//TODO 遥控

			}
			if ykRes {
				//通知前端切断负荷成功
				cutOffReq := &black_strat.OffGridMQReq{
					Code:          UBLACKSTART_Removal,
					MainStep:      BlackStartCutOffHeavyLoads,
					RadioAreaMrid: bigPower.RadioAreaMrid,
					RadioAreaName: bigPower.RadioAreaName,
					Step:          1,
					Success:       true,
					TimeOut:       Timeout(),
					TimeStr:       time.Now().Format("2006-01-02 15:04:05"),
					TimeUnix:      time.Now().UnixMilli(),
				}
				err := utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_Removal, 0, false, cutOffReq)
				if !err {
					log.Errorf("推送MQ消息提示前端切断负荷成功失败: %v", err)
				}
			} else {
				cutOffReq := &black_strat.OffGridMQReq{
					Code:          UBLACKSTART_Removal,
					MainStep:      BlackStartCutOffHeavyLoads,
					RadioAreaMrid: bigPower.RadioAreaMrid,
					RadioAreaName: bigPower.RadioAreaName,
					Step:          1,
					Success:       false,
					TimeOut:       Timeout(),
					TimeStr:       time.Now().Format("2006-01-02 15:04:05"),
					TimeUnix:      time.Now().UnixMilli(),
				}
				err := utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_Removal, 0, false, cutOffReq)
				if !err {
					log.Errorf("推送MQ消息提示前端切断负荷成功失败: %v", err)
				}
			}
		}
	}
	if pv != nil && len(pv) > 0 {
		log.Infof("切除光伏")
		for _, pvTemp := range pv {
			user := pvTemp.ElectricityUser
			var totw float64
			var ykRes = true
			for _, electricityUser := range user {
				log.Infof("切除光伏用户: %s", electricityUser.ElectricityUserName)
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
					}
				}
			}
			if ykRes {
				//通知前端切断光伏成功
				cutOffReq := &black_strat.OffGridMQReq{
					Code:          UBLACKSTART_Removal,
					MainStep:      BlackStartCutOffDistributedPower,
					RadioAreaMrid: pvTemp.RadioAreaMrid,
					RadioAreaName: pvTemp.RadioAreaName,
					Step:          1,
					Success:       true,
					TimeOut:       Timeout(),
					TimeStr:       time.Now().Format("2006-01-02 15:04:05"),
					TimeUnix:      time.Now().UnixMilli(),
				}
				err := utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_Removal, 0, false, cutOffReq)
				if !err {
					log.Errorf("推送MQ消息提示前端切断光伏成功失败: %v", err)
				}
			} else {
				cutOffReq := &black_strat.OffGridMQReq{
					Code:          UBLACKSTART_Removal,
					MainStep:      BlackStartCutOffDistributedPower,
					RadioAreaMrid: pvTemp.RadioAreaMrid,
					RadioAreaName: pvTemp.RadioAreaName,
					Step:          1,
					Success:       false,
					TimeOut:       Timeout(),
					TimeStr:       time.Now().Format("2006-01-02 15:04:05"),
					TimeUnix:      time.Now().UnixMilli(),
				}
				err := utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_Removal, 0, false, cutOffReq)
				if !err {
					log.Errorf("推送MQ消息提示前端切断光伏成功失败: %v", err)
				}
			}
		}
	}
	return true
}
func (b blackStartService) RestorePowerAndPv(c *gin.Context, feederMrid string) bool {
	bigPowerAndPv, _ := b.QueryBigPowerAndPv(c, feederMrid)
	if bigPowerAndPv == nil {
		log.Infof("查询大负荷和光伏为空")
		return false
	}
	log.Infof("开始恢复大负荷")
	power := bigPowerAndPv.BigPower
	pv := bigPowerAndPv.Pv
	if power != nil && len(power) > 0 {
		log.Infof("恢复大负荷")
		for _, bigPower := range power {
			user := bigPower.ElectricityUser
			var breakKes []string
			var ykRes bool
			var totw float64
			for _, electricityUser := range user {
				breakMrid := electricityUser.BreakerMrid
				breakerTotw := common_config.T_DT_YC + breakMrid + ":" + BreakerTotw
				breakKes = append(breakKes, breakerTotw)

			}
			breakValue, _ := utils.HPipGetData2Map(c, b.redisCli.Client, breakKes)
			for _, electricityUser := range user {
				log.Infof("恢复大负荷用户: %s", electricityUser.ElectricityUserName)
				breakerTotw := common_config.T_DT_YC + electricityUser.BreakerMrid + ":" + BreakerTotw
				ycTotW, _ := utils.ParseYcFloatValue(breakValue, breakerTotw)
				totw += ycTotW
				//TODO 遥控

			}
			if ykRes {
				//通知前端切断负荷成功
				cutOffReq := &black_strat.OffGridMQReq{
					Code:          UBLACKSTART_Recover,
					MainStep:      BlackStartRestoreHeavyLoads,
					RadioAreaMrid: bigPower.RadioAreaMrid,
					RadioAreaName: bigPower.RadioAreaName,
					Step:          1,
					Success:       true,
					TimeOut:       Timeout(),
					TimeStr:       time.Now().Format("2006-01-02 15:04:05"),
					TimeUnix:      time.Now().UnixMilli(),
				}
				err := utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_Recover, 0, false, cutOffReq)
				if !err {
					log.Errorf("推送MQ消息提示前端切断负荷成功失败: %v", err)
				}
			} else {
				cutOffReq := &black_strat.OffGridMQReq{
					Code:          UBLACKSTART_Recover,
					MainStep:      BlackStartRestoreHeavyLoads,
					RadioAreaMrid: bigPower.RadioAreaMrid,
					RadioAreaName: bigPower.RadioAreaName,
					Step:          1,
					Success:       false,
					TimeOut:       Timeout(),
					TimeStr:       time.Now().Format("2006-01-02 15:04:05"),
					TimeUnix:      time.Now().UnixMilli(),
				}
				err := utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_Recover, 0, false, cutOffReq)
				if !err {
					log.Errorf("推送MQ消息提示前端切断负荷成功失败: %v", err)
				}
			}
		}
	}
	if pv != nil && len(pv) > 0 {
		log.Infof("恢复光伏")
		for _, pvTemp := range pv {
			user := pvTemp.ElectricityUser
			var totw float64
			var ykRes = true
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
					}
				}
			}
			if ykRes {
				//通知前端切断光伏成功
				cutOffReq := &black_strat.OffGridMQReq{
					Code:          UBLACKSTART_Recover,
					MainStep:      BlackStartRestoreDistributedPower,
					RadioAreaMrid: pvTemp.RadioAreaMrid,
					RadioAreaName: pvTemp.RadioAreaName,
					Step:          1,
					Success:       true,
					TimeOut:       Timeout(),
					TimeStr:       time.Now().Format("2006-01-02 15:04:05"),
					TimeUnix:      time.Now().UnixMilli(),
				}
				err := utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_Recover, 0, false, cutOffReq)
				if !err {
					log.Errorf("推送MQ消息提示前端恢复分布式电源成功失败: %v", err)
				}
			} else {
				cutOffReq := &black_strat.OffGridMQReq{
					Code:          UBLACKSTART_Recover,
					MainStep:      BlackStartRestoreDistributedPower,
					RadioAreaMrid: pvTemp.RadioAreaMrid,
					RadioAreaName: pvTemp.RadioAreaName,
					Step:          1,
					Success:       false,
					TimeOut:       Timeout(),
					TimeStr:       time.Now().Format("2006-01-02 15:04:05"),
					TimeUnix:      time.Now().UnixMilli(),
				}
				err := utils.MqttPublishJSON(b.mqttCli, UBLACKSTART_Recover, 0, false, cutOffReq)
				if !err {
					log.Errorf("推送MQ消息提示前端恢复分布式电源成功失败: %v", err)
				}
			}
		}
	}
	return true
}
func (b blackStartService) CngwControl(c *gin.Context, feederMrid string) bool {
	//查询馈线下所有储能10014设备类型
	var storageEquipments []*tbaseequipment.TBaseEquipment
	b.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).Where("feeder_mrid = ?", feederMrid).Where("equipment_type = ?", 10014).Find(&storageEquipments)
	if storageEquipments == nil || len(storageEquipments) == 0 {
		log.Infof("查询馈线下所有储能设备类型为空")
		return false
	}
	for _, storageEquipment := range storageEquipments {
		log.Infof("开始调用储能构网控制指令，设备: %s", storageEquipment.Name)
		//TODO 调用储能构网控制指令
	}
	return true
}

func (b blackStartService) QueryBigPowerAndPv(c *gin.Context, mrid string) (*black_strat.BigPowerAndPv, error) {
	//查询馈线下所有充电桩光伏沼气塑壳设备
	var equipmentList []*tbaseequipment.TBaseEquipment
	//查询馈线下所有塑壳设备10007断路器 10012 光伏 10017 充电枪 10013 沼气
	b.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).Where("feeder_mrid = ?", mrid).Where("equipment_type = ?", 10007).Find(&equipmentList)
	if equipmentList == nil || len(equipmentList) == 0 {
		return nil, errors.WithCode(code.ErrBusinessCode, "查询馈线下所有塑壳设备为空！")
	}
	electricityUserEquipmentMap := make(map[string][]*tbaseequipment.TBaseEquipment)
	for _, equipmentT := range equipmentList {
		if equipmentT.ElectricityUserMrid != nil && *equipmentT.ElectricityUserMrid != "" {
			electricityUserEquipmentMap[*equipmentT.ElectricityUserMrid] = append(electricityUserEquipmentMap[*equipmentT.ElectricityUserMrid], equipmentT)
		}
	}
	var powerArea []*tbasepowerarea.TBasePowerArea
	b.srv.Store().GetGORMDB().WithContext(c).Model(&tbasepowerarea.TBasePowerArea{}).Where("feeder_mrid = ?", mrid).Find(&powerArea)
	if powerArea == nil || len(powerArea) == 0 {
		return nil, errors.WithCode(code.ErrBusinessCode, "该馈线下未配置微网！")
	}
	powerRadioAreas := make(map[string]*tbaseradioarea.TBaseRadioArea)
	for _, powerAreaT := range powerArea {
		temp := powerAreaT.RadioAreaMrid
		if temp != "" {
			areas := strings.Split(temp, ",")
			for _, area := range areas {
				powerRadioAreas[area] = &tbaseradioarea.TBaseRadioArea{}
			}
		}
	}
	var radioArea []*tbaseradioarea.TBaseRadioArea
	b.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseradioarea.TBaseRadioArea{}).Where("feeder_mrid = (?)", mrid).Find(&radioArea)
	if radioArea == nil || len(radioArea) == 0 {
		return nil, errors.WithCode(code.ErrBusinessCode, "该馈线下未配置台区！")
	}
	for _, radioAreaT := range radioArea {
		//先判断台区是否在微网中，只有当key存在且之前值为nil时才赋值
		if _, exists := powerRadioAreas[radioAreaT.Mrid]; exists {
			powerRadioAreas[radioAreaT.Mrid] = radioAreaT
		}
	}
	bigPowerAndPv := &black_strat.BigPowerAndPv{}
	bigPowerAndPv.FeederMrid = mrid
	bigPowerList := make([]*black_strat.BigPowerVO, 0)
	pvList := make([]*black_strat.PvVO, 0)
	for _, value := range powerRadioAreas {
		//查询所有大负荷用户（用户级别为7）
		var bigPowerUser []*tbaseelectricityuser.TBaseElectricityUser
		b.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseelectricityuser.TBaseElectricityUser{}).Where("radio_area_mrid = ?", value.Mrid).Where("grade = ?", 7).Find(&bigPowerUser)
		if bigPowerUser != nil && len(bigPowerUser) > 0 {
			bigPower := &black_strat.BigPowerVO{
				RadioAreaMrid: value.Mrid,
				RadioAreaName: value.Name,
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
