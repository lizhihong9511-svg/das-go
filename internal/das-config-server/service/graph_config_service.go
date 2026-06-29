package service

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseelectricityuser"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasefeeder"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseradioarea"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasestation"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
)

type graphConfigService struct {
	srv srv_interface.Service
}

func newGraphConfigService(srv srv_interface.Service) srv_interface.GraphConfigService {
	return &graphConfigService{
		srv: srv,
	}
}

func (g graphConfigService) GetBalanceConfig(c *gin.Context, dto api.ActiveBalanceDTO) (*api.ActiveBalanceVO, error) {
	feederEntity, _ := g.srv.Store().FeederRepository().GetFeeder(c, dto.FeederMrid)
	if feederEntity == nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "未找到对应馈线")
	}
	stationMrid := feederEntity.StationMrid
	stationEntity, _ := g.srv.Store().StationRepository().GetById(c, stationMrid)
	if stationEntity == nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "未找到对应变电站")
	}
	radios := make([]*tbaseradioarea.TBaseRadioArea, 0)
	g.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseradioarea.TBaseRadioArea{}).Where("feeder_mrid = ?", dto.FeederMrid).Find(&radios)
	if len(radios) == 0 {
		return nil, errors.WithCode(code.ErrBusinessCode, "未找到对应台区")
	}
	var activeBalanceVO api.ActiveBalanceVO
	activeBalanceVO.StationName = stationEntity.Name
	activeBalanceVO.StationId = stationEntity.Mrid
	var activeFeederVO api.ActiveFeederVO
	activeFeederVO.FeederLineName = feederEntity.Name
	activeFeederVO.FeederLineId = feederEntity.Mrid
	var totalPower api.TotalPower
	totalPower.CimId = feederEntity.Mrid + "_sum"
	totalPower.Key = "总功率"
	totalPower.Value = 0
	totalPower.Unit = "kW"
	totalPower.Suffix = "sum"
	activeFeederVO.TotalPower = totalPower
	for i, radio := range radios {
		var activeRadioVO api.ActiveRadioVO
		activeRadioVO.TqName = radio.Name
		activeRadioVO.TqId = radio.Mrid
		var equipmentEntity tbaseequipment.TBaseEquipment
		err := g.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).Where("radio_area_mrid = ?", radio.Mrid).Where("equipment_type = ?", 10001).First(&equipmentEntity).Error //查出变压器
		if err != nil {
			log.Info(radio.Name + "台区下未找到对应变压器")
			continue
		}
		activeRadioVO.TransformerId = equipmentEntity.Mrid
		activeRadioVO.TransformerName = equipmentEntity.Name
		//组装数据类型
		var datas []*api.DataTypeDTO
		datas = makeDatas(dto.BusinessType, i, stationEntity, feederEntity, radio, &equipmentEntity)
		activeRadioVO.Datas = datas
		activeFeederVO.Datas = append(activeFeederVO.Datas, activeRadioVO)
	}
	activeBalanceVO.Datas = append(activeBalanceVO.Datas, activeFeederVO)
	return &activeBalanceVO, nil
}

