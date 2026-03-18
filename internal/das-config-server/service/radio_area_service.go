package service

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/radio_area"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseradioarea"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseradioareatype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasestation"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
)

type radioAreaService struct {
	repo                store.RadioAreaRepository
	repoRadioAreaType   store.RadioAreaTypeRepository
	repoStation         store.StationRepository
	xmlModelUtil        *common.XmlModelUtil
	equipmentRepository store.EquipmentRepository
}

func newRadioAreaService(repo store.RadioAreaRepository, repoRadioAreaType store.RadioAreaTypeRepository, repoStation store.StationRepository, repoEquipment store.EquipmentRepository) *radioAreaService {
	return &radioAreaService{
		repo:                repo,
		repoRadioAreaType:   repoRadioAreaType,
		repoStation:         repoStation,
		xmlModelUtil:        common.NewXmlModelUtil(),
		equipmentRepository: repoEquipment,
	}
}

type RadioAreaService interface {
	Add(context *gin.Context, area *radio_area.BaseRadioAreaDTO) (bool, error)
	Update(context *gin.Context, area *radio_area.BaseRadioAreaDTO) (bool, error)
	Delete(context *gin.Context, mrid string) (bool, error)
	BatchDelete(context *gin.Context, list []string) (bool, error)
	List(context *gin.Context, dto radio_area.RadioAreaQueryDTO) ([]*tbaseradioarea.TBaseRadioArea, error)
	ListCommonList(context *gin.Context, dto radio_area.RadioAreaQueryDTO) ([]*tbaseradioarea.TBaseRadioArea, error)
	Page(context *gin.Context, dto radio_area.RadioAreaPageDTO) ([]*tbaseradioarea.TBaseRadioArea, int, error)
	PageNew(context *gin.Context, dto radio_area.RadioAreaPageDTO) ([]*tbaseradioarea.TBaseRadioArea, int, error)
	BatchCreateOrUpdate(context *gin.Context, areas []tbaseradioarea.TBaseRadioArea) (bool, error)
	ListByMridList(context *gin.Context, dto radio_area.RadioAreaQueryDTO) ([]*tbaseradioarea.TBaseRadioArea, error)
	GetBaseRadioAreaCase(context *gin.Context, mrid string) (common.XmlTypeDto, error)
	RadioBindGraph(context *gin.Context, powerTransformId string, graphId string) (bool, error)
	GetRadioAreaById(context *gin.Context, mrid string) (*tbaseradioarea.TBaseRadioArea, error)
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
