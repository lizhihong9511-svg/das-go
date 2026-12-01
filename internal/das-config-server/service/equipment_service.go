package service

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/api/equipment"
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqcch"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqrtu"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseelectricityuser"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseelectricityusertype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipmentsmalltype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipmenttype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasefeeder"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseradioarea"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseregion"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasestation"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasesubregion"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasevoltagebase"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadadd"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadaset"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayc"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayk"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayx"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayxalarm"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/code"
	pkgCommon "git.utapp.cn/das-go/internal/pkg/common"
	"git.utapp.cn/das-go/internal/pkg/locale"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
	"sort"
	"strconv"
	"strings"
	"time"
)

type equipmentService struct {
	repo     store.EquipmentRepository
	repoType store.EquipmentTypeRepository
	srv      srv_interface.Service
	xmlUtil  common.XmlModelUtil
}

func newEquipmentService(srv srv_interface.Service) srv_interface.EquipmentService {
	return &equipmentService{
		repo:     srv.Store().EquipmentRepository(),
		repoType: srv.Store().EquipmentTypeRepository(),
		srv:      srv,
		xmlUtil:  common.XmlModelUtil{},
	}
}

const (
	PREFIX         = "自动成图"
	TempObjectCase = "<UTMODEL><Digital><items modelIndex=\"1\" measType=\"5\" name=\"SwitchPos\" desc=\"状态\" dataType=\"int\" display=\"true\" acqFlag=\"true\" statisticsCfg=\"6e756c6c\" logicCalculationTemplate=\"7b2263616c63756c6174696f6e223a7b226d726964223a22222c226e616d65223a22222c226465736372697074696f6e223a22222c2265787072223a22222c226576616c54797065223a302c2274797065223a302c22706572696f64223a302c2273746174696f6e4d726964223a6e756c6c2c2265717569706d656e744d726964223a6e756c6c2c22656e61626c65466c6167223a302c226d72696454797065223a302c2273617665506572696f64223a302c2264656c6179223a302c227265736574223a302c2265787472656d65466c6167223a302c226d65617375726554797065223a307d2c2263616c63756c6174696f6e5963416c61726d223a6e756c6c2c2263616c63756c6174696f6e5978416c61726d223a6e756c6c7d\"></items></Digital></UTMODEL>"
	SYSRTUMRID     = "1848326536090898432"
)

func (s *equipmentService) UpdateEquipmentOperationStatus(c *gin.Context, list []string, status string) (bool, error) {
	operationTime := time.Now().UnixMilli()
	s.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).Where("mrid IN ?", list).Update("operation_status", status).Update("operation_time", operationTime)
	return true, nil
}

func (s *equipmentService) QueryPTFList(c *gin.Context, mrid string) ([]*equipment.SpecificPowerTransformer, error) {
	var equipmentType *tbaseequipmenttype.TBaseEquipmentType
	s.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipmenttype.TBaseEquipmentType{}).Where("alias_name = ?", "PowerTransformer").Find(&equipmentType)
	if equipmentType == nil || equipmentType.ID == 0 {
		return nil, errors.WithCode(code.ErrBusinessCode, "设备类型不存在")
	}
	var equipmentList []*tbaseequipment.TBaseEquipment
	s.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).Where("equipment_type = ?", equipmentType.ID).Where("feeder_mrid = ?", mrid).Find(&equipmentList)
	if equipmentList == nil || len(equipmentList) == 0 {
		return nil, errors.WithCode(code.ErrBusinessCode, "设备列表为空")
	}
	var specificPowerTransformerList []*equipment.SpecificPowerTransformer
	for _, equipmentEntity := range equipmentList {
		specificPowerTransformer := &equipment.SpecificPowerTransformer{
			PowerTransformerId:   equipmentEntity.Mrid,
			PowerTransformerName: equipmentEntity.Name,
			RadioAreaMrid:        *equipmentEntity.RadioAreaMrid,
		}
		specificPowerTransformerList = append(specificPowerTransformerList, specificPowerTransformer)
	}
	return specificPowerTransformerList, nil
}

// QueryRadioAreaPTFList 获取已关联台区的变压器列表
func (s *equipmentService) QueryRadioAreaPTFList(c *gin.Context, feederMridList []string) ([]*equipment.SpecificPowerTransformer, error) {
	if len(feederMridList) == 0 {
		return nil, errors.WithCode(code.ErrBusinessCode, "馈线id列表不能为空")
	}
	var equipmentType *tbaseequipmenttype.TBaseEquipmentType
	s.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipmenttype.TBaseEquipmentType{}).Where("alias_name = ?", "PowerTransformer").Find(&equipmentType)
	if equipmentType == nil || equipmentType.ID == 0 {
		return nil, errors.WithCode(code.ErrBusinessCode, "变压器类型不存在！")
	}
	var equipmentList []*tbaseequipment.TBaseEquipment
	err := s.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).
		Where("equipment_type = ?", equipmentType.ID).
		Where("feeder_mrid IN ?", feederMridList).
		Where("radio_area_mrid IS NOT NULL").
		Where("radio_area_mrid <> ?", "").
		Find(&equipmentList).Error
	if err != nil {
		return nil, err
	}
	specificPowerTransformerList := make([]*equipment.SpecificPowerTransformer, 0, len(equipmentList))
	for _, equipmentEntity := range equipmentList {
		radioAreaMrid := ""
		if equipmentEntity.RadioAreaMrid != nil {
			radioAreaMrid = *equipmentEntity.RadioAreaMrid
		}
		specificPowerTransformerList = append(specificPowerTransformerList, &equipment.SpecificPowerTransformer{
			PowerTransformerId:   equipmentEntity.Mrid,
			PowerTransformerName: equipmentEntity.Name,
			RadioAreaMrid:        radioAreaMrid,
		})
	}
	return specificPowerTransformerList, nil
}

// QuerySpecificPTFList 根据馈线获取具备上级单元设备的专变，以及专变下面的台区信息
func (s *equipmentService) QuerySpecificPTFList(c *gin.Context, feederMrid string) ([]*equipment.SpecificPTFInfo, error) {
	db := s.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).
		Select("t_base_equipment.mrid, t_base_equipment.name, t_base_equipment.ledger_case, "+
			"t_base_equipment.superior_unit_equip_id, superior.name AS superior_unit_equip_name, "+
			"t_base_equipment.radio_area_mrid, radio.name AS radio_area_name").
		Joins("LEFT JOIN t_base_equipment superior ON superior.mrid = t_base_equipment.superior_unit_equip_id").
		Joins("LEFT JOIN t_base_radio_area radio ON radio.mrid = t_base_equipment.radio_area_mrid").
		Where("t_base_equipment.superior_unit_equip_id IS NOT NULL").
		Where("t_base_equipment.superior_unit_equip_id <> ?", "")
	if feederMrid != "" {
		db = db.Where("t_base_equipment.feeder_mrid = ?", feederMrid)
	}
	specificPTFInfoList := make([]*equipment.SpecificPTFInfo, 0)
	if err := db.Scan(&specificPTFInfoList).Error; err != nil {
		return nil, err
	}
	for _, specificPTFInfo := range specificPTFInfoList {
		if specificPTFInfo.LedgerCase == "" {
			continue
		}
		var xmlTypeDto common.XmlTypeDto
		if err := s.xmlUtil.ParseXMLToModel(specificPTFInfo.LedgerCase, &xmlTypeDto); err != nil {
			log.Warnf("解析变压器%s台账模型失败: %v", specificPTFInfo.PowerTransformerId, err)
			specificPTFInfo.LedgerCase = ""
			continue
		}
		for _, ledger := range xmlTypeDto.ObjectModelLedger {
			if ledger.Name == "RatedCapacity" && ledger.Mrid != "" {
				specificPTFInfo.PowerTransformerCapacity = ledger.Mrid
				break
			}
		}
		specificPTFInfo.LedgerCase = ""
	}
	return specificPTFInfoList, nil
}

func (s *equipmentService) ListLedgerCaseByEquipmentMrid(c *gin.Context, mrid string) (*equipment.BaseEquipmentSmalltypeDTO, error) {
	equipmentEntity, _ := s.repo.GetById(c, mrid)
	var baseEquipmentSmalltypeDto equipment.BaseEquipmentSmalltypeDTO
	if equipmentEntity != nil && equipmentEntity.LedgerCase != nil {
		lc := *equipmentEntity.LedgerCase
		if lc != "" {
			_ = s.xmlUtil.ParseXMLToModel(lc, &baseEquipmentSmalltypeDto.XmlTypeDto)
		}
	}
	return &baseEquipmentSmalltypeDto, nil
}

// ptTopology 记录一次收资导入过程中推导出的拓扑信息。
//
// 区域/子区域/供区三级均来自 t_base_subregion：
//   - 区域：subregion.region_mrid
//   - 子区域：parent_mrid 为空的记录
//   - 供区：parent_mrid 指向子区域的记录（变电站表的 subregion_child_mrid 即指向它）
type ptTopology struct {
	regionMrid    string // 区域
	subregionMrid string // 子区域
	powerAreaMrid string // 供区
	stationMrid   string // 变电站
	stationName   string // 变电站名称
	feederMrid    string // 馈线
	feederName    string // 馈线名称
}

// ptTopologyResolver 用于解析收资导入中的区域/子区域/供区，内置缓存避免逐行重复查库。
type ptTopologyResolver struct {
	srv        srv_interface.Service
	subregions map[string]*tbasesubregion.TBaseSubregion // 子区域（含供区）缓存，key=mrid
	children   map[string][]string                       // 子区域下的供区缓存，key=子区域mrid
}

// getSubregion 按 mrid 查询子区域（供区）记录，带缓存。
func (r *ptTopologyResolver) getSubregion(c *gin.Context, mrid string) *tbasesubregion.TBaseSubregion {
	if mrid == "" {
		return nil
	}
	if subregion, ok := r.subregions[mrid]; ok {
		return subregion
	}
	var subregion tbasesubregion.TBaseSubregion
	if err := r.srv.Store().GetGORMDB().WithContext(c).
		Where("mrid = ?", mrid).First(&subregion).Error; err != nil {
		r.subregions[mrid] = nil
		return nil
	}
	r.subregions[mrid] = &subregion
	return &subregion
}

// getPowerAreaChildren 查询某个子区域下的供区（parent_mrid 指向该子区域的记录），带缓存。
func (r *ptTopologyResolver) getPowerAreaChildren(c *gin.Context, subregionMrid string) []string {
	if subregionMrid == "" {
		return nil
	}
	if children, ok := r.children[subregionMrid]; ok {
		return children
	}
	var list []*tbasesubregion.TBaseSubregion
	if err := r.srv.Store().GetGORMDB().WithContext(c).
		Where("parent_mrid = ?", subregionMrid).Find(&list).Error; err != nil {
		r.children[subregionMrid] = nil
		return nil
	}
	var mrids []string
	for _, item := range list {
		mrids = append(mrids, item.Mrid)
	}
	r.children[subregionMrid] = mrids
	return mrids
}

// resolveBySubregionMrid 通过子区域 mrid 解析出区域/子区域/供区。
//
// 收资数据给出的子区域 mrid 既可能指向子区域本身，也可能直接指向其下的供区，
// 这里根据 parent_mrid 是否为空自动区分：
//   - parent_mrid 非空 → 该记录即供区，其父节点即子区域；
//   - parent_mrid 为空 → 该记录即子区域，其下第一个子节点即供区。
func (r *ptTopologyResolver) resolveBySubregionMrid(c *gin.Context, mrid string) (regionMrid, subregionMrid, powerAreaMrid string, err error) {
	if mrid == "" {
		return "", "", "", errors.WithCode(code.ErrBusinessCode, "子区域MRID不能为空")
	}
	subregion := r.getSubregion(c, mrid)
	if subregion == nil {
		return "", "", "", errors.WithCode(code.ErrBusinessCode, "子区域[%s]不存在", mrid)
	}
	regionMrid = subregion.RegionMrid
	if subregion.ParentMrid != "" {
		// 该记录本身即供区
		return regionMrid, subregion.ParentMrid, subregion.Mrid, nil
	}
	// 该记录是子区域，其下的子节点即供区
	if children := r.getPowerAreaChildren(c, subregion.Mrid); len(children) > 0 {
		powerAreaMrid = children[0]
	}
	return regionMrid, subregion.Mrid, powerAreaMrid, nil
}

// resolveByStation 依据已存在的变电站解析区域/子区域/供区。
//
// 变电站上记录了子区域(subregion_mrid)与供区(subregion_child_mrid)，
// 区域需要通过子区域记录反查；若厂站信息不全，则回落到收资数据给出的子区域 mrid。
func (r *ptTopologyResolver) resolveByStation(c *gin.Context, station *tbasestation.TBaseStation, fallbackSubregionMrid string) (regionMrid, subregionMrid, powerAreaMrid string, err error) {
	subregionMrid = station.SubregionMrid
	powerAreaMrid = station.SubregionChildMrid
	if subregion := r.getSubregion(c, subregionMrid); subregion != nil {
		regionMrid = subregion.RegionMrid
	}
	if regionMrid == "" {
		if subregion := r.getSubregion(c, powerAreaMrid); subregion != nil {
			regionMrid = subregion.RegionMrid
		}
	}
	if subregionMrid == "" || powerAreaMrid == "" {
		fbRegion, fbSubregion, fbPowerArea, fbErr := r.resolveBySubregionMrid(c, fallbackSubregionMrid)
		if fbErr == nil {
			if subregionMrid == "" {
				subregionMrid = fbSubregion
			}
			if powerAreaMrid == "" {
				powerAreaMrid = fbPowerArea
			}
			if regionMrid == "" {
				regionMrid = fbRegion
			}
		}
	}
	return regionMrid, subregionMrid, powerAreaMrid, nil
}

// toStationValues 把变电站指针切片转换为仓储层需要的值切片。
func toStationValues(list []*tbasestation.TBaseStation) []tbasestation.TBaseStation {
	values := make([]tbasestation.TBaseStation, 0, len(list))
	for _, item := range list {
		if item == nil {
			continue
		}
		values = append(values, *item)
	}
	return values
}

// toFeederValues 把馈线指针切片转换为仓储层需要的值切片。
func toFeederValues(list []*tbasefeeder.TBaseFeeder) []tbasefeeder.TBaseFeeder {
	values := make([]tbasefeeder.TBaseFeeder, 0, len(list))
	for _, item := range list {
		if item == nil {
			continue
		}
		values = append(values, *item)
	}
	return values
}

// toRadioAreaValues 把台区指针切片转换为仓储层需要的值切片。
func toRadioAreaValues(list []*tbaseradioarea.TBaseRadioArea) []tbaseradioarea.TBaseRadioArea {
	values := make([]tbaseradioarea.TBaseRadioArea, 0, len(list))
	for _, item := range list {
		if item == nil {
			continue
		}
		values = append(values, *item)
	}
	return values
}

// pickEquipmentByName 按名称在候选设备中挑选出可以复用的设备。
//
// 系统中变压器名称并非全局唯一（不同变电站可能存在同名变压器），
// 因此按名称匹配时优先选择归属同一变电站的设备；
// 只有唯一候选时才允许跨变电站复用，避免误改其它变电站的设备。
func pickEquipmentByName(candidates []*tbaseequipment.TBaseEquipment, stationMrid string) *tbaseequipment.TBaseEquipment {
	if len(candidates) == 0 {
		return nil
	}
	if stationMrid != "" {
		for _, item := range candidates {
			if item.StationMrid == stationMrid {
				return item
			}
		}
	}
	if len(candidates) == 1 {
		return candidates[0]
	}
	return nil
}

// importText 选择导入流程写入业务数据的中文 / 英文文案。
// 导入会把前缀、兜底名称等写进数据库，必须跟随请求语言，避免英文界面落中文数据。
func importText(c *gin.Context, zh, en string) string {
	if strings.EqualFold(locale.FromContext(c), locale.English) {
		return en
	}
	return zh
}

// graphImportPrefix 生成自动成图导入写入台区 / 馈线 / 设备 / 变电站的前缀：
// 中文界面为“自动成图-文件名”，英文界面为“AutoGraph-FileName”。
func graphImportPrefix(c *gin.Context, fileName string) string {
	return importText(c, PREFIX, "AutoGraph") + "-" + fileName
}

// assetImportPrefix 生成收资导入写入台区 / 用电用户 / 设备的前缀，跟随请求语言：
// 中文界面为“收资导入-台区名”，英文界面为“DataCollection-RadioAreaName”。
// radioAreaName 为空表示变压器尚未关联台区，用占位名兜底。
func assetImportPrefix(c *gin.Context, radioAreaName string) string {
	en := strings.EqualFold(locale.FromContext(c), locale.English)
	name := strings.TrimSpace(radioAreaName)
	if name == "" {
		name = "缺失台区"
		if en {
			name = "MissingRadioArea"
		}
	}
	if en {
		return "DataCollection-" + name
	}
	return "收资导入-" + name
}

