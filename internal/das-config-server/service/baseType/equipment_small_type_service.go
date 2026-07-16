package baseType

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/equipment"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipmentsmalltype"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
	"sort"
	"strconv"
	"sync"
)

type equipmentSmallTypeService struct {
	repo          store.EquipmentSmallTypeRepository
	repoEquipment store.EquipmentRepository
	xmlModelUtil  *common.XmlModelUtil
	srv           srv_interface.Service
}

func NewEquipmentSmallTypeService(srv srv_interface.Service) srv_interface.EquipmentSmallTypeService {
	return &equipmentSmallTypeService{
		repo:          srv.Store().EquipmentSmallTypeRepository(),
		repoEquipment: srv.Store().EquipmentRepository(),
		xmlModelUtil:  common.NewXmlModelUtil(),
		srv:           srv,
	}
}

func (s equipmentSmallTypeService) ListByEquipmentType(c *gin.Context, equipmentType string, keyword string) ([]*equipment.BaseEquipmentSmalltypeDTO, error) {
	var etype int64
	if equipmentType != "" {
		etype, _ = strconv.ParseInt(equipmentType, 10, 64)
	}
	res, err := s.repo.ListByEquipmentType(c, etype, keyword)
	if err != nil {
		return nil, err
	}
	var equipmentTypeDTOList []*equipment.BaseEquipmentSmalltypeDTO
	for _, v := range res {
		equipmentTypeDTO := &equipment.BaseEquipmentSmalltypeDTO{
			Id:             v.ID,
			Name:           v.Name,
			Description:    v.Description,
			AliasName:      v.AliasName,
			PathName:       v.PathName,
			PathAliasName:  v.PathAliasName,
			AttributeModel: v.AttributeModel,
			EquipmentType:  v.EquipmentType,
			PsrtypeId:      v.PsrtypeID,
			ShapeType:      v.ShapeType,
		}
		objectDto := &common.XmlTypeDto{}
		ledgerDto := &common.XmlTypeDto{}
		err = s.xmlModelUtil.ParseXMLToModel(v.LedgerModel, ledgerDto)
		equipmentTypeDTO.ObjectModelLedger = ledgerDto.ObjectModelLedger
		err = s.xmlModelUtil.ParseXMLToModel(v.ObjectModel, objectDto)
		equipmentTypeDTO.ObjectModelAnalog = objectDto.ObjectModelAnalog
		equipmentTypeDTO.ObjectModelAnalog = objectDto.ObjectModelAnalog
		equipmentTypeDTO.ObjectModelCalculate = objectDto.ObjectModelCalculate
		equipmentTypeDTO.ObjectModelControl = objectDto.ObjectModelControl
		equipmentTypeDTO.ObjectModelDigital = objectDto.ObjectModelDigital
		equipmentTypeDTO.ObjectModelSetting = objectDto.ObjectModelSetting
		equipmentTypeDTO.ObjectModelStatics = objectDto.ObjectModelStatics
		equipmentTypeDTOList = append(equipmentTypeDTOList, equipmentTypeDTO)
	}
	return equipmentTypeDTOList, nil
}

func (s equipmentSmallTypeService) Add(context *gin.Context, dto *equipment.BaseEquipmentSmalltypeDTO) (bool, error) {
	equipmentSmallType := &tbaseequipmentsmalltype.TBaseEquipmentSmalltype{}
	maxId, _ := s.repo.GetMaxId(context)
	var newId int64
	if maxId != nil {
		newId = maxId.ID + 1
	} else {
		newId = 10001
	}
	equipmentSmallType.ID = newId
	equipmentSmallType.Name = dto.Name
	equipmentSmallType.Description = dto.Description
	equipmentSmallType.AliasName = dto.AliasName
	equipmentSmallType.PathName = dto.PathName
	equipmentSmallType.PathAliasName = dto.PathAliasName
	equipmentSmallType.EquipmentType = dto.EquipmentType
	equipmentSmallType.AttributeModel = dto.AttributeModel
	equipmentSmallType.PsrtypeID = dto.PsrtypeId
	equipmentSmallType.ShapeType = dto.ShapeType
	objectDto := &common.XmlTypeDto{}
	objectDto.ObjectModelAccumulate = dto.ObjectModelAccumulate
	objectDto.ObjectModelAnalog = dto.ObjectModelAnalog
	objectDto.ObjectModelAnalog = dto.ObjectModelAnalog
	objectDto.ObjectModelCalculate = dto.ObjectModelCalculate
	objectDto.ObjectModelControl = dto.ObjectModelControl
	objectDto.ObjectModelDigital = dto.ObjectModelDigital
	objectDto.ObjectModelLedger = dto.ObjectModelLedger
	objectDto.ObjectModelSetting = dto.ObjectModelSetting
	objectDto.ObjectModelStatics = dto.ObjectModelStatics
	if objectDto != nil {
		res, err := s.xmlModelUtil.TypeToObjectModel(objectDto)
		if err != nil {
			return false, err
		}
		resL, err := s.xmlModelUtil.TypeLedgerModel(objectDto)
		equipmentSmallType.ObjectModel = res
		equipmentSmallType.LedgerModel = resL
	}
	return s.repo.Add(context, equipmentSmallType)
}

