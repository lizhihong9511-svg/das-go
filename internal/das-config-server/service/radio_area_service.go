package service

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/radio_area"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseelectricityuser"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipmenttype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseradioarea"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseradioareatype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasestation"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/dbutil"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
)

type radioAreaService struct {
	repo                store.RadioAreaRepository
	repoRadioAreaType   store.RadioAreaTypeRepository
	repoStation         store.StationRepository
	xmlModelUtil        *common.XmlModelUtil
	equipmentRepository store.EquipmentRepository
	srv                 srv_interface.Service
}

func newRadioAreaService(srv srv_interface.Service) srv_interface.RadioAreaService {
	return &radioAreaService{
		repo:                srv.Store().RadioAreaRepository(),
		repoRadioAreaType:   srv.Store().RadioAreaTypeRepository(),
		repoStation:         srv.Store().StationRepository(),
		xmlModelUtil:        common.NewXmlModelUtil(),
		equipmentRepository: srv.Store().EquipmentRepository(),
		srv:                 srv,
	}
}

func (s *radioAreaService) ListByFeederHasTransfer(c *gin.Context, feederMrid string) ([]*radio_area.RadioAreaTransformerVO, error) {
	var radioAreaTransformerVOList []*radio_area.RadioAreaTransformerVO
	db := s.srv.Store().GetGORMDB().WithContext(c)
	db.Table("t_base_radio_area").
		Select("mrid, name, alias_name, description, graph_fh, prefix, region_mrid, "+
			"subregion_mrid, graph_main, graph_gf, graph_cn, graph_zq, graph_cd, "+
			"station_mrid, feeder_mrid, power_area_mrid, power_grid_mrid, "+
			"power_grid_unit_mrid, area, "+dbutil.Quote(db, tbaseradioarea.ColType)).
		Where("feeder_mrid = ?", feederMrid).Find(&radioAreaTransformerVOList)
	if radioAreaTransformerVOList == nil {
		return make([]*radio_area.RadioAreaTransformerVO, 0), nil
	}
	for _, radioAreaTransformerVO := range radioAreaTransformerVOList {
		radioMrid := radioAreaTransformerVO.Mrid
		var equipmentTransfer tbaseequipment.TBaseEquipment
		err := s.srv.Store().GetGORMDB().WithContext(c).Table("t_base_equipment").Select("mrid, name").Where("equipment_type = ?", 10001).Where("radio_area_mrid = ?", radioMrid).First(&equipmentTransfer).Error
		if err != nil {
			log.Error(err.Error())
			continue
		}
		radioAreaTransformerVO.TransformerMrid = equipmentTransfer.Mrid
		radioAreaTransformerVO.TransformerName = equipmentTransfer.Name
	}
	return radioAreaTransformerVOList, nil
}

func (s *radioAreaService) Add(context *gin.Context, area *radio_area.BaseRadioAreaDTO) (bool, error) {
	if area.ObjectCaseObject != nil {
		res, err := s.xmlModelUtil.TypeToObjectModel(area.ObjectCaseObject)
		if err != nil {
			return false, err
		}
		area.ObjectCase = res
	}
	radioArea := area.TBaseRadioArea
	return s.repo.Add(context, radioArea)
}

func (s *radioAreaService) Update(context *gin.Context, area *radio_area.BaseRadioAreaDTO) (bool, error) {
	if area.ObjectCaseObject != nil {
		res, err := s.xmlModelUtil.TypeToObjectModel(area.ObjectCaseObject)
		if err != nil {
			return false, err
		}
		area.ObjectCase = res
	}
	radioArea := area.TBaseRadioArea
	return s.repo.Update(context, radioArea)
}

func (s *radioAreaService) Delete(context *gin.Context, mrid string) (bool, error) {
	return s.repo.Delete(context, mrid)
}

func (s *radioAreaService) BatchDelete(context *gin.Context, list []string) (bool, error) {
	return s.repo.BatchDelete(context, list)
}

func (s *radioAreaService) List(context *gin.Context, dto radio_area.RadioAreaQueryDTO) ([]*tbaseradioarea.TBaseRadioArea, error) {
	return s.repo.List(context, dto)
}

func (s *radioAreaService) ListCommonList(context *gin.Context, dto radio_area.RadioAreaQueryDTO) ([]*tbaseradioarea.TBaseRadioArea, error) {
	var radioAreaTypes []*tbaseradioareatype.TBaseRadioAreaType
	radioAreaTypes, _ = s.repoRadioAreaType.ListAll(context)
	var radioAreaInteger []*int64
	for _, radioAreaType := range radioAreaTypes {
		if "CommBoardArea" == radioAreaType.AliasName {
			radioAreaInteger = append(radioAreaInteger, &radioAreaType.ID)
		} else if "SmartStationRoom" == radioAreaType.AliasName {
			radioAreaInteger = append(radioAreaInteger, &radioAreaType.ID)
		} else if "SmartStationSwitchRoom" == radioAreaType.AliasName {
			radioAreaInteger = append(radioAreaInteger, &radioAreaType.ID)
		}
	}
	dto.TypeList = radioAreaInteger
	return s.repo.List(context, dto)
}

func (s *radioAreaService) Page(context *gin.Context, dto radio_area.RadioAreaPageDTO) ([]*tbaseradioarea.TBaseRadioArea, int, error) {
	return s.repo.Page(context, dto)
}

func (s *radioAreaService) PageNew(context *gin.Context, dto radio_area.RadioAreaPageDTO) ([]*tbaseradioarea.TBaseRadioArea, int, error) {
	if dto.SubregionChildMrid != "" {
		var stationMrids []*tbasestation.TBaseStation
		stationMrids, _ = s.repoStation.ListBySubregionChildMrid(context, dto.SubregionChildMrid)
		if len(stationMrids) > 0 {
			var stationMridList []string
			for _, stationMrid := range stationMrids {
				stationMridList = append(stationMridList, stationMrid.Mrid)
			}
			dto.StationList = stationMridList
		}
	}
	return s.repo.Page(context, dto)
}