func (s *equipmentService) ImportPowerTransformerAssetFile(c *gin.Context, assets []equipment.PowerTransformerAsset) (bool, error) {
	if assets == nil || len(assets) == 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "资产列表为空")
	}
	// 本接口只处理变压器：设备类型固定为 PowerTransformer，设备小类固定为 transformer2
	var powerTransformerType *tbaseequipmenttype.TBaseEquipmentType
	s.srv.Store().GetGORMDB().Model(&tbaseequipmenttype.TBaseEquipmentType{}).WithContext(c).Where("alias_name = ?", "PowerTransformer").Find(&powerTransformerType)
	if powerTransformerType == nil || powerTransformerType.ID == 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "设备类型[PowerTransformer]不存在")
	}
	var powerTransformerSmallType *tbaseequipmentsmalltype.TBaseEquipmentSmalltype
	s.srv.Store().GetGORMDB().Model(&tbaseequipmentsmalltype.TBaseEquipmentSmalltype{}).WithContext(c).Where("alias_name = ?", "transformer2").Find(&powerTransformerSmallType)
	if powerTransformerSmallType == nil || powerTransformerSmallType.ID == 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "设备小类[transformer2]不存在")
	}
	// 预加载系统已有的厂站、馈线、台区、变压器并建立索引，避免逐行查库
	stationByMrid := map[string]*tbasestation.TBaseStation{}
	stationByName := map[string]*tbasestation.TBaseStation{}
	var stationListDB []*tbasestation.TBaseStation
	if err := s.srv.Store().GetGORMDB().WithContext(c).Model(&tbasestation.TBaseStation{}).Find(&stationListDB).Error; err != nil {
		return false, err
	}
	for _, station := range stationListDB {
		stationByMrid[station.Mrid] = station
		if _, ok := stationByName[station.Name]; !ok {
			stationByName[station.Name] = station
		}
	}
	feederByMrid := map[string]*tbasefeeder.TBaseFeeder{}
	feederByName := map[string]*tbasefeeder.TBaseFeeder{}
	var feederListDB []*tbasefeeder.TBaseFeeder
	if err := s.srv.Store().GetGORMDB().WithContext(c).Model(&tbasefeeder.TBaseFeeder{}).Find(&feederListDB).Error; err != nil {
		return false, err
	}
	for _, feeder := range feederListDB {
		feederByMrid[feeder.Mrid] = feeder
		if _, ok := feederByName[feeder.Name]; !ok {
			feederByName[feeder.Name] = feeder
		}
	}
	radioAreaByMrid := map[string]*tbaseradioarea.TBaseRadioArea{}
	radioAreaByName := map[string]*tbaseradioarea.TBaseRadioArea{}
	var radioAreaListDB []*tbaseradioarea.TBaseRadioArea
	if err := s.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseradioarea.TBaseRadioArea{}).Find(&radioAreaListDB).Error; err != nil {
		return false, err
	}
	for _, radioArea := range radioAreaListDB {
		radioAreaByMrid[radioArea.Mrid] = radioArea
		if _, ok := radioAreaByName[radioArea.Name]; !ok {
			radioAreaByName[radioArea.Name] = radioArea
		}
	}
	// 变压器设备：只查询变压器类型的数据（去掉风机/光伏/断路器等其它设备类型）
	equipmentByMrid := map[string]*tbaseequipment.TBaseEquipment{}
	// 同名变压器在系统中并非唯一（不同变电站可能存在同名设备），这里保留全部候选
	equipmentByName := map[string][]*tbaseequipment.TBaseEquipment{}
	var equipmentListDB []*tbaseequipment.TBaseEquipment
	if err := s.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).
		Where("equipment_type = ?", powerTransformerType.ID).Find(&equipmentListDB).Error; err != nil {
		return false, err
	}
	for _, equip := range equipmentListDB {
		equipmentByMrid[equip.Mrid] = equip
		equipmentByName[equip.Name] = append(equipmentByName[equip.Name], equip)
	}
	// 台区占用关系：台区已被别的设备占用时不能被本行的变压器复用
	radioAreaOwner := map[string]string{}
	var radioAreaRefList []*tbaseequipment.TBaseEquipment
	if err := s.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).
		Select("mrid", "radio_area_mrid").Find(&radioAreaRefList).Error; err != nil {
		return false, err
	}
	for _, equip := range radioAreaRefList {
		if equip.RadioAreaMrid != nil && *equip.RadioAreaMrid != "" {
			radioAreaOwner[*equip.RadioAreaMrid] = equip.Mrid
		}
	}
	resolver := &ptTopologyResolver{
		srv:        s.srv,
		subregions: map[string]*tbasesubregion.TBaseSubregion{},
		children:   map[string][]string{},
	}
	var stationsAdd []*tbasestation.TBaseStation
	var feederListAdd []*tbasefeeder.TBaseFeeder
	var radioAreaListAdd []*tbaseradioarea.TBaseRadioArea
	var radioAreaListUpdate []*tbaseradioarea.TBaseRadioArea
	var equipmentsAdd []*tbaseequipment.TBaseEquipment
	var equipmentsUpdate []*tbaseequipment.TBaseEquipment
	// 本次导入中已处理过的对象，避免同一份 Excel 内重复新增/重复更新
	createdRadioAreaMrids := map[string]bool{}
	createdEquipmentMrids := map[string]bool{}
	updatedRadioAreaMrids := map[string]bool{}
	updatedEquipmentMrids := map[string]bool{}
	// 同一份收资文件内的变压器名称不允许重复，否则台区/设备会被反复覆盖
	batchNameRow := map[string]int{}
	for index, asset := range assets {
		row := index + 1
		transformerName := strings.TrimSpace(asset.PowerTransformerName)
		if transformerName == "" {
			return false, errors.WithCode(code.ErrBusinessCode, "第%d行:变压器名称不能为空", row)
		}
		if firstRow, ok := batchNameRow[transformerName]; ok {
			return false, errors.WithCode(code.ErrBusinessCode, "第%d行:变压器名称[%s]与第%d行重复", row, transformerName, firstRow)
		}
		batchNameRow[transformerName] = row
		topo := ptTopology{}
		// ==================== 馈线匹配 ====================
		// 先匹配馈线：馈线上记录的变电站可用于反查变电站，且不依赖变电站的解析结果
		feederMridInput := strings.TrimSpace(asset.FeederMrid)
		feederNameInput := strings.TrimSpace(asset.FeederName)
		var feeder *tbasefeeder.TBaseFeeder
		if feederMridInput != "" {
			feeder = feederByMrid[feederMridInput]
		}
		if feeder == nil && feederNameInput != "" {
			feeder = feederByName[feederNameInput]
		}
		// ==================== 变电站 ====================
		// 变电站只新增不更新：已存在的一律沿用系统中数据，不修改任何字段
		stationMridInput := strings.TrimSpace(asset.StationMrid)
		stationNameInput := strings.TrimSpace(asset.StationName)
		var station *tbasestation.TBaseStation
		if feeder != nil && feeder.StationMrid != "" {
			// 馈线已存在：其归属变电站即设备所属变电站
			station = stationByMrid[feeder.StationMrid]
		} else {
			if stationMridInput != "" {
				station = stationByMrid[stationMridInput]
			}
			if station == nil && stationNameInput != "" {
				station = stationByName[stationNameInput]
			}
		}
		if station != nil {
			// 厂站已存在：只读取其区域/子区域/供区供设备与台区使用，不回写变电站
			regionMrid, subregionMrid, powerAreaMrid, err := resolver.resolveByStation(c, station, asset.SubregionMrid)
			if err != nil {
				return false, errors.WithCode(code.ErrBusinessCode, "第%d行:变电站[%s]%v", row, stationNameInput, err)
			}
			topo.regionMrid = regionMrid
			topo.subregionMrid = subregionMrid
			topo.powerAreaMrid = powerAreaMrid
			topo.stationMrid = station.Mrid
			topo.stationName = station.Name
		} else {
			// 厂站不存在：新增，依据收资数据给出的子区域确定区域/子区域/供区
			subregionMridInput := strings.TrimSpace(asset.SubregionMrid)
			if subregionMridInput == "" && feeder != nil {
				subregionMridInput = feeder.SubregionMrid
			}
			if subregionMridInput == "" {
				return false, errors.WithCode(code.ErrBusinessCode, "第%d行:变电站[%s]缺少子区域MRID，无法确定区域与供区", row, stationNameInput)
			}
			regionMrid, subregionMrid, powerAreaMrid, err := resolver.resolveBySubregionMrid(c, subregionMridInput)
			if err != nil {
				return false, errors.WithCode(code.ErrBusinessCode, "第%d行:变电站[%s]%v", row, stationNameInput, err)
			}
			newStationMrid := stationMridInput
			if feeder != nil && feeder.StationMrid != "" {
				// 馈线已存在但其归属变电站缺失，按馈线记录的变电站MRID补建，保证馈线与设备归属一致
				newStationMrid = feeder.StationMrid
			}
			newStation := &tbasestation.TBaseStation{
				Mrid:               newStationMrid,
				Name:               stationNameInput,
				AliasName:          stationNameInput,
				Description:        stationNameInput,
				StationType:        1,
				SubregionMrid:      subregionMrid,
				SubregionChildMrid: powerAreaMrid,
			}
			if newStation.Mrid == "" {
				newStation.Mrid = "PD_" + pkgCommon.GenerateID()
			}
			if newStation.Name == "" {
				newStation.Name = newStation.Mrid
				newStation.AliasName = newStation.Mrid
				newStation.Description = newStation.Mrid
			}
			stationsAdd = append(stationsAdd, newStation)
			stationByMrid[newStation.Mrid] = newStation
			stationByName[newStation.Name] = newStation
			// 新增的变电站同样给设备赋值
			topo.regionMrid = regionMrid
			topo.subregionMrid = subregionMrid
			topo.powerAreaMrid = powerAreaMrid
			topo.stationMrid = newStation.Mrid
			topo.stationName = newStation.Name
		}
		// ==================== 馈线 ====================
		if feeder != nil {
			// 馈线已存在：沿用其记录的变电站/区域/子区域，不做任何更新
			if feeder.RegionMrid != "" {
				topo.regionMrid = feeder.RegionMrid
			}
			if feeder.SubregionMrid != "" {
				topo.subregionMrid = feeder.SubregionMrid
			}
			if feeder.StationMrid != "" {
				topo.stationMrid = feeder.StationMrid
			}
			topo.feederMrid = feeder.Mrid
			topo.feederName = feeder.Name
			// 供区按馈线所属子区域解析，保证与馈线归属保持一致
			if feeder.SubregionMrid != "" {
				if _, _, powerAreaMrid, err := resolver.resolveBySubregionMrid(c, feeder.SubregionMrid); err == nil {
					topo.powerAreaMrid = powerAreaMrid
				}
			}
		} else if feederMridInput != "" || feederNameInput != "" {
			// 馈线不存在：用变电站的数据新增馈线
			newFeeder := &tbasefeeder.TBaseFeeder{
				Mrid:          feederMridInput,
				Name:          feederNameInput,
				AliasName:     feederNameInput,
				Description:   feederNameInput,
				StationMrid:   topo.stationMrid,
				SubregionMrid: topo.subregionMrid,
				RegionMrid:    topo.regionMrid,
			}
			if newFeeder.Mrid == "" {
				newFeeder.Mrid = "PD_" + pkgCommon.GenerateID()
			}
			if newFeeder.Name == "" {
				newFeeder.Name = newFeeder.Mrid
				newFeeder.AliasName = newFeeder.Mrid
				newFeeder.Description = newFeeder.Mrid
			}
			feederListAdd = append(feederListAdd, newFeeder)
			feederByMrid[newFeeder.Mrid] = newFeeder
			feederByName[newFeeder.Name] = newFeeder
			topo.feederMrid = newFeeder.Mrid
			topo.feederName = newFeeder.Name
		}
		// 供区兜底：馈线数据可能未带供区，用最终确定的子区域反查供区
		if topo.powerAreaMrid == "" && topo.subregionMrid != "" {
			if _, _, powerAreaMrid, err := resolver.resolveBySubregionMrid(c, topo.subregionMrid); err == nil {
				topo.powerAreaMrid = powerAreaMrid
			}
		}
		// ==================== 台区 ====================
		// 先定位已存在的变压器设备，用于判断台区与设备是新增还是更新
		var existEquipment *tbaseequipment.TBaseEquipment
		if strings.TrimSpace(asset.PowerTransformerMrid) != "" {
			existEquipment = equipmentByMrid[strings.TrimSpace(asset.PowerTransformerMrid)]
		}
		if existEquipment == nil {
			existEquipment = pickEquipmentByName(equipmentByName[transformerName], topo.stationMrid)
		}
		var radioArea *tbaseradioarea.TBaseRadioArea
		if existEquipment != nil && existEquipment.RadioAreaMrid != nil && *existEquipment.RadioAreaMrid != "" {
			radioArea = radioAreaByMrid[*existEquipment.RadioAreaMrid]
		}
		if radioArea == nil {
			// 按名称匹配台区：台区已被其它设备占用时不能复用，否则会抢占他人台区
			if candidate := radioAreaByName[transformerName]; candidate != nil {
				owner, occupied := radioAreaOwner[candidate.Mrid]
				occupiedBySelf := existEquipment != nil && owner == existEquipment.Mrid
				if occupied && !occupiedBySelf {
					return false, errors.WithCode(code.ErrBusinessCode, "第%d行:台区[%s]已被设备[%s]占用，无法复用", row, candidate.Name, owner)
				}
				radioArea = candidate
			}
		}
		prefix := assetImportPrefix(c, transformerName)
		if radioArea != nil {
			// 台区已存在：更新其归属的变电站、馈线、区域、子区域、供区
			radioArea.StationMrid = topo.stationMrid
			radioArea.FeederMrid = topo.feederMrid
			radioArea.RegionMrid = topo.regionMrid
			radioArea.SubregionMrid = topo.subregionMrid
			radioArea.PowerAreaMrid = topo.powerAreaMrid
			radioArea.Prefix = prefix
			// 本批次内刚新建的台区无需再进更新列表，其指针已是最新值
			if !createdRadioAreaMrids[radioArea.Mrid] && !updatedRadioAreaMrids[radioArea.Mrid] {
				updatedRadioAreaMrids[radioArea.Mrid] = true
				radioAreaListUpdate = append(radioAreaListUpdate, radioArea)
			}
		} else {
			newRadioArea := &tbaseradioarea.TBaseRadioArea{
				Mrid:          "PD_" + pkgCommon.GenerateID(),
				Name:          transformerName,
				AliasName:     transformerName,
				Description:   transformerName,
				Prefix:        prefix,
				StationMrid:   topo.stationMrid,
				FeederMrid:    topo.feederMrid,
				RegionMrid:    topo.regionMrid,
				SubregionMrid: topo.subregionMrid,
				PowerAreaMrid: topo.powerAreaMrid,
			}
			radioAreaListAdd = append(radioAreaListAdd, newRadioArea)
			radioAreaByMrid[newRadioArea.Mrid] = newRadioArea
			radioAreaByName[newRadioArea.Name] = newRadioArea
			createdRadioAreaMrids[newRadioArea.Mrid] = true
			radioArea = newRadioArea
		}
		// ==================== 变压器设备 ====================
		// 台账实例：按小类台账模板生成，变压器容量取收资数据
		var ledgerCase string
		var ledgerCaseFlag int64
		if powerTransformerSmallType.LedgerModel != "" {
			var xmlTypeDto common.XmlTypeDto
			if err := s.xmlUtil.ParseXMLToModel(powerTransformerSmallType.LedgerModel, &xmlTypeDto); err == nil {
				for _, model := range xmlTypeDto.ObjectModelLedger {
					if model != nil && model.Name == "RatedCapacity" && asset.PowerTransformerCapacity != nil {
						model.Mrid = strconv.FormatFloat(*asset.PowerTransformerCapacity, 'f', -1, 64)
					}
				}
				ledgerCase, _ = s.xmlUtil.SmalltypeToLedgerModel(&xmlTypeDto)
			}
		}
		equipmentTypeID := int64(powerTransformerType.ID)
		equipmentSmallTypeID := int64(powerTransformerSmallType.ID)
		objectCaseFlag := int64(0)
		superiorUnitEquipID := asset.SuperiorUnitEquipId
		regionMrid := topo.regionMrid
		subregionMrid := topo.subregionMrid
		//powerAreaMrid := topo.powerAreaMrid
		feederMrid := topo.feederMrid
		radioAreaMrid := radioArea.Mrid
		if existEquipment != nil {
			// 设备已存在（MRID 或名称命中）：走更新，基于库中已有数据做合并，避免整行覆盖丢失其它字段
			existEquipment.Name = transformerName
			existEquipment.AliasName = &transformerName
			existEquipment.Description = transformerName
			existEquipment.Prefix = &prefix
			existEquipment.SuperiorUnitEquipID = &superiorUnitEquipID
			existEquipment.StationMrid = topo.stationMrid
			existEquipment.FeederMrid = &feederMrid
			existEquipment.RegionMrid = &regionMrid
			existEquipment.SubregionMrid = &subregionMrid
			//existEquipment.PowerAreaMrid = &powerAreaMrid
			existEquipment.RadioAreaMrid = &radioAreaMrid
			radioAreaOwner[radioAreaMrid] = existEquipment.Mrid
			existEquipment.EquipmentType = &equipmentTypeID
			existEquipment.EquipmentSmalltype = &equipmentSmallTypeID
			existEquipment.ObjectCase = &powerTransformerSmallType.ObjectModel
			existEquipment.ObjectCaseFlag = &objectCaseFlag
			if ledgerCase != "" {
				existEquipment.LedgerCase = &ledgerCase
				existEquipment.LedgerCaseFlag = &ledgerCaseFlag
			}
			// 本批次内刚新建的设备无需再进更新列表，其指针已是最新值
			if !createdEquipmentMrids[existEquipment.Mrid] && !updatedEquipmentMrids[existEquipment.Mrid] {
				updatedEquipmentMrids[existEquipment.Mrid] = true
				equipmentsUpdate = append(equipmentsUpdate, existEquipment)
			}
		} else {
			// 设备不存在：新增变压器
			newEquipment := &tbaseequipment.TBaseEquipment{
				Mrid:                strings.TrimSpace(asset.PowerTransformerMrid),
				Name:                transformerName,
				AliasName:           &transformerName,
				Description:         transformerName,
				Prefix:              &prefix,
				SuperiorUnitEquipID: &superiorUnitEquipID,
				StationMrid:         topo.stationMrid,
				FeederMrid:          &feederMrid,
				RegionMrid:          &regionMrid,
				SubregionMrid:       &subregionMrid,
				//PowerAreaMrid:       &powerAreaMrid,
				RadioAreaMrid:      &radioAreaMrid,
				EquipmentType:      &equipmentTypeID,
				EquipmentSmalltype: &equipmentSmallTypeID,
				ObjectCase:         &powerTransformerSmallType.ObjectModel,
				ObjectCaseFlag:     &objectCaseFlag,
			}
			if newEquipment.Mrid == "" {
				newEquipment.Mrid = "PD_zb_30200002_" + pkgCommon.GenerateID()
			}
			if ledgerCase != "" {
				newEquipment.LedgerCase = &ledgerCase
				newEquipment.LedgerCaseFlag = &ledgerCaseFlag
			}
			equipmentsAdd = append(equipmentsAdd, newEquipment)
			equipmentByMrid[newEquipment.Mrid] = newEquipment
			equipmentByName[newEquipment.Name] = append(equipmentByName[newEquipment.Name], newEquipment)
			createdEquipmentMrids[newEquipment.Mrid] = true
			radioAreaOwner[radioAreaMrid] = newEquipment.Mrid
		}
	}
	// 落库顺序：变电站 → 馈线 → 台区 → 变压器设备，保证外键引用的对象先存在
	if len(stationsAdd) > 0 {
		if _, err := s.srv.Store().StationRepository().BatchCreateOrUpdate(c, toStationValues(stationsAdd)); err != nil {
			return false, err
		}
	}
	if len(feederListAdd) > 0 {
		if _, err := s.srv.Store().FeederRepository().BatchCreateOrUpdate(c, toFeederValues(feederListAdd)); err != nil {
			return false, err
		}
	}
	if len(radioAreaListAdd) > 0 {
		if _, err := s.srv.Store().RadioAreaRepository().BatchCreateOrUpdate(c, toRadioAreaValues(radioAreaListAdd)); err != nil {
			return false, err
		}
	}
	if len(radioAreaListUpdate) > 0 {
		if _, err := s.srv.Store().RadioAreaRepository().BatchCreateOrUpdate(c, toRadioAreaValues(radioAreaListUpdate)); err != nil {
			return false, err
		}
	}
	if len(equipmentsAdd) > 0 {
		if _, err := s.srv.Store().EquipmentRepository().BatchCreateOrUpdate(c, equipmentsAdd); err != nil {
			return false, err
		}
	}
	if len(equipmentsUpdate) > 0 {
		if _, err := s.srv.Store().EquipmentRepository().BatchCreateOrUpdate(c, equipmentsUpdate); err != nil {
			return false, err
		}
	}
	return true, nil
}

func (s *equipmentService) ImportRadioAssetFile(c *gin.Context, assets []equipment.RadioAreaAsset) (bool, error) {
	if assets == nil || len(assets) == 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "资产列表为空")
	}
	equipmentSKType, _ := s.srv.Store().EquipmentSmallTypeRepository().GetEquipmentSmallTypeIdsByAliasName(c, []string{"BreakerHY", "BreakerMD"})
	var equipmentSKTypes []int64
	for _, smallType := range equipmentSKType {
		equipmentSKTypes = append(equipmentSKTypes, smallType.ID)
	}
	equipmentOtherTypes := []int64{10001, 10011, 10012, 10013, 10014, 10015, 10016, 10017} //变压器、风机、光伏、沼气、储能、电动汽车、充电桩、充电枪,塑壳断路器查询出所有数据
	var equipmentListDB []*tbaseequipment.TBaseEquipment
	queryEq := s.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).Select("mrid", "name", "description", "equipment_type", "equipment_smalltype", "station_mrid", "feeder_mrid", "subregion_mrid", "radio_area_mrid", "rtu_mrid")
	if len(equipmentOtherTypes) > 0 {
		queryEq = queryEq.Where("equipment_type IN ? or equipment_smalltype IN ?", equipmentOtherTypes, equipmentSKTypes)
	}
	if err := queryEq.Find(&equipmentListDB).Error; err != nil {
		return false, err
	}
	equipmentTypeListDB, _ := s.srv.Store().EquipmentTypeRepository().List(c, 0, "")
	equipmentSmallTypeListDB, _ := s.srv.Store().EquipmentSmallTypeRepository().List(c)
	systemCurrentTime := time.Now().UnixMilli()
	var powerTransformerType tbaseequipmenttype.TBaseEquipmentType
	for _, equipmentType := range equipmentTypeListDB {
		if equipmentType.AliasName == "PowerTransformer" {
			powerTransformerType = *equipmentType
			break
		}
	}
	var baseElectricityUserListAll []*tbaseelectricityuser.TBaseElectricityUser
	s.srv.Store().GetGORMDB().Model(&tbaseelectricityuser.TBaseElectricityUser{}).WithContext(c).Find(&baseElectricityUserListAll)
	baseElectricityUserListDB := make(map[string]*tbaseelectricityuser.TBaseElectricityUser)
	for _, baseElectricityUser := range baseElectricityUserListAll {
		baseElectricityUserListDB[baseElectricityUser.Name] = baseElectricityUser
	}
	equipmentList := make([]*tbaseequipment.TBaseEquipment, 0)
	baseElectricityUserList := make([]tbaseelectricityuser.TBaseElectricityUser, 0)
	for i, asset := range assets {
		var powerTransformer *tbaseequipment.TBaseEquipment
		if asset.PowerTransformMrid != "" {
			// 从 equipmentListDB（设备列表）中查找第一个满足以下条件的变压器设备
			for _, equipmentTEMP := range equipmentListDB {
				if int64(powerTransformerType.ID) == *equipmentTEMP.EquipmentType &&
					asset.PowerTransformMrid != "" &&
					equipmentTEMP.Mrid == asset.PowerTransformMrid {
					powerTransformer = equipmentTEMP
					break
				}
			}
			if powerTransformer == nil {
				return false, errors.WithCode(code.ErrBusinessCode, fmt.Sprintf("所属变压器【%s】不存在", asset.PowerTransformMrid))
			}
		}
		var baseRadioArea *tbaseradioarea.TBaseRadioArea
		if powerTransformer != nil && powerTransformer.RadioAreaMrid != nil && *powerTransformer.RadioAreaMrid != "" {
			baseRadioArea, _ = s.srv.Store().RadioAreaRepository().GetById(c, *powerTransformer.RadioAreaMrid)
		}
		// 处理光储充设备
		switch asset.EquipmentTypeAliasName {
		case "EnergyStorage", "ChargingGun", "SolarPower", "BreakerHY", "BreakerMD":
			// 查找设备类型
			var equipmentType *tbaseequipmenttype.TBaseEquipmentType
			var smallType *tbaseequipmentsmalltype.TBaseEquipmentSmalltype
			for _, et := range equipmentTypeListDB {
				if et.AliasName == asset.EquipmentTypeAliasName {
					equipmentType = et
					break
				}
			}
			// 查找设备小类型
			for _, st := range equipmentSmallTypeListDB {
				switch asset.EquipmentTypeAliasName {
				case "SolarPower":
					if st.AliasName == "PhotoVoltaicDevice" {
						smallType = st
					}
				case "ChargingGun":
					if st.AliasName == "ChargingPileGun" {
						smallType = st
					}
				case "EnergyStorage":
					if st.AliasName == "StorageDevice" {
						smallType = st
					}
				case "BreakerHY":
					if st.AliasName == "BreakerHY" {
						smallType = st
					}
				case "BreakerMD":
					if st.AliasName == "BreakerMD" {
						smallType = st
					}
				}
				if smallType != nil {
					break
				}
			}
			var baseElectricityUser tbaseelectricityuser.TBaseElectricityUser
			if asset.ElectricityUserName != "" {
				baseElectricityUser = tbaseelectricityuser.TBaseElectricityUser{}
				baseElectricityUser.Name = asset.ElectricityUserName
				baseElectricityUser.Description = asset.ElectricityUserName

				// 优先通过变压器补充电力用户信息，继承变压器链路信息，如果变压器为空继承台区信息
				if powerTransformer != nil {
					baseElectricityUser.StationMrid = powerTransformer.StationMrid
					if powerTransformer.SubregionMrid != nil {
						baseElectricityUser.SubregionMrid = *powerTransformer.SubregionMrid
					}
					if powerTransformer.RegionMrid != nil {
						baseElectricityUser.RegionMrid = *powerTransformer.RegionMrid
					}
					if powerTransformer.FeederMrid != nil {
						baseElectricityUser.FeederMrid = *powerTransformer.FeederMrid
					}
				} else if baseRadioArea != nil {
					baseElectricityUser.StationMrid = baseRadioArea.StationMrid
					baseElectricityUser.SubregionMrid = baseRadioArea.SubregionMrid
					baseElectricityUser.RegionMrid = baseRadioArea.RegionMrid
					baseElectricityUser.FeederMrid = baseRadioArea.FeederMrid
				}
				userAreaName := ""
				if baseRadioArea != nil {
					userAreaName = baseRadioArea.Name
				}
				baseElectricityUser.Prefix = assetImportPrefix(c, userAreaName)
				baseElectricityUser.Grade = 3
				if baseRadioArea != nil {
					baseElectricityUser.RadioAreaMrid = baseRadioArea.Mrid
				}

				userType := ""
				switch asset.EquipmentTypeAliasName {
				case "SolarPower":
					userType = "SolarPowerUser"
				case "EnergyStorage":
					userType = "EnergyStorageUser"
				case "ChargingGun":
					userType = "ChargingGunUser"
				case "BreakerHY", "BreakerMD":
					userType = "EnergyConsumerUser"
				}
				// 这里需要调用电力用户类型服务获取用户类型信息
				// 注意：由于我们没有直接访问baseElectricityUserTypeService，这里可能需要通过store来获取
				// 获取电力用户类型
				var baseElectricityUserType *tbaseelectricityusertype.TBaseElectricityUserType
				s.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseelectricityusertype.TBaseElectricityUserType{}).Where("alias_name = ?", userType).First(&baseElectricityUserType)
				if baseElectricityUserType != nil {
					baseElectricityUser.Type = baseElectricityUserType.ID
					baseElectricityUser.ObjectCase = baseElectricityUserType.ObjectModel
					baseElectricityUser.ObjectCaseFlag = 0
				}

				if asset.ElectricityUserMRID == "" {
					if existingUser, exists := baseElectricityUserListDB[baseElectricityUser.Name]; exists {
						baseElectricityUser.Mrid = existingUser.Mrid
					} else {
						// 这里应该生成一个新的ID，但我们暂时使用一个占位符
						// 在实际应用中，您可能需要一个ID生成服务
						baseElectricityUser.Mrid = "PD_" + utils.GenerateSnowflakeIDStr()
					}
				} else {
					baseElectricityUser.Mrid = asset.ElectricityUserMRID
					baseElectricityUser.Name = asset.ElectricityUserName
				}

				// 检查用户是否已经存在于列表中
				userExists := false
				for _, user := range baseElectricityUserList {
					if user.Name != "" && user.Name == baseElectricityUser.Name {
						userExists = true
						break
					}
				}
				if !userExists {
					baseElectricityUserList = append(baseElectricityUserList, baseElectricityUser)
				} else {
					// 如果用户已存在，获取其MRID
					for _, user := range baseElectricityUserList {
						if user.Name != "" && user.Name == baseElectricityUser.Name {
							baseElectricityUser.Mrid = user.Mrid
							break
						}
					}
				}
			}
			// 生成设备实例
			equipmentEntity := &tbaseequipment.TBaseEquipment{}
			if asset.EquipmentMrid != "" {
				equipmentEntity.Mrid = asset.EquipmentMrid
			} else {
				// 如果系统存在设备实例，用现有设备赋值mrid
				for _, equ := range equipmentListDB {
					if asset.Name == equ.Name {
						equipmentEntity.Mrid = equ.Mrid
						break
					}
				}
			}

			if equipmentEntity.Mrid == "" {
				equipmentEntity.CreatedAt = &systemCurrentTime
			}
			if equipmentEntity.Mrid == "" {
				equipmentEntity.Mrid = "PD_" + fmt.Sprintf("%d", time.Now().UnixNano())
			}
			assets[i].EquipmentMrid = equipmentEntity.Mrid

			if asset.EquipmentTypeAliasName == "ChargingGun" && asset.ChargingGunType != nil && *asset.ChargingGunType == 3 {
				chargingPile := ""
				if asset.Name != "" {
					parts := strings.Split(asset.Name, "_")
					if len(parts) > 0 {
						chargingPile = parts[0]
					}
				}
				equipmentEntity.AliasName = &chargingPile
			} else {
				equipmentEntity.AliasName = &asset.Name
			}
			equipmentEntity.Name = asset.Name
			equipmentEntity.Description = asset.Name
			if equipmentType != nil {
				var eqType int64
				eqType = int64(equipmentType.ID)
				equipmentEntity.EquipmentType = &eqType
			}
			if equipmentType != nil {
				var eqClass int32
				eqClass = equipmentType.EquipmentClass
				equipmentEntity.EquipmentClass = &eqClass
			}
			if baseRadioArea != nil {
				equipmentEntity.RadioAreaMrid = &baseRadioArea.Mrid
			}
			// 超过28位的sn码，就不拼接8个0；小于或等于28位的sn码才拼接8个0
			if asset.Sn != "" {
				if len(asset.Sn) <= 28 {
					snId := asset.Sn + "00000000"
					equipmentEntity.SnID = &snId
				} else {
					equipmentEntity.SnID = &asset.Sn
				}
			}
			equipmentAreaName := ""
			if baseRadioArea != nil {
				equipmentAreaName = baseRadioArea.Name
			}
			prefixTmp := assetImportPrefix(c, equipmentAreaName)
			equipmentEntity.Prefix = &prefixTmp
			// 获取设备所属的线路，优先继承变压器，否则继承台区
			if powerTransformer != nil {
				if powerTransformer.StationMrid != "" {
					equipmentEntity.StationMrid = powerTransformer.StationMrid
				}
				if powerTransformer.SubregionMrid != nil {
					equipmentEntity.SubregionMrid = powerTransformer.SubregionMrid
				}
				if powerTransformer.RegionMrid != nil {
					equipmentEntity.RegionMrid = powerTransformer.RegionMrid
				}
				if powerTransformer.FeederMrid != nil {
					equipmentEntity.FeederMrid = powerTransformer.FeederMrid
				}
				// 如果变压器存在rtu，并且不是系统rtu，则继承rtu
				if powerTransformer.RtuMrid != nil && *powerTransformer.RtuMrid != "" && *powerTransformer.RtuMrid != "1848326536090898432" {
					equipmentEntity.RtuMrid = powerTransformer.RtuMrid
				}
			} else if baseRadioArea != nil {
				equipmentEntity.StationMrid = baseRadioArea.StationMrid
				equipmentEntity.SubregionMrid = &baseRadioArea.SubregionMrid
				equipmentEntity.RegionMrid = &baseRadioArea.RegionMrid
				equipmentEntity.FeederMrid = &baseRadioArea.FeederMrid
			}
			// 设置更新时间
			equipmentEntity.UpdatedAt = &systemCurrentTime

			// 设置父设备MRID
			if powerTransformer != nil && powerTransformer.Mrid != "" {
				equipmentEntity.ParentMrid = &powerTransformer.Mrid
			}

			// 设置电力用户MRID
			if baseElectricityUser.Mrid != "" {
				equipmentEntity.ElectricityUserMrid = &baseElectricityUser.Mrid
			}
			// 如果设备类型存在，则设置设备对象模型，优先使用设备小类
			if equipmentType != nil {
				objectCase := equipmentType.ObjectModel
				equipmentEntity.ObjectCase = objectCase
				flagZero := int64(0)
				equipmentEntity.ObjectCaseFlag = &flagZero
				ledgerCase := equipmentType.LedgerModel
				equipmentEntity.LedgerCase = ledgerCase
				equipmentEntity.LedgerCaseFlag = &flagZero
			}
			// 如果设备小类型存在，则设置设备小类相关信息
			if smallType != nil && smallType.ID != 0 {
				equipmentEntity.EquipmentSmalltype = &smallType.ID
				equipmentEntity.EquipmentType = &smallType.EquipmentType
				objectCase := smallType.ObjectModel
				equipmentEntity.ObjectCase = &objectCase
				flagZero := int64(0)
				equipmentEntity.ObjectCaseFlag = &flagZero
				ledgerCase := smallType.LedgerModel
				equipmentEntity.LedgerCase = &ledgerCase
				equipmentEntity.LedgerCaseFlag = &flagZero
			}
			// 如果有台账模版数据则赋值否则使用设备台账模版数据
			if equipmentEntity.LedgerCase != nil && *equipmentEntity.LedgerCase != "" {
				var xmlTypeDto common.XmlTypeDto
				err := s.xmlUtil.ParseXMLToModel(*equipmentEntity.LedgerCase, &xmlTypeDto)
				if err == nil && xmlTypeDto.ObjectModelLedger != nil {
					for _, modelXML := range xmlTypeDto.ObjectModelLedger {
						switch modelXML.Name {
						case "CommissioningTime":
							if asset.CommissioningTime != "" {
								modelXML.Mrid = asset.CommissioningTime
							}
						case "RatedCapacity":
							if asset.SolarPowerInstallCapacity != nil {
								strValue := fmt.Sprintf("%g", *asset.SolarPowerInstallCapacity)
								modelXML.Mrid = strValue
							}
						case "SolarPowerOperatingCapacity":
							if asset.SolarPowerRunCapacity != nil {
								strValue := fmt.Sprintf("%g", *asset.SolarPowerRunCapacity)
								modelXML.Mrid = strValue
							}
						case "ManufacturerName":
							if asset.Manufacturer != "" {
								modelXML.Mrid = asset.Manufacturer
							}
						case "DeviceModel":
							if asset.DeviceModel != "" {
								modelXML.Mrid = asset.DeviceModel
							}
						case "ChargingGunType":
							if asset.ChargingGunType != nil {
								strValue := fmt.Sprintf("%d", *asset.ChargingGunType)
								modelXML.Mrid = strValue
							}
						case "RatedPower":
							if asset.RatedPower != nil {
								strValue := fmt.Sprintf("%g", *asset.RatedPower)
								modelXML.Mrid = strValue
							}
						}
					}

					updatedLedgerCase, err := s.xmlUtil.SmalltypeToLedgerModel(&xmlTypeDto)
					if err == nil {
						equipmentEntity.LedgerCase = &updatedLedgerCase
						flagZero := int64(0)
						equipmentEntity.LedgerCaseFlag = &flagZero
					}
				}
			}
			// SN码相同，即为同一个设备，以收资表里的设备名称、光储充台账数据为准
			sameFlag := false
			// 如果设备已存在，则更新设备名称、台账数据
			for _, equ := range equipmentListDB {
				if equipmentEntity.SnID != nil && equ.SnID != nil && *equipmentEntity.SnID == *equ.SnID {
					// 这里应该执行更新操作，但为了简化，我们只是标记为相同设备
					// 实际更新操作可能需要调用repository的更新方法
					s.srv.Store().GetGORMDB().Model(&tbaseequipment.TBaseEquipment{}).Where("mrid = ?", equipmentEntity.Mrid).Update("name", equipmentEntity.Name).Update("ledger_case", equipmentEntity.LedgerCase)
					sameFlag = true
					break
				}
			}

			if !sameFlag {
				equipmentList = append(equipmentList, equipmentEntity)
			}

			break
		default:
			break
		}
	}
	// 创建索引映射和设备MRID映射
	radioAreaAssetIndexMap := make(map[string]*equipment.RadioAreaAsset)
	radioAreaAssetEquipmentMap := make(map[string]*equipment.RadioAreaAsset)

	for _, asset := range assets {
		radioAreaAssetIndexMap[asset.Index] = &asset
		if asset.EquipmentMrid != "" {
			radioAreaAssetEquipmentMap[asset.EquipmentMrid] = &asset
		}
	}
	// 遍历设备列表，设置上级设备ID
	for _, equipmentTemp := range equipmentList {
		if asset, exists := radioAreaAssetEquipmentMap[equipmentTemp.Mrid]; exists {
			if asset.ParentIndex != "" {
				if parentAsset, parentExists := radioAreaAssetIndexMap[asset.ParentIndex]; parentExists {
					if parentAsset.ElectricityUserName != "" {
						return false, errors.WithCode(code.ErrBusinessCode, fmt.Sprintf("【%s】的上级设备【%s】存在用户，请检查收资表数据！", equipmentTemp.Name, parentAsset.Name))
					}
					equipmentTemp.SuperiorUnitEquipID = &parentAsset.EquipmentMrid
				}
			} else {
				equipmentTemp.SuperiorUnitEquipID = &asset.PowerTransformMrid
			}
		}
	}
	// 保存电力用户和设备
	if len(baseElectricityUserList) > 0 {
		// 这里需要调用电力用户服务进行批量保存
		_, _ = s.srv.Store().ElectricityUserRepository().BatchCreateOrUpdate(c, baseElectricityUserList)
	}
	if len(equipmentList) > 0 {
		// 这里需要调用设备服务进行批量保存
		_, _ = s.srv.Store().EquipmentRepository().BatchCreateOrUpdate(c, equipmentList)

		// 增量同步
		var mridList []string
		for _, equipmentTemp := range equipmentList {
			mridList = append(mridList, equipmentTemp.Mrid)
		}
		s.srv.BaseScadaService().SetSaveOrUpdateTmpRedis(c,
			mridList,
			scada_api.ADD.GetOperation(),
			scada_api.UPDATE_EQUIPMENT.GetKey(),
			scada_api.TABLE_EQUIPMENT.GetTableName(),
		)

		// 异步处理采集点
		go func() {
			for _, equipmentTemp := range equipmentList {
				if equipmentTemp.ObjectCase != nil && *equipmentTemp.ObjectCase != "" {
					// 删除采集点
					log.Info(fmt.Sprintf("收资导入 -> 1、删除设备 %s(%s) 前置采集点", equipmentTemp.Name, equipmentTemp.Mrid))
					_, _ = s.DeletePointByModelCase(c, equipmentTemp.Mrid)

					// 新增采集点
					log.Info(fmt.Sprintf("收资导入 -> 1、新增设备 %s(%s) 前置采集点", equipmentTemp.Name, equipmentTemp.Mrid))
					var xmlObject common.XmlTypeDto
					err := s.xmlUtil.ParseXMLToModel(*equipmentTemp.ObjectCase, &xmlObject)
					if err == nil {
						addEquipmentAndCase := equipment.AddEquipmentAndCase{
							Equipment: *equipmentTemp,
						}
						baseEquipmentSmalltypeDto := equipment.BaseEquipmentSmalltypeDTO{
							Id:         *equipmentTemp.EquipmentSmalltype,
							XmlTypeDto: xmlObject,
						}
						addEquipmentAndCase.BaseEquipmentSmalltypeDto = baseEquipmentSmalltypeDto

						// 新增前置采集点
						autoAddPoint, err := s.AutoAddAcqScadaSync(c, addEquipmentAndCase)
						if !autoAddPoint || err != nil {
							log.Error("自动生成前置采集点失败")
						}
					}
				} else {
					log.Error(fmt.Sprintf("设备->%s，未配置设备模板，生成点表失败", equipmentTemp.Name))
				}
			}
		}()
	}
	return true, nil
}