// 同步中的设备小类ID集合（线程安全）
var (
	// SMALLTYPE_CURRENTMODEL_OBJECT 正在同步对象模型的设备小类ID集合
	SMALLTYPE_CURRENTMODEL_OBJECT = &sync.Map{}
	// SMALLTYPE_CURRENTMODEL_LEDGER 正在同步台账模型的设备小类ID集合
	SMALLTYPE_CURRENTMODEL_LEDGER = &sync.Map{}
)

func (s equipmentSmallTypeService) Update(context *gin.Context, dto *equipment.BaseEquipmentSmalltypeDTO) (bool, error) {
	id := dto.Id

	// 检查是否正在同步中
	if _, exists := SMALLTYPE_CURRENTMODEL_OBJECT.Load(id); exists {
		return false, fmt.Errorf("该设备正在同步中请稍后重试！")
	}
	if _, exists := SMALLTYPE_CURRENTMODEL_LEDGER.Load(id); exists {
		return false, fmt.Errorf("该设备正在同步中请稍后重试！")
	}
	// 获取旧的设备小类信息
	baseEquipmentSmalltypeOld, err := s.repo.GetOneById(context, id)
	if err != nil {
		return false, fmt.Errorf("获取设备小类信息失败: %w", err)
	}
	equipmentSmallType := &tbaseequipmentsmalltype.TBaseEquipmentSmalltype{}
	equipmentSmallType.ID = dto.Id
	equipmentSmallType.Name = dto.Name
	equipmentSmallType.Description = dto.Description
	equipmentSmallType.AliasName = dto.AliasName
	equipmentSmallType.PathName = dto.PathName
	equipmentSmallType.PathAliasName = dto.PathAliasName
	equipmentSmallType.EquipmentType = dto.EquipmentType
	equipmentSmallType.AttributeModel = dto.AttributeModel
	equipmentSmallType.PsrtypeID = dto.PsrtypeId
	equipmentSmallType.ShapeType = dto.ShapeType
	objectDto := &common.XmlTypeDto{}
	objectDto.ObjectModelAccumulate = dto.ObjectModelAccumulate
	objectDto.ObjectModelAnalog = dto.ObjectModelAnalog
	objectDto.ObjectModelAnalog = dto.ObjectModelAnalog
	objectDto.ObjectModelCalculate = dto.ObjectModelCalculate
	objectDto.ObjectModelControl = dto.ObjectModelControl
	objectDto.ObjectModelDigital = dto.ObjectModelDigital
	objectDto.ObjectModelLedger = dto.ObjectModelLedger
	objectDto.ObjectModelSetting = dto.ObjectModelSetting
	objectDto.ObjectModelStatics = dto.ObjectModelStatics
	var objectModelNew, ledgerModelNew string
	if objectDto != nil {
		res, err := s.xmlModelUtil.TypeToObjectModel(objectDto)
		if err != nil {
			return false, err
		}
		resL, err := s.xmlModelUtil.TypeLedgerModel(objectDto)
		if err != nil {
			return false, err
		}
		objectModelNew = res
		ledgerModelNew = resL
		equipmentSmallType.ObjectModel = res
		equipmentSmallType.LedgerModel = resL
	}
	// 更新设备小类
	save, err := s.repo.Update(context, equipmentSmallType)
	if err != nil {
		return false, err
	}
	// 台账模型变更时，异步同步设备台账
	if ledgerModelNew != baseEquipmentSmalltypeOld.LedgerModel {
		SMALLTYPE_CURRENTMODEL_LEDGER.Store(id, true)
		go s.syncLedgerModel(context, id, ledgerModelNew, dto)
	}
	// 对象模型变更时，异步同步设备点表
	if objectModelNew != baseEquipmentSmalltypeOld.ObjectModel {
		SMALLTYPE_CURRENTMODEL_OBJECT.Store(id, true)
		go s.syncObjectModel(context, id, objectModelNew, dto)
	}
	return save, nil
}

