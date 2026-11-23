package service

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/equipment"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/das-go/internal/pkg/httpclient/dasclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"github.com/gin-gonic/gin"
	"strconv"
)

type queryEquipmentService struct {
	repo     store.EquipmentRepository
	srv      srv_interface.Service
	redisCli *redis.Redis
	xmlUtil  common.XmlModelUtil
}

func newQueryEquipmentService(srv srv_interface.Service) srv_interface.QueryEquipmentService {
	redisCli, _ := datasource.GetRedisManager().GetClient("DB0")
	return &queryEquipmentService{
		repo:     srv.Store().EquipmentRepository(),
		srv:      srv,
		redisCli: redisCli,
		xmlUtil:  common.XmlModelUtil{},
	}
}

const (
	SwitchEquipmentTypeId = 10007
	PhotovoltaicTypeId    = 10012
)

func (s queryEquipmentService) ListSwitch(c *gin.Context, vo equipment.SwitchQueryVO) ([]*equipment.SwitchEquipmentVO, error) {
	feederMrid := vo.FeederMrid
	if feederMrid == "" {
		return []*equipment.SwitchEquipmentVO{}, nil
	}
	baseFeeder, _ := s.srv.FeederService().GetFeeder(c, feederMrid)
	if baseFeeder == nil {
		return []*equipment.SwitchEquipmentVO{}, nil
	}
	isSpecialType := false
	if baseFeeder.Type == 100012 {
		isSpecialType = true
	}
	oneEquipments, _ := s.repo.ListOneEquipment(c, feederMrid, vo.FilterSecondEmpty, isSpecialType, SwitchEquipmentTypeId)
	if oneEquipments == nil && len(oneEquipments) == 0 {
		return []*equipment.SwitchEquipmentVO{}, nil
	}
	// 查询馈线下的出线开关
	switchDTO, err := dasclient.NewDasGraphHttpClient().TopoAnalysisService().QueryOutputSwitchByFeederId(c, feederMrid)
	if err != nil || switchDTO == nil {
		log.Info("查询馈线下的出线开关失败")
		return []*equipment.SwitchEquipmentVO{}, errors.WithCode(code.ErrBusinessCode, "调用topo接口异常")
	}
	containSwitch := s.containSwitch(oneEquipments, switchDTO)
	if !containSwitch {
		outputEquipment, _ := s.repo.GetById(c, switchDTO.ID)
		if outputEquipment != nil {
			key := fmt.Sprintf("t_dt_yc:%s:Ia1", switchDTO.ID)
			val := s.redisCli.Client.HGet(c, key, "quality")
			res, _ := strconv.Atoi(val.Val())
			int32res := int32(res)
			outputEquipment.Active = &int32res
			oneEquipments = append(oneEquipments, outputEquipment)
		}
	}
	if len(oneEquipments) == 0 {
		return []*equipment.SwitchEquipmentVO{}, nil
	}
	// 1. 收集一次设备的 parentMrid（去重）
	//parentOfOneMrids := make(map[string]struct{})
	//for _, eq := range oneEquipments {
	//	if pm := eq.ParentMrid; pm != nil && *pm != "" {
	//		parentOfOneMrids[*pm] = struct{}{}
	//	}
	//}

	// 4. 查询二次设备
	//secondMap := make(map[string]*tbaseequipment.TBaseEquipment)
	//if len(parentOfOneMrids) > 0 {
	//	var parentIds []string
	//	for id := range parentOfOneMrids {
	//		parentIds = append(parentIds, id)
	//	}
	//	// 提取类型ID切片
	//	var typeIds = []int64{
	//		20004,
	//	}
	//	var smallIds = []int64{
	//		100018,
	//	}
	//	// 查询二次设备
	//	seconds, _ := s.repo.ListSecondEquipment(c, parentIds, typeIds, smallIds)
	//	for _, sec := range seconds {
	//		secondMap[sec.Mrid] = sec
	//	}
	//}

	// 5. 组装返回结果
	var res []*equipment.SwitchEquipmentVO
	for _, one := range oneEquipments {
		vo := &equipment.SwitchEquipmentVO{
			Name:          one.Name,
			FirstMrid:     one.Mrid,
			RadioAreaMrid: *one.RadioAreaMrid,
			StationMrid:   one.StationMrid,
		}

		// 6. 匹配二次设备
		//second := secondMap[*one.ParentMrid]
		if one.ParentMrid != nil {
			vo.SecondMrid = *one.ParentMrid

			// 从Redis获取二次设备状态
			key := fmt.Sprintf("iot:device:active:%s", *one.ParentMrid)
			val, _ := s.redisCli.Client.Get(c, key).Result()
			vo.SecondActive = val == "1" // Convert string to bool
		}

		// 7. 解析台账XML
		if one.LedgerCase != nil && *one.LedgerCase != "" {
			baseEquipmentSmalltypeDto := &equipment.BaseEquipmentSmalltypeDTO{}
			_ = s.xmlUtil.ParseXMLToModel(*one.LedgerCase, &baseEquipmentSmalltypeDto.XmlTypeDto)
			if baseEquipmentSmalltypeDto.ObjectModelLedger != nil {
				for _, model := range baseEquipmentSmalltypeDto.ObjectModelLedger {
					switch model.Name {
					case "RatedVoltage":
						vo.RatedVoltage, _ = strconv.ParseFloat(model.Mrid, 64)
					case "RatedCapacityUnit":
						vo.RatedVoltageUnit = model.Mrid
					case "RatedCurrent":
						vo.RatedCurrent, _ = strconv.ParseFloat(model.Mrid, 64)
					case "RatedCurrentUnit":
						vo.RatedCurrentUnit = model.Mrid
					}
				}
			}
		}
		// 8. 是否出线开关
		if one.Mrid == switchDTO.ID {
			vo.IsOutputSwitch = true
			if one.Active != nil {
				vo.SecondActive = *one.Active == 1
			}
		}
		res = append(res, vo)
	}

	return res, nil
}