func (s *equipmentService) QueryMainPTF(c *gin.Context, subregionMrid string, stationMrid string, name string, returnMaxCount int64) ([]*equipment.EquipmentSimpleVO, error) {
	result := make([]*equipment.EquipmentSimpleVO, 0)
	smallTypeIds, _ := s.srv.Store().EquipmentSmallTypeRepository().GetEquipmentSmallTypeIdsByAliasName(c, []string{"PowerTransformer-BD3", "PowerTransformer-BD2"})
	if smallTypeIds == nil || len(smallTypeIds) == 0 {
		return result, errors.WithCode(code.ErrBusinessCode, "设备小类列表为空")
	}
	var smTypes []int64
	for _, smallType := range smallTypeIds {
		smTypes = append(smTypes, smallType.ID)
	}
	res, err := s.repo.QueryMainPTF(c, subregionMrid, stationMrid, name, smTypes, returnMaxCount)
	if err != nil {
		return result, err
	}
	if res == nil || len(res) == 0 {
		return result, nil
	} else {
		for _, item := range res {
			result = append(result, &equipment.EquipmentSimpleVO{
				EquipmentMrid: item.Mrid,
				EquipmentName: item.Name,
			})
		}
	}
	return result, nil
}

func (s *equipmentService) ListByBays(c *gin.Context, dto equipment.ListByBaysDTO) ([]*equipment.EquipNameDescriptionVO, error) {
	var bayMridList []string
	if dto.BayMrids != "" {
		bayMridList = strings.Split(dto.BayMrids, ",")
	}
	if dto.ReturnMaxCount == nil {
		tempInt := int64(1000)
		dto.ReturnMaxCount = &tempInt
	}
	// 构建查询，只选择需要的字段
	db := s.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).
		Select("mrid", "name", "description")

	// 添加过滤条件
	if dto.StationMrid != "" {
		db = db.Where("station_mrid = ?", dto.StationMrid)
	}
	if dto.FeederMrid != "" {
		db = db.Where("feeder_mrid = ?", dto.FeederMrid)
	}
	if dto.RadioAreaMrid != "" {
		db = db.Where("radio_area_mrid = ?", dto.RadioAreaMrid)
	}
	if dto.EquipmentType != nil && *dto.EquipmentType != 0 {
		db = db.Where("equipment_type = ?", *dto.EquipmentType)
	}
	if dto.EquipmentSmallType != nil && *dto.EquipmentSmallType != 0 {
		db = db.Where("equipment_smalltype = ?", *dto.EquipmentSmallType)
	}
	if len(bayMridList) > 0 {
		db = db.Where("bay_mrid IN (?)", bayMridList)
	}

	// 关键字模糊查询
	if dto.Keyword != "" {
		keyword := "%" + dto.Keyword + "%"
		db = db.Where(db.Or("name LIKE ?", keyword).Or("description LIKE ?", keyword))
	}

	// 限制返回数量
	if dto.ReturnMaxCount != nil && *dto.ReturnMaxCount > 0 {
		db = db.Limit(int(*dto.ReturnMaxCount))
	}

	// 执行查询
	var equipmentList []*tbaseequipment.TBaseEquipment
	if err := db.Find(&equipmentList).Error; err != nil {
		return nil, err
	}
	var result []*equipment.EquipNameDescriptionVO
	for _, equipmentTemp := range equipmentList {
		result = append(result, &equipment.EquipNameDescriptionVO{
			Mrid:        equipmentTemp.Mrid,
			Name:        equipmentTemp.Name,
			Description: equipmentTemp.Description,
		})
	}
	return result, nil
}

func (s *equipmentService) QueryBoundEquipmentList(c *gin.Context, dto equipment.QueryBoundEquipmentListDTO) ([]*equipment.EquipmentPageVO, int, error) {
	equipmentTypes, _ := s.repoType.GetEquipmentTypeIds(c, 1)
	equipmentTypeIds := make([]int32, 0)
	if equipmentTypes == nil || len(equipmentTypes) == 0 {
		return nil, 0, errors.WithCode(code.ErrBusinessCode, "设备类型列表为空")
	}
	for _, equipmentType := range equipmentTypes {
		equipmentTypeIds = append(equipmentTypeIds, equipmentType.ID)
	}
	return s.repo.QueryBoundEquipmentList(c, dto, equipmentTypeIds)
}

func (s *equipmentService) BatchUpdateEquipmentLedgerCase(c *gin.Context, dto equipment.BatchUpdateLedgerCaseDTO) (bool, error) {
	mrids := dto.Mrids
	if mrids == nil || len(mrids) == 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "更新的ID列表为空")
	}
	ledgerModelXMLs := dto.ObjectModelLedger
	if ledgerModelXMLs == nil || len(ledgerModelXMLs) == 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "更新的LedgerModelXML列表为空")
	}
	equipmentList, _ := s.ListEquipmentByMrids(c, mrids)
	if equipmentList == nil || len(equipmentList) == 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "更新的设备列表为空")
	}
	go func() {
		for _, equipmentEntity := range equipmentList {
			ledgerCase := equipmentEntity.LedgerCase
			var ledgerDto equipment.BaseEquipmentSmalltypeDTO
			if ledgerCase != nil {
				// 将旧台账转换为对象
				var ledgerDtoOld equipment.BaseEquipmentSmalltypeDTO
				_ = s.xmlUtil.ParseXMLToModel(*ledgerCase, &ledgerDtoOld.XmlTypeDto)

				// 获取新旧台账的ModelXML列表
				ledgerModelXMLsNew := ledgerModelXMLs
				ledgerModelXMLsOld := ledgerDtoOld.ObjectModelLedger

				// 创建新旧台账的映射
				ledgerMapNew := make(map[string]*common.ModelXML)
				for _, modelXML := range ledgerModelXMLsNew {
					if modelXML.Name != "" {
						ledgerMapNew[modelXML.Name] = modelXML
					}
				}

				ledgerMapOld := make(map[string]*common.ModelXML)
				for _, modelXML := range ledgerModelXMLsOld {
					if modelXML.Name != "" {
						ledgerMapOld[modelXML.Name] = modelXML
					}
				}

				// 以新模板为基准，保留同名的并且有值的旧字段，新增新字段
				var modelXMLList []*common.ModelXML
				for key, modelXMLNew := range ledgerMapNew {
					if modelXMLOld, exists := ledgerMapOld[key]; exists {
						// 如果新字段的mrid为空，但旧字段的mrid不为空，则保留旧字段
						if modelXMLOld.Mrid != "" && modelXMLNew.Mrid == "" {
							modelXMLList = append(modelXMLList, modelXMLOld)
						} else {
							modelXMLList = append(modelXMLList, modelXMLNew)
						}
					} else {
						modelXMLList = append(modelXMLList, modelXMLNew)
					}
				}

				// 按ModelIndex排序
				sort.Slice(modelXMLList, func(i, j int) bool {
					return modelXMLList[i].ModelIndex < modelXMLList[j].ModelIndex
				})

				ledgerDto.ObjectModelLedger = modelXMLList
				resLedger, _ := s.xmlUtil.SmalltypeToLedgerModel(&ledgerDto.XmlTypeDto)
				equipmentEntity.LedgerCase = &resLedger

				// 更新数据库
				s.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).
					Where("mrid = ?", equipmentEntity.Mrid).
					UpdateColumn("ledger_case", equipmentEntity.LedgerCase)
			} else {
				// 如果没有旧台账，直接使用新模板
				ledgerDto.ObjectModelLedger = ledgerModelXMLs
				resLedger, _ := s.xmlUtil.SmalltypeToLedgerModel(&ledgerDto.XmlTypeDto)
				equipmentEntity.LedgerCase = &resLedger
				s.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).
					Where("mrid = ?", equipmentEntity.Mrid).
					UpdateColumn("ledger_case", equipmentEntity.LedgerCase)
			}
		}
	}()
	return true, nil
}

func (s *equipmentService) GetListByTypes(c *gin.Context, dto equipment.GetListByTypesDTO) ([]*tbaseequipment.TBaseEquipment, error) {
	return s.repo.GetListByTypes(c, dto)
}

func (s *equipmentService) GetBreakerByFeeders(c *gin.Context, feeders []string) ([]*tbaseequipment.TBaseEquipment, error) {
	return s.repo.GetBreakerByFeeders(c, feeders)
}

func (s *equipmentService) GetExcelExportList(c *gin.Context, equclassid int, stationMrid string) ([]*tbaseequipment.TBaseEquipment, error) {
	equipmentTypes, _ := s.repoType.GetEquipmentTypeIds(c, equclassid)
	if equipmentTypes == nil || len(equipmentTypes) == 0 {
		return []*tbaseequipment.TBaseEquipment{}, errors.WithCode(code.ErrBusinessCode, "设备类型不存在")
	}
	equipmentTypeIds := make([]int64, 0)
	for _, equipmentType := range equipmentTypes {
		equipmentTypeIds = append(equipmentTypeIds, int64(equipmentType.ID))
	}
	return s.repo.GetExcelExportList(c, equipmentTypeIds, stationMrid)
}

func (s *equipmentService) DeletePointByMrids(c *gin.Context, mrids []string) (bool, error) {
	if mrids == nil || len(mrids) == 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "删除的ID列表为空")
	}
	for _, mrid := range mrids {
		_, _ = s.DeletePointByModelCase(c, mrid)
	}
	return true, nil
}

func (s *equipmentService) ListCaseByEquipmentTypeId(c *gin.Context, mrid string) (equipment.BaseEquipmentTypeVO, error) {
	equipmentEntity, _ := s.repo.GetById(c, mrid)
	if equipmentEntity == nil {
		return equipment.BaseEquipmentTypeVO{}, errors.WithCode(code.ErrBusinessCode, "设备类型不存在")
	}
	if equipmentEntity.EquipmentType == nil {
		return equipment.BaseEquipmentTypeVO{}, errors.WithCode(code.ErrBusinessCode, "设备类型不存在")
	}
	baseEquipmentType, _ := s.repoType.QueryModelByid(c, *equipmentEntity.EquipmentType)
	baseEquipmenttypeDto := equipment.BaseEquipmentTypeVO{
		Id:             int64(baseEquipmentType.ID),
		Name:           baseEquipmentType.Name,
		AliasName:      baseEquipmentType.AliasName,
		Description:    baseEquipmentType.Description,
		PathName:       baseEquipmentType.PathName,
		PathAliasName:  baseEquipmentType.PathAliasName,
		AttributeModel: baseEquipmentType.AttributeModel,
		EquipmentClass: int64(baseEquipmentType.EquipmentClass),
		PsrtypeId:      baseEquipmentType.PsrtypeID,
		ShapeType:      baseEquipmentType.ShapeType,
	}
	if baseEquipmentType.ObjectModel != nil {
		_ = s.xmlUtil.ParseXMLToModel(*baseEquipmentType.ObjectModel, &baseEquipmenttypeDto.XmlTypeDto)
	}
	if baseEquipmentType.LedgerModel != nil {
		_ = s.xmlUtil.ParseXMLToModel(*baseEquipmentType.LedgerModel, &baseEquipmenttypeDto.XmlTypeDto)
	}
	return baseEquipmenttypeDto, nil
}