// syncLedgerModel 同步台账模型到设备
func (s equipmentSmallTypeService) syncLedgerModel(context *gin.Context, id int64, ledgerModelNew string, dto *equipment.BaseEquipmentSmalltypeDTO) {
	defer SMALLTYPE_CURRENTMODEL_LEDGER.Delete(id)

	// 查询该设备小类下的所有设备
	equipmentList, err := s.repoEquipment.GetListByType(context, nil, &id)
	if err != nil {
		log.Error(fmt.Sprintf("查询设备小类%d下设备失败: %v", id, err))
		return
	}

	if len(equipmentList) == 0 {
		log.Error(fmt.Sprintf("设备小类%d下无设备，无需更新设备台账！", id))
		return
	}

	log.Info(fmt.Sprintf("-------设备小类%d下设备台账更新开始！设备总数为：%d------", id, len(equipmentList)))

	record := 0
	for _, equip := range equipmentList {
		ledgerModel := s.checkLedgerModel(ledgerModelNew, equip.LedgerCase)
		log.Info(fmt.Sprintf("%s,%s开始！", equip.Mrid, ledgerModel))

		// 更新设备台账
		equip.LedgerCase = &ledgerModel
		flag := int64(1)
		equip.LedgerCaseFlag = &flag
		_, err := s.repoEquipment.UpdateEquipment(context, equip)
		if err != nil {
			log.Error(fmt.Sprintf("设备%s更新失败！", equip.Mrid))
		}

		record++
		log.Info(fmt.Sprintf("-----已更新设备%d个，剩余%d个设备---------------", record, len(equipmentList)-record))
	}

	log.Info(fmt.Sprintf("设备台账:%d,更新已经完成！,共更新设备数：%d，", id, len(equipmentList)))
}

// syncObjectModel 同步对象模型到设备（点表）
func (s equipmentSmallTypeService) syncObjectModel(context *gin.Context, id int64, objectModelNew string, dto *equipment.BaseEquipmentSmalltypeDTO) {
	defer SMALLTYPE_CURRENTMODEL_OBJECT.Delete(id)

	// 查询该设备小类下的所有设备
	equipmentList, err := s.repoEquipment.GetListByType(context, nil, &id)
	if err != nil {
		log.Error(fmt.Sprintf("查询设备小类%d下设备失败: %v", id, err))
		return
	}

	if len(equipmentList) == 0 {
		log.Error(fmt.Sprintf("设备小类%d下无设备，无需更新设备点表！", id))
		return
	}

	log.Info(fmt.Sprintf("-------设备小类%d下设备点表更新开始！设备总数为：%d------", id, len(equipmentList)))

	record := 0
	addPointFlag := true
	var equipmentSmallTypesDTU []*tbaseequipmentsmalltype.TBaseEquipmentSmalltype
	s.srv.Store().GetGORMDB().Model(&tbaseequipmentsmalltype.TBaseEquipmentSmalltype{}).Where("alias_name like ?", "%DTU%").Find(&equipmentSmallTypesDTU)
	mapDTUType := make(map[int64]*tbaseequipmentsmalltype.TBaseEquipmentSmalltype)
	if equipmentSmallTypesDTU != nil && len(equipmentSmallTypesDTU) > 0 {
		for _, smalltype := range equipmentSmallTypesDTU {
			mapDTUType[smalltype.ID] = smalltype
		}
	}
	for _, equip := range equipmentList {
		// 如果是一次设备类型，如果是馈线断路器.
		if equip.EquipmentClass != nil && *equip.EquipmentClass == 1 {
			if equip.EquipmentType != nil && *equip.EquipmentType == 10007 {
				// 断路器，不需要需要更新对象模型
				// 如果不是塑壳，而是其他断路器，跳过流程
				if !(*equip.EquipmentSmalltype == 100060 || *equip.EquipmentSmalltype == 100061) {
					continue
				}
			}
		} else if equip.EquipmentClass != nil && *equip.EquipmentClass == 2 {
			// 判断是否是DTU设备/FTU设备
			if equip.EquipmentType != nil && (*equip.EquipmentType == 20004 || *equip.EquipmentType == 20005 || mapDTUType[*equip.EquipmentSmalltype] != nil) {
				//查询所有绑定了改设备的一次设备
				var equipmentOnes []*tbaseequipment.TBaseEquipment
				s.srv.Store().GetGORMDB().Model(&tbaseequipment.TBaseEquipment{}).Where("parent_mrid = ?", equip.Mrid).Where("equipment_class = ?", 1).Find(&equipmentOnes)
				if equipmentOnes != nil && len(equipmentOnes) > 0 {
					//更新所有一次设备的采集点点表
					go func() {
						for _, equipmentOne := range equipmentOnes {
							addEquipmentAndCaseOne := equipment.AddEquipmentAndCase{
								Equipment:                 *equipmentOne,
								BaseEquipmentSmalltypeDto: *dto,
								AddPointFlag:              &addPointFlag,
							}
							_, _ = s.srv.EquipmentService().DeletePointByModelCase(context, equipmentOne.Mrid)
							resAdd, _ := s.srv.EquipmentService().AutoAddAcqScadaSync(context, addEquipmentAndCaseOne)
							if !resAdd {
								log.Infof("生成设备：%s 设备点表失败 ", equipmentOne.Mrid)
							}
							log.Infof("一次设备：%s 关联二次设备：%s", equipmentOne.Mrid, equip.Mrid)
						}
					}()
				}
			}
		}
		// 更新设备对象模型
		equip.ObjectCase = &objectModelNew
		addEquipmentCase := equipment.AddEquipmentAndCase{
			Equipment:                 *equip,
			BaseEquipmentSmalltypeDto: *dto,
			AddPointFlag:              &addPointFlag,
		}
		_, err := s.repoEquipment.UpdateEquipment(context, equip)
		if err != nil {
			log.Error(fmt.Sprintf("设备%s对象模型更新失败！", equip.Mrid))
		}
		// 删除设备SCADA点表
		_, err = s.srv.EquipmentService().DeleteScadaByMrid(context, equip.Mrid)
		if err != nil {
			return
		}
		// 自动添加设备点表
		_, _ = s.srv.EquipmentService().AutoAddAcqScadaSync(context, addEquipmentCase)
		record++
		log.Info(fmt.Sprintf("-----已更新设备%d个，剩余%d个设备---------------", record, len(equipmentList)-record))
	}

	log.Info(fmt.Sprintf("设备点表:%d,更新已经完成！,共更新设备数：%d，", id, len(equipmentList)))
}