// containSwitch 判断设备列表中是否包含指定ID的开关
func (s queryEquipmentService) containSwitch(oneEquipments []*tbaseequipment.TBaseEquipment, switchDTO *api.NodeDTO) bool {
	for _, eq := range oneEquipments {
		if switchDTO.ID == eq.Mrid {
			return true
		}
	}
	return false
}

func (s queryEquipmentService) QueryCourtsScuId(c *gin.Context, courtsId string) ([]*string, error) {
	if courtsId == "" {
		return []*string{}, nil
	}
	scuEquipmentTypeIds := []int64{20003}
	scuSmallTypeIds := []int64{100090}
	equipments, _ := s.repo.QueryCourtsScuId(c, courtsId, scuEquipmentTypeIds, scuSmallTypeIds)
	if equipments == nil || len(equipments) == 0 {
		return []*string{}, nil
	}
	var res []*string
	for _, eq := range equipments {
		res = append(res, &eq.Mrid)
	}
	return res, nil
}

func (s queryEquipmentService) ListAllBindSecondEquipment(c *gin.Context, dto equipment.BindSecondFeederDTO) ([]*equipment.BindSecondEquipmentVO, error) {
	feederMrids := dto.FeederMrids
	if feederMrids == nil || len(feederMrids) == 0 {
		return []*equipment.BindSecondEquipmentVO{}, nil
	}
	equipments, _ := s.repo.ListAllBindSecondEquipment(c, feederMrids)
	if equipments == nil || len(equipments) == 0 {
		log.Info("查询绑定的二次设备为空")
		return []*equipment.BindSecondEquipmentVO{}, nil
	}
	var res []*equipment.BindSecondEquipmentVO
	for _, eq := range equipments {
		bindSecondEquipment := &equipment.BindSecondEquipmentVO{
			Mrid:                eq.Mrid,
			SecondEquipmentMrid: *eq.RtuMrid,
			Name:                eq.Name,
			EquipmentSmalltype:  eq.EquipmentSmalltype,
			EquipmentType:       eq.EquipmentType,
		}
		objectModelLedger := eq.ObjectCase
		baseEquipmentSmalltypeDto := &equipment.BaseEquipmentSmalltypeDTO{}
		if objectModelLedger != nil && *objectModelLedger != "" {
			_ = s.xmlUtil.ParseXMLToModel(*objectModelLedger, &baseEquipmentSmalltypeDto.XmlTypeDto)
			// 2. 过滤测点（只保留 display = true） ← 你要补的核心
			s.filterPoint(baseEquipmentSmalltypeDto)
			bindSecondEquipment.ObjectModelAnalog = baseEquipmentSmalltypeDto.ObjectModelAnalog
			bindSecondEquipment.ObjectModelDigital = baseEquipmentSmalltypeDto.ObjectModelDigital
			bindSecondEquipment.ObjectModelAccumulate = baseEquipmentSmalltypeDto.ObjectModelAccumulate
			bindSecondEquipment.ObjectModelControl = baseEquipmentSmalltypeDto.ObjectModelControl
			bindSecondEquipment.ObjectModelSetting = baseEquipmentSmalltypeDto.ObjectModelSetting
		}
		res = append(res, bindSecondEquipment)
	}
	return res, nil
}