func (s *equipmentService) ImportEquipment(c *gin.Context, dto equipment.ImportEquipmentDTO) (bool, error) {
	log.Infof("ImportEquipment start:{}", dto)
	equipmentListDB := s.repo.GetAllMrid(c)
	baseFeederMridListDB := s.srv.Store().FeederRepository().GetAllMrid(c)
	stationMridListDB := s.srv.Store().StationRepository().GetAllMrid(c)
	baseRadioAreaMridListDB := s.srv.Store().RadioAreaRepository().GetAllMrid(c)
	regionListDB := s.srv.Store().RegionRepository().GetAllMrid(c)
	subregionListDB := s.srv.Store().SubregionRepository().GetAllMrid(c)
	equipmentTypeAllHasPsrtypeId := s.repoType.GetAllHasPsrtypeId(c)
	equipmentSmalltypeAllHasPsrtypeId := s.srv.Store().EquipmentSmallTypeRepository().GetAllHasPsrtypeId(c)
	voltageBaseListHasPsrtypeId := s.srv.Store().VoltageBaseRepository().GetAllMrid(c)
	equipmentTypeListDBStringMap := make(map[string]*tbaseequipmenttype.TBaseEquipmentType)
	equipmentTypeListDBIntMap := make(map[int32]*tbaseequipmenttype.TBaseEquipmentType)
	equipmentSmalltypeListDBMap := make(map[string]*tbaseequipmentsmalltype.TBaseEquipmentSmalltype)
	voltageBaseListDBMap := make(map[string]*tbasevoltagebase.TBaseVoltageBase)
	equipmentListDBMap := make(map[string]string)
	for _, equipmentE := range equipmentListDB {
		equipmentListDBMap[*equipmentE] = ""
	}
	for _, equipmentType := range equipmentTypeAllHasPsrtypeId {
		equipmentTypeListDBStringMap[equipmentType.PsrtypeID] = equipmentType
		equipmentTypeListDBIntMap[equipmentType.ID] = equipmentType
	}
	for _, equipmentSmalltype := range equipmentSmalltypeAllHasPsrtypeId {
		equipmentSmalltypeListDBMap[equipmentSmalltype.PsrtypeID] = equipmentSmalltype
	}
	for _, voltageBase := range voltageBaseListHasPsrtypeId {
		voltageBaseListDBMap[*voltageBase.ResID] = voltageBase
	}
	//需要新增的台账
	tempTime := time.Now().UnixMilli()
	equipmentListAdd := make([]*tbaseequipment.TBaseEquipment, 0)
	// 2. 给重名（不同 mrid）的设备名字后面加 _i
	nameIndex := make(map[string]int)
	// 3. 判断是否重名不重mrid
	mridName := make(map[string]string)
	errMsg := make([]string, 0)
	baseFeederListAdd := make([]tbasefeeder.TBaseFeeder, 0)
	stationListAdd := make([]tbasestation.TBaseStation, 0)
	baseRadioAreaListAdd := make([]tbaseradioarea.TBaseRadioArea, 0)
	//baseElectricityUserAdd := make([]tbaseelectricityuser.TBaseElectricityUser, 0)

	//需要更新的台账
	equipmentListUpdate := make([]*tbaseequipment.TBaseEquipment, 0)
	baseFeederListUpdate := make([]*tbasefeeder.TBaseFeeder, 0)
	stationListUpdate := make([]tbasestation.TBaseStation, 0)
	baseRadioAreaListUpdate := make([]tbaseradioarea.TBaseRadioArea, 0)
	//baseElectricityUserUpdate := make([]tbaseelectricityuser.TBaseElectricityUser, 0)
	var region tbaseregion.TBaseRegion
	var subregion tbasesubregion.TBaseSubregion
	areaType := "KX"
	// 遍历 map
	equipmentMap := dto.EquipmentMap
	graphId := dto.GraphId
	//subregionId := dto.SubregionId
	if equipmentMap == nil {
		return false, errors.WithCode(code.ErrBusinessCode, "设备数据为空")
	}
	for k, v := range equipmentMap {
		_ = k // 如果你没用到key，可以这样忽略

		// 从map中获取 type、name、id
		typeVal := v["type"]
		nameVal := v["name"]
		idVal := v["id"]

		// 过滤类型
		//if typeVal != "GeographicalRegion" && typeVal != "SubGeographicalRegion" {
		//	continue
		//}
		// 赋值逻辑
		if typeVal == "GeographicalRegion" {
			region.Mrid = idVal
			region.Name = nameVal
			region.Description = nameVal
			region.PathName = nameVal
		} else if typeVal == "SubGeographicalRegion" {
			subregion.Mrid = idVal
			subregion.Name = nameVal
			subregion.Description = nameVal
		}
	}
	if region.Name == "" || subregion.Name == "" {
		return false, errors.WithCode(code.ErrBusinessCode, "区域或子区域名称为空")
	}
	subregion.PathName = region.PathName + "-" + subregion.Name
	subregion.RegionMrid = region.Mrid
	//收集没有所属馈线、变电站的设备
	exceptionEquipmenIdList := make([]*string, 0)
	//馈线图的变电站、馈线
	kxStationId := ""
	kxFeederId := ""
	//获取台区图的台区id
	lowVoltageAreasId := ""
	lowVoltageAreasFeederId := ""
	//获取低压台区相关
	// 遍历找到第一个 LowVoltageAreas
	for _, val := range equipmentMap {
		if val["type"] == "LowVoltageAreas" {
			stringMap := val
			typ := stringMap["type"]
			name := stringMap["name"]
			id := stringMap["id"]
			fileName := stringMap["fileName"]
			belongToPowerTransformer := stringMap["BelongToPowerTransformer"]

			areaType = "TQ"
			lowVoltageAreasId = id

			// 处理所属馈线
			if transformer, ok := equipmentMap[belongToPowerTransformer]; ok {
				// 优先取 EquipmentBelongtoFeeder，没有则取 EquipmentContainer
				feederId := transformer["EquipmentBelongtoFeeder"]
				if feederId == "" {
					feederId = transformer["EquipmentContainer"]
				}
				lowVoltageAreasFeederId = feederId
			} else {
				// 遍历找第一个 PowerTransformer
				for _, pt := range equipmentMap {
					if pt["type"] == "PowerTransformer" {
						lowVoltageAreasFeederId = pt["EquipmentContainer"]
						break
					}
				}
			}

			// 构建 BaseRadioArea
			baseRadioArea := &tbaseradioarea.TBaseRadioArea{
				Mrid:          id,
				Name:          name,
				Description:   name,
				SubregionMrid: subregion.Mrid,
				RegionMrid:    region.Mrid,
				FeederMrid:    lowVoltageAreasFeederId,
				GraphMain:     graphId,
				Prefix:        graphImportPrefix(c, fileName),
			}

			// 查询台区类型
			baseRadioAreaType, _ := s.srv.Store().RadioAreaTypeRepository().GetByAliasName(c, typ)

			if baseRadioAreaType != nil {
				baseRadioArea.Type = baseRadioAreaType.ID
				baseRadioArea.ObjectCase = *baseRadioAreaType.ObjectModel
				baseRadioArea.ObjectCaseFlag = 0
			}

			// 判断新增还是更新
			exist := false
			for _, dbMrid := range baseRadioAreaMridListDB {
				if *dbMrid == baseRadioArea.Mrid {
					exist = true
					break
				}
			}
			if !exist {
				baseRadioAreaListAdd = append(baseRadioAreaListAdd, *baseRadioArea)
			} else {
				baseRadioAreaListUpdate = append(baseRadioAreaListUpdate, *baseRadioArea)
			}
			break
		}
	}
	// 台区成图
	if areaType == "TQ" {
		for _, val := range equipmentMap {
			if val == nil || val["PSRType"] == "" {
				continue
			}
			stringMap := val
			typ := stringMap["type"]
			name := stringMap["name"]
			aliasname := stringMap["aliasname"]
			id := stringMap["id"]
			fileName := stringMap["fileName"]
			baseVoltage := stringMap["BaseVoltage"]
			// 分割 PSRType
			psrType := ""
			if parts := strings.Split(val["PSRType"], "_"); len(parts) >= 2 {
				psrType = parts[1]
			}

			// 跳过类型
			switch typ {
			case "Terminal", "EnergyConsumer":
				continue
			}

			// ===================== 构建设备 =====================
			equipment := &tbaseequipment.TBaseEquipment{}
			equipment.Mrid = id
			equipment.Name = name
			equipment.AliasName = &aliasname
			equipment.Description = name
			equipment.Aggregate = 0
			equipment.NormallyServiceFlag = 1
			tempClass := int32(1)
			equipment.EquipmentClass = &tempClass
			equipment.SubregionMrid = &subregion.Mrid
			equipment.RegionMrid = &region.Mrid
			equipment.RadioAreaMrid = &lowVoltageAreasId
			equipment.FeederMrid = &lowVoltageAreasFeederId
			temp := graphImportPrefix(c, fileName)
			equipment.Prefix = &temp
			//现在成图不需要生成点表，不用默认设置系统rtu
			// 表箱特殊名称
			if typ == "MeterBox" {
				if name != "" {
					equipment.Name = name
				} else {
					equipment.Name = importText(c, "用户计量箱-", "User Meter Box-") + id
				}
			}
			// 设备类型匹配
			//新版改为只有设备小类，取消设备通过设备大类匹配
			typeHasFlag := false
			if est, ok := equipmentSmalltypeListDBMap[psrType]; ok {
				equipment.EquipmentType = &est.EquipmentType
				equipment.EquipmentSmalltype = &est.ID
				equipment.LedgerCase = &est.LedgerModel
				equipment.ObjectCase = &est.ObjectModel
				typeHasFlag = true
			} else if et, ok := equipmentTypeListDBStringMap[psrType]; ok {
				temp := int64(et.ID)
				equipment.EquipmentType = &temp
				typeHasFlag = true
			}
			if !typeHasFlag {
				//不是同源id不需要生成设备
				continue
			}
			// 电压基准
			if vb, ok := voltageBaseListDBMap[baseVoltage]; ok && vb.ID != 0 {
				idInt := int64(vb.ID)
				equipment.VoltageBaseMrid = &idInt
			}

			// 新增 or 更新
			exist := false
			if _, ok := equipmentListDBMap[id]; ok {
				exist = true
			}
			if exist {
				// 查询现有设备
				equipmentHave, _ := s.srv.Store().EquipmentRepository().GetById(c, id)

				if equipmentHave != nil {
					// 保留原有 RTU
					if equipmentHave.RtuMrid != nil && *equipmentHave.RtuMrid != "" {
						equipment.RtuMrid = equipmentHave.RtuMrid
					}
					// 保留原有小类
					if equipmentHave.EquipmentSmalltype != nil && *equipmentHave.EquipmentSmalltype > 0 && equipmentHave.EquipmentSmalltype != equipment.EquipmentSmalltype {
						equipment.EquipmentSmalltype = equipmentHave.EquipmentSmalltype
						equipment.LedgerCase = equipmentHave.LedgerCase
						equipment.ObjectCase = equipmentHave.ObjectCase
					}
				}
				equipment.UpdatedAt = &tempTime
				equipmentListUpdate = append(equipmentListUpdate, equipment)
			} else {
				equipment.CreatedAt = &tempTime
				equipment.UpdatedAt = &tempTime
				_, ok := mridName[id]
				if !ok {
					mridName[id] = name
					_, okI := nameIndex[name]
					if !okI {
						nameIndex[name] = 0
					} else {
						equipment.Name = name + importText(c, "_重名设备_", "_Duplicate_") + strconv.Itoa(nameIndex[name])
						nameIndex[name]++
					}
				} else {
					errMsg = append(errMsg, id)
					log.Error(fmt.Sprintf("设备mrid重复，mrid:%s, name:%s,已存在的设备为：%s", id, name, mridName[id]))
					continue
				}
				equipmentListAdd = append(equipmentListAdd, equipment)
			}
		}
	} else if areaType == "KX" {
		for _, val := range equipmentMap {
			if val == nil || val["PSRType"] == "" {
				continue
			}

			stringMap := val
			name := stringMap["name"]
			aliasname := stringMap["aliasname"]
			id := stringMap["id"]
			normalEnergizingSubstation := stringMap["NormalEnergizingSubstation"]
			fileName := stringMap["fileName"]
			isCurrentFeeder := stringMap["IsCurrentFeeder"]
			baseVoltage := stringMap["BaseVoltage"]
			equipmentBelongtoFeeder := stringMap["EquipmentBelongtoFeeder"]
			equipmentContainer := stringMap["EquipmentContainer"]

			// 拆分 PSRType
			psrType := ""
			if parts := strings.Split(val["PSRType"], "_"); len(parts) >= 2 {
				psrType = parts[1]
			}

			// 拆分 Assets
			assets := ""
			if val["Assets"] != "" {
				if parts := strings.Split(val["Assets"], "_"); len(parts) >= 2 {
					assets = parts[1]
				}
			}

			// ===================== Switch 根据 psrType 处理 =====================
			switch psrType {

			// ===================== 1. 馈线 =====================
			case "10000100":
				if isCurrentFeeder == "false" {
					continue
				}
				kxFeederId = id
				baseFeeder := &tbasefeeder.TBaseFeeder{}
				baseFeeder.Mrid = id
				baseFeeder.Name = name
				baseFeeder.Description = name
				baseFeeder.SubregionMrid = subregion.Mrid
				baseFeeder.RegionMrid = region.Mrid
				baseFeeder.StationMrid = normalEnergizingSubstation
				baseFeeder.Prefix = graphImportPrefix(c, fileName)
				if isCurrentFeeder == "true" {
					baseFeeder.ActiveBalanceGraph = graphId
					baseFeeder.MonitorGraph = graphId
				}

				// 查询馈线类型
				//baseFeederType, _ := baseFeederTypeService.LambdaQuery().Eq("psrtype_id", psrType).One()
				baseFeederType, _ := s.srv.Store().FeederRepository().GetFeederByPsrType(c, psrType)
				if baseFeederType != nil {
					baseFeeder.ObjectCase = baseFeederType.ObjectCase
					baseFeeder.ObjectCaseFlag = 0
					baseFeeder.Type = baseFeederType.Type
				}
				// 新增/更新
				existFeeder := false
				for _, m := range baseFeederMridListDB {
					if *m == baseFeeder.Mrid {
						existFeeder = true
						break
					}
				}
				if !existFeeder {
					baseFeederListAdd = append(baseFeederListAdd, *baseFeeder)
				} else {
					baseFeederListUpdate = append(baseFeederListUpdate, baseFeeder)
				}

			// ===================== 2. 变电站 =====================
			case "30000000":
				station := &tbasestation.TBaseStation{}
				kxStationId = id
				station.Name = name
				station.Mrid = id
				station.AssetID = assets
				station.Description = graphImportPrefix(c, fileName)
				station.SubregionMrid = subregion.Mrid
				station.StationType = 1 // 固定写死

				// 新增/更新
				existStation := false
				for _, m := range stationMridListDB {
					if *m == station.Mrid {
						existStation = true
						break
					}
				}
				if !existStation {
					stationListAdd = append(stationListAdd, *station)
				} else {
					stationListUpdate = append(stationListUpdate, *station)
				}

			// ===================== 3. 默认 → 普通设备 =====================
			default:
				equipment := &tbaseequipment.TBaseEquipment{}
				equipment.Mrid = id
				equipment.Name = name
				equipment.AliasName = &aliasname
				equipmentClass := int32(1)
				equipment.EquipmentClass = &equipmentClass
				equipment.Description = name
				equipment.Aggregate = 0
				equipment.NormallyServiceFlag = 1
				equipment.SubregionMrid = &subregion.Mrid
				equipment.RegionMrid = &region.Mrid
				equipment.AssetID = &assets
				tempPre := graphImportPrefix(c, fileName)
				equipment.Prefix = &tempPre
				// 匹配设备类型
				typeHasFlag := false
				if est, ok := equipmentSmalltypeListDBMap[psrType]; ok {
					equipment.EquipmentType = &est.EquipmentType
					equipment.EquipmentSmalltype = &est.ID
					equipment.LedgerCase = &est.LedgerModel
					equipment.ObjectCase = &est.ObjectModel
					typeHasFlag = true
				} else if et, ok := equipmentTypeListDBStringMap[psrType]; ok {
					temp := int64(et.ID)
					equipment.EquipmentType = &temp
					typeHasFlag = true
				}
				if !typeHasFlag {
					//不是同源id不需要生成设备
					continue
				}
				equipment.FeederMrid = &equipmentBelongtoFeeder
				// 电压基准
				if vb, ok := voltageBaseListDBMap[baseVoltage]; ok && vb.ID != 0 {
					idInt := int64(vb.ID)
					equipment.VoltageBaseMrid = &idInt
				}

				// 处理变电站 ID
				eqContainer, containerOk := equipmentMap[equipmentContainer]
				if equipmentBelongtoFeeder == "" && containerOk {
					containerPsrType := ""
					if parts := strings.Split(eqContainer["PSRType"], "_"); len(parts) >= 2 {
						containerPsrType = parts[1]
					}
					if containerPsrType == "30000000" {
						equipment.StationMrid = equipmentContainer
					} else {
						exceptionEquipmenIdList = append(exceptionEquipmenIdList, &equipment.Mrid)
					}
				} else if equipmentBelongtoFeeder != "" {
					if baseFeederMap, ok := equipmentMap[equipmentBelongtoFeeder]; ok {
						nes := baseFeederMap["NormalEnergizingSubstation"]
						if nes != "" {
							equipment.StationMrid = nes
							kxStationId = nes
							kxFeederId = *equipment.FeederMrid
						}
					}
				}

				// 新增 or 更新
				existEq := false
				if _, ok := equipmentListDBMap[id]; ok {
					existEq = true
				}
				if existEq {
					// 查询现有设备
					equipmentHave, _ := s.srv.Store().EquipmentRepository().GetById(c, id)

					if equipmentHave != nil {
						// 保留原有 RTU
						if equipmentHave.RtuMrid != nil && *equipmentHave.RtuMrid != "" {
							equipment.RtuMrid = equipmentHave.RtuMrid
						}
						// 保留原有小类
						if equipmentHave.EquipmentSmalltype != nil && *equipmentHave.EquipmentSmalltype > 0 && equipmentHave.EquipmentSmalltype != equipment.EquipmentSmalltype {
							equipment.EquipmentSmalltype = equipmentHave.EquipmentSmalltype
							equipment.LedgerCase = equipmentHave.LedgerCase
							equipment.ObjectCase = equipmentHave.ObjectCase
						}
					}
					equipment.UpdatedAt = &tempTime
					equipmentListUpdate = append(equipmentListUpdate, equipment)
				} else {
					equipment.UpdatedAt = &tempTime
					equipment.CreatedAt = &tempTime
					_, ok := mridName[id]
					if !ok {
						mridName[id] = name
						_, okI := nameIndex[name]
						if !okI {
							nameIndex[name] = 0
						} else {
							equipment.Name = name + importText(c, "_重名设备_", "_Duplicate_") + strconv.Itoa(nameIndex[name])
							nameIndex[name]++
						}
					} else {
						errMsg = append(errMsg, id)
						log.Error(fmt.Sprintf("设备mrid重复，mrid:%s, name:%s,已存在的设备为：%s", id, name, mridName[id]))
						continue
					}
					equipmentListAdd = append(equipmentListAdd, equipment)
				}
			}
		}
	}
	// 新增区域
	if !utils.Contains(regionListDB, region.Mrid) {
		// 查询是否已存在同名 但 不同mrid的区域
		existRegion, _ := s.srv.Store().RegionRepository().GetByName(c, region.Name)
		if existRegion != nil && existRegion.Mrid != region.Mrid {
			log.Error(fmt.Sprintf("区域名-%s已存在，系统区域id为%s，同源模型区域id为%s", region.Name, existRegion.Mrid, region.Mrid))
			return false, errors.WithCode(code.ErrBusinessCode, fmt.Sprintf("区域名-%s已存在，系统区域id为%s，同源模型区域id为%s", region.Name, existRegion.Mrid, region.Mrid))
		}
		// 保存
		_, _ = s.srv.Store().RegionRepository().Add(c, &region)
	}

	// 新增子区域
	if !utils.Contains(subregionListDB, subregion.Mrid) {
		// 查询是否已存在同名 但 不同mrid的子区域
		existSubRegion, _ := s.srv.Store().SubregionRepository().GetByName(c, subregion.Name)

		if existSubRegion != nil && existSubRegion.Mrid != subregion.Mrid {
			log.Error(fmt.Sprintf("子区域-%s已存在，系统子区域id为%s，同源模型子区域id为%s", subregion.Name, existSubRegion.Mrid, subregion.Mrid))
			return false, errors.WithCode(code.ErrBusinessCode, fmt.Sprintf("子区域-%s已存在，系统子区域id为%s，同源模型子区域id为%s", subregion.Name, existSubRegion.Mrid, subregion.Mrid))
		}
		// 保存
		_, _ = s.srv.Store().SubregionRepository().Add(c, &subregion)
	}
	if areaType == "KX" {
		// ==================== 新增或更新变电站 ====================
		if len(stationListAdd) > 0 {
			// 校验重名
			for _, station := range stationListAdd {
				existStation, _ := s.srv.Store().StationRepository().GetByName(c, station.Name)
				if existStation != nil && existStation.Mrid != station.Mrid {
					log.Error(fmt.Sprintf("变电站-%s已存在，系统变电站id为%s，同源模型变电站id为%s", station.Name, existStation.Mrid, station.Mrid))
					return false, errors.WithCode(code.ErrBusinessCode, fmt.Sprintf("变电站-%s已存在，系统变电站id为%s，同源模型变电站id为%s", station.Name, existStation.Mrid, station.Mrid))
				}
			}
			// 批量保存
			_, _ = s.srv.Store().StationRepository().BatchCreateOrUpdate(c, stationListAdd)
		}
		// 更新变电站
		if len(stationListUpdate) > 0 {
			// 更新变电站
			_, _ = s.srv.Store().StationRepository().BatchCreateOrUpdate(c, stationListUpdate)
		}

		// ==================== 新增或更新馈线 ====================
		if len(baseFeederListAdd) > 0 {
			// 校验重名
			for _, feeder := range baseFeederListAdd {
				existFeeder, _ := s.srv.Store().FeederRepository().GetByName(c, feeder.Name)
				if existFeeder != nil && existFeeder.Mrid != feeder.Mrid {
					log.Error(fmt.Sprintf("馈线-%s已存在，系统馈线id为%s，同源模型馈线id为%s", feeder.Name, existFeeder.Mrid, feeder.Mrid))
					return false, errors.WithCode(code.ErrBusinessCode, fmt.Sprintf("馈线-%s已存在，系统馈线id为%s，同源模型馈线id为%s", feeder.Name, existFeeder.Mrid, feeder.Mrid))
				}
			}
			// 批量保存
			_, _ = s.srv.Store().FeederRepository().BatchCreateOrUpdate(c, baseFeederListAdd)
		}

		// 更新馈线
		if len(baseFeederListUpdate) > 0 {
			for _, feeder := range baseFeederListUpdate {
				// 过滤空数据
				if feeder.StationMrid == "" && feeder.ActiveBalanceGraph == "" {
					continue
				}
				_, _ = s.srv.Store().FeederRepository().Update(c, feeder)
			}
		}

		// ==================== 新增或更新设备 ====================
		if len(equipmentListAdd) > 0 {
			// 修复异常设备的 馈线/变电站

			// 记录Redis
			mridList := make([]string, 0, len(equipmentListAdd))
			for _, eq := range equipmentListAdd {
				if utils.Contains(exceptionEquipmenIdList, eq.Mrid) {
					eq.FeederMrid = &kxFeederId
					eq.StationMrid = kxStationId
				}
				mridList = append(mridList, eq.Mrid)
				//如果是开关设备生成虚拟SwitchPos
				var tempCase equipment.BaseEquipmentSmalltypeDTO
				tempCase.Id = 10007
				tempFlag := true
				_ = s.xmlUtil.ParseXMLToModel(TempObjectCase, &tempCase.XmlTypeDto)
				if eq.EquipmentType != nil && *eq.EquipmentType == 10007 {
					tempRtuMrid := SYSRTUMRID
					eq.RtuMrid = &tempRtuMrid
					addEquipmentCase := equipment.AddEquipmentAndCase{
						Equipment:                 *eq,
						BaseEquipmentSmalltypeDto: tempCase,
						AddPointFlag:              &tempFlag,
					}
					go func() {
						_, _ = s.AutoAddAcqScadaSync(c, addEquipmentCase)
					}()
				}
			}
			// 批量保存
			_, _ = s.srv.Store().EquipmentRepository().BatchAdd(c, equipmentListAdd)
			s.srv.BaseScadaService().SetSaveOrUpdateTmpRedis(c,
				mridList,
				scada_api.ADD.GetOperation(),
				scada_api.UPDATE_EQUIPMENT.GetKey(),
				scada_api.TABLE_EQUIPMENT.GetTableName(),
			)
		}

		if len(equipmentListUpdate) > 0 {
			// 修复异常设备
			mridList := make([]string, 0, len(equipmentListUpdate))
			for _, eq := range equipmentListUpdate {
				if utils.Contains(exceptionEquipmenIdList, eq.Mrid) {
					eq.FeederMrid = &kxFeederId
					eq.StationMrid = kxStationId
				}
				mridList = append(mridList, eq.Mrid)
			}
			_, _ = s.srv.Store().EquipmentRepository().BatchCreateOrUpdate(c, equipmentListUpdate)
			s.srv.BaseScadaService().SetSaveOrUpdateTmpRedis(c,
				mridList,
				scada_api.EDIT.GetOperation(),
				scada_api.UPDATE_EQUIPMENT.GetKey(),
				scada_api.TABLE_EQUIPMENT.GetTableName(),
			)
		}
	} else if areaType == "TQ" {
		// ==================== 新增或更新台区 ====================
		// 新增台区
		if len(baseRadioAreaListAdd) > 0 {
			for i := range baseRadioAreaListAdd {
				ra := baseRadioAreaListAdd[i]
				feederDB, _ := s.srv.Store().FeederRepository().GetFeeder(c, ra.FeederMrid)
				if feederDB != nil {
					ra.StationMrid = feederDB.StationMrid
				}
			}
			_, _ = s.srv.Store().RadioAreaRepository().BatchCreateOrUpdate(c, baseRadioAreaListAdd)
		}
		// 更新台区
		if len(baseRadioAreaListUpdate) > 0 {
			for _, ra := range baseRadioAreaListUpdate {
				feederDB, _ := s.srv.Store().FeederRepository().GetFeeder(c, ra.FeederMrid)
				if feederDB != nil {
					ra.StationMrid = feederDB.StationMrid
				}
			}
		}
		// ==================== 新增或更新设备 ====================
		// 新增设备
		if len(equipmentListAdd) > 0 {
			for i := range equipmentListAdd {
				eq := equipmentListAdd[i]
				feederDB, _ := s.srv.Store().FeederRepository().GetFeeder(c, *eq.FeederMrid)
				if feederDB != nil {
					eq.StationMrid = feederDB.StationMrid
				}
			}
			// 批量保存
			_, _ = s.srv.Store().EquipmentRepository().BatchAdd(c, equipmentListAdd)

			// 记录Redis
			mridList := make([]string, 0, len(equipmentListAdd))
			for _, eq := range equipmentListAdd {
				mridList = append(mridList, eq.Mrid)
			}
			s.srv.BaseScadaService().SetSaveOrUpdateTmpRedis(c,
				mridList,
				scada_api.ADD.GetOperation(),
				scada_api.UPDATE_EQUIPMENT.GetKey(),
				scada_api.TABLE_EQUIPMENT.GetTableName(),
			)
		}
		// 更新设备
		if len(equipmentListUpdate) > 0 {
			for _, eq := range equipmentListUpdate {
				feederDB, _ := s.srv.Store().FeederRepository().GetFeeder(c, *eq.FeederMrid)
				if feederDB != nil {
					eq.StationMrid = feederDB.StationMrid
				}
			}
			_, _ = s.srv.Store().EquipmentRepository().BatchCreateOrUpdate(c, equipmentListUpdate)

			// 记录Redis
			mridList := make([]string, 0, len(equipmentListUpdate))
			for _, eq := range equipmentListUpdate {
				mridList = append(mridList, eq.Mrid)
			}
			s.srv.BaseScadaService().SetSaveOrUpdateTmpRedis(c,
				mridList,
				scada_api.EDIT.GetOperation(),
				scada_api.UPDATE_EQUIPMENT.GetKey(),
				scada_api.TABLE_EQUIPMENT.GetTableName(),
			)
		}

		// ==================== 新增或更新用电用户 ====================
		// 新增用户
	}
	// 现在cim导入不生成点表
	if len(errMsg) > 0 {
		return true, errors.WithCode(code.ErrBusinessCode, strings.Join(errMsg, ","))
	}
	return true, nil
}
func (s *equipmentService) ListByMridList(c *gin.Context, dto equipment.EquipmentQueryDTO) ([]*equipment.EquipmentVO, error) {
	var equipmentClassList []int32
	if dto.Equclassid != nil {
		equipmentClassListRes, _ := s.repoType.GetEquipmentTypeIds(c, int(*dto.Equclassid))
		if len(equipmentClassListRes) > 0 {
			for _, equipmentClass := range equipmentClassListRes {
				equipmentClassList = append(equipmentClassList, equipmentClass.ID)
			}
		}
	}
	return s.repo.ListByMridList(c, dto, equipmentClassList)
}