// checkLedgerModel 检查并处理台账模型
func (s equipmentSmallTypeService) checkLedgerModel(ledgerModelNew string, ledgerCase *string) string {
	// 如果旧台账为空，直接返回新台账
	if ledgerCase == nil || *ledgerCase == "" {
		return ledgerModelNew
	}
	ledgerModelOld := *ledgerCase

	// 如果新台账为空，返回旧台账
	if ledgerModelNew == "" {
		return ledgerModelOld
	}

	// 解析新旧台账模型
	ledgerDtoNew := &common.XmlTypeDto{}
	ledgerDtoOld := &common.XmlTypeDto{}

	if err := s.xmlModelUtil.ParseXMLToModel(ledgerModelNew, ledgerDtoNew); err != nil {
		// 解析失败，返回新台账
		return ledgerModelNew
	}

	if err := s.xmlModelUtil.ParseXMLToModel(ledgerModelOld, ledgerDtoOld); err != nil {
		// 解析失败，返回新台账
		return ledgerModelNew
	}

	modelXMLListNew := ledgerDtoNew.ObjectModelLedger
	modelXMLListOld := ledgerDtoOld.ObjectModelLedger

	// 新旧台账模版都不为空时才进行合并
	var modelXMLList []*common.ModelXML

	if len(modelXMLListOld) == 0 {
		modelXMLList = append(modelXMLList, modelXMLListNew...)
	} else if len(modelXMLListNew) == 0 {
		modelXMLList = append(modelXMLList, modelXMLListOld...)
	} else {
		// 构建旧台账map（key为name，过滤掉name为空的）
		ledgerMapOld := make(map[string]*common.ModelXML)
		for _, model := range modelXMLListOld {
			if model != nil && model.Name != "" {
				ledgerMapOld[model.Name] = model
			}
		}

		// 以新模版为基准，保留同名的并且有值的旧字段，新增新字段
		for _, modelNew := range modelXMLListNew {
			if modelNew == nil {
				continue
			}

			if modelOld, exists := ledgerMapOld[modelNew.Name]; exists && modelOld != nil {
				// 同名字段存在，检查旧字段是否有mrid值
				if modelOld.Mrid != "" {
					// 保留旧字段（有值）
					modelXMLList = append(modelXMLList, modelOld)
				} else {
					// 使用新字段
					modelXMLList = append(modelXMLList, modelNew)
				}
			} else {
				// 新增字段
				modelXMLList = append(modelXMLList, modelNew)
			}
		}
	}

	// 按ModelIndex排序
	sort.Slice(modelXMLList, func(i, j int) bool {
		return modelXMLList[i].ModelIndex < modelXMLList[j].ModelIndex
	})

	// 构建合并后的台账DTO
	ledgerDto := &common.XmlTypeDto{
		ObjectModelLedger: modelXMLList,
	}

	// 转换为XML字符串
	ledgerModel, err := s.xmlModelUtil.SmalltypeToLedgerModel(ledgerDto)
	if err != nil {
		// 转换失败，返回新台账
		return ledgerModelNew
	}

	return ledgerModel
}