func makeDatas(businessType string, index int, stationEntity *tbasestation.TBaseStation, feederEntity *tbasefeeder.TBaseFeeder, radio *tbaseradioarea.TBaseRadioArea, equipmentEntity *tbaseequipment.TBaseEquipment) []*api.DataTypeDTO {
	var datas []*api.DataTypeDTO
	if "WGKZ" == businessType {
		// 组装台区负载率,放第一个成图去取
		var dataParasFzl []api.DataParas
		dataFzl := &api.DataTypeDTO{
			Key:    "负载率",
			Value:  0,
			Unit:   "%",
			Suffix: "LoadRate",
		}
		dataParaFzl := api.DataParas{
			StationName: stationEntity.Name,
			StationId:   stationEntity.Mrid,
			Desc:        equipmentEntity.Name + "_负载率",
			Name:        equipmentEntity.Name + "_负载率",
			Id:          equipmentEntity.Mrid + ":LoadRate",
			TypeId:      "2",
			TypeName:    "遥测",
		}
		dataParasFzl = append(dataParasFzl, dataParaFzl)
		dataFzl.DataParas = dataParasFzl
		datas = append(datas, dataFzl)
		// 组装台区功率
		var dataParasYg []api.DataParas
		dataYg := &api.DataTypeDTO{
			Key:    "有功功率",
			Value:  0,
			Unit:   "kW",
			Suffix: "TotW",
			CimId:  feederEntity.Mrid + "_" + fmt.Sprintf("%d", index),
		}
		dataParaYg := api.DataParas{
			StationName: stationEntity.Name,
			StationId:   stationEntity.Mrid,
			Desc:        equipmentEntity.Name + "_有功功率",
			Name:        equipmentEntity.Name + "_有功功率",
			Id:          equipmentEntity.Mrid + ":TotW",
			TypeId:      "2",
			TypeName:    "遥测",
		}
		dataParasYg = append(dataParasYg, dataParaYg)
		dataYg.DataParas = dataParasYg
		datas = append(datas, dataYg)
		// 组装台区无功功率
		var dataParasWg []api.DataParas
		dataWg := &api.DataTypeDTO{
			Key:    "无功功率",
			Value:  0,
			Unit:   "kVar",
			Suffix: "TotVar",
		}
		dataParaWg := api.DataParas{
			StationName: stationEntity.Name,
			StationId:   stationEntity.Mrid,
			Desc:        equipmentEntity.Name + "_无功功率",
			Name:        equipmentEntity.Name + "_无功功率",
			Id:          equipmentEntity.Mrid + ":TotVar",
			TypeId:      "2",
			TypeName:    "遥测",
		}
		dataParasWg = append(dataParasWg, dataParaWg)
		dataWg.DataParas = dataParasWg
		datas = append(datas, dataWg)
		// 组装台区电压
		var dataParasDy []api.DataParas
		dataDy := &api.DataTypeDTO{
			Key:    "台区电压",
			Value:  0,
			Unit:   "V",
			Suffix: "LinV_phsAB",
			CimId:  equipmentEntity.Mrid + "_" + fmt.Sprintf("%d", index),
		}
		dataParaDy := api.DataParas{
			StationName: stationEntity.Name,
			StationId:   stationEntity.Mrid,
			Desc:        equipmentEntity.Name + "_AB线电压",
			Name:        equipmentEntity.Name + "_AB线电压",
			Id:          equipmentEntity.Mrid + ":LinV_phsAB",
			TypeId:      "2",
			TypeName:    "遥测",
		}
		dataParasDy = append(dataParasDy, dataParaDy)
		dataDy.DataParas = dataParasDy
		datas = append(datas, dataDy)
		// 组装台区电压品质
		var dataParasDzq []api.DataParas
		dataDzq := &api.DataTypeDTO{
			Key:    "台区电压品质",
			Value:  0,
			Unit:   "",
			Suffix: "PhVPassDay_phsA",
		}
		dataParaDzq := api.DataParas{
			StationName: stationEntity.Name,
			StationId:   stationEntity.Mrid,
			Desc:        equipmentEntity.Name + "_电压品质",
			Name:        equipmentEntity.Name + "_电压品质",
			Id:          equipmentEntity.Mrid + ":PhVPassDay_phsA",
			TypeId:      "2",
			TypeName:    "遥测",
		}
		dataParasDzq = append(dataParasDzq, dataParaDzq)
		dataDzq.DataParas = dataParasDzq
		datas = append(datas, dataDzq)
		//组装功率因数
		var dataParasDf []api.DataParas
		dataDf := &api.DataTypeDTO{
			Key:    "功率因数",
			Value:  0,
			Unit:   "",
			Suffix: "TotPF",
			CimId:  equipmentEntity.Mrid + "_" + fmt.Sprintf("%d", index),
		}
		dataParaDf := api.DataParas{
			StationName: stationEntity.Name,
			StationId:   stationEntity.Mrid,
			Desc:        equipmentEntity.Name + "_功率因数",
			Name:        equipmentEntity.Name + "_功率因数",
			Id:          equipmentEntity.Mrid + ":TotPF",
			TypeId:      "2",
			TypeName:    "遥测",
		}
		dataParasDf = append(dataParasDf, dataParaDf)
		dataDf.DataParas = dataParasDf
		datas = append(datas, dataDf)
		return datas
	} else if "KXZDPH" == businessType {
		// 组装台区功率,放第一个成图去取
		var dataParasYg []api.DataParas
		dataYg := &api.DataTypeDTO{
			Key:    "配变功率",
			Value:  0,
			Unit:   "kW",
			Suffix: "TotW",
			CimId:  feederEntity.Mrid + "_" + fmt.Sprintf("%d", index),
		}
		dataParaYg := api.DataParas{
			StationName: stationEntity.Name,
			StationId:   stationEntity.Mrid,
			Desc:        equipmentEntity.Name + "_有功功率",
			Name:        equipmentEntity.Name + "_有功功率",
			Id:          equipmentEntity.Mrid + ":TotW",
			TypeId:      "2",
			TypeName:    "遥测",
		}
		dataParasYg = append(dataParasYg, dataParaYg)
		dataYg.DataParas = dataParasYg
		datas = append(datas, dataYg)
		// 组装台区状态
		dataTQZT := &api.DataTypeDTO{
			Key:    "台区状态",
			Value:  0,
			Unit:   "",
			Suffix: "status",
			CimId:  equipmentEntity.Mrid + ":status",
		}
		datas = append(datas, dataTQZT)
		// 组装台区电压
		var dataParasDy []api.DataParas
		dataDy := &api.DataTypeDTO{
			Key:    "台区电压",
			Value:  0,
			Unit:   "V",
			Suffix: "LinV_phsAB",
			CimId:  equipmentEntity.Mrid + "_" + fmt.Sprintf("%d", index),
		}
		dataParaDy := api.DataParas{
			StationName: stationEntity.Name,
			StationId:   stationEntity.Mrid,
			Desc:        equipmentEntity.Name + "_AB线电压",
			Name:        equipmentEntity.Name + "_AB线电压",
			Id:          equipmentEntity.Mrid + ":LinV_phsAB",
			TypeId:      "2",
			TypeName:    "遥测",
		}
		dataParasDy = append(dataParasDy, dataParaDy)
		dataDy.DataParas = dataParasDy
		datas = append(datas, dataDy)
		//组装光伏消纳率
		dataConsume := &api.DataTypeDTO{
			Key:    "光伏消纳率",
			Value:  0,
			Unit:   "%",
			Suffix: "consume",
			CimId:  radio.Mrid + ":consume",
		}
		datas = append(datas, dataConsume)
		//组装储能调节空间
		dataStorage := &api.DataTypeDTO{
			Key:    "储能调节空间",
			Value:  0,
			Unit:   "",
			Suffix: "stroageRang",
			CimId:  radio.Mrid + ":stroageRang",
		}
		datas = append(datas, dataStorage)
		//组装充电桩调节空间
		dataCharging := &api.DataTypeDTO{
			Key:    "充电桩调节空间",
			Value:  0,
			Unit:   "",
			Suffix: "chargingRang",
			CimId:  radio.Mrid + ":chargingRang",
		}
		datas = append(datas, dataCharging)
		return datas
	} else {
		log.Info("未找到对应业务类型:" + businessType)
		return nil
	}
}