func (s *equipmentService) ListVo(c *gin.Context, mrid string) (*equipment.EquipmentPageVO, error) {
	return s.repo.PageVO(c, mrid)
}

func (s *equipmentService) Clone(c *gin.Context, mrid string) (*equipment.EquipmentPageVO, error) {
	res, err := s.repo.PageVO(c, mrid)
	if err != nil {
		log.Error("equipmentService.Clone error")
		return nil, err
	}
	if res == nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "设备不存在")
	}
	name := res.Name
	res.Mrid = utils.GenerateRandomID()
	res.Name = name + "(克隆设备,请重新修改)"
	res.CloneEquipmentMrid = mrid
	res.CloneEquipmentName = name
	return res, nil
}

func (s *equipmentService) PageSecondNew(c *gin.Context, dto *equipment.EquipmentQueryNewDTO) ([]*equipment.EquipmentPageVO, int, error) {
	var equipmentClassList []int32
	//二次设备
	equipmentClassListRes, _ := s.repoType.GetEquipmentTypeIds(c, 2)
	if len(equipmentClassListRes) > 0 {
		for _, equipmentClass := range equipmentClassListRes {
			equipmentClassList = append(equipmentClassList, equipmentClass.ID)
		}
	} else {
		return make([]*equipment.EquipmentPageVO, 0), 0, nil
	}
	return s.repo.PageSecondNew(c, dto, equipmentClassList)
}

func (s *equipmentService) PageOneNew(c *gin.Context, dto *equipment.EquipmentQueryNewDTO) ([]*equipment.EquipmentPageVO, int, error) {
	var equipmentClassList []int32
	//一次设备
	equipmentClassListRes, _ := s.repoType.GetEquipmentTypeIds(c, 1)
	if len(equipmentClassListRes) > 0 {
		for _, equipmentClass := range equipmentClassListRes {
			equipmentClassList = append(equipmentClassList, equipmentClass.ID)
		}
	} else {
		return make([]*equipment.EquipmentPageVO, 0), 0, nil
	}
	return s.repo.PageOneNew(c, dto, equipmentClassList)
}

func (s *equipmentService) ListByQueryDTO(c *gin.Context, queryDTO *equipment.EquipmentQueryOneDTO) ([]*equipment.EquipmentVO, error) {
	var equipmentClassList []int32
	if queryDTO.Equclassid != nil {
		equipmentClassListRes, _ := s.repoType.GetEquipmentTypeIds(c, int(*queryDTO.Equclassid))
		if len(equipmentClassListRes) > 0 {
			for _, equipmentClass := range equipmentClassListRes {
				equipmentClassList = append(equipmentClassList, equipmentClass.ID)
			}
		}
	}
	return s.repo.ListByQueryDTO(c, queryDTO, equipmentClassList)
}

func (s *equipmentService) UpdatePointStation(c *gin.Context, mrid string, station string) (bool, error) {
	_, _ = s.srv.ScadaYxService().UpdatePointStation(c, mrid, station)
	_, _ = s.srv.ScadaYcService().UpdatePointStation(c, mrid, station)
	_, _ = s.srv.ScadaYkService().UpdatePointStation(c, mrid, station)
	_, _ = s.srv.ScadaSetService().UpdatePointStation(c, mrid, station)
	_, _ = s.srv.ScadaDdService().UpdatePointStation(c, mrid, station)
	return true, nil
}

func (s *equipmentService) BatchUpdate(c *gin.Context, equipmentAndUpdateStation *equipment.UpdateEquipmentAndStationDTO) (bool, error) {
	equipmentEntity := equipmentAndUpdateStation.Equipment
	//if equipmentEntity.Mrid == "" {
	//	return false, errors.New("设备信息为空")
	//}
	batchUpdateMridListDTO := equipmentAndUpdateStation.BatchUpdateMridListDTO
	if len(batchUpdateMridListDTO.MridList) == 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "批量更新设备信息失败,id列表为空")
	}
	updateMarkEquipmentAndStationDto := equipmentAndUpdateStation.UpdateMarkEquipmentAndStationDto
	station, _ := s.srv.StationService().GetById(c, equipmentEntity.StationMrid)
	if station == nil {
		return false, errors.WithCode(code.ErrBusinessCode, "设备所属站不存在")
	} else {
		equipmentEntity.SubregionMrid = &station.SubregionMrid
		subregion, _ := s.srv.SubregionService().GetById(c, station.SubregionMrid)
		if subregion == nil {
			return false, errors.WithCode(code.ErrBusinessCode, "设备所属子区域不存在")
		} else {
			equipmentEntity.RegionMrid = &subregion.RegionMrid
		}
	}
	res, _ := s.repo.BatchUpdate(c, equipmentEntity, batchUpdateMridListDTO.MridList, updateMarkEquipmentAndStationDto)
	if equipmentAndUpdateStation.NeedUpdateStation {
		for _, equipmentMrid := range batchUpdateMridListDTO.MridList {
			_, _ = s.srv.EquipmentService().UpdatePointStation(c, equipmentMrid, equipmentEntity.StationMrid)
		}
	}
	if res {
		s.srv.BaseScadaService().SetSaveOrUpdateTmpRedis(c, batchUpdateMridListDTO.MridList, scada_api.EDIT.GetOperation(), scada_api.UPDATE_EQUIPMENT.GetKey(), scada_api.TABLE_EQUIPMENT.GetTableName())
	}
	return res, nil
}

func (s *equipmentService) UpdateEquipmentRPC(c *gin.Context, updateEquipmentDTO *equipment.UpdateEquipmentDTO) (bool, error) {
	//log.Infof("UpdateEquipmentRPC start:", updateEquipmentDTO)
	equipmentNew := updateEquipmentDTO.Equipment
	equipmentOld, _ := s.repo.GetById(c, equipmentNew.Mrid)
	if equipmentOld == nil {
		return false, errors.New("设备不存在")
	}
	if equipmentNew.Name == "" {
		equipmentNew.Name = equipmentOld.Name
	}
	//只有是终端管理调用都重新生成点表
	addPointFlag := true
	//如果rtu为空则不更新
	if equipmentNew.RtuMrid == nil {
		log.Info(fmt.Sprintf("设备：%s【终端】传入的RTU：%v有问题,现将已有的RTU:%v赋值进入设备", equipmentNew.Mrid, equipmentNew.RtuMrid, equipmentOld.RtuMrid))
		equipmentNew.RtuMrid = equipmentOld.RtuMrid
	}
	var equipmentTypes []tbaseequipmenttype.TBaseEquipmentType
	s.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipmenttype.TBaseEquipmentType{}).Find(&equipmentTypes)
	equipmentOneMap := make(map[int32]*tbaseequipmenttype.TBaseEquipmentType)
	equipmentTwoMap := make(map[int32]*tbaseequipmenttype.TBaseEquipmentType)
	equipmentOneList := make([]int32, 0)
	equipmentTwoList := make([]int32, 0)
	if len(equipmentTypes) > 0 {
		for _, equipmentType := range equipmentTypes {
			if equipmentType.EquipmentClass == 1 {
				equipmentOneMap[equipmentType.ID] = &equipmentType
				equipmentOneList = append(equipmentOneList, equipmentType.ID)
			} else if equipmentType.EquipmentClass == 2 {
				equipmentTwoMap[equipmentType.ID] = &equipmentType
				equipmentTwoList = append(equipmentTwoList, equipmentType.ID)
			}
		}
	}
	objectCase := ""
	var smalltypeDto equipment.BaseEquipmentSmalltypeDTO
	if equipmentNew.EquipmentSmalltype != nil && *equipmentNew.EquipmentSmalltype != 0 {
		baseEquipmentSmalltype, _ := s.srv.Store().EquipmentSmallTypeRepository().GetOneById(c, *equipmentNew.EquipmentSmalltype)
		if baseEquipmentSmalltype != nil {
			objectCase = baseEquipmentSmalltype.ObjectModel
		}
	} else if equipmentOld.ObjectCase != nil {
		objectCase = *equipmentOld.ObjectCase
	}
	if objectCase != "" {
		equipmentNew.ObjectCase = &objectCase
		_ = s.xmlUtil.ParseXMLToModel(objectCase, &smalltypeDto.XmlTypeDto)
		if equipmentNew.EquipmentSmalltype != nil {
			smalltypeDto.Id = *equipmentNew.EquipmentSmalltype
		}
	}
	var smalltypeOld common.XmlTypeDto
	if updateEquipmentDTO.ObjectModelLedger != nil && len(updateEquipmentDTO.ObjectModelLedger) > 0 {
		if equipmentOld.LedgerCase != nil && *equipmentOld.LedgerCase != "" {
			// 1. 新台账转 map：key=Name, value=ModelXML（覆盖重复key）
			ledgerMap := make(map[string]*common.ModelXML)
			for _, model := range updateEquipmentDTO.ObjectModelLedger {
				ledgerMap[model.Name] = model
			}

			// 2. 解析旧台账XML -> 实体对象
			_ = s.xmlUtil.ParseXMLToModel(*equipmentOld.LedgerCase, &smalltypeOld)
			objectModelLedgerOld := smalltypeOld.ObjectModelLedger

			// 3. 旧台账转 map
			ledgerMapOld := make(map[string]*common.ModelXML)
			for _, model := range objectModelLedgerOld {
				ledgerMapOld[model.Name] = model
			}

			// 4. 用新值覆盖旧值（只覆盖存在的key）
			for key, newModel := range ledgerMap {
				if _, exists := ledgerMapOld[key]; exists {
					ledgerMapOld[key] = newModel
				}
			}

			// 5. map 转 list，并按照 modelIndex 排序（防止乱序）
			objectModelLedgerNew := make([]*common.ModelXML, 0)
			for _, v := range ledgerMapOld {
				objectModelLedgerNew = append(objectModelLedgerNew, v)
			}
			// 排序：根据 ModelIndex 升序
			sort.Slice(objectModelLedgerNew, func(i, j int) bool {
				return objectModelLedgerNew[i].ModelIndex < objectModelLedgerNew[j].ModelIndex
			})

			// 6. 设置回旧对象
			smalltypeOld.ObjectModelLedger = objectModelLedgerNew

			// 7. 序列化为台账XML，设置标记=1
			ledgerCase, _ := s.xmlUtil.TypeLedgerModel(&smalltypeOld)
			equipmentNew.LedgerCase = &ledgerCase // 字符串转指针
			flag := int64(1)
			equipmentNew.LedgerCaseFlag = &flag
		}
	} else {
		log.Info("无需更新新台账模板")
		equipmentNew.LedgerCase = equipmentOld.LedgerCase
	}
	currentTime := time.Now().UnixMilli()
	equipmentNew.UpdatedAt = &currentTime
	var equipmentSmallTypesDTU []*tbaseequipmentsmalltype.TBaseEquipmentSmalltype
	s.srv.Store().GetGORMDB().Model(&tbaseequipmentsmalltype.TBaseEquipmentSmalltype{}).Where("alias_name like ?", "%DTU%").Find(&equipmentSmallTypesDTU)
	mapDTUType := make(map[int64]*tbaseequipmentsmalltype.TBaseEquipmentSmalltype)
	if equipmentSmallTypesDTU != nil && len(equipmentSmallTypesDTU) > 0 {
		for _, smalltype := range equipmentSmallTypesDTU {
			mapDTUType[smalltype.ID] = smalltype
		}
	}
	if equipmentNew.EquipmentType != nil && equipmentOneMap[int32(*equipmentNew.EquipmentType)] != nil {
		//是一次设备需要进行判断是否有父设备
		if equipmentNew.ParentMrid != nil && *equipmentNew.ParentMrid != "" {
			parentEquipment, _ := s.srv.Store().EquipmentRepository().GetById(c, *equipmentNew.ParentMrid)
			if parentEquipment == nil {
				log.Error("设备父设备不存在")
				return false, errors.WithCode(code.ErrBusinessCode, "设备父设备不存在")
			}
			if parentEquipment.EquipmentType != nil && equipmentTwoMap[int32(*parentEquipment.EquipmentType)] != nil {
				if parentEquipment.EquipmentType != nil && (*parentEquipment.EquipmentType == 20004 || *parentEquipment.EquipmentType == 20005 || mapDTUType[*parentEquipment.EquipmentSmalltype] != nil) {
					log.Infof("一次设备关联二次设备为FTU/DTU,将采用二次设备点表生成采集点")
					objectCase = *parentEquipment.ObjectCase
					var smalltypeDtoParent equipment.BaseEquipmentSmalltypeDTO
					_ = s.xmlUtil.ParseXMLToModel(objectCase, &smalltypeDtoParent.XmlTypeDto)
					smalltypeDtoParent.Id = *parentEquipment.EquipmentSmalltype
					smalltypeDto = smalltypeDtoParent
				}
			} else {
				log.Warn("设备父设备不是二次设备！")
			}
		}
	} else if equipmentNew.EquipmentType != nil && equipmentTwoMap[int32(*equipmentNew.EquipmentType)] != nil {
		//是二次设备

		// 判断是否是DTU设备/FTU设备
		if equipmentNew.EquipmentType != nil && (*equipmentNew.EquipmentType == 20004 || *equipmentNew.EquipmentType == 20005 || mapDTUType[*equipmentNew.EquipmentSmalltype] != nil) {
			//查询所有绑定了改设备的一次设备
			var equipmentOnes []*tbaseequipment.TBaseEquipment
			s.srv.Store().GetGORMDB().Model(&tbaseequipment.TBaseEquipment{}).Where("parent_mrid = ?", equipmentNew.Mrid).Where("equipment_class in (?)", equipmentOneList).Find(&equipmentOnes)
			if equipmentOnes != nil && len(equipmentOnes) > 0 {
				//更新所有一次设备的采集点点表
				go func() {
					for _, equipmentOne := range equipmentOnes {
						addEquipmentAndCaseOne := equipment.AddEquipmentAndCase{
							Equipment:                 *equipmentOne,
							BaseEquipmentSmalltypeDto: smalltypeDto,
							AddPointFlag:              &addPointFlag,
						}
						//_, _ = s.srv.EquipmentService().DeleteScadaByModelCase(c, equipmentNew.Mrid)
						resAdd, _ := s.AutoAddAcqScadaSync(c, addEquipmentAndCaseOne)
						if !resAdd {
							log.Infof("生成设备：%s 设备点表失败 ", equipmentOne.Mrid)
						}
						log.Infof("一次设备：%s 关联二次设备：%s", equipmentOne.Mrid, equipmentNew.Mrid)
					}
				}()
			}
		}
	}
	res, _ := s.repo.UpdateEquipmentRPC(c, equipmentNew)
	if res {
		//增量同步
		s.srv.BaseScadaService().SetStringSaveOrUpdateTmpRedis(c, equipmentNew.Mrid, scada_api.EDIT.GetOperation(), scada_api.UPDATE_EQUIPMENT.GetKey(), scada_api.TABLE_EQUIPMENT.GetTableName())
		if addPointFlag {
			addEquipmentAndCase := equipment.AddEquipmentAndCase{
				Equipment:                 equipmentNew,
				BaseEquipmentSmalltypeDto: smalltypeDto,
				AddPointFlag:              &addPointFlag,
			}
			go func() {
				//_, _ = s.srv.EquipmentService().DeleteScadaByModelCase(c, equipmentNew.Mrid)
				resAuto, _ := s.AutoAddAcqScadaSync(c, addEquipmentAndCase)
				if !resAuto {
					log.Info(equipmentNew.Mrid + "自动添加设备点表失败")
				}
			}()
		}
	}
	return res, nil
}

func (s *equipmentService) UpdateEquipmentAndCase(c *gin.Context, updataEquipmentAndCase *equipment.UpdataEquipmentAndCase) (bool, error) {
	baseEquipmentSmalltypeDto := updataEquipmentAndCase.BaseEquipmentSmalltypeDto
	updateEquipmentAndStationDto := updataEquipmentAndCase.EquipmentAndUpdateStation
	objectCase := ""
	ledgerCase := ""
	if baseEquipmentSmalltypeDto.Id != 0 {
		objectCase, _ = s.xmlUtil.TypeToObjectModel(&baseEquipmentSmalltypeDto.XmlTypeDto)
		ledgerCase, _ = s.xmlUtil.SmalltypeToLedgerModel(&baseEquipmentSmalltypeDto.XmlTypeDto)
	} else {
		var smalltypeDto equipment.BaseEquipmentSmalltypeDTO
		if updateEquipmentAndStationDto.Equipment.EquipmentSmalltype != nil && *updateEquipmentAndStationDto.Equipment.EquipmentSmalltype != 0 {
			baseEquipmentSmalltype, _ := s.srv.Store().EquipmentSmallTypeRepository().GetOneById(c, *updateEquipmentAndStationDto.Equipment.EquipmentSmalltype)
			if baseEquipmentSmalltype != nil {
				objectCase = baseEquipmentSmalltype.ObjectModel
				ledgerCase = baseEquipmentSmalltype.LedgerModel
			}
			if objectCase != "" {
				_ = s.xmlUtil.ParseXMLToModel(objectCase, &smalltypeDto.XmlTypeDto)
			}
			updataEquipmentAndCase.BaseEquipmentSmalltypeDto = smalltypeDto
		}
	}
	updataEquipmentAndCase.EquipmentAndUpdateStation.Equipment.ObjectCase = &objectCase
	updataEquipmentAndCase.EquipmentAndUpdateStation.Equipment.LedgerCase = &ledgerCase
	equipmentAndUpdateStation := updataEquipmentAndCase.EquipmentAndUpdateStation
	equipmentEntity := equipmentAndUpdateStation.Equipment
	beforeEquipment, _ := s.srv.Store().EquipmentRepository().GetById(c, equipmentEntity.Mrid)
	addPointFlag := updataEquipmentAndCase.AddPointFlag
	removeFlag := updataEquipmentAndCase.RemovePointFlag
	hasRtu := false
	if equipmentEntity.RtuMrid != nil {
		acqRtu, _ := s.srv.AcqStore().AcqRtuRepository().GetOneById(c, *equipmentEntity.RtuMrid)
		if acqRtu != nil && acqRtu.Mrid != "" {
			hasRtu = true
		} else {
			log.Error("设备关联的rtu不存在")
		}
		if beforeEquipment != nil && beforeEquipment.RtuMrid != nil &&
			*equipmentEntity.RtuMrid != *beforeEquipment.RtuMrid {
			log.Info("设备关联的rtu改变，需要更新设备关联的rtu")
			addPointFlag = true
			removeFlag = true
		}
	}
	if beforeEquipment != nil && beforeEquipment.Mrid != "" {
		if equipmentEntity.EquipmentSmalltype != nil && *equipmentEntity.EquipmentSmalltype != 0 {
			// BUG 修复：原代码比较两个 *int64 指针（EquipmentSmalltype 字段类型），指针永远不相等，
			// 导致每次更新都会无条件认为"小类变了"并触发重建测点。改为解引用后的值比较。
			if beforeEquipment.EquipmentSmalltype == nil ||
				*equipmentEntity.EquipmentSmalltype != *beforeEquipment.EquipmentSmalltype {
				log.Info("设备小类改变，需要更新设备小类")
				addPointFlag = true
				removeFlag = true
			}
		}
	}
	//equipmentUpdateSendMq := viper.GetBool("equipment.update.sendMq")
	////如果
	//if equipmentUpdateSendMq {
	//	// BUG 修复：原代码 beforeEquipment.ParentMrid（*string）!= equipmentEntity.ParentMrid（*string）
	//	// 是指针比较，永远 true。改为值比较，并补 nil 防护。
	//	beforeParent := ""
	//	if beforeEquipment != nil && beforeEquipment.ParentMrid != nil {
	//		beforeParent = *beforeEquipment.ParentMrid
	//	}
	//	currentParent := ""
	//	if equipmentEntity.ParentMrid != nil {
	//		currentParent = *equipmentEntity.ParentMrid
	//	}
	//	if beforeEquipment == nil || beforeParent != currentParent {
	//		//通知一二次设备转换服务
	//		//todo
	//	}
	//}
	var equipmentTypes []tbaseequipmenttype.TBaseEquipmentType
	s.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipmenttype.TBaseEquipmentType{}).Find(&equipmentTypes)
	equipmentOneMap := make(map[int32]*tbaseequipmenttype.TBaseEquipmentType)
	equipmentTwoMap := make(map[int32]*tbaseequipmenttype.TBaseEquipmentType)
	equipmentOneList := make([]int32, 0)
	equipmentTwoList := make([]int32, 0)
	if len(equipmentTypes) > 0 {
		for _, equipmentType := range equipmentTypes {
			if equipmentType.EquipmentClass == 1 {
				equipmentOneMap[equipmentType.ID] = &equipmentType
				equipmentOneList = append(equipmentOneList, equipmentType.ID)
			} else if equipmentType.EquipmentClass == 2 {
				equipmentTwoMap[equipmentType.ID] = &equipmentType
				equipmentTwoList = append(equipmentTwoList, equipmentType.ID)
			}
		}
	}
	var equipmentSmallTypesDTU []*tbaseequipmentsmalltype.TBaseEquipmentSmalltype
	s.srv.Store().GetGORMDB().Model(&tbaseequipmentsmalltype.TBaseEquipmentSmalltype{}).Where("alias_name like ?", "%DTU%").Find(&equipmentSmallTypesDTU)
	mapDTUType := make(map[int64]*tbaseequipmentsmalltype.TBaseEquipmentSmalltype)
	if equipmentSmallTypesDTU != nil && len(equipmentSmallTypesDTU) > 0 {
		for _, smalltype := range equipmentSmallTypesDTU {
			mapDTUType[smalltype.ID] = smalltype
		}
	}
	if equipmentEntity.EquipmentType != nil && equipmentOneMap[int32(*equipmentEntity.EquipmentType)] != nil {
		//是一次设备需要进行判断是否有父设备
		if equipmentEntity.ParentMrid != nil && *equipmentEntity.ParentMrid != "" {
			parentEquipment, _ := s.srv.Store().EquipmentRepository().GetById(c, *equipmentEntity.ParentMrid)
			if parentEquipment == nil {
				log.Error("设备父设备不存在")
				return false, errors.WithCode(code.ErrBusinessCode, "设备父设备不存在")
			}
			if parentEquipment.EquipmentType != nil && equipmentTwoMap[int32(*parentEquipment.EquipmentType)] != nil {
				if parentEquipment.EquipmentType != nil && (*parentEquipment.EquipmentType == 20004 || *parentEquipment.EquipmentType == 20005 || mapDTUType[*parentEquipment.EquipmentSmalltype] != nil) {
					log.Infof("一次设备关联二次设备为FTU/DTU,将采用二次设备点表生成采集点")
					objectCase = *parentEquipment.ObjectCase
					var smalltypeDtoParent equipment.BaseEquipmentSmalltypeDTO
					_ = s.xmlUtil.ParseXMLToModel(objectCase, &smalltypeDtoParent.XmlTypeDto)
					smalltypeDtoParent.Id = *parentEquipment.EquipmentSmalltype
					updataEquipmentAndCase.BaseEquipmentSmalltypeDto = smalltypeDtoParent
				}
			} else {
				log.Warn("设备父设备不是二次设备！")
			}
		}
	} else if equipmentEntity.EquipmentType != nil && equipmentTwoMap[int32(*equipmentEntity.EquipmentType)] != nil {
		//是二次设备

		// 判断是否是DTU设备/FTU设备
		if equipmentEntity.EquipmentType != nil && (*equipmentEntity.EquipmentType == 20004 || *equipmentEntity.EquipmentType == 20005 || mapDTUType[*equipmentEntity.EquipmentSmalltype] != nil) {
			//查询所有绑定了改设备的一次设备
			var equipmentOnes []*tbaseequipment.TBaseEquipment
			s.srv.Store().GetGORMDB().Model(&tbaseequipment.TBaseEquipment{}).Where("parent_mrid = ?", equipmentEntity.Mrid).Where("equipment_type in (?)", equipmentOneList).Find(&equipmentOnes)
			if equipmentOnes != nil && len(equipmentOnes) > 0 {
				//更新所有一次设备的采集点点表
				go func() {
					for _, equipmentOne := range equipmentOnes {
						addEquipmentAndCaseOne := equipment.AddEquipmentAndCase{
							Equipment:                 *equipmentOne,
							BaseEquipmentSmalltypeDto: updataEquipmentAndCase.BaseEquipmentSmalltypeDto,
							AddPointFlag:              &addPointFlag,
						}
						//_, _ = s.srv.EquipmentService().DeleteScadaByModelCase(c, equipmentEntity.Mrid)
						resAdd, _ := s.AutoAddAcqScadaSync(c, addEquipmentAndCaseOne)
						if !resAdd {
							log.Infof("生成设备：%s 设备点表失败 ", equipmentOne.Mrid)
						}
						log.Infof("一次设备：%s 关联二次设备：%s", equipmentOne.Mrid, equipmentEntity.Mrid)
					}
				}()
			}
		}
	}
	res, err := s.repo.UpdateEquipment(c, &equipmentEntity)
	if err != nil {
		return false, err
	}
	if !res {
		return false, errors.WithCode(code.ErrBusinessCode, "更新设备失败")
	}
	if addPointFlag && hasRtu {
		addEquipmentAndCase := equipment.AddEquipmentAndCase{
			Equipment:                 equipmentEntity,
			BaseEquipmentSmalltypeDto: updataEquipmentAndCase.BaseEquipmentSmalltypeDto,
			AddPointFlag:              &addPointFlag,
		}
		//异步方法
		go func() {
			if removeFlag {
				_, _ = s.srv.EquipmentService().DeleteScadaByModelCase(c, equipmentEntity.Mrid)
			}
			resAdd, _ := s.AutoAddAcqScadaSync(c, addEquipmentAndCase)
			if !resAdd {
				log.Info("自动添加设备点表失败")
			}
		}()
	}
	//增量同步
	s.srv.BaseScadaService().SetStringSaveOrUpdateTmpRedis(c, equipmentEntity.Mrid, scada_api.EDIT.GetOperation(), scada_api.UPDATE_EQUIPMENT.GetKey(), scada_api.TABLE_EQUIPMENT.GetTableName())
	return res, nil
}

