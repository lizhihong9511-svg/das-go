package service

import (
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseelectricityuser"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasefeeder"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseradioarea"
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
	for _, radio := range radios {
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
		datas := makeDatas(dto.BusinessType)
		activeRadioVO.Datas = datas
		activeFeederVO.Datas = append(activeFeederVO.Datas, activeRadioVO)
	}
	activeBalanceVO.Datas = append(activeBalanceVO.Datas, activeFeederVO)
	return &activeBalanceVO, nil
}

func makeDatas(businessType string) []*api.DataTypeDTO {
	if "WGKZ" == businessType {
		return []*api.DataTypeDTO{
			{
				Key:    "有功功率",
				Value:  0,
				Unit:   "kW",
				Suffix: "Totw",
			},
			{
				Key:    "负载率",
				Value:  0,
				Unit:   "%",
				Suffix: "LoadRate",
			},
			{
				Key:    "无功功率",
				Value:  0,
				Unit:   "kVar",
				Suffix: "TotVar",
			},
			{
				Key:    "台区电压",
				Value:  0,
				Unit:   "V",
				Suffix: "LinV_phsAB",
			},
			{
				Key:    "功率因数",
				Value:  0,
				Unit:   "",
				Suffix: "TotPF",
			},
		}
	} else if "KXZDPH" == businessType {
		return []*api.DataTypeDTO{
			{
				Key:    "配变功率",
				Value:  0,
				Unit:   "kW",
				Suffix: "Totw",
			},
			{
				Key:    "台区状态",
				Value:  0,
				Unit:   "",
				Suffix: "status",
			},
			{
				Key:    "台区电压",
				Value:  0,
				Unit:   "V",
				Suffix: "LinV_phsAB",
			},
			{
				Key:    "光伏消纳率",
				Value:  0,
				Unit:   "%",
				Suffix: "consume",
			},
			{
				Key:    "储能调节空间",
				Value:  0,
				Unit:   "",
				Suffix: "stroageRang",
			},
			{
				Key:    "充电桩调节空间",
				Value:  0,
				Unit:   "",
				Suffix: "chargingRang",
			},
		}
	} else {
		log.Info("未找到对应业务类型:" + businessType)
		return nil
	}
}

func (g graphConfigService) UpdateGraphId(c *gin.Context, dto api.UpdateGraphIdDTO) (bool, error) {
	if dto.GraphId == "" || dto.Mrid == "" || dto.Type == "" {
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