func (g graphConfigService) UpdateGraphId(c *gin.Context, dto api.UpdateGraphIdDTO) (bool, error) {
	if dto.Mrid == "" || dto.Type == "" {
		return false, errors.WithCode(code.ErrBusinessCode, "参数错误")
	}
	switch dto.Type {
	case "feeder":
		updates := make(map[string]interface{})
		if dto.GraphId != "" {
			updates["monitor_graph"] = dto.GraphId
		}
		if dto.ActiveBalanceGraph != "" {
			updates["active_balance_graph"] = dto.ActiveBalanceGraph
		}
		if dto.ReactivePowerControlGraph != "" {
			updates["reactive_power_control_graph"] = dto.ReactivePowerControlGraph
		}
		if len(updates) > 0 {
			result := g.srv.Store().GetGORMDB().WithContext(c).Model(&tbasefeeder.TBaseFeeder{}).Where("mrid = ?", dto.Mrid).Updates(updates)
			if result.Error != nil {
				return false, result.Error
			}
		}
		break
	case "radio":
		g.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseradioarea.TBaseRadioArea{}).Where("mrid = ?", dto.Mrid).Update("graph_main", dto.GraphId)
		break
	case "electricityUser":
		g.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseelectricityuser.TBaseElectricityUser{}).Where("mrid = ?", dto.Mrid).Update("graph_main", dto.GraphId)
		break
	default:
		return false, errors.WithCode(code.ErrBusinessCode, "未找到对应类型")
	}
	return true, nil
}