func (s *equipmentService) GetSimpleListByFileds(c *gin.Context, dto *equipment.EquipmentSimpleQueryDTO) ([]equipment.EquipmentSimpleVO, error) {
	if dto.ReturnMaxCount <= 0 {
		dto.ReturnMaxCount = 200
	}
	return s.repo.GetSimpleListByFileds(c, dto)
}

func (s *equipmentService) GetSimpleList(c *gin.Context, subRegionMrid string, name string, countInt64 int64) ([]equipment.EquipmentSimpleVO, error) {
	return s.repo.GetSimpleList(c, subRegionMrid, name, countInt64)
}

func (s *equipmentService) PageOne(ctx *gin.Context, req *api.EquipmentReq) ([]*api.EquipmentVO, int64, error) {
	listTyp, errType := s.repoType.GetEquipmentTypeIds(ctx, 1)
	if errType != nil {
		log.Info("未查询到一次设备类型")
		return nil, 0, errType
	}
	//print(listTyp, errType)
	var typeIds []int32
	for _, typ := range listTyp {
		typeIds = append(typeIds, typ.ID)
	}
	req.EquipmentTypes = typeIds
	list, total, err := s.repo.PageOne(ctx, req)
	if err != nil {
		return nil, 0, err
	}
	return list, total, err
}

func (s *equipmentService) PageSecond(ctx *gin.Context, filter *api.EquipmentReq) ([]*api.EquipmentVO, int64, error) {
	listTyp, errType := s.repoType.GetEquipmentTypeIds(ctx, 2)
	if errType != nil {
		log.Info("未查询到二次设备类型")
		return nil, 0, errType
	}
	var typeIds []int32
	for _, typ := range listTyp {
		typeIds = append(typeIds, typ.ID)
	}
	filter.EquipmentTypes = typeIds
	list, total, err := s.repo.PageSecond(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	return list, total, err
}

func (s *equipmentService) Delete(c *gin.Context, mrid string) (bool, error) {
	res, err := s.repo.Delete(c, mrid)
	if err != nil {
		return false, err
	}
	if res {
		_, _ = s.RemovePoints(c, mrid)
		s.srv.BaseScadaService().SetStringSaveOrUpdateTmpRedis(c, mrid, scada_api.DEL.GetOperation(), scada_api.UPDATE_EQUIPMENT.GetKey(), scada_api.TABLE_EQUIPMENT.GetTableName())
	}
	return res, nil
}

// RemovePoints
// 通过设备mrid批量删除点表
func (s *equipmentService) RemovePoints(c *gin.Context, mrid string) (bool, error) {
	yxPointList, _ := s.srv.Store().ScadaYxRepository().ListLeftJoin(c, mrid)
	if yxPointList != nil && len(yxPointList) > 0 {
		_, _ = s.srv.ScadaYxService().RemoveBatchByIds(c, yxPointList)
		_, _ = s.srv.ScadaYxAlarmService().BatchDeleteByList(c, yxPointList)
		_, _ = s.srv.AcqService().AcqYxService().BatchDeleteByIds(c, yxPointList)
	}
	ycPointList, _ := s.srv.Store().ScadaYcRepository().ListLeftJoin(c, mrid)
	if ycPointList != nil && len(ycPointList) > 0 {
		_, _ = s.srv.ScadaYcService().RemoveBatchByIds(c, ycPointList)
		_, _ = s.srv.ScadaYcAlarmService().BatchDeleteByList(c, ycPointList)
		_, _ = s.srv.AcqService().AcqYcService().BatchDeleteByIds(c, ycPointList)
	}
	ddPointList, _ := s.srv.Store().ScadaDdRepository().ListLeftJoin(c, mrid)
	if ddPointList != nil && len(ddPointList) > 0 {
		_, _ = s.srv.ScadaDdService().RemoveBatchByIds(c, ddPointList)
		_, _ = s.srv.AcqService().AcqDdService().BatchDeleteByIds(c, ddPointList)
	}
	ykPointList, _ := s.srv.Store().ScadaYkRepository().ListLeftJoin(c, mrid)
	if ykPointList != nil && len(ykPointList) > 0 {
		_, _ = s.srv.ScadaYkService().RemoveBatchByIds(c, ykPointList)
		_, _ = s.srv.AcqService().AcqYkService().BatchDeleteByIds(c, ykPointList)
	}
	setPointList, _ := s.srv.Store().ScadaSetRepository().ListLeftJoin(c, mrid)
	if setPointList != nil && len(setPointList) > 0 {
		_, _ = s.srv.ScadaSetService().RemoveBatchByIds(c, setPointList)
		_, _ = s.srv.AcqService().AcqSetService().BatchDeleteByIds(c, setPointList)
	}
	return true, nil
}

func (s *equipmentService) BatchDelete(c *gin.Context, mrids string) (bool, error) {
	equipmentMrids := strings.Split(mrids, ",")
	res, err := s.repo.BatchDelete(c, equipmentMrids)
	if err != nil {
		return false, err
	}
	if res {
		for _, mrid := range equipmentMrids {
			_, _ = s.RemovePoints(c, mrid)
		}
		s.srv.BaseScadaService().SetDelTmpRedis(c, equipmentMrids, scada_api.UPDATE_EQUIPMENT.GetKey(), scada_api.TABLE_EQUIPMENT.GetTableName())
	}
	return res, nil
}

func (s *equipmentService) Add(c *gin.Context, t *tbaseequipment.TBaseEquipment) (bool, error) {
	station, _ := s.srv.StationService().GetById(c, t.StationMrid)
	if station != nil {
		t.SubregionMrid = &station.SubregionMrid
		subregion, _ := s.srv.SubregionService().GetById(c, station.SubregionMrid)
		if subregion != nil {
			t.RegionMrid = &subregion.RegionMrid
		}
	}
	res, err := s.repo.Add(c, t)
	if err != nil {
		return false, err
	}
	return res, nil
}

func (s *equipmentService) UpdateEquipment(c *gin.Context, t *tbaseequipment.TBaseEquipment) (bool, error) {
	res, err := s.repo.UpdateEquipment(c, t)
	if err != nil {
		return false, err
	}
	return res, nil
}

// List 根据条件查询设备列表
func (s *equipmentService) List(c *gin.Context, stationMrid, bayMrid string, equclassid, equipmentType, equipmentSmallType *int64,
	voltageBaseMrid string, professionType *int64, keyword, regionMrid, subregionMrid, feederMrid,
	areaMrid, gridMrid, gridUnitMrid, radioAreaMrid, electricityUserMrid, ip string) ([]*tbaseequipment.TBaseEquipment, error) {

	dto := equipment.EquipmentQueryOneDTO{
		StationMrid:         stationMrid,
		BayMrid:             bayMrid,
		Equclassid:          equclassid,
		VoltageBaseMrid:     voltageBaseMrid,
		ProfessionType:      professionType,
		Keyword:             keyword,
		RegionMrid:          regionMrid,
		SubregionMrid:       subregionMrid,
		FeederMrid:          feederMrid,
		AreaMrid:            areaMrid,
		GridMrid:            gridMrid,
		GridUnitMrid:        gridUnitMrid,
		RadioAreaMrid:       radioAreaMrid,
		ElectricityUserMrid: electricityUserMrid,
		Ip:                  ip,
	}

	// 设备类型
	if equipmentType != nil && *equipmentType != 0 {
		dto.EquipmentType = *equipmentType
	}

	// 设备小类型
	if equipmentSmallType != nil && *equipmentSmallType != 0 {
		dto.EquipmentSmallType = equipmentSmallType
	}

	// 如果指定了电气类型(equclassid)，需要查询对应的设备类型列表
	if equclassid != nil && *equclassid != 0 {
		equipmentTypeList, err := s.repoType.GetEquipmentTypeIds(c, int(*equclassid))
		if err == nil && len(equipmentTypeList) > 0 {
			var typeIds []int64
			for _, typ := range equipmentTypeList {
				typeIds = append(typeIds, int64(typ.ID))
			}
			dto.EquipmentTypeList = typeIds
		}
	}

	return s.repo.GetListByDTO(c, dto)
}

func (s *equipmentService) DeleteScadaByMrid(c *gin.Context, mrid string) (bool, error) {
	resEquipment, _ := s.repo.GetById(c, mrid)
	if resEquipment == nil {
		log.Info("设备不存在")
		return false, nil
	}
	return true, nil
}

// ListEquipmentByMrids 根据MRID列表查询设备列表（排除object_case字段）
// 对应Java: listEquipmentByMrids
func (s *equipmentService) ListEquipmentByMrids(c *gin.Context, equipmentMridSet []string) ([]*tbaseequipment.TBaseEquipment, error) {
	// 如果MRID列表为空，返回空列表
	if len(equipmentMridSet) == 0 {
		return []*tbaseequipment.TBaseEquipment{}, nil
	}
	return s.repo.ListEquipmentByMrids(c, equipmentMridSet)
}

func (s *equipmentService) AddAndUpdateCase(c *gin.Context, e *equipment.BaseEquipmentCaseDTO) (bool, error) {
	if e == nil {
		return false, nil
	}
	equipmentMrid := e.Mrid
	baseEquipmentSmalltypeDto := e.BaseEquipmentSmalltypeDto
	//模板实例
	objectCase, _ := s.xmlUtil.TypeToObjectModel(&baseEquipmentSmalltypeDto.XmlTypeDto)
	//台账实例
	ledgerCase, _ := s.xmlUtil.SmalltypeToLedgerModel(&baseEquipmentSmalltypeDto.XmlTypeDto)
	return s.repo.AddAndUpdateCase(c, equipmentMrid, objectCase, ledgerCase)
}

func (s *equipmentService) AddEquipmentAndCaseRPC(c *gin.Context, e *equipment.AddEquipmentRpcDTO) (*tbaseequipment.TBaseEquipment, error) {
	equipmentEntity := &tbaseequipment.TBaseEquipment{
		Mrid:               e.Mrid,
		Name:               e.Name,
		Description:        e.Description,
		StationMrid:        e.StationMrid,
		EquipmentType:      e.EquipmentType,
		EquipmentSmalltype: e.EquipmentSmallType,
		SubregionMrid:      &e.SubregionMrid,
		FeederMrid:         &e.FeederMrid,
		RadioAreaMrid:      &e.RadioAreaMrid,
		ParentNode:         &e.ParentNode,
		Model:              &e.Model,
		DebugState:         &e.DebugState,
		RtuMrid:            &e.RtuMrid,
		SnID:               &e.SnId,
	}
	if equipmentEntity.RtuMrid == nil || *equipmentEntity.RtuMrid == "" {
		equipmentEntity.RtuMrid = &e.Mrid
	}
	if equipmentEntity.SubregionMrid == nil || *equipmentEntity.SubregionMrid == "" {
		var stationEntity *tbasestation.TBaseStation
		stationEntity, _ = s.srv.Store().StationRepository().GetById(c, e.StationMrid)
		if stationEntity != nil {
			equipmentEntity.SubregionMrid = &stationEntity.SubregionMrid
		}
	}
	equipmentType := e.EquipmentType
	equipmentSmalltype := e.EquipmentSmallType
	equipmentClass := e.EquipmentClass
	var objectCase string = ""
	var ledgerCase string = ""
	var protocolIdTemp string = ""
	//改版了一定要有设备小类，不然无法生成点表
	var baseEquipmentSmalltype tbaseequipmentsmalltype.TBaseEquipmentSmalltype
	if equipmentType != nil && *equipmentType != 0 && equipmentSmalltype != nil && *equipmentSmalltype != 0 {
		typeRes, _ := s.srv.Store().EquipmentSmallTypeRepository().GetOneById(c, *equipmentSmalltype)
		if typeRes != nil {
			baseEquipmentSmalltype = *typeRes
			objectCase = baseEquipmentSmalltype.ObjectModel
			ledgerCase = baseEquipmentSmalltype.LedgerModel
			protocolIdTemp = baseEquipmentSmalltype.AttributeModel
		}
	}
	equipmentEntity.ObjectCase = &objectCase
	equipmentEntity.LedgerCase = &ledgerCase
	var addPointFlag bool
	if e.AddPointFlag != nil {
		addPointFlag = *e.AddPointFlag
	}
	// 新增二次设备时，并且二级设备类型为SCU、FTU、DTU时，新增RTU与通道
	if equipmentClass != nil && *equipmentClass == 2 {
		if *equipmentType == 20002 || *equipmentType == 20005 || *equipmentType == 20004 {
			rtu := &tacqrtu.TacqRtu{
				Mrid: e.Mrid,
				Name: e.Name + "_RTU",
			}
			var addr int32 = 1
			descr := e.Name + "_RTU"   // Description
			chDescr := e.Name + "_CCH" // Description
			//默认协议参数
			protocolParam := "{\"ykType\":\"SCO\",\"devConnStatusTimeout\":\"15\"}"
			//临时节点MRID
			nodeMrid := "1821855881994764288"
			rtu.Addr = &addr
			rtu.Description = &descr
			channel := &tacqcch.TacqCch{
				//随机生成一个mrid
				Mrid:          utils.GenerateRandomID(),
				Name:          e.Name + "_CCH",
				Description:   &chDescr,
				ProtocolId:    509,
				ProtocolParam: &protocolParam,
				NodeMrid:      &nodeMrid,
				Type:          4,
				UseFlag:       1,
				WlglFlag:      1,
			}
			if "SCU-1A" == baseEquipmentSmalltype.PathAliasName || "SCU-1A" == baseEquipmentSmalltype.AliasName ||
				"SCU" == baseEquipmentSmalltype.PathAliasName || "SCU" == baseEquipmentSmalltype.AliasName {
				channel.ProtocolId = 510
			} else if protocolIdTemp != "" {
				protocol, _ := s.srv.AcqStore().AcqProtocolRepository().GetOneById(c, protocolIdTemp)
				if protocol != nil {
					channel.ProtocolId = protocol.Id
					parm, _ := utils.ConvertParamArrayToObject(*protocol.ParamModel)
					channel.ProtocolParam = &parm
				}
			}
			addChannel, _ := s.srv.AcqStore().AcqCchRepository().AddChannel(c, channel)
			if addChannel {
				rtu.Master = &channel.Mrid
				_, _ = s.srv.AcqStore().AcqRtuRepository().AddRtu(c, rtu)
			}
			if equipmentEntity.RtuMrid == nil || *equipmentEntity.RtuMrid == "" {
				equipmentEntity.RtuMrid = &rtu.Mrid
			}
			addPointFlag = true
		}
	}
	currentTime := time.Now().UnixMilli()
	equipmentEntity.CreatedAt = &currentTime
	equipmentEntity.UpdatedAt = &currentTime
	resAdd, _ := s.repo.Add(c, equipmentEntity)
	if !resAdd {
		return nil, errors.WithCode(code.ErrBusinessCode, "添加设备失败")
	}
	//增量同步
	s.srv.BaseScadaService().SetStringSaveOrUpdateTmpRedis(c, e.Mrid, scada_api.ADD.GetOperation(), scada_api.UPDATE_EQUIPMENT.GetKey(), scada_api.TABLE_EQUIPMENT.GetTableName())
	baseEquipmentSmalltypeDto := equipment.BaseEquipmentSmalltypeDTO{
		Id:             baseEquipmentSmalltype.ID,
		Name:           baseEquipmentSmalltype.Name,
		Description:    baseEquipmentSmalltype.Description,
		AliasName:      baseEquipmentSmalltype.AliasName,
		PathAliasName:  baseEquipmentSmalltype.PathAliasName,
		PathName:       baseEquipmentSmalltype.PathName,
		PsrtypeId:      baseEquipmentSmalltype.PsrtypeID,
		ShapeType:      baseEquipmentSmalltype.ShapeType,
		AttributeModel: baseEquipmentSmalltype.AttributeModel,
		EquipmentType:  baseEquipmentSmalltype.EquipmentType,
	}
	if baseEquipmentSmalltype.ObjectModel != "" {
		_ = s.xmlUtil.ParseXMLToModel(baseEquipmentSmalltype.ObjectModel, &baseEquipmentSmalltypeDto.XmlTypeDto)
	}
	if baseEquipmentSmalltype.LedgerModel != "" {
		_ = s.xmlUtil.ParseXMLToModel(baseEquipmentSmalltype.LedgerModel, &baseEquipmentSmalltypeDto.XmlTypeDto)
	}
	addEquipmentAndCase := equipment.AddEquipmentAndCase{
		BaseEquipmentSmalltypeDto: baseEquipmentSmalltypeDto,
		Equipment:                 *equipmentEntity,
		AddPointFlag:              &addPointFlag,
	}
	if addPointFlag {
		//异步方法
		go func() {
			//_, _ = s.DeleteScadaByModelCase(c, e.Mrid)
			res, _ := s.AutoAddAcqScadaSync(c, addEquipmentAndCase)
			if !res {
				log.Info("自动添加设备点表失败")
			}
		}()
	}
	return equipmentEntity, nil
}

func (s *equipmentService) AddEquipmentAndCase(c *gin.Context, addEquipmentAndCase *equipment.AddEquipmentAndCase) (bool, error) {
	equipmentEntity := addEquipmentAndCase.Equipment
	baseEquipmentSmalltypeDto := addEquipmentAndCase.BaseEquipmentSmalltypeDto
	var objectCase string = ""
	var ledgerCase string = ""
	var protocolIdTemp string = ""
	var baseEquipmentSmalltype *tbaseequipmentsmalltype.TBaseEquipmentSmalltype
	if baseEquipmentSmalltypeDto.Id != 0 {
		objectCase, _ = s.xmlUtil.TypeToObjectModel(&baseEquipmentSmalltypeDto.XmlTypeDto)
		ledgerCase, _ = s.xmlUtil.SmalltypeToLedgerModel(&baseEquipmentSmalltypeDto.XmlTypeDto)
		protocolIdTemp = baseEquipmentSmalltypeDto.AttributeModel
	} else {
		var smalltypeDto equipment.BaseEquipmentSmalltypeDTO
		if equipmentEntity.EquipmentSmalltype != nil && *equipmentEntity.EquipmentSmalltype != 0 {
			baseEquipmentSmalltype, _ = s.srv.Store().EquipmentSmallTypeRepository().GetOneById(c, *equipmentEntity.EquipmentSmalltype)
			if baseEquipmentSmalltype != nil && baseEquipmentSmalltype.ID != 0 {
				objectCase, _ = s.xmlUtil.TypeToObjectModel(&smalltypeDto.XmlTypeDto)
				ledgerCase, _ = s.xmlUtil.SmalltypeToLedgerModel(&smalltypeDto.XmlTypeDto)
				protocolIdTemp = smalltypeDto.AttributeModel
			}
		}
		if objectCase != "" {
			_ = s.xmlUtil.ParseXMLToModel(objectCase, &smalltypeDto.XmlTypeDto)
		}
		addEquipmentAndCase.BaseEquipmentSmalltypeDto = smalltypeDto
	}
	equipmentEntity.ObjectCase = &objectCase
	equipmentEntity.LedgerCase = &ledgerCase
	addPointFlag := addEquipmentAndCase.AddPointFlag
	// 新增二次设备时，并且二级设备类型为SCU、FTU、DTU时，新增RTU与通道
	if equipmentEntity.EquipmentClass != nil && *equipmentEntity.EquipmentClass == 2 {
		if equipmentEntity.EquipmentType != nil && (*equipmentEntity.EquipmentType == 20002 || *equipmentEntity.EquipmentType == 20005 || *equipmentEntity.EquipmentType == 20004) {
			rtu := &tacqrtu.TacqRtu{
				Mrid: equipmentEntity.Mrid,
				Name: equipmentEntity.Name + "_RTU",
			}
			var addr int32 = 1
			descr := equipmentEntity.Name + "_RTU"   // Description
			chDescr := equipmentEntity.Name + "_CCH" // Description
			//默认协议参数
			protocolParam := "{\"ykType\":\"SCO\",\"devConnStatusTimeout\":\"15\"}"
			//临时节点MRID
			nodeMrid := "1821855881994764288"
			rtu.Addr = &addr
			rtu.Description = &descr
			channel := &tacqcch.TacqCch{
				//随机生成一个mrid
				Mrid:          utils.GenerateRandomID(),
				Name:          equipmentEntity.Name + "_CCH",
				Description:   &chDescr,
				ProtocolId:    509,
				ProtocolParam: &protocolParam,
				NodeMrid:      &nodeMrid,
				Type:          4,
				UseFlag:       1,
				WlglFlag:      1,
			}
			if baseEquipmentSmalltype != nil && ("SCU-1A" == baseEquipmentSmalltype.PathAliasName || "SCU-1A" == baseEquipmentSmalltype.AliasName ||
				"SCU" == baseEquipmentSmalltype.PathAliasName || "SCU" == baseEquipmentSmalltype.AliasName) {
				channel.ProtocolId = 510
			} else if protocolIdTemp != "" {
				protocol, _ := s.srv.AcqStore().AcqProtocolRepository().GetOneById(c, protocolIdTemp)
				if protocol != nil {
					channel.ProtocolId = protocol.Id
					parm, _ := utils.ConvertParamArrayToObject(*protocol.ParamModel)
					channel.ProtocolParam = &parm
				}
			}
			addChannel, _ := s.srv.AcqStore().AcqCchRepository().AddChannel(c, channel)
			if addChannel {
				rtu.Master = &channel.Mrid
				_, _ = s.srv.AcqStore().AcqRtuRepository().AddRtu(c, rtu)
			}
			if equipmentEntity.RtuMrid == nil || *equipmentEntity.RtuMrid == "" {
				equipmentEntity.RtuMrid = &equipmentEntity.Mrid
			}
			tempAddPointFlag := true
			addPointFlag = &tempAddPointFlag
		}
	} else {
		if equipmentEntity.ParentMrid != nil && *equipmentEntity.ParentMrid != "" {
			equipmentEntityParent, _ := s.srv.Store().EquipmentRepository().GetById(c, *equipmentEntity.ParentMrid)
			var equipmentSmallTypesDTU []*tbaseequipmentsmalltype.TBaseEquipmentSmalltype
			s.srv.Store().GetGORMDB().Model(&tbaseequipmentsmalltype.TBaseEquipmentSmalltype{}).Where("alias_name like ?", "%DTU%").Find(&equipmentSmallTypesDTU)
			mapDTUType := make(map[int64]*tbaseequipmentsmalltype.TBaseEquipmentSmalltype)
			if equipmentSmallTypesDTU != nil && len(equipmentSmallTypesDTU) > 0 {
				for _, smalltype := range equipmentSmallTypesDTU {
					mapDTUType[smalltype.ID] = smalltype
				}
			}
			if equipmentEntity.EquipmentType != nil && (*equipmentEntityParent.EquipmentType == 20004 || *equipmentEntityParent.EquipmentType == 20005 || mapDTUType[*equipmentEntityParent.EquipmentSmalltype] != nil) {
				var smalltypeDtoParent equipment.BaseEquipmentSmalltypeDTO
				objectCase = *equipmentEntityParent.ObjectCase
				if objectCase != "" {
					_ = s.xmlUtil.ParseXMLToModel(objectCase, &smalltypeDtoParent.XmlTypeDto)
				}
				smalltypeDtoParent.Id = *equipmentEntity.EquipmentSmalltype
				addEquipmentAndCase.BaseEquipmentSmalltypeDto = smalltypeDtoParent
			}
		}
	}
	currentTime := time.Now().UnixMilli()
	equipmentEntity.CreatedAt = &currentTime
	equipmentEntity.UpdatedAt = &currentTime
	addEquipmentAndCase.Equipment = equipmentEntity
	resAdd, err := s.repo.Add(c, &equipmentEntity)
	if !resAdd {
		return false, err
	}
	//增量同步
	s.srv.BaseScadaService().SetStringSaveOrUpdateTmpRedis(c, equipmentEntity.Mrid, scada_api.ADD.GetOperation(), scada_api.UPDATE_EQUIPMENT.GetKey(), scada_api.TABLE_EQUIPMENT.GetTableName())
	if *addPointFlag {
		//异步方法
		go func() {
			//_, _ = s.DeleteScadaByModelCase(c, equipmentEntity.Mrid)
			res, _ := s.AutoAddAcqScadaSync(c, *addEquipmentAndCase)
			if !res {
				log.Info("自动添加设备点表失败")
			}
		}()
	}
	return true, nil
}

func (s *equipmentService) AddEquipmentAndCaseCipherRPC(c *gin.Context, e *equipment.AddEquipmentRpcDTO) (*tbaseequipment.TBaseEquipment, error) {
	equipmentEntity := &tbaseequipment.TBaseEquipment{
		Mrid:               e.Mrid,
		Name:               e.Name,
		Description:        e.Description,
		StationMrid:        e.StationMrid,
		EquipmentType:      e.EquipmentType,
		EquipmentSmalltype: e.EquipmentSmallType,
		SubregionMrid:      &e.SubregionMrid,
		FeederMrid:         &e.FeederMrid,
		RadioAreaMrid:      &e.RadioAreaMrid,
		ParentNode:         &e.ParentNode,
		Model:              &e.Model,
		DebugState:         &e.DebugState,
		RtuMrid:            &e.RtuMrid,
		SnID:               &e.SnId,
	}
	if equipmentEntity.RtuMrid == nil || *equipmentEntity.RtuMrid == "" {
		equipmentEntity.RtuMrid = &e.Mrid
	}
	if equipmentEntity.SubregionMrid == nil || *equipmentEntity.SubregionMrid == "" {
		var stationEntity *tbasestation.TBaseStation
		stationEntity, _ = s.srv.Store().StationRepository().GetById(c, e.StationMrid)
		if stationEntity != nil {
			equipmentEntity.SubregionMrid = &stationEntity.SubregionMrid
		}
	}
	equipmentType := e.EquipmentType
	equipmentSmalltype := e.EquipmentSmallType
	var objectCase string = ""
	var ledgerCase string = ""
	addPointFlag := false
	var modelXML *common.ModelXML
	if *equipmentType == 20002 || *equipmentType == 20005 || *equipmentType == 20004 {
		var addr int32 = 1
		descr := e.Name + "_RTU" // Description
		acqRtu := tacqrtu.TacqRtu{
			Mrid:        e.Mrid,
			Name:        e.Name + "_RTU",
			Addr:        &addr,
			Description: &descr,
		}
		resRTUGroup, _ := s.srv.AcqService().AcqRtuService().GetRTUGroup(c)
		if resRTUGroup != nil && len(resRTUGroup) > 0 {
			// 1. 过滤：移除 childRtuCount >= 1024 的元素（和Java removeIf 逻辑一致）
			filteredList := make([]*acq.AcqGroupDTO, 0) // 替换成你实际的结构体类型 acq.TAcqGroup
			for _, item := range resRTUGroup {
				if *item.ChildRtuCount < 1024 { // 只保留 <1024 的
					filteredList = append(filteredList, item)
				}
			}
			if filteredList == nil || len(filteredList) == 0 {
				return nil, errors.WithCode(code.ErrBusinessCode, "没有可用的RTU组")
			} else {
				// 3. 获取第一个元素
				firstRtu := filteredList[0]
				// 4. 赋值 acqRtu
				acqRtu.ParentRtu = &firstRtu.Mrid // 绑定父RTU节点
				acqRtu.Master = &firstRtu.Master  // 绑定父RTU的通道节点
				acqRtu.ChildRtuFlag = 1           // 是否为子RTU
				// 5. 赋值 modelXML
				modelXML.DataType = "String"                          // 数据类型
				modelXML.Name = "localPort"                           // 属性名
				modelXML.Desc = "本地端口号"                               // 描述
				modelXML.Mrid = fmt.Sprintf("%d", firstRtu.LocalPort) // 端口号
			}
		}
		_, _ = s.srv.AcqStore().AcqRtuRepository().AddRtu(c, &acqRtu)
		if equipmentEntity.RtuMrid == nil || *equipmentEntity.RtuMrid == "" {
			equipmentEntity.RtuMrid = &e.Mrid
		}
		addPointFlag = true
	}
	var ledgerDto equipment.BaseEquipmentSmalltypeDTO
	var baseEquipmentSmalltype tbaseequipmentsmalltype.TBaseEquipmentSmalltype
	if equipmentType != nil && *equipmentType != 0 && equipmentSmalltype != nil && *equipmentSmalltype != 0 {
		typeRes, _ := s.srv.Store().EquipmentSmallTypeRepository().GetOneById(c, *equipmentSmalltype)
		if typeRes != nil {
			baseEquipmentSmalltype = *typeRes
			objectCase = baseEquipmentSmalltype.ObjectModel
			ledgerCase = baseEquipmentSmalltype.LedgerModel
		}
	}
	if ledgerCase != "" {
		_ = s.xmlUtil.ParseXMLToModel(ledgerCase, &ledgerDto.XmlTypeDto)
		index := 0
		if ledgerDto.ObjectModelLedger != nil {
			index = len(ledgerDto.ObjectModelLedger)
		}
		modelXML.ModelIndex = index
		ledgerDto.ObjectModelLedger = append(ledgerDto.ObjectModelLedger, modelXML)
		ledgerCase, _ = s.xmlUtil.SmalltypeToLedgerModel(&ledgerDto.XmlTypeDto)
	}
	equipmentEntity.ObjectCase = &objectCase
	equipmentEntity.LedgerCase = &ledgerCase
	currentTime := time.Now().UnixMilli()
	equipmentEntity.CreatedAt = &currentTime
	equipmentEntity.UpdatedAt = &currentTime
	resAdd, _ := s.repo.Add(c, equipmentEntity)
	if !resAdd {
		return nil, errors.WithCode(code.ErrBusinessCode, "添加设备失败")
	}
	//增量同步
	s.srv.BaseScadaService().SetStringSaveOrUpdateTmpRedis(c, e.Mrid, scada_api.ADD.GetOperation(), scada_api.UPDATE_EQUIPMENT.GetKey(), scada_api.TABLE_EQUIPMENT.GetTableName())
	baseEquipmentSmalltypeDto := equipment.BaseEquipmentSmalltypeDTO{
		Id:             baseEquipmentSmalltype.ID,
		Name:           baseEquipmentSmalltype.Name,
		Description:    baseEquipmentSmalltype.Description,
		AliasName:      baseEquipmentSmalltype.AliasName,
		PathAliasName:  baseEquipmentSmalltype.PathAliasName,
		PathName:       baseEquipmentSmalltype.PathName,
		PsrtypeId:      baseEquipmentSmalltype.PsrtypeID,
		ShapeType:      baseEquipmentSmalltype.ShapeType,
		AttributeModel: baseEquipmentSmalltype.AttributeModel,
		EquipmentType:  baseEquipmentSmalltype.EquipmentType,
	}
	if baseEquipmentSmalltype.ObjectModel != "" {
		_ = s.xmlUtil.ParseXMLToModel(baseEquipmentSmalltype.ObjectModel, &baseEquipmentSmalltypeDto.XmlTypeDto)
	}
	if baseEquipmentSmalltype.LedgerModel != "" {
		_ = s.xmlUtil.ParseXMLToModel(baseEquipmentSmalltype.LedgerModel, &baseEquipmentSmalltypeDto.XmlTypeDto)
	}
	addEquipmentAndCase := equipment.AddEquipmentAndCase{
		BaseEquipmentSmalltypeDto: baseEquipmentSmalltypeDto,
		Equipment:                 *equipmentEntity,
		AddPointFlag:              &addPointFlag,
	}
	if addPointFlag {
		//异步方法
		go func() {
			//_, _ = s.DeleteScadaByModelCase(c, e.Mrid)
			res, _ := s.AutoAddAcqScadaSync(c, addEquipmentAndCase)
			if !res {
				log.Info("自动添加设备点表失败")
			}
		}()
	}
	return equipmentEntity, nil
}
func (s *equipmentService) AddEquipmentAndCaseCipherNew(c *gin.Context, addEquipmentAndCase *equipment.AddEquipmentAndCase) (bool, error) {
	equipmentEntity := addEquipmentAndCase.Equipment
	baseEquipmentSmalltypeDto := addEquipmentAndCase.BaseEquipmentSmalltypeDto
	var objectCase string = ""
	var ledgerCase string = ""
	addPointFlag := false
	var modelXML *common.ModelXML
	if *equipmentEntity.EquipmentType == 20002 || *equipmentEntity.EquipmentType == 20005 || *equipmentEntity.EquipmentType == 20004 {
		var addr int32 = 1
		descr := equipmentEntity.Name + "_RTU" // Description
		acqRtu := tacqrtu.TacqRtu{
			Mrid:        equipmentEntity.Mrid,
			Name:        equipmentEntity.Name + "_RTU",
			Addr:        &addr,
			Description: &descr,
		}
		resRTUGroup, _ := s.srv.AcqService().AcqRtuService().GetRTUGroup(c)
		if resRTUGroup != nil && len(resRTUGroup) > 0 {
			// 1. 过滤：移除 childRtuCount >= 1024 的元素（和Java removeIf 逻辑一致）
			var filteredList []*acq.AcqGroupDTO // 替换成你实际的结构体类型 acq.TAcqGroup
			for _, item := range resRTUGroup {
				if *item.ChildRtuCount < 1024 { // 只保留 <1024 的
					filteredList = append(filteredList, item)
				}
			}
			if filteredList == nil || len(filteredList) == 0 {
				return false, errors.WithCode(code.ErrBusinessCode, "没有可用的RTU组")
			} else {
				// 3. 获取第一个元素
				firstRtu := filteredList[0]
				// 4. 赋值 acqRtu
				acqRtu.ParentRtu = &firstRtu.Mrid // 绑定父RTU节点
				acqRtu.Master = &firstRtu.Master  // 绑定父RTU的通道节点
				acqRtu.ChildRtuFlag = 1           // 是否为子RTU
				// 5. 赋值 modelXML
				modelXML.DataType = "String"                          // 数据类型
				modelXML.Name = "localPort"                           // 属性名
				modelXML.Desc = "本地端口号"                               // 描述
				modelXML.Mrid = fmt.Sprintf("%d", firstRtu.LocalPort) // 端口号
			}
		}
		_, _ = s.srv.AcqStore().AcqRtuRepository().AddRtu(c, &acqRtu)
		if equipmentEntity.RtuMrid == nil || *equipmentEntity.RtuMrid == "" {
			equipmentEntity.RtuMrid = &acqRtu.Mrid
		}
		addPointFlag = true
	}
	if baseEquipmentSmalltypeDto.Id != 0 {
		index := 0
		if baseEquipmentSmalltypeDto.ObjectModelLedger != nil {
			index = len(baseEquipmentSmalltypeDto.ObjectModelLedger)
		}
		modelXML.ModelIndex = index
		baseEquipmentSmalltypeDto.ObjectModelLedger = append(baseEquipmentSmalltypeDto.ObjectModelLedger, modelXML)
		ledgerCase, _ = s.xmlUtil.SmalltypeToLedgerModel(&baseEquipmentSmalltypeDto.XmlTypeDto)
	} else {
		var ledgerDto equipment.BaseEquipmentSmalltypeDTO
		var smalltypeDto equipment.BaseEquipmentSmalltypeDTO
		if equipmentEntity.EquipmentSmalltype != nil && *equipmentEntity.EquipmentSmalltype != 0 {
			typeRes, _ := s.srv.Store().EquipmentSmallTypeRepository().GetOneById(c, *equipmentEntity.EquipmentSmalltype)
			if typeRes != nil {
				objectCase = typeRes.ObjectModel
				ledgerCase = typeRes.LedgerModel
			}
		}
		if objectCase != "" {
			_ = s.xmlUtil.ParseXMLToModel(objectCase, &smalltypeDto.XmlTypeDto)
		}
		if ledgerCase != "" {
			_ = s.xmlUtil.ParseXMLToModel(ledgerCase, &ledgerDto.XmlTypeDto)
			index := 0
			if ledgerDto.ObjectModelLedger != nil {
				index = len(ledgerDto.ObjectModelLedger)
			}
			modelXML.ModelIndex = index
			ledgerDto.ObjectModelLedger = append(ledgerDto.ObjectModelLedger, modelXML)
			ledgerCase, _ = s.xmlUtil.SmalltypeToLedgerModel(&ledgerDto.XmlTypeDto)
		}
		addEquipmentAndCase.BaseEquipmentSmalltypeDto = smalltypeDto
	}
	currentTime := time.Now().UnixMilli()
	equipmentEntity.CreatedAt = &currentTime
	equipmentEntity.UpdatedAt = &currentTime
	if equipmentEntity.SubregionMrid == nil || *equipmentEntity.SubregionMrid == "" {
		var stationEntity *tbasestation.TBaseStation
		stationEntity, _ = s.srv.Store().StationRepository().GetById(c, equipmentEntity.StationMrid)
		if stationEntity != nil {
			equipmentEntity.SubregionMrid = &stationEntity.SubregionMrid
		}
	}
	resAdd, _ := s.repo.Add(c, &equipmentEntity)
	if !resAdd {
		return false, errors.WithCode(code.ErrBusinessCode, "添加设备失败")
	}
	//增量同步
	s.srv.BaseScadaService().SetStringSaveOrUpdateTmpRedis(c, equipmentEntity.Mrid, scada_api.ADD.GetOperation(), scada_api.UPDATE_EQUIPMENT.GetKey(), scada_api.TABLE_EQUIPMENT.GetTableName())
	if addPointFlag {
		//异步方法
		go func() {
			//_, _ = s.DeleteScadaByModelCase(c, equipmentEntity.Mrid)
			res, _ := s.AutoAddAcqScadaSync(c, *addEquipmentAndCase)
			if !res {
				log.Info("自动添加设备点表失败")
			}
		}()
	}
	return true, nil
}
func (s *equipmentService) ListCaseByMrid(c *gin.Context, mrid string) (*equipment.BaseEquipmentSmalltypeDTO, error) {
	equipmentEntity, _ := s.repo.GetById(c, mrid)
	if equipmentEntity == nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "设备不存在")
	}
	if equipmentEntity.EquipmentSmalltype == nil || *equipmentEntity.EquipmentSmalltype == 0 {
		return nil, errors.WithCode(code.ErrBusinessCode, "设备小类不存在")
	}
	var baseEquipmentSmalltypeDto equipment.BaseEquipmentSmalltypeDTO
	baseEquipmentSmalltype, _ := s.srv.Store().EquipmentSmallTypeRepository().GetOneById(c, *equipmentEntity.EquipmentSmalltype)
	if baseEquipmentSmalltype != nil {
		baseEquipmentSmalltypeDto.Id = baseEquipmentSmalltype.ID
		baseEquipmentSmalltypeDto.Name = baseEquipmentSmalltype.Name
		baseEquipmentSmalltypeDto.Description = baseEquipmentSmalltype.Description
		baseEquipmentSmalltypeDto.AliasName = baseEquipmentSmalltype.AliasName
		baseEquipmentSmalltypeDto.PathAliasName = baseEquipmentSmalltype.PathAliasName
		baseEquipmentSmalltypeDto.PathName = baseEquipmentSmalltype.PathName
		baseEquipmentSmalltypeDto.PsrtypeId = baseEquipmentSmalltype.PsrtypeID
		baseEquipmentSmalltypeDto.ShapeType = baseEquipmentSmalltype.ShapeType
		baseEquipmentSmalltypeDto.AttributeModel = baseEquipmentSmalltype.AttributeModel
	}
	if equipmentEntity.ObjectCase != nil && *equipmentEntity.ObjectCase != "" {
		_ = s.xmlUtil.ParseXMLToModel(*equipmentEntity.ObjectCase, &baseEquipmentSmalltypeDto.XmlTypeDto)
	}
	if equipmentEntity.LedgerCase != nil && *equipmentEntity.LedgerCase != "" {
		_ = s.xmlUtil.ParseXMLToModel(*equipmentEntity.LedgerCase, &baseEquipmentSmalltypeDto.XmlTypeDto)
	}
	return &baseEquipmentSmalltypeDto, nil
}