func (s equipmentSmallTypeService) Delete(context *gin.Context, mrid string) (bool, error) {
	id, _ := strconv.ParseInt(mrid, 10, 64)
	return s.repo.Delete(context, id)
}

func (s equipmentSmallTypeService) BatchDelete(context *gin.Context, list []int64) (bool, error) {
	return s.repo.BatchDelete(context, list)
}

func (s equipmentSmallTypeService) List(context *gin.Context) ([]*tbaseequipmentsmalltype.TBaseEquipmentSmalltype, error) {
	return s.repo.List(context)
}

func (s equipmentSmallTypeService) QueryModelByid(context *gin.Context, id string) (*equipment.BaseEquipmentSmalltypeDTO, error) {
	idNew, _ := strconv.ParseInt(id, 10, 64)
	res, err := s.repo.GetOneById(context, idNew)
	if err != nil {
		return nil, err
	}
	if res == nil {
		log.Error(fmt.Sprintf("设备小类%d不存在！", id))
		return nil, nil
	}
	equipmentTypeDTO := &equipment.BaseEquipmentSmalltypeDTO{}
	equipmentTypeDTO.Id = res.ID
	equipmentTypeDTO.Name = res.Name
	equipmentTypeDTO.AliasName = res.AliasName
	equipmentTypeDTO.PathName = res.PathName
	equipmentTypeDTO.PathAliasName = res.PathAliasName
	equipmentTypeDTO.AttributeModel = res.AttributeModel
	equipmentTypeDTO.Description = res.Description
	equipmentTypeDTO.EquipmentType = res.EquipmentType
	equipmentTypeDTO.PsrtypeId = res.PsrtypeID
	equipmentTypeDTO.ShapeType = res.ShapeType
	objectDto := &common.XmlTypeDto{}
	ledgerDto := &common.XmlTypeDto{}
	err = s.xmlModelUtil.ParseXMLToModel(res.ObjectModel, objectDto)
	if err != nil {
		return nil, err
	}
	err = s.xmlModelUtil.ParseXMLToModel(res.LedgerModel, ledgerDto)
	if err != nil {
		return nil, err
	}
	equipmentTypeDTO.ObjectModelAnalog = objectDto.ObjectModelAnalog
	equipmentTypeDTO.ObjectModelCalculate = objectDto.ObjectModelCalculate
	equipmentTypeDTO.ObjectModelControl = objectDto.ObjectModelControl
	equipmentTypeDTO.ObjectModelDigital = objectDto.ObjectModelDigital
	equipmentTypeDTO.ObjectModelLedger = ledgerDto.ObjectModelLedger
	equipmentTypeDTO.ObjectModelSetting = objectDto.ObjectModelSetting
	equipmentTypeDTO.ObjectModelSetting = objectDto.ObjectModelSetting
	equipmentTypeDTO.ObjectModelStatics = objectDto.ObjectModelStatics
	return equipmentTypeDTO, nil
}