// filterPoint 过滤点：只保留 display = true 的测点
func (s queryEquipmentService) filterPoint(dto *equipment.BaseEquipmentSmalltypeDTO) {
	if dto == nil {
		return
	}

	// 过滤 遥测（模拟量）
	dto.ObjectModelAnalog = s.filterDisplay(dto.ObjectModelAnalog)

	// 过滤 遥信（数字量）
	dto.ObjectModelDigital = s.filterDisplay(dto.ObjectModelDigital)

	// 过滤 遥脉（累加量）
	dto.ObjectModelAccumulate = s.filterDisplay(dto.ObjectModelAccumulate)

	// 过滤 遥控（控制量）
	dto.ObjectModelControl = s.filterDisplay(dto.ObjectModelControl)

	// 过滤 遥调（参数下装）
	dto.ObjectModelSetting = s.filterDisplay(dto.ObjectModelSetting)
}

// filterDisplay 真正的过滤逻辑：只保留 display == true
func (s queryEquipmentService) filterDisplay(list []*common.ModelXML) []*common.ModelXML {
	if len(list) == 0 {
		return list
	}

	result := make([]*common.ModelXML, 0)
	for _, item := range list {
		if item.Display != nil && *item.Display {
			result = append(result, item)
		}
	}
	return result
}

func (s queryEquipmentService) QuerySeconEquipmentHaveOne(c *gin.Context, dto equipment.QueryEquipmentDTO) ([]*tbaseequipment.TBaseEquipment, error) {
	return s.repo.QuerySeconEquipmentHaveOne(c, dto)
}

func (s queryEquipmentService) QueryAllMicroSwitch(c *gin.Context, dto equipment.QueryEquipmentDTO) ([]*tbaseequipment.TBaseEquipment, error) {
	switchType, _ := s.srv.Store().EquipmentSmallTypeRepository().GetOneByAliasName(c, "PMCCB")
	if switchType == nil {
		log.Info("系统未查询到PMCCB设备类型，请检查！")
		return []*tbaseequipment.TBaseEquipment{}, nil
	}
	dto.EquipmentSmallType = &switchType.ID
	return s.repo.QueryAllMicroSwitch(c, dto)
}

func (s queryEquipmentService) PageOneNoParent(c *gin.Context, dto equipment.QueryEquipmentDTO) ([]*equipment.EquipmentPageVO, int, error) {
	equipmentTypes, _ := s.srv.Store().EquipmentTypeRepository().GetEquipmentTypeIds(c, 1)
	if equipmentTypes == nil || len(equipmentTypes) == 0 {
		log.Info("系统未查询到设备类型，请检查！")
		return []*equipment.EquipmentPageVO{}, 0, nil
	}
	equipmentTypesList := make([]int64, len(equipmentTypes))
	for i, v := range equipmentTypes {
		equipmentTypesList[i] = int64(v.ID)
	}
	return s.repo.PageOneNoParent(c, dto, equipmentTypesList)
}

func (s queryEquipmentService) DeleteEquipmentPartPoint(c *gin.Context, dto equipment.DeleteEquipmentPartPointDTO) (bool, error) {
	equipmentMrids := dto.EquipmentMrids
	smalltypeDto := dto.BaseEquipmentSmalltypeDTO
	if equipmentMrids == nil || len(equipmentMrids) == 0 {
		log.Info("设备Mrid为空")
		return false, nil
	}
	objectModel, _ := s.xmlUtil.TypeToObjectModel(&smalltypeDto.XmlTypeDto)
	equipments, _ := s.repo.ListEquipmentByMrids(c, equipmentMrids)
	deleteRes, _ := s.srv.EquipmentService().DeletePointByMrids(c, equipmentMrids)
	if deleteRes {
		res, _ := s.repo.UpdateObjectModel(c, objectModel, equipmentMrids)
		if res {
			go func() {
				for _, eq := range equipments {
					tempFlag := true
					addEq := equipment.AddEquipmentAndCase{
						BaseEquipmentSmalltypeDto: smalltypeDto,
						Equipment:                 *eq,
						AddPointFlag:              &tempFlag,
					}
					_, _ = s.srv.EquipmentService().AutoAddAcqScadaSync(c, addEq)
				}
			}()
		}
	}
	return true, nil
}