func (s *equipmentService) DeleteScadaByModelCase(c *gin.Context, mrid string) (string, error) {
	//处理遥信点
	yxPointList, _ := s.srv.ScadaYxService().ListLeftJoin(c, mrid)
	if yxPointList != nil && len(yxPointList) > 0 {
		yxDelet, _ := s.srv.Store().ScadaYxRepository().BatchDelete(c, yxPointList)
		if yxDelet {
			_, _ = s.srv.Store().ScadaYxAlarmRepository().DeleteByMrids(c, yxPointList)
			s.srv.BaseScadaService().SetDelTmpRedis(c, yxPointList, scada_api.UPDATE_YX.GetKey(), scada_api.TABLE_YX.GetTableName())
		}
	}
	//处理遥测点
	ycPointList, _ := s.srv.ScadaYcService().ListLeftJoin(c, mrid)
	if ycPointList != nil && len(ycPointList) > 0 {
		ycDelet, _ := s.srv.Store().ScadaYcRepository().BatchDelete(c, ycPointList)
		if ycDelet {
			_, _ = s.srv.Store().ScadaYcAlarmRepository().DeleteByMrids(c, ycPointList)
			s.srv.BaseScadaService().SetDelTmpRedis(c, ycPointList, scada_api.UPDATE_YC.GetKey(), scada_api.TABLE_YC.GetTableName())
		}
	}
	//处理遥脉点
	ddPointList, _ := s.srv.ScadaDdService().ListLeftJoin(c, mrid)
	if ddPointList != nil && len(ddPointList) > 0 {
		ddDelet, _ := s.srv.Store().ScadaDdRepository().BatchDelete(c, ddPointList)
		if ddDelet {
			s.srv.BaseScadaService().SetDelTmpRedis(c, ddPointList, scada_api.UPDATE_DD.GetKey(), scada_api.TABLE_DD.GetTableName())
		}
	}
	//处理遥控点
	ykPointList, _ := s.srv.ScadaYkService().ListLeftJoin(c, mrid)
	if ykPointList != nil && len(ykPointList) > 0 {
		ykDelet, _ := s.srv.Store().ScadaYkRepository().BatchDelete(c, ykPointList)
		if ykDelet {
			s.srv.BaseScadaService().SetDelTmpRedis(c, ykPointList, scada_api.UPDATE_YK.GetKey(), scada_api.TABLE_YK.GetTableName())
		}
	}
	//处理设置点
	setPointList, _ := s.srv.ScadaSetService().ListLeftJoin(c, mrid)
	if setPointList != nil && len(setPointList) > 0 {
		setDelet, _ := s.srv.Store().ScadaSetRepository().BatchDelete(c, setPointList)
		if setDelet {
			s.srv.BaseScadaService().SetDelTmpRedis(c, setPointList, scada_api.UPDATE_SET.GetKey(), scada_api.TABLE_SET.GetTableName())
		}
	}
	//统计点逻辑点暂时不处理
	return "删除成功", nil
}
func (s *equipmentService) DeletePointByModelCase(c *gin.Context, mrid string) (bool, error) {
	yxPointList, _ := s.srv.ScadaYxService().ListLeftJoin(c, mrid)
	if yxPointList != nil && len(yxPointList) > 0 {
		log.Info("设备关联的量测点存在，开始删除量测点")
		_, _ = s.srv.ScadaYxAlarmService().BatchDeleteByList(c, yxPointList)
		_, _ = s.srv.ScadaYxService().RemoveBatchByIds(c, yxPointList)
		_, _ = s.srv.AcqService().AcqYxService().BatchDeleteByIds(c, yxPointList)
	}
	ycPointList, _ := s.srv.ScadaYcService().ListLeftJoin(c, mrid)
	if ycPointList != nil && len(ycPointList) > 0 {
		log.Info("设备关联的量测点存在，开始删除量测点")
		_, _ = s.srv.ScadaYcAlarmService().BatchDeleteByList(c, ycPointList)
		_, _ = s.srv.ScadaYcService().RemoveBatchByIds(c, ycPointList)
		_, _ = s.srv.AcqService().AcqYcService().BatchDeleteByIds(c, ycPointList)
	}
	ddPointList, _ := s.srv.ScadaDdService().ListLeftJoin(c, mrid)
	if ddPointList != nil && len(ddPointList) > 0 {
		log.Info("设备关联的量测点存在，开始删除量测点")
		_, _ = s.srv.ScadaDdService().RemoveBatchByIds(c, ddPointList)
		_, _ = s.srv.AcqService().AcqDdService().BatchDeleteByIds(c, ddPointList)
	}
	ykPointList, _ := s.srv.ScadaYkService().ListLeftJoin(c, mrid)
	if ykPointList != nil && len(ykPointList) > 0 {
		log.Info("设备关联的量测点存在，开始删除量测点")
		_, _ = s.srv.ScadaYkService().RemoveBatchByIds(c, ykPointList)
		_, _ = s.srv.AcqService().AcqYkService().BatchDeleteByIds(c, ykPointList)
	}
	setPointList, _ := s.srv.ScadaSetService().ListLeftJoin(c, mrid)
	if setPointList != nil && len(setPointList) > 0 {
		log.Info("设备关联的量测点存在，开始删除量测点")
		_, _ = s.srv.ScadaSetService().RemoveBatchByIds(c, setPointList)
		_, _ = s.srv.AcqService().AcqSetService().BatchDeleteByIds(c, setPointList)
	}
	return true, nil
}
func (s *equipmentService) AutoAddAcqScadaSync(c *gin.Context, andCase equipment.AddEquipmentAndCase) (bool, error) {
	baseEquipmentSmalltypeDto := andCase.BaseEquipmentSmalltypeDto
	equipmentEntity := andCase.Equipment
	if baseEquipmentSmalltypeDto.Id == 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "设备小类ID不能为空")
	}
	if equipmentEntity.Mrid == "" {
		return false, errors.WithCode(code.ErrBusinessCode, "设备MRID不能为空")
	}
	// ===================== 1. 获取各类点位 =====================
	// 遥测点（模拟量）
	objectModelAng := baseEquipmentSmalltypeDto.ObjectModelAnalog
	// 过滤：移除不需要采集的点
	if len(objectModelAng) > 0 {
		filtered := make([]*common.ModelXML, 0, len(objectModelAng))
		for _, model := range objectModelAng {
			// Optional.ofNullable(model.getAcqFlag()).orElse(true)
			acqFlag := true
			if model.AcqFlag != nil {
				acqFlag = *model.AcqFlag
			}
			if acqFlag {
				filtered = append(filtered, model)
			}
		}
		baseEquipmentSmalltypeDto.ObjectModelAnalog = filtered
	}

	// 遥信点（数字量）
	objectModelDig := baseEquipmentSmalltypeDto.ObjectModelDigital
	if len(objectModelDig) > 0 {
		filtered := make([]*common.ModelXML, 0, len(objectModelDig))
		for _, model := range objectModelDig {
			acqFlag := true
			if model.AcqFlag != nil {
				acqFlag = *model.AcqFlag
			}
			if acqFlag {
				filtered = append(filtered, model)
			}
		}
		baseEquipmentSmalltypeDto.ObjectModelDigital = filtered
	}

	// 遥脉点（累加量）
	objectModelAccu := baseEquipmentSmalltypeDto.ObjectModelAccumulate
	if len(objectModelAccu) > 0 {
		filtered := make([]*common.ModelXML, 0, len(objectModelAccu))
		for _, model := range objectModelAccu {
			acqFlag := true
			if model.AcqFlag != nil {
				acqFlag = *model.AcqFlag
			}
			if acqFlag {
				filtered = append(filtered, model)
			}
		}
		baseEquipmentSmalltypeDto.ObjectModelAccumulate = filtered
	}

	// 遥控点（控制量）
	objectModelCtrl := baseEquipmentSmalltypeDto.ObjectModelControl
	if len(objectModelCtrl) > 0 {
		filtered := make([]*common.ModelXML, 0, len(objectModelCtrl))
		for _, model := range objectModelCtrl {
			acqFlag := true
			if model.AcqFlag != nil {
				acqFlag = *model.AcqFlag
			}
			if acqFlag {
				filtered = append(filtered, model)
			}
		}
		baseEquipmentSmalltypeDto.ObjectModelControl = filtered
	}

	// 遥调点（参数下装）
	objectModelSet := baseEquipmentSmalltypeDto.ObjectModelSetting
	if len(objectModelSet) > 0 {
		filtered := make([]*common.ModelXML, 0, len(objectModelSet))
		for _, model := range objectModelSet {
			acqFlag := true
			if model.AcqFlag != nil {
				acqFlag = *model.AcqFlag
			}
			if acqFlag {
				filtered = append(filtered, model)
			}
		}
		baseEquipmentSmalltypeDto.ObjectModelSetting = filtered
	}

	// ===================== 2. 获取设备信息 =====================
	equipmentMrid := equipmentEntity.Mrid
	equipmentName := equipmentEntity.Name
	stationMrid := equipmentEntity.StationMrid
	rtuMrid := equipmentEntity.RtuMrid

	// ===================== 3. 校验 RTU 不能为空 =====================
	if rtuMrid == nil || *rtuMrid == "" {
		log.Warn("【设备实例-》前置采集点】传入的rtuMrid为空！")
		return false, errors.WithCode(code.ErrBusinessCode, "rtuMrid为空")
	}
	//处理处理遥信点
	if baseEquipmentSmalltypeDto.ObjectModelDigital != nil && len(baseEquipmentSmalltypeDto.ObjectModelDigital) > 0 {
		s.processYxBatch(c, baseEquipmentSmalltypeDto.ObjectModelDigital, &equipmentEntity, equipmentMrid, equipmentName, stationMrid, rtuMrid)
	}
	//处理遥测点
	if baseEquipmentSmalltypeDto.ObjectModelAnalog != nil && len(baseEquipmentSmalltypeDto.ObjectModelAnalog) > 0 {
		s.processYcBatch(c, baseEquipmentSmalltypeDto.ObjectModelAnalog, &equipmentEntity, equipmentMrid, equipmentName, stationMrid, rtuMrid)
	}
	//处理遥控点
	if baseEquipmentSmalltypeDto.ObjectModelControl != nil && len(baseEquipmentSmalltypeDto.ObjectModelControl) > 0 {
		s.processYkBatch(c, baseEquipmentSmalltypeDto.ObjectModelControl, &equipmentEntity, equipmentMrid, equipmentName, stationMrid, rtuMrid)
	}
	//处理设置点
	if baseEquipmentSmalltypeDto.ObjectModelSetting != nil && len(baseEquipmentSmalltypeDto.ObjectModelSetting) > 0 {
		s.processSetBatch(c, baseEquipmentSmalltypeDto.ObjectModelSetting, &equipmentEntity, equipmentMrid, equipmentName, stationMrid, rtuMrid)
	}
	//处理遥脉点
	if baseEquipmentSmalltypeDto.ObjectModelAccumulate != nil && len(baseEquipmentSmalltypeDto.ObjectModelAccumulate) > 0 {
		s.processDdBatch(c, baseEquipmentSmalltypeDto.ObjectModelAccumulate, &equipmentEntity, equipmentMrid, equipmentName, stationMrid, rtuMrid)
	}
	return true, nil
}