func (s equipmentSmallTypeService) ListByEquipmentClass(context *gin.Context, class string) ([]equipment.BaseEquipmentSmalltypeDTO, error) {
	intClass, _ := strconv.ParseInt(class, 10, 64)
	res, err := s.repo.ListByEquipmentClass(context, intClass)
	if err != nil {
		return nil, err
	}
	// 初始化为空数组而不是nil
	var equipmentTypeDTOList = make([]equipment.BaseEquipmentSmalltypeDTO, 0)
	for _, v := range res {
		equipmentTypeDTO := &equipment.BaseEquipmentSmalltypeDTO{
			Id:             v.ID,
			Name:           v.Name,
			Description:    v.Description,
			AliasName:      v.AliasName,
			PathName:       v.PathName,
			PathAliasName:  v.PathAliasName,
			AttributeModel: v.AttributeModel,
			EquipmentType:  v.EquipmentType,
			PsrtypeId:      v.PsrtypeID,
			ShapeType:      v.ShapeType,
		}
		objectDto := &common.XmlTypeDto{}
		ledgerDto := &common.XmlTypeDto{}
		err = s.xmlModelUtil.ParseXMLToModel(v.LedgerModel, ledgerDto)
		equipmentTypeDTO.ObjectModelLedger = ledgerDto.ObjectModelLedger
		err = s.xmlModelUtil.ParseXMLToModel(v.ObjectModel, objectDto)
		equipmentTypeDTO.ObjectModelAnalog = objectDto.ObjectModelAnalog
		equipmentTypeDTO.ObjectModelAnalog = objectDto.ObjectModelAnalog
		equipmentTypeDTO.ObjectModelCalculate = objectDto.ObjectModelCalculate
		equipmentTypeDTO.ObjectModelControl = objectDto.ObjectModelControl
		equipmentTypeDTO.ObjectModelDigital = objectDto.ObjectModelDigital
		equipmentTypeDTO.ObjectModelSetting = objectDto.ObjectModelSetting
		equipmentTypeDTO.ObjectModelStatics = objectDto.ObjectModelStatics
		equipmentTypeDTOList = append(equipmentTypeDTOList, *equipmentTypeDTO)
	}
	return equipmentTypeDTOList, nil
}

func (s equipmentSmallTypeService) ListNew(context *gin.Context, equipmentType string, keyword string, class string) ([]*tbaseequipmentsmalltype.TBaseEquipmentSmalltype, error) {
	var etype int64
	if equipmentType != "" {
		etype, _ = strconv.ParseInt(equipmentType, 10, 64)
	}
	var eclass int64
	if class != "" {
		eclass, _ = strconv.ParseInt(class, 10, 64)
	}
	return s.repo.ListNew(context, etype, keyword, eclass)

}

func (s equipmentSmallTypeService) Page(context *gin.Context, dto equipment.EquipmentSmallTypeQueryDTO) ([]equipment.BaseEquipmentSmalltypeDTO, int, error) {
	res, total, err := s.repo.Page(context, dto)
	if err != nil {
		return nil, 0, err
	}
	// 初始化为空数组而不是nil
	var equipmentTypeDTOList = make([]equipment.BaseEquipmentSmalltypeDTO, 0)
	for _, v := range res {
		equipmentTypeDTO := &equipment.BaseEquipmentSmalltypeDTO{
			Id:             v.ID,
			Name:           v.Name,
			Description:    v.Description,
			AliasName:      v.AliasName,
			PathName:       v.PathName,
			PathAliasName:  v.PathAliasName,
			AttributeModel: v.AttributeModel,
			EquipmentType:  v.EquipmentType,
			PsrtypeId:      v.PsrtypeID,
			ShapeType:      v.ShapeType,
		}
		objectDto := &common.XmlTypeDto{}
		ledgerDto := &common.XmlTypeDto{}
		err = s.xmlModelUtil.ParseXMLToModel(v.LedgerModel, ledgerDto)
		equipmentTypeDTO.ObjectModelLedger = ledgerDto.ObjectModelLedger
		err = s.xmlModelUtil.ParseXMLToModel(v.ObjectModel, objectDto)
		equipmentTypeDTO.ObjectModelAnalog = objectDto.ObjectModelAnalog
		equipmentTypeDTO.ObjectModelAnalog = objectDto.ObjectModelAnalog
		equipmentTypeDTO.ObjectModelCalculate = objectDto.ObjectModelCalculate
		equipmentTypeDTO.ObjectModelControl = objectDto.ObjectModelControl
		equipmentTypeDTO.ObjectModelDigital = objectDto.ObjectModelDigital
		equipmentTypeDTO.ObjectModelSetting = objectDto.ObjectModelSetting
		equipmentTypeDTO.ObjectModelStatics = objectDto.ObjectModelStatics
		equipmentTypeDTOList = append(equipmentTypeDTOList, *equipmentTypeDTO)
	}
	return equipmentTypeDTOList, int(total), nil
}

func (s equipmentSmallTypeService) IsUsedOfSmallType(context *gin.Context, mrid string) (bool, error) {
	id, _ := strconv.ParseInt(mrid, 10, 64)
	return s.repo.IsUsedOfSmallType(context, id)
}