func (s queryEquipmentService) QueryTerminalSecondLedger(c *gin.Context, dto equipment.QueryEquipmentDTO) ([]*equipment.TerminalSecondLedgerVO, error) {
	list := make([]*equipment.TerminalSecondLedgerVO, 0)
	equipmentTypesRes, _ := s.srv.Store().EquipmentTypeRepository().GetEquipmentTypeIds(c, 1)
	equipmentTwoTypesRes, _ := s.srv.Store().EquipmentTypeRepository().GetEquipmentTypeIds(c, 2)
	equipmentTypes := make([]int64, len(equipmentTypesRes))
	equipmentTwoTypes := make([]int64, len(equipmentTwoTypesRes))
	for i, v := range equipmentTypesRes {
		equipmentTypes[i] = int64(v.ID)
	}
	for i, v := range equipmentTwoTypesRes {
		equipmentTwoTypes[i] = int64(v.ID)
	}
	equipmentPageVOS, _ := s.repo.QueryTerminalSecondLedger(c, dto, equipmentTwoTypes)
	if equipmentPageVOS == nil || len(equipmentPageVOS) == 0 {
		return list, nil
	}
	equipmentPageVOMap := make(map[string]*equipment.EquipmentPageVO)
	for _, v := range equipmentPageVOS {
		equipmentPageVOMap[v.Mrid] = v
	}
	terminalSecondLedgerVOS, _ := s.repo.QueryTerminalOneLedger(c, dto, equipmentTypes)
	// 7. 构建Redis查询键
	equipmentKeys := make(map[string]bool)
	for _, v := range terminalSecondLedgerVOS {
		equipmentKeys["iot_api:device:active:"+v.TerminalEquipmentId] = true
	}
	redisKeys := make([]string, 0)
	for key := range equipmentKeys {
		redisKeys = append(redisKeys, key)
	}
	data2Map, _ := utils.PipGetData2Map(c, s.redisCli.Client, redisKeys)
	for _, vo := range terminalSecondLedgerVOS {
		// 1. 从 redisMap 中获取设备状态 active
		redisKey := fmt.Sprintf("iot_api:device:active:%s", vo.TerminalEquipmentId)
		if val, ok := data2Map[redisKey]; ok {
			vo.Active = val == "1" // 值为1则设置为true
		}

		// 2. 从 equipmentPageVOMap 中补充名称、类型名称
		if eq, ok := equipmentPageVOMap[vo.TerminalEquipmentId]; ok {
			vo.TerminalEquipmentName = eq.Name
			vo.SecondEquipmentTypeName = eq.EquipmentTypeDescription
			vo.SecondEquipmentSmallTypeName = eq.EquipmentSmallTypeDescription
		}

		// 添加到结果集
		list = append(list, vo)
	}
	return list, nil
}

func (s queryEquipmentService) QueryPhotovoltaicCapacity(c *gin.Context, radioAreaMrid string, mrid string) (float64, error) {
	if mrid == "" && radioAreaMrid == "" {
		return 0.0, errors.WithCode(code.ErrBusinessCode, "传参不能为空")
	}
	query := s.srv.Store().GetGORMDB().WithContext(c).Model(tbaseequipment.TBaseEquipment{}).Where("equipment_type = ?", PhotovoltaicTypeId)
	if mrid != "" {
		query = query.Where("mrid = ?", mrid)
	}
	if radioAreaMrid != "" {
		query = query.Where("radio_area_mrid = ?", radioAreaMrid)
	}
	var equipments []*tbaseequipment.TBaseEquipment
	// 必须传 &equipments：GORM 内部对参数做 reflect.MakeSlice 后回写，
	// 传切片值（nil slice）会得到 unaddressable value 并 panic：
	//   reflect: reflect.Value.Set using unaddressable value
	err := query.Find(&equipments).Error
	if err != nil {
		return 0.0, err
	}
	//解析xml文件
	var capacity float64
	if len(equipments) > 0 {
		for _, baseEquipment := range equipments {
			// 解析XML模板文件获取额定电流
			xmlModelUtil := common.NewXmlModelUtil()
			baseEquipmentSmalltypeDto := &common.XmlTypeDto{}
			err := xmlModelUtil.ParseXMLToModel(*baseEquipment.LedgerCase, baseEquipmentSmalltypeDto)
			if err == nil && baseEquipmentSmalltypeDto.ObjectModelLedger != nil {
				for _, modelXML := range baseEquipmentSmalltypeDto.ObjectModelLedger {
					if modelXML.Name == "RatedCapacity" {
						if ratedCapacityStr := modelXML.Mrid; ratedCapacityStr != "" {
							if ratedCapacity, err := strconv.ParseFloat(ratedCapacityStr, 64); err == nil {
								capacity += ratedCapacity
							}
						}
						break
					}
				}
			}
		}
	}
	return capacity, nil
}