func (s *equipmentService) processYxBatch(c *gin.Context, points []*common.ModelXML, equipmentEntity *tbaseequipment.TBaseEquipment, equipmentMrid string, equipmentName string, stationMrid string, rtuMrid *string) {
	batchAcqPoint := s.createBatchAcqPoint(points, equipmentMrid, equipmentName, rtuMrid)
	if batchAcqPoint != nil {
		// 调用远程服务批量添加
		resultData, err := s.srv.AcqService().AcqYxService().BatchAdd(c, *batchAcqPoint)
		if err != nil {
			log.Errorf("【设备实例-》前置采集点】调用批量添加遥信点接口失败: %v", err)
			return
		}
		if resultData {
			log.Info(fmt.Sprintf("厂站:%s 设备:%s 同步添加采集遥信点成功,数量:%d",
				stationMrid, equipmentName, len(batchAcqPoint.AcqPointList)))
		}
	}
	// 2. 添加SCADA系统点
	scadaPoints := s.makeScadaPoints(equipmentEntity, points)
	yxs := make([]*tscadayx.TScadaYx, 0, len(scadaPoints))
	for _, dto := range scadaPoints {
		temp := int64(1)
		yx := &tscadayx.TScadaYx{
			Mrid:          dto.Mrid,
			Name:          dto.Name,
			Description:   dto.Description,
			Prefix:        dto.Prefix,
			StationMrid:   dto.StationMrid,
			EquipmentMrid: dto.EquipmentMrid,
			Type:          dto.Type,
			ManualFlag:    &temp,
			ControlFlag:   &temp,
			ModelIndex:    dto.ModelIndex,
		}
		yxs = append(yxs, yx)
	}
	// 批量保存或更新
	if len(yxs) > 0 {
		if _, err := s.srv.ScadaYxService().SaveOrUpdateBatch(c, yxs); err != nil {
			log.Errorf("【设备实例-%s】批量保存SCADA遥信点失败: %v", equipmentName, err)
		}
	}

	// 4. 处理告警配置
	var yxAlarmAddList []*tscadayxalarm.TScadaYxAlarm
	var yxAlarmDelIdList []string

	for _, dto := range scadaPoints {
		if dto.AlarmFlag != nil && *dto.AlarmFlag {
			// 构建告警
			tempDetailType := int64(0)
			tempD0to1AlarmCfg := `{"alarmType":2,"alarmLevel":1,"alarmSoundFlag":0,"alarmSaveFlag":1,"alarmIntervalFlag":0}`
			tempD1to0AlarmCfg := `{"alarmType":2,"alarmLevel":0,"alarmSoundFlag":0,"alarmSaveFlag":1,"alarmIntervalFlag":0}`
			alarm := &tscadayxalarm.TScadaYxAlarm{
				Mrid:          dto.Mrid,
				AlarmDelay:    0,
				JoinFlag:      0,
				DetailType:    &tempDetailType,
				ForbitTime:    0,
				D0to1AlarmCfg: &tempD0to1AlarmCfg,
				D1to0AlarmCfg: &tempD1to0AlarmCfg,
			}
			yxAlarmAddList = append(yxAlarmAddList, alarm)
		} else {
			yxAlarmDelIdList = append(yxAlarmDelIdList, dto.Mrid)
		}
	}

	// 批量保存告警
	if len(yxAlarmAddList) > 0 {
		_, _ = s.srv.ScadaYxAlarmService().SaveOrUpdateBatch(c, yxAlarmAddList)
	}

	// 批量删除告警
	if len(yxAlarmDelIdList) > 0 {
		_, _ = s.srv.ScadaYxAlarmService().BatchDeleteByList(c, yxAlarmDelIdList)
	}
}

func (s *equipmentService) processYcBatch(c *gin.Context, points []*common.ModelXML, equipmentEntity *tbaseequipment.TBaseEquipment, equipmentMrid string, equipmentName string, stationMrid string, rtuMrid *string) {
	batchAcqPoint := s.createBatchAcqPoint(points, equipmentMrid, equipmentName, rtuMrid)
	if batchAcqPoint != nil {
		// 调用远程服务批量添加
		resultData, err := s.srv.AcqService().AcqYcService().BatchAdd(c, *batchAcqPoint)
		if err != nil {
			log.Errorf("【设备实例-》前置采集点】调用批量添加遥测点接口失败: %v", err)
			return
		}
		if resultData {
			log.Info(fmt.Sprintf("厂站:%s 设备:%s 同步添加采集遥测点成功,数量:%d",
				stationMrid, equipmentName, len(batchAcqPoint.AcqPointList)))
		}
	}
	// 2. 添加SCADA系统点
	scadaPoints := s.makeScadaPoints(equipmentEntity, points)
	ycs := make([]*tscadayc.TScadaYc, 0, len(scadaPoints))
	for _, dto := range scadaPoints {
		temp := int64(1)
		yc := &tscadayc.TScadaYc{
			Mrid:            dto.Mrid,
			Name:            dto.Name,
			Description:     dto.Description,
			Prefix:          dto.Prefix,
			StationMrid:     dto.StationMrid,
			EquipmentMrid:   dto.EquipmentMrid,
			Type:            dto.Type,
			ManualFlag:      &temp,
			ControlFlag:     &temp,
			ModelIndex:      dto.ModelIndex,
			SavePeriod:      dto.SavePeriod,
			MaxEnginerrunit: dto.MaxEnginerrunit,
			MinEngineerunit: dto.MinEngineerunit,
			FirstTag:        dto.FirstTag,
			SecondTag:       dto.SecondTag,
			UnitText:        dto.UnitText,
			Accuracy:        dto.Accuracy,
			Modulus:         dto.Modulus,
		}
		ycs = append(ycs, yc)
	}
	// 批量保存或更新
	if len(ycs) > 0 {
		_, _ = s.srv.ScadaYcService().SaveOrUpdateBatch(c, ycs)
	}
}

func (s *equipmentService) processYkBatch(c *gin.Context, control []*common.ModelXML, equipmentEntity *tbaseequipment.TBaseEquipment, equipmentMrid string, equipmentName string, stationMrid string, rtuMrid *string) {
	batchAcqPoint := s.createBatchAcqPoint(control, equipmentMrid, equipmentName, rtuMrid)
	if batchAcqPoint != nil {
		// 调用远程服务批量添加
		resultData, err := s.srv.AcqService().AcqYkService().BatchAdd(c, *batchAcqPoint)
		if err != nil {
			log.Errorf("【设备实例-》前置采集点】调用批量添加遥控点接口失败: %v", err)
			return
		}
		if resultData {
			log.Info(fmt.Sprintf("厂站:%s 设备:%s 同步添加采集遥控点成功,数量:%d",
				stationMrid, equipmentName, len(batchAcqPoint.AcqPointList)))
		}
	}
	// 2. 添加SCADA系统点
	scadaPoints := s.makeScadaPoints(equipmentEntity, control)
	yks := make([]*tscadayk.TScadaYk, 0, len(scadaPoints))
	for _, dto := range scadaPoints {
		yk := &tscadayk.TScadaYk{
			Mrid:          dto.Mrid,
			Name:          dto.Name,
			Description:   dto.Description,
			Prefix:        &dto.Prefix,
			StationMrid:   dto.StationMrid,
			EquipmentMrid: &dto.EquipmentMrid,
			Type:          dto.Type,
			ModelIndex:    dto.ModelIndex,
		}
		yks = append(yks, yk)
	}
	// 批量保存或更新
	if len(yks) > 0 {
		_, _ = s.srv.ScadaYkService().SaveOrUpdateBatch(c, yks)
	}
}

func (s *equipmentService) processSetBatch(c *gin.Context, setting []*common.ModelXML, equipmentEntity *tbaseequipment.TBaseEquipment, equipmentMrid string, equipmentName string, stationMrid string, rtuMrid *string) {
	batchAcqPoint := s.createBatchAcqPoint(setting, equipmentMrid, equipmentName, rtuMrid)
	if batchAcqPoint != nil {
		// 调用远程服务批量添加
		resultData, err := s.srv.AcqService().AcqSetService().BatchAdd(c, *batchAcqPoint)
		if err != nil {
			log.Errorf("【设备实例-》前置采集点】调用批量添加设置点接口失败: %v", err)
			return
		}
		if resultData {
			log.Info(fmt.Sprintf("厂站:%s 设备:%s 同步添加采集设置点成功,数量:%d",
				stationMrid, equipmentName, len(batchAcqPoint.AcqPointList)))
		}
	}
	// 2. 添加SCADA系统点
	scadaPoints := s.makeScadaPoints(equipmentEntity, setting)
	sets := make([]*tscadaset.TScadaSet, 0, len(scadaPoints))
	for _, dto := range scadaPoints {
		temp := int8(1)
		modules := int32(1)
		if dto.Modulus != nil {
			modules = int32(*dto.Modulus)
		}
		tempType := int32(1)
		if dto.Type != nil {
			tempType = int32(*dto.Type)
		}
		set := &tscadaset.TScadaSet{
			Mrid:            dto.Mrid,
			Name:            dto.Name,
			Description:     dto.Description,
			Prefix:          &dto.Prefix,
			StationMrid:     dto.StationMrid,
			EquipmentMrid:   &dto.EquipmentMrid,
			Type:            tempType,
			ManualFlag:      temp,
			ControlFlag:     temp,
			ModelIndex:      dto.ModelIndex,
			SavePeriod:      dto.SavePeriod,
			MaxEnginerrunit: dto.MaxEnginerrunit,
			MinEngineerunit: dto.MinEngineerunit,
			FirstTag:        &dto.FirstTag,
			SecondTag:       &dto.SecondTag,
			Accuracy:        dto.Accuracy,
			Modulus:         modules,
			UnitText:        dto.UnitText,
		}
		sets = append(sets, set)
	}
	// 批量保存或更新
	if len(sets) > 0 {
		_, _ = s.srv.ScadaSetService().SaveOrUpdateBatch(c, sets)
	}
}

func (s *equipmentService) processDdBatch(c *gin.Context, accumulate []*common.ModelXML, equipmentEntity *tbaseequipment.TBaseEquipment, equipmentMrid string, equipmentName string, stationMrid string, rtuMrid *string) {
	batchAcqPoint := s.createBatchAcqPoint(accumulate, equipmentMrid, equipmentName, rtuMrid)
	if batchAcqPoint != nil {
		// 调用远程服务批量添加
		resultData, err := s.srv.AcqService().AcqDdService().BatchAdd(c, *batchAcqPoint)
		if err != nil {
			log.Errorf("【设备实例-》前置采集点】调用批量添加电镀点接口失败: %v", err)
			return
		}
		if resultData {
			log.Info(fmt.Sprintf("厂站:%s 设备:%s 同步添加采集电镀点成功,数量:%d",
				stationMrid, equipmentName, len(batchAcqPoint.AcqPointList)))
		}
	}
	// 2. 添加SCADA系统点
	scadaPoints := s.makeScadaPoints(equipmentEntity, accumulate)
	dds := make([]*tscadadd.TScadaDd, 0, len(scadaPoints))
	for _, dto := range scadaPoints {
		tempAccuracy := int64(dto.Accuracy)
		dd := &tscadadd.TScadaDd{
			Mrid:          dto.Mrid,
			Name:          dto.Name,
			Description:   dto.Description,
			Prefix:        &dto.Prefix,
			StationMrid:   dto.StationMrid,
			EquipmentMrid: &dto.EquipmentMrid,
			ModelIndex:    dto.ModelIndex,
			FirstTag:      &dto.FirstTag,
			SecondTag:     &dto.SecondTag,
			Accuracy:      &tempAccuracy,
			Modulus:       dto.Modulus,
			UnitText:      &dto.UnitText,
			Type:          dto.Type,
		}
		dds = append(dds, dd)
	}
	// 批量保存或更新
	if len(dds) > 0 {
		_, _ = s.srv.ScadaDdService().SaveOrUpdateBatch(c, dds)
	}
}

func (s *equipmentService) createBatchAcqPoint(point []*common.ModelXML, equipmentMrid string, equipmentName string, rtuMrid *string) *acq.BatchAcqPoint {
	if rtuMrid == nil {
		return nil
	}

	// 过滤 + 转换
	var pointList []*acq.AcqPoint
	for _, modelXML := range point {
		if !s.isValidModelXML(modelXML) {
			continue
		}
		pointList = append(pointList, s.createAcqPoint(equipmentMrid, equipmentName, modelXML))
	}

	// 空集合返回 null
	if len(pointList) == 0 {
		return nil
	}

	// 组装返回
	return &acq.BatchAcqPoint{
		AcqPointList: pointList,
		RtuMrid:      *rtuMrid,
	}
}

// ===================== 1. 校验 ModelXML 是否有效（和 Java 完全一样） =====================
func (s *equipmentService) isValidModelXML(modelXML *common.ModelXML) bool {
	if modelXML == nil {
		return false
	}
	// 校验 name、desc、dataType 都不能为空
	return modelXML.Name != "" && modelXML.Desc != "" && modelXML.DataType != ""
}

// ===================== 2. 创建单个采集点（和 Java 逻辑完全一致） =====================
func (s *equipmentService) createAcqPoint(equipmentMrid string, equipmentName string, modelXML *common.ModelXML) *acq.AcqPoint {
	acqPoint := &acq.AcqPoint{}

	// 拼接 mrid = equipmentMrid + ":" + modelXML.getName()
	mrid := equipmentMrid + ":" + modelXML.Name
	// 拼接 name = equipmentName + "_" + modelXML.getDesc()
	name := equipmentName + "_" + modelXML.Desc

	acqPoint.Mrid = mrid
	acqPoint.Name = name
	acqPoint.Description = name
	acqPoint.Prefix = "" // 空字符串
	// PointNo 不设置，保持默认值 0
	if modelXML.PointNo != nil {
		acqPoint.PointNo = int32(*modelXML.PointNo)
	}

	return acqPoint
}

func (s *equipmentService) makeScadaPoints(entity *tbaseequipment.TBaseEquipment, points []*common.ModelXML) []*equipment.AddScadaPointDTO {
	var scadaPoints []*equipment.AddScadaPointDTO

	// 遍历 + 过滤有效的点位
	for _, model := range points {
		// 过滤：只保留有效的 modelXML
		if !s.isValidModelXML(model) {
			continue
		}

		point := &equipment.AddScadaPointDTO{}
		// 拼接 mrid & name
		mrid := entity.Mrid + ":" + model.Name
		name := entity.Name + "_" + model.Desc
		var tempType int64
		if model.MeasType != nil {
			tempType = int64(*model.MeasType)
		}
		var tempModelIndex int64
		tempModelIndex = int64(model.ModelIndex)
		// 赋值所有字段（和 Java 完全一致）
		point.Mrid = mrid
		point.Name = name
		point.Description = name
		point.ModelIndex = &tempModelIndex
		point.ProAttr = model.Name
		point.ProAttrName = model.Desc
		point.AlarmFlag = model.AlarmFlag
		if model.Accuracy != nil {
			point.Accuracy = int32(*model.Accuracy)
		}
		point.FirstTag = model.FirstTag
		point.SecondTag = model.SecondTag
		point.Modulus = model.Modulus
		point.MaxEnginerrunit = model.MaxEnginerrunit
		point.MinEngineerunit = model.MinEngineerunit
		point.UnitText = model.Unit
		point.Prefix = ""
		point.Type = &tempType
		point.PointNo = model.PointNo
		point.StationMrid = entity.StationMrid
		point.EquipmentMrid = entity.Mrid
		point.FwFlag = 0
		if model.SavePeriod != nil {
			point.SavePeriod = int32(*model.SavePeriod)
		}
		scadaPoints = append(scadaPoints, point)
	}

	return scadaPoints
}

// GetChildren 根据父设备MRID和厂站MRID查询子设备列表
// 对应Java: getChildren
func (s *equipmentService) GetChildren(c *gin.Context, stationMrid, mrid string) ([]*tbaseequipment.TBaseEquipment, error) {
	return s.repo.GetChildren(c, stationMrid, mrid)
}

// QueryEquipmentRatedCurrent 查询设备列表额定电流信息
func (s *equipmentService) QueryEquipmentRatedCurrent(c *gin.Context, equipmentIdList []string) ([]equipment.EquipmentRatedCurrent, error) {
	if len(equipmentIdList) == 0 {
		return nil, errors.WithCode(code.ErrBusinessCode, "设备id列表不能为空")
	}

	var equipmentListDB []*tbaseequipment.TBaseEquipment
	if err := s.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).
		Where("mrid IN ?", equipmentIdList).
		Select("mrid", "name", "ledger_case").
		Find(&equipmentListDB).Error; err != nil {
		return nil, err
	}

	equipmentMap := make(map[string]*tbaseequipment.TBaseEquipment)
	for _, eq := range equipmentListDB {
		equipmentMap[eq.Mrid] = eq
	}

	var result []equipment.EquipmentRatedCurrent
	for _, equipmentId := range equipmentIdList {
		eq, exists := equipmentMap[equipmentId]
		if !exists || eq == nil {
			continue
		}

		if eq.LedgerCase == nil || *eq.LedgerCase == "" {
			continue
		}

		var xmlDto common.XmlTypeDto
		if err := s.xmlUtil.ParseXMLToModel(*eq.LedgerCase, &xmlDto); err != nil {
			log.Warnf("设备%s XML解析失败: %v", equipmentId, err)
			continue
		}

		currentInfo := equipment.EquipmentRatedCurrent{
			EquipmentMrid: equipmentId,
			EquipmentName: eq.Name,
		}

		for _, ledger := range xmlDto.ObjectModelLedger {
			if ledger == nil {
				continue
			}
			if ledger.Name == "RatedCurrent" && ledger.Mrid != "" {
				currentInfo.RatedCurrent = ledger.Mrid
			} else if ledger.Name == "RatedCurrentUnit" && ledger.Mrid != "" {
				currentInfo.RatedCurrentUnit = ledger.Mrid
			}
			if ledger.Name == "RatedVoltage" && ledger.Mrid != "" {
				currentInfo.RatedVoltage = ledger.Mrid
			} else if ledger.Name == "RatedVoltageUnit" && ledger.Mrid != "" {
				currentInfo.RatedVoltageUnit = ledger.Mrid
			}
		}

		result = append(result, currentInfo)
	}

	return result, nil
}
func (s *equipmentService) GetSimpleListByFiledsNew(c *gin.Context, dto *equipment.EquipmentSimpleQueryDTO) ([]*equipment.EquipmentSimpleVO, error) {
	if dto == nil {
		return nil, nil
	}
	returnMaxCount := dto.ReturnMaxCount
	if returnMaxCount <= 0 {
		returnMaxCount = 200
	}
	// SELECT equipment.mrid AS equipment_mrid, equipment.name AS equipment_name
	// FROM t_base_equipment AS equipment
	// LEFT JOIN t_base_equipment_type AS equipment_type ON equipment.equipment_type = equipment_type.id
	// WHERE ... LIMIT returnMaxCount
	db := s.srv.Store().GetGORMDB().WithContext(c).
		Table("t_base_equipment AS equipment").
		Select("equipment.mrid AS equipment_mrid, equipment.name AS equipment_name").
		Joins("LEFT JOIN t_base_equipment_type AS equipment_type ON equipment.equipment_type = equipment_type.id")

	if dto.SubregionMrid != "" {
		db = db.Where("equipment.subregion_mrid = ?", dto.SubregionMrid)
	}
	if dto.StationMrid != "" {
		db = db.Where("equipment.station_mrid = ?", dto.StationMrid)
	}
	if dto.FeederMrid != "" {
		db = db.Where("equipment.feeder_mrid = ?", dto.FeederMrid)
	}
	if dto.RadioAreaMrid != "" {
		db = db.Where("equipment.radio_area_mrid = ?", dto.RadioAreaMrid)
	}
	if dto.EquipmentType != nil && *dto.EquipmentType != 0 {
		db = db.Where("equipment.equipment_type = ?", *dto.EquipmentType)
	}
	if dto.EquipmentSmallType != nil && *dto.EquipmentSmallType != 0 {
		db = db.Where("equipment.equipment_smalltype = ?", *dto.EquipmentSmallType)
	}
	if dto.EquipmentClass != nil && *dto.EquipmentClass != 0 {
		db = db.Where("equipment_type.equipment_class = ?", *dto.EquipmentClass)
	}
	if dto.EquipmentName != "" {
		db = db.Where("equipment.name LIKE ?", "%"+dto.EquipmentName+"%")
	}

	db = db.Limit(int(returnMaxCount))

	var result []*equipment.EquipmentSimpleVO
	if err := db.Scan(&result).Error; err != nil {
		return nil, err
	}
	return result, nil
}