func (s *radioAreaService) BatchCreateOrUpdate(context *gin.Context, areas []tbaseradioarea.TBaseRadioArea) (bool, error) {
	res, _ := s.repoRadioAreaType.ListAll(context)
	// 将列表转换为map，key为ID，value为RadioAreaType
	radioAreaTypeMap := make(map[int64]*tbaseradioareatype.TBaseRadioAreaType)
	for _, radioAreaType := range res {
		radioAreaTypeMap[radioAreaType.ID] = radioAreaType
	}
	for i := range areas {
		if radioAreaTypeMap[areas[i].Type] != nil {
			areas[i].ObjectCase = *radioAreaTypeMap[areas[i].Type].ObjectModel
		}
	}
	return s.repo.BatchCreateOrUpdate(context, areas)
}

func (s *radioAreaService) ListByMridList(context *gin.Context, dto radio_area.RadioAreaQueryDTO) ([]*tbaseradioarea.TBaseRadioArea, error) {
	return s.repo.ListByMridList(context, dto)
}

func (s *radioAreaService) GetBaseRadioAreaCase(context *gin.Context, mrid string) (common.XmlTypeDto, error) {
	res, _ := s.repo.GetById(context, mrid)
	if res.ObjectCase != "" {
		var result common.XmlTypeDto
		err := s.xmlModelUtil.ParseXMLToModel(res.ObjectCase, &result)
		if err != nil {
			return common.XmlTypeDto{}, err
		}
		return result, nil
	}
	return common.XmlTypeDto{}, nil
}

func (s *radioAreaService) RadioBindGraph(context *gin.Context, powerTransformId string, graphId string) (bool, error) {
	res, _ := s.equipmentRepository.GetById(context, powerTransformId)
	if res == nil {
		log.Info("变压器不存在！")
		return false, nil
	} else if res.RadioAreaMrid == nil || *res.RadioAreaMrid == "" {
		log.Info("变压器暂未关联台区，无法绑定！")
		return false, nil
	}
	area, _ := s.repo.GetById(context, *res.RadioAreaMrid)
	if area == nil {
		log.Info("台区不存在！")
		return false, nil
	}
	area.GraphMain = graphId
	return s.repo.Update(context, *area)
}

func (s *radioAreaService) GetRadioAreaById(context *gin.Context, mrid string) (*tbaseradioarea.TBaseRadioArea, error) {
	return s.repo.GetById(context, mrid)
}

func (s *radioAreaService) GetRadioAreaBreakerNumber(context *gin.Context, mrid string) (radio_area.RadioAreaConfigVO, error) {
	radioAreaConfigVO := radio_area.RadioAreaConfigVO{}
	radioAreaConfigVO.RadioAreaMrid = mrid
	breaker_10KV := 1
	var transformerTotal int64
	var breakerTotal int64
	var sensitiveUserTotal int64
	var importantUserTotal int64
	var electricityUserList []*tbaseelectricityuser.TBaseElectricityUser
	s.srv.Store().GetGORMDB().WithContext(context).Table("t_base_equipment").Where("equipment_type = ?", 10001).Where("radio_area_mrid = ?", mrid).Count(&transformerTotal)
	s.srv.Store().GetGORMDB().WithContext(context).Table("t_base_equipment").Where("equipment_type = ?", 10007).Where("radio_area_mrid = ?", mrid).Count(&breakerTotal)
	s.srv.Store().GetGORMDB().WithContext(context).Table("t_base_electricity_user").Where("radio_area_mrid = ?", mrid).Find(&electricityUserList)
	if electricityUserList != nil {
		for _, electricityUser := range electricityUserList {
			if electricityUser.Grade == 2 {
				sensitiveUserTotal++
			} else if electricityUser.Grade == 1 {
				importantUserTotal++
			}
		}
	}
	radioAreaConfigVO.Breaker_10KV = int64(breaker_10KV)
	radioAreaConfigVO.Breaker_400V = breakerTotal
	radioAreaConfigVO.SensitiveUserTotal = sensitiveUserTotal
	radioAreaConfigVO.ImportantUserTotal = importantUserTotal
	radioAreaConfigVO.TransformerTotal = transformerTotal
	return radioAreaConfigVO, nil
}
func (s *radioAreaService) QueryPhotovoltaicRadio(c *gin.Context, mrid string) ([]*tbaseradioarea.TBaseRadioArea, error) {
	var photovoltaic tbaseequipmenttype.TBaseEquipmentType
	s.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipmenttype.TBaseEquipmentType{}).Where("alias_name = ?", "SolarPower").Select("id,name").Find(&photovoltaic)
	if photovoltaic.ID == 0 {
		return []*tbaseradioarea.TBaseRadioArea{}, nil
	}
	var equipmentList []*tbaseequipment.TBaseEquipment
	s.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).Where("equipment_type = ?", photovoltaic.ID).Where("subregion_mrid = ?", mrid).Find(&equipmentList)
	var radioAreaMrids []string
	if equipmentList != nil && len(equipmentList) > 0 {
		for _, equipment := range equipmentList {
			radioAreaMrids = append(radioAreaMrids, *equipment.RadioAreaMrid)
		}
	}
	var radioAreaList []*tbaseradioarea.TBaseRadioArea
	s.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseradioarea.TBaseRadioArea{}).Select("mrid,name").Where("mrid in ?", radioAreaMrids).Find(&radioAreaList)
	return radioAreaList, nil
}
