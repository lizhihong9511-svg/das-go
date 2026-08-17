package service

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/equipment"
	"git.utapp.cn/das-go/internal/das-config-server/api/iot_api"
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/api/subregion"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipmentreport"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipmentsmalltype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasefeeder"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasefeederlineinstallationplan"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tcalculation"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadadd"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadaset"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayc"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayk"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayx"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"github.com/gin-gonic/gin"
	"github.com/tjfoc/gmsm/sm4"
	"gorm.io/gorm"
	"sort"
	"strconv"
	"strings"
	"time"
)

type iotLedgerService struct {
	srv      srv_interface.Service
	redisCli *redis.Redis
	xmlUtil  common.XmlModelUtil
}

func newIotLedgerService(srv srv_interface.Service) srv_interface.IotLedgerService {
	redisCli, _ := datasource.GetRedisManager().GetClient("DB0")
	return &iotLedgerService{
		srv:      srv,
		redisCli: redisCli,
		xmlUtil:  common.XmlModelUtil{},
	}
}

const (
	t_dt_yx         = "t_dt_yx:"
	t_dt_yc         = "t_dt_yc:"
	iot_device      = "iot:device:active:"
	iot_device_time = "iot:device:properties:"
	DEBUGGED        = "DEBUGGED"  //投运
	DEBUGGING       = "DEBUGGING" //调试中
	algorithm       = "SM4"
	modePadding     = "SM4/ECB/PKCS5Padding"
	// 和 Java 一致的密钥
	sm4Key     = "XDbbB4YkSq8G472Q"
	TELEACTION = "TELEACTION" //遥信
	TELEMETRY  = "TELEMETRY"  //遥测
)

func (i iotLedgerService) SaveEquipmentReport(c *gin.Context, req iot_api.CreateEquipmentReportRequest) (bool, error) {
	var equipmentEntity tbaseequipment.TBaseEquipment
	i.srv.Store().GetGORMDB().WithContext(c).Model(&equipmentEntity).Where("mrid = ?", req.EquipmentMrid).Find(&equipmentEntity)
	if equipmentEntity.Mrid == "" {
		return false, errors.WithCode(code.ErrBusinessCode, "设备不存在!")
	}
	//获取时间搓毫秒
	milli := time.Now().UnixMilli()
	var insert tbaseequipmentreport.TBaseEquipmentReport
	insert.ID = utils.GenerateSnowflakeID()
	insert.EquipmentMrid = &req.EquipmentMrid
	content := req.Content
	//转json
	jsonContent, err := json.Marshal(content)
	if err != nil {
		return false, errors.WithCode(code.ErrBusinessCode, "json转换失败!")
	}
	//json转字符串
	str := "终端调试模块"
	jsonContentStr := string(jsonContent)
	insert.CONTENT = &jsonContentStr
	insert.CreatedAt = &milli
	insert.CreatedBy = &str
	insert.UpdatedAt = &milli
	insert.UpdatedBy = &str
	result := i.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipmentreport.TBaseEquipmentReport{}).Create(&insert)
	if result.Error != nil {
		return false, errors.WithCode(code.ErrBusinessCode, "保存设备报告失败!")
	}
	return true, nil
}

func (i iotLedgerService) RenameSecondaryDeviceUnitInterval(c *gin.Context, r iot_api.RenameDTUUnitIntervalNameReqDto) (bool, error) {
	// 记录存在，更新指定字段
	updateFields := make(map[string]interface{})
	if r.Name != nil && *r.Name != "" {
		updateFields["name"] = *r.Name
	}
	if r.Esn != nil && *r.Esn != "" {
		updateFields["esn"] = *r.Esn
	}
	if r.SnId != nil && *r.SnId != "" {
		updateFields["sn_id"] = *r.SnId
	}
	if r.IotCardIp != nil && *r.IotCardIp != "" {
		updateFields["ip"] = *r.IotCardIp
	}
	result := i.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).Where("mrid = ?", r.Mrid).Updates(updateFields)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (i iotLedgerService) UpdateFeederLineInstallationPlan(c *gin.Context, request iot_api.UpdateFeederLineInstallationPlanRequest) (string, error) {
	if request.FeederLineMrid == "" {
		return "馈线mrid不能为空", nil
	}
	current := time.Now().UnixMilli()
	tempBy := "终端调试模块"
	// 记录存在，更新指定字段
	updateFields := make(map[string]interface{})

	if request.ScuCnt != nil {
		updateFields["scu_cnt"] = *request.ScuCnt
	}
	if request.FtuCnt != nil {
		updateFields["ftu_cnt"] = *request.FtuCnt
	}
	if request.DtuCnt != nil {
		updateFields["dtu_cnt"] = *request.DtuCnt
	}
	if request.Qy1683Cnt != nil {
		updateFields["qy1683_cnt"] = *request.Qy1683Cnt
	}

	updateFields["updated_at"] = current
	updateFields["updated_by"] = tempBy

	result := i.srv.Store().GetGORMDB().Model(&tbasefeederlineinstallationplan.TBaseFeederLineInstallationPlan{}).
		Select("scu_cnt", "ftu_cnt", "dtu_cnt", "qy1683_cnt", "updated_at", "updated_by").
		Where("feeder_line_mrid = ?", request.FeederLineMrid).
		Updates(updateFields)

	if result.Error != nil {
		return "更新记录失败", result.Error
	}
	return "更新成功", nil
}

func (i iotLedgerService) SyncPlansByFeederTable(c *gin.Context) (string, error) {
	var allFeederPlans []*tbasefeederlineinstallationplan.TBaseFeederLineInstallationPlan
	i.srv.Store().GetGORMDB().WithContext(c).Model(&tbasefeederlineinstallationplan.TBaseFeederLineInstallationPlan{}).Find(&allFeederPlans)
	var notExistPlanFeederLineMrids []*tbasefeeder.TBaseFeeder
	var feederMrids []string
	if len(allFeederPlans) == 0 {
		i.srv.Store().GetGORMDB().Model(&tbasefeeder.TBaseFeeder{}).Find(&notExistPlanFeederLineMrids)
	} else {
		for _, plan := range allFeederPlans {
			feederMrids = append(feederMrids, *plan.FeederLineMrid)
		}
		i.srv.Store().GetGORMDB().Model(&tbasefeeder.TBaseFeeder{}).Where("mrid NOT IN ?", feederMrids).Find(&notExistPlanFeederLineMrids)
	}
	current := time.Now().UnixMilli()
	var plan []*tbasefeederlineinstallationplan.TBaseFeederLineInstallationPlan
	var tempInt64 int64 = 0
	tempBy := "终端调试模块"
	for _, feeder := range notExistPlanFeederLineMrids {
		plan = append(plan, &tbasefeederlineinstallationplan.TBaseFeederLineInstallationPlan{
			ID:             utils.GenerateSnowflakeID(),
			FeederLineMrid: &feeder.Mrid,
			ScuCnt:         &tempInt64,
			DtuCnt:         &tempInt64,
			FtuCnt:         &tempInt64,
			Qy1683Cnt:      &tempInt64,
			CreatedAt:      &current,
			CreatedBy:      &tempBy,
			UpdatedAt:      &current,
			UpdatedBy:      &tempBy,
		})
	}
	if len(plan) > 0 {
		i.srv.Store().GetGORMDB().WithContext(c).Model(&tbasefeederlineinstallationplan.TBaseFeederLineInstallationPlan{}).Create(&plan)
	}
	return "同步成功", nil
}

func (i iotLedgerService) ListFeederInstallPlansPage(c *gin.Context, dto iot_api.FeederInstallPlanDTO) (*iot_api.FeederInstallPlanPageVO, error) {
	var feeders []*tbasefeeder.TBaseFeeder
	query := i.srv.Store().GetGORMDB().WithContext(c).Model(&tbasefeeder.TBaseFeeder{})
	if dto.SubRegionMrid != "" {
		query = query.Where("subregion_mrid = ?", dto.SubRegionMrid)
	}
	if dto.Keyword != "" {
		query = query.Where("name LIKE ?", "%"+dto.Keyword+"%")
	}
	if dto.Ordering == "ASCENDING" {
		query = query.Order("mrid ASC")
	} else {
		query = query.Order("mrid DESC")
	}
	var count int64
	query.Count(&count)
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("查询总数失败: %w", err)
	}
	//查询数据
	pageConf := gormutil.GetLimitAndOffset(dto.Index, dto.Limit)
	if err := query.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("mrid desc").
		Find(&feeders).Error; err != nil {
		return nil, fmt.Errorf("查询数据失败: %w", err)
	}
	if len(feeders) == 0 {
		return &iot_api.FeederInstallPlanPageVO{}, nil
	}
	var voList []*iot_api.FeederInstallPlanVO
	var feederMrids []string
	for _, feeder := range feeders {
		feederMrids = append(feederMrids, feeder.Mrid)
		voList = append(voList, &iot_api.FeederInstallPlanVO{
			FeederLineMrid: feeder.Mrid,
			FeederLineName: feeder.Name,
		})
	}
	var feederLineInstallationPlanList []*tbasefeederlineinstallationplan.TBaseFeederLineInstallationPlan
	i.srv.Store().GetGORMDB().Model(&tbasefeederlineinstallationplan.TBaseFeederLineInstallationPlan{}).Where("feeder_line_mrid IN ?", feederMrids).Find(&feederLineInstallationPlanList)
	if len(feederLineInstallationPlanList) == 0 {
		return &iot_api.FeederInstallPlanPageVO{
			Current: *dto.Index,
			Records: voList,
			Size:    *dto.Limit,
			Total:   total,
		}, nil
	}
	feederLineInstallationPlanMap := make(map[string]*tbasefeederlineinstallationplan.TBaseFeederLineInstallationPlan)
	for _, plan := range feederLineInstallationPlanList {
		feederLineInstallationPlanMap[*plan.FeederLineMrid] = plan
	}
	for _, vo := range voList {
		if plan, exists := feederLineInstallationPlanMap[vo.FeederLineMrid]; exists {
			vo.Id = plan.ID
			vo.ScuCnt = *plan.ScuCnt
			vo.DtuCnt = *plan.DtuCnt
			vo.FtuCnt = *plan.FtuCnt
			vo.Qy1683Cnt = *plan.Qy1683Cnt
		}
	}
	return &iot_api.FeederInstallPlanPageVO{
		Current: *dto.Index,
		Records: voList,
		Size:    *dto.Limit,
		Total:   total,
	}, nil
}

func (i iotLedgerService) GetEdgeEquipmentDetail(c *gin.Context, mrid string) (*iot_api.IotEquipmentVO, error) {
	var iotEquipmentVO *iot_api.IotEquipmentVO
	// 构建查询
	query := i.srv.Store().GetGORMDB().WithContext(c).Table("t_base_equipment as equipment").
		Select(`
			equipment.mrid, equipment.name, equipment.region_mrid, equipment.subregion_mrid, equipment.feeder_mrid, 
			equipment.alias_name, equipment.description, equipment.path_name, equipment.path_alias_name, equipment.equipment_type, 
			equipment.aggregate, equipment.normally_service_flag, equipment."model", equipment.manufacturer, equipment.madein, 
			equipment.production_num, equipment.production_date, equipment.phyasset_id, equipment.position_x, equipment.position_y, 
			equipment.station_mrid, equipment.voltage_level_mrid, equipment.bay_mrid, equipment.cabinet_mrid, 
			equipment.profession_type, equipment.fw_check_flag, equipment.prefix, equipment.parent_mrid, equipment.system_type, 
			equipment.fw_mrid, equipment.area_mrid, equipment.equipment_smalltype, equipment.power_area_mrid, 
			equipment.power_grid_mrid, equipment.power_grid_unit_mrid, equipment.radio_area_mrid, equipment.electricity_user_mrid, 
			equipment.voltage_base_mrid, equipment.rtu_mrid, equipment.operation_status, equipment.convergence_model, 
			equipment.operation_time, equipment.down_time, equipment.object_case_flag, equipment.ledger_case_flag, 
			equipment.master, equipment.ip, equipment.mainboard_manufacturer, equipment.manage_unit, equipment.chip_serial_num, 
			equipment.sn_id, equipment.active, equipment.esn, equipment.created_at, equipment.updated_at, equipment.debug_state, 
			equipment.parent_node, equipment.superior_unit_equip_id, equipment.main_transformer_id, equipment.asset_id, 
			equipment_parent.name as parent_name,
			et.name as equipment_type_description,
			station."name" AS station_name,
			feeder."name" AS feeder_name,
			base_radio_area."name" AS radio_area_name,
			est.alias_name as equipment_small_type_alias_name,
			est.name as equipment_small_type_description
		`).
		Joins("LEFT JOIN t_base_equipment AS equipment_parent ON equipment.parent_mrid = equipment_parent.mrid").
		Joins("LEFT JOIN t_base_equipment_type et ON equipment.equipment_type = et.id").
		Joins("LEFT JOIN t_base_equipment_smalltype est ON equipment.equipment_smalltype = est.id").
		Joins("LEFT JOIN t_base_station AS station ON equipment.station_mrid = station.mrid").
		Joins("LEFT JOIN t_base_feeder AS feeder ON equipment.feeder_mrid = feeder.mrid").
		Joins("LEFT JOIN t_base_radio_area AS base_radio_area ON equipment.radio_area_mrid = base_radio_area.mrid").
		Where("equipment.mrid = ?", mrid)
	err := query.Find(&iotEquipmentVO).Error
	if err != nil {
		return nil, err
	}
	if iotEquipmentVO == nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "设备不存在")
	}
	var keys []string
	keys = append(keys, iot_device+iotEquipmentVO.Mrid)
	tempFlag := true
	valueMap, _ := utils.PipGetData2Map(c, i.redisCli.Client, keys)
	if status, exists := valueMap[iot_device+iotEquipmentVO.Mrid]; exists {
		if status == "1" {
			iotEquipmentVO.Active = &tempFlag
		}
	}
	iotEquipmentVO.IotCardIp = iotEquipmentVO.Ip
	return iotEquipmentVO, nil
}

func (i iotLedgerService) GetSubregionTreeForZD(c *gin.Context, mrid string) (*subregion.BaseDataTreeNode, error) {
	res, _ := i.srv.SubregionService().GetSubregionTreeForZD(c, mrid)
	return res, nil
}

func (i iotLedgerService) GetEquipmentProperties(c *gin.Context, id string, controlType string, keyword string) ([]*iot_api.IotEquipmentPropertiesVO, error) {
	var equipmentEntity *tbaseequipment.TBaseEquipment
	equipmentEntity, _ = i.srv.Store().EquipmentRepository().GetById(c, id)
	if equipmentEntity == nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "设备不存在")
	}
	var iotEquipmentPropertiesVOList []*iot_api.IotEquipmentPropertiesVO
	switch controlType {
	case TELEACTION:
		var yxList []*tscadayx.TScadaYx
		query := i.srv.Store().GetGORMDB().Model(&tscadayx.TScadaYx{}).Where("equipment_mrid = ?", id)
		if keyword != "" {
			query = query.Where("name LIKE ? or mrid LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
		}
		query.Find(&yxList)
		if yxList == nil || len(yxList) == 0 {
			return nil, errors.WithCode(code.ErrBusinessCode, "无数据")
		} else {
			var keys []string
			for _, yx := range yxList {
				keys = append(keys, t_dt_yx+yx.Mrid)
			}
			valueMap, _ := utils.HPipGetData2Map(c, i.redisCli.Client, keys)
			for _, yx := range yxList {
				var iotEquipmentPropertiesVO iot_api.IotEquipmentPropertiesVO
				iotEquipmentPropertiesVO.Mrid = yx.Mrid
				nameEn := strings.Split(yx.Mrid, ":")[1]
				splitValue := strings.Split(yx.Name, "_")
				nameCn := splitValue[len(splitValue)-1]
				iotEquipmentPropertiesVO.NameEn = nameEn
				iotEquipmentPropertiesVO.NameCn = nameCn
				if value, exists := valueMap[t_dt_yx+yx.Mrid]; exists {
					iotEquipmentPropertiesVO.LatestValue = value["value"]
					iotEquipmentPropertiesVO.UpdateTs, _ = strconv.ParseInt(value["time_stamp"], 10, 64)
				}
				iotEquipmentPropertiesVOList = append(iotEquipmentPropertiesVOList, &iotEquipmentPropertiesVO)
			}
		}
		break
	case TELEMETRY:
		var ycList []*tscadayc.TScadaYc
		query := i.srv.Store().GetGORMDB().Model(&tscadayc.TScadaYc{}).Where("equipment_mrid = ?", id)
		if keyword != "" {
			query = query.Where("name LIKE ? or mrid LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
		}
		query.Find(&ycList)
		if ycList == nil || len(ycList) == 0 {
			return nil, errors.WithCode(code.ErrBusinessCode, "无数据")
		} else {
			var keys []string
			for _, yc := range ycList {
				keys = append(keys, t_dt_yc+yc.Mrid)
			}
			valueMap, _ := utils.HPipGetData2Map(c, i.redisCli.Client, keys)
			for _, yc := range ycList {
				var iotEquipmentPropertiesVO iot_api.IotEquipmentPropertiesVO
				iotEquipmentPropertiesVO.Mrid = yc.Mrid
				nameEn := strings.Split(yc.Mrid, ":")[1]
				splitValue := strings.Split(yc.Name, "_")
				nameCn := splitValue[len(splitValue)-1]
				iotEquipmentPropertiesVO.NameEn = nameEn
				iotEquipmentPropertiesVO.NameCn = nameCn
				iotEquipmentPropertiesVO.Unit = yc.UnitText
				if value, exists := valueMap[t_dt_yc+yc.Mrid]; exists {
					iotEquipmentPropertiesVO.LatestValue = value["value"]
					iotEquipmentPropertiesVO.UpdateTs, _ = strconv.ParseInt(value["time_stamp"], 10, 64)
				}
				iotEquipmentPropertiesVOList = append(iotEquipmentPropertiesVOList, &iotEquipmentPropertiesVO)
			}
		}
		break
	case "YK":
		var ykList []*tscadayk.TScadaYk
		query := i.srv.Store().GetGORMDB().Model(&tscadayk.TScadaYk{}).Where("equipment_mrid = ?", id)
		if keyword != "" {
			query = query.Where("name LIKE ? or mrid LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
		}
		query.Find(&ykList)
		if ykList == nil || len(ykList) == 0 {
			return nil, errors.WithCode(code.ErrBusinessCode, "无数据")
		} else {
			for _, yk := range ykList {
				var iotEquipmentPropertiesVO iot_api.IotEquipmentPropertiesVO
				iotEquipmentPropertiesVO.Mrid = yk.Mrid
				nameEn := strings.Split(yk.Mrid, ":")[1]
				splitValue := strings.Split(yk.Name, "_")
				nameCn := splitValue[len(splitValue)-1]
				iotEquipmentPropertiesVO.NameEn = nameEn
				iotEquipmentPropertiesVO.NameCn = nameCn
				iotEquipmentPropertiesVOList = append(iotEquipmentPropertiesVOList, &iotEquipmentPropertiesVO)
			}
		}
		break
	case "SET":
		var setList []*tscadaset.TScadaSet
		query := i.srv.Store().GetGORMDB().Model(&tscadaset.TScadaSet{}).Where("equipment_mrid = ?", id)
		if keyword != "" {
			query = query.Where("name LIKE ? or mrid LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
		}
		query.Find(&setList)
		if setList == nil || len(setList) == 0 {
			return nil, errors.WithCode(code.ErrBusinessCode, "无数据")
		} else {
			for _, set := range setList {
				var iotEquipmentPropertiesVO iot_api.IotEquipmentPropertiesVO
				iotEquipmentPropertiesVO.Mrid = set.Mrid
				nameEn := strings.Split(set.Mrid, ":")[1]
				splitValue := strings.Split(set.Name, "_")
				nameCn := splitValue[len(splitValue)-1]
				iotEquipmentPropertiesVO.NameEn = nameEn
				iotEquipmentPropertiesVO.NameCn = nameCn
				iotEquipmentPropertiesVO.FirstTag = *set.FirstTag
				iotEquipmentPropertiesVO.SecondTag = *set.SecondTag
				iotEquipmentPropertiesVO.GroupTag = *set.SecondTag
				iotEquipmentPropertiesVOList = append(iotEquipmentPropertiesVOList, &iotEquipmentPropertiesVO)
			}
		}
		break
	case "DD":
		var ddList []*tscadadd.TScadaDd
		query := i.srv.Store().GetGORMDB().Model(&tscadadd.TScadaDd{}).Where("equipment_mrid = ?", id)
		if keyword != "" {
			query = query.Where("name LIKE ? or mrid LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
		}
		query.Find(&ddList)
		if ddList == nil || len(ddList) == 0 {
			return nil, errors.WithCode(code.ErrBusinessCode, "无数据")
		} else {
			for _, dd := range ddList {
				var iotEquipmentPropertiesVO iot_api.IotEquipmentPropertiesVO
				iotEquipmentPropertiesVO.Mrid = dd.Mrid
				nameEn := strings.Split(dd.Mrid, ":")[1]
				splitValue := strings.Split(dd.Name, "_")
				nameCn := splitValue[len(splitValue)-1]
				iotEquipmentPropertiesVO.NameEn = nameEn
				iotEquipmentPropertiesVO.NameCn = nameCn
				iotEquipmentPropertiesVO.Unit = *dd.UnitText
				iotEquipmentPropertiesVOList = append(iotEquipmentPropertiesVOList, &iotEquipmentPropertiesVO)
			}
		}
		break
	case "ACCUMULATOR":
		var calcList []*tcalculation.TCalculation
		query := i.srv.Store().GetGORMDB().Model(&tcalculation.TCalculation{}).Where("equipment_mrid = ?", id)
		if keyword != "" {
			query = query.Where("name LIKE ? or mrid LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
		}
		query.Find(&calcList)
		if calcList == nil || len(calcList) == 0 {
			return nil, errors.WithCode(code.ErrBusinessCode, "无数据")
		} else {
			for _, calc := range calcList {
				var iotEquipmentPropertiesVO iot_api.IotEquipmentPropertiesVO
				iotEquipmentPropertiesVO.Mrid = calc.Mrid
				nameEn := strings.Split(calc.Mrid, ":")[1]
				splitValue := strings.Split(calc.Name, "_")
				nameCn := splitValue[len(splitValue)-1]
				iotEquipmentPropertiesVO.NameEn = nameEn
				iotEquipmentPropertiesVO.NameCn = nameCn
				iotEquipmentPropertiesVOList = append(iotEquipmentPropertiesVOList, &iotEquipmentPropertiesVO)
			}
		}
		break
	default:
		break
	}
	return iotEquipmentPropertiesVOList, nil
}

func (i iotLedgerService) ListPageEquipments(c *gin.Context, dto iot_api.ListEdgeEquipmentFilterDTO) (*iot_api.IotTerminalEquipments, error) {
	equipmentTypes, _ := i.srv.Store().EquipmentTypeRepository().GetEquipmentTypeIds(c, 2)
	equipmentTypeIds := make([]int32, len(equipmentTypes))
	var equipmentList []*iot_api.IotEquipmentVO
	query := i.srv.Store().GetGORMDB().WithContext(c).Table("t_base_equipment as equipment").
		Select(`
			equipment.mrid,equipment.name,equipment.region_mrid,equipment.subregion_mrid,equipment.feeder_mrid,equipment.alias_name,equipment.description,equipment.path_name,equipment.path_alias_name,equipment.equipment_type,equipment.aggregate,
			equipment.normally_service_flag,equipment."model",equipment.manufacturer,equipment.madein,equipment.production_num,equipment.production_date,equipment.phyasset_id,
			equipment.position_x,equipment.position_y,equipment.station_mrid,equipment.voltage_level_mrid,equipment.bay_mrid,equipment.cabinet_mrid,
			equipment.profession_type,equipment.fw_check_flag,equipment.prefix,equipment.parent_mrid,equipment.system_type,equipment.fw_mrid,
			equipment.area_mrid,equipment.equipment_smalltype,equipment.power_area_mrid,equipment.power_grid_mrid,equipment.power_grid_unit_mrid,
			equipment.radio_area_mrid,equipment.electricity_user_mrid,equipment.voltage_base_mrid,equipment.rtu_mrid,equipment.operation_status,equipment.convergence_model,
			equipment.operation_time,equipment.down_time,equipment.object_case_flag,equipment.ledger_case_flag,equipment.master,equipment.ip,equipment.mainboard_manufacturer,equipment.manage_unit,
			equipment.chip_serial_num,equipment.sn_id,equipment.active,equipment.esn,equipment.created_at,equipment.updated_at,equipment.debug_state,equipment.parent_node,equipment.superior_unit_equip_id,equipment.main_transformer_id,equipment.asset_id,
			equipment_parent.name as parent_name,
			equipment_parent.equipment_type as parent_equipment_type,
			et.name as equipment_type_description,
			est.alias_name as equipment_small_type_aliasName,
			est.name as equipment_small_type_description`).
		Joins("LEFT JOIN t_base_equipment AS equipment_parent ON equipment.parent_mrid = equipment_parent.mrid").
		Joins("LEFT JOIN t_base_equipment_type et ON equipment.equipment_type = et.id").
		Joins("LEFT JOIN t_base_equipment_smalltype est ON equipment.equipment_smalltype = est.id").
		Order("equipment.mrid DESC")

	// 根据设备类型过滤
	if len(equipmentTypeIds) > 0 {
		query = query.Where("equipment.equipment_type IN ?", equipmentTypeIds)
	}

	// 添加其他过滤条件
	if dto.StationMrid != "" {
		query = query.Where("equipment.station_mrid = ?", dto.StationMrid)
	}

	if dto.RtuMrid != "" {
		query = query.Where("equipment.rtu_mrid = ?", dto.RtuMrid)
	}

	if dto.SubregionMrid != "" {
		query = query.Where("equipment.subregion_mrid = ?", dto.SubregionMrid)
	}

	if dto.RadioAreaMrid != "" {
		query = query.Where("equipment.radio_area_mrid = ?", dto.RadioAreaMrid)
	}

	if dto.FeederMrid != "" {
		query = query.Where("equipment.feeder_mrid = ?", dto.FeederMrid)
	}

	if dto.EquipmentType != nil {
		query = query.Where("equipment.equipment_type = ?", *dto.EquipmentType)
	}

	if dto.EquipmentSubType != nil {
		query = query.Where("equipment.equipment_smalltype = ?", *dto.EquipmentSubType)
	}

	if dto.Keyword != "" {
		keyword := "%" + dto.Keyword + "%"
		query = query.Where("equipment.name LIKE ? ", keyword)
	}

	if dto.DebugState != "" {
		query = query.Where("equipment.debug_state = ?", dto.DebugState)
	}

	if dto.SnId != "" {
		query = query.Where("equipment.sn_id = ?", dto.SnId)
	}

	// 获取总数
	var total int64
	err := query.Count(&total).Error
	if err != nil {
		return nil, err
	}

	// 设置分页参数
	pageNumber := 1
	pageSize := 10
	if dto.PageNumber != nil && *dto.PageNumber > 0 {
		pageNumber = int(*dto.PageNumber)
	}
	if dto.PageSize != nil && *dto.PageSize > 0 {
		pageSize = int(*dto.PageSize)
	}

	// 执行分页查询
	offset := (pageNumber - 1) * pageSize
	queryList := query.Order("equipment.mrid DESC").Offset(offset).Limit(pageSize)
	err = queryList.Find(&equipmentList).Error
	if err != nil {
		return nil, err
	}
	if len(equipmentList) > 0 {
		var activeKey []string
		for _, v := range equipmentList {
			activeKey = append(activeKey, iot_device+v.Mrid)
		}
		valueMap, _ := utils.PipGetData2Map(c, i.redisCli.Client, activeKey)
		tempFlag := true
		for _, v := range equipmentList {
			deviceKey := iot_device + v.Mrid
			if status, exists := valueMap[deviceKey]; exists {
				if status == "1" {
					v.Active = &tempFlag
				}
			}
		}
	}
	return &iot_api.IotTerminalEquipments{
		TotalCount: total,
		Items:      equipmentList,
	}, nil
}

func (i iotLedgerService) ListTerminalEquipments(c *gin.Context, dto iot_api.ListEdgeEquipmentFilterDTO) (*iot_api.IotTerminalEquipments, error) {
	equipmentTypes, _ := i.srv.Store().EquipmentTypeRepository().GetEquipmentTypeIds(c, 1)
	equipmentTypeIds := make([]int32, len(equipmentTypes))
	for _, v := range equipmentTypes {
		equipmentTypeIds = append(equipmentTypeIds, v.ID)
	}
	var equipmentList []*iot_api.IotEquipmentVO
	var parentTypeList []int32 = []int32{20002, 20003, 20004, 20005}
	query := i.srv.Store().GetGORMDB().WithContext(c).Table("t_base_equipment as equipment").
		Select(`
			equipment.mrid,equipment.name,equipment.region_mrid,equipment.subregion_mrid,equipment.feeder_mrid,equipment.alias_name,equipment.description,equipment.path_name,equipment.path_alias_name,equipment.equipment_type,equipment.aggregate,
			equipment.normally_service_flag,equipment."model",equipment.manufacturer,equipment.madein,equipment.production_num,equipment.production_date,equipment.phyasset_id,
			equipment.position_x,equipment.position_y,equipment.station_mrid,equipment.voltage_level_mrid,equipment.bay_mrid,equipment.cabinet_mrid,
			equipment.profession_type,equipment.fw_check_flag,equipment.prefix,equipment.parent_mrid,equipment.system_type,equipment.fw_mrid,
			equipment.area_mrid,equipment.equipment_smalltype,equipment.power_area_mrid,equipment.power_grid_mrid,equipment.power_grid_unit_mrid,
			equipment.radio_area_mrid,equipment.electricity_user_mrid,equipment.voltage_base_mrid,equipment.rtu_mrid,equipment.operation_status,equipment.convergence_model,
			equipment.operation_time,equipment.down_time,equipment.object_case_flag,equipment.ledger_case_flag,equipment.master,equipment.ip,equipment.mainboard_manufacturer,equipment.manage_unit,
			equipment.chip_serial_num,equipment.sn_id,equipment.active,equipment.esn,equipment.created_at,equipment.updated_at,equipment.debug_state,equipment.parent_node,equipment.superior_unit_equip_id,equipment.main_transformer_id,equipment.asset_id,
			equipment_parent.name as parent_name,
			equipment_parent.equipment_type as parent_equipment_type,
			et.name as equipment_type_description,
			est.alias_name as equipment_small_type_aliasName,
			est.name as equipment_small_type_description`).
		Joins("LEFT JOIN t_base_equipment AS equipment_parent ON equipment.parent_mrid = equipment_parent.mrid").
		Joins("LEFT JOIN t_base_equipment_type et ON equipment.equipment_type = et.id").
		Joins("LEFT JOIN t_base_equipment_smalltype est ON equipment.equipment_smalltype = est.id").
		Order("equipment.mrid DESC")

	// 根据设备类型过滤
	if len(equipmentTypeIds) > 0 {
		query = query.Where("equipment.equipment_type IN ?", equipmentTypeIds)
	}

	// 添加其他过滤条件
	if dto.StationMrid != "" {
		query = query.Where("equipment.station_mrid = ?", dto.StationMrid)
	}

	if dto.RtuMrid != "" {
		query = query.Where("equipment.rtu_mrid = ?", dto.RtuMrid)
	}
	if dto.IsBound != nil {
		if 1 == *dto.IsBound {
			query.Where("equipment_parent.equipment_type IN (?)", parentTypeList)
		} else {
			query.Where("equipment_parent.equipment_type IS NULL or equipment_parent.equipment_type = '' or equipment_parent.equipment_type NOT IN (?)", parentTypeList)
		}
	}
	if dto.SubregionMrid != "" {
		query = query.Where("equipment.subregion_mrid = ?", dto.SubregionMrid)
	}

	if dto.RadioAreaMrid != "" {
		query = query.Where("equipment.radio_area_mrid = ?", dto.RadioAreaMrid)
	}
	if dto.IsFeeder != nil && *dto.IsFeeder {
		if dto.FeederMrid != "" {
			query = query.Where("equipment.feeder_mrid = ?", dto.FeederMrid)
		}
	}
	if dto.EquipmentType != nil && *dto.EquipmentType != 0 {
		query = query.Where("equipment.equipment_type = ?", *dto.EquipmentType)
	}

	if dto.EquipmentSubType != nil && *dto.EquipmentSubType != 0 {
		query = query.Where("equipment.equipment_smalltype = ?", *dto.EquipmentSubType)
	}

	if dto.Keyword != "" {
		keyword := "%" + dto.Keyword + "%"
		query = query.Where("equipment.name LIKE ? ", keyword)
	}

	if dto.DebugState != "" {
		query = query.Where("equipment.debug_state = ?", dto.DebugState)
	}

	if dto.SnId != "" {
		query = query.Where("equipment.sn_id = ?", dto.SnId)
	}

	// 获取总数
	var total int64
	err := query.Count(&total).Error
	if err != nil {
		return nil, err
	}

	// 设置分页参数
	pageNumber := 1
	pageSize := 10
	if dto.PageNumber != nil && *dto.PageNumber > 0 {
		pageNumber = int(*dto.PageNumber)
	}
	if dto.PageSize != nil && *dto.PageSize > 0 {
		pageSize = int(*dto.PageSize)
	}

	// 执行分页查询
	offset := (pageNumber - 1) * pageSize
	queryList := query.Order("equipment.mrid DESC").Offset(offset).Limit(pageSize)
	err = queryList.Find(&equipmentList).Error
	if err != nil {
		return nil, err
	}
	if len(equipmentList) > 0 {
		for _, equipmentT := range equipmentList {
			if equipmentT.ParentEquipmentType != nil && *equipmentT.ParentEquipmentType == 20002 {
				equipmentT.RtuType = "SCU"
			} else if equipmentT.ParentEquipmentType != nil && *equipmentT.ParentEquipmentType == 20003 {
				equipmentT.RtuType = "6183"
			} else if equipmentT.ParentEquipmentType != nil && *equipmentT.ParentEquipmentType == 20004 {
				equipmentT.RtuType = "FTU"
			} else if equipmentT.ParentEquipmentType != nil && *equipmentT.ParentEquipmentType == 20005 {
				equipmentT.RtuType = "DTU"
			}
		}
	}
	return &iot_api.IotTerminalEquipments{
		TotalCount: total,
		Items:      equipmentList,
	}, nil
}

func (i iotLedgerService) GetEdgeRunInfo(c *gin.Context, mrid string) (*iot_api.IotI6183nfo, error) {
	var controlTermialNum int64
	//QY6183Type := 20003
	var equipmentEntity *tbaseequipment.TBaseEquipment
	i.srv.Store().GetGORMDB().Model(&tbaseequipment.TBaseEquipment{}).Where("mrid = ?", mrid).First(&equipmentEntity)
	if equipmentEntity == nil || equipmentEntity.Mrid == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "设备不存在")
	}
	i.srv.Store().GetGORMDB().Table("t_base_equipment").Where("parent_node = ?", mrid).Count(&controlTermialNum)
	iotI6183nfo := &iot_api.IotI6183nfo{}
	iotI6183nfo.Mrid = equipmentEntity.Mrid
	iotI6183nfo.Name = equipmentEntity.Name
	iotI6183nfo.Active = 0
	var active []string
	active = append(active, equipmentEntity.Mrid+iot_device)
	valueMap, _ := utils.PipGetData2Map(c, i.redisCli.Client, active)
	deviceKey := iot_device + equipmentEntity.Mrid
	if status, exists := valueMap[deviceKey]; exists {
		if status == "1" {
			iotI6183nfo.Active = 1
		}
	}
	if equipmentEntity.DebugState != nil {
		iotI6183nfo.DebugState = *equipmentEntity.DebugState
	}
	if equipmentEntity.OperationTime != nil {
		iotI6183nfo.DebugTime = *equipmentEntity.OperationTime
	}
	iotI6183nfo.ControlTerminalNum = controlTermialNum
	return iotI6183nfo, nil
}

func (i iotLedgerService) UpdateEquipmentObjectModelLedger(c *gin.Context, dto iot_api.UpdateEquipmentObjectModelLedgerDTO) (bool, error) {
	mrid := dto.EquipmentMrid
	var equipmentOld *tbaseequipment.TBaseEquipment
	if mrid != "" {
		i.srv.Store().GetGORMDB().Model(&tbaseequipment.TBaseEquipment{}).Where("mrid = ?", mrid).Find(&equipmentOld)
	} else {
		return false, errors.WithCode(code.ErrBusinessCode, "设备ID不能为空")
	}
	if equipmentOld == nil {
		return false, errors.WithCode(code.ErrBusinessCode, "设备不存在")
	}
	newLedger := ""
	var smalltypeOld common.XmlTypeDto
	objectModelLedger := dto.ObjectModelLedger
	if objectModelLedger == nil || len(objectModelLedger) == 0 {
		objectModelLedger = append(objectModelLedger, &common.ModelXML{
			Name:     "JurisdictionalUnit",
			Desc:     "管辖单位",
			DataType: "string",
			Mrid:     dto.JurisdictionalUnit,
		})
		objectModelLedger = append(objectModelLedger, &common.ModelXML{
			Name:     "ChipManufacturerName",
			Desc:     "芯片厂家名",
			DataType: "string",
			Mrid:     dto.ChipManufacturerName,
		})
		objectModelLedger = append(objectModelLedger, &common.ModelXML{
			Name:     "ManufactureDate",
			Desc:     "出厂日期",
			DataType: "string",
			Mrid:     dto.ManufactureDate,
		})
	} else {
		existJurisdictionalUnit, existChipManufacturerName, existManufactureDate := false, false, false
		// 看下这三个字段是否存在,不存在还得创建兼容下
		for i := range objectModelLedger {
			if objectModelLedger[i].Name == "JurisdictionalUnit" {
				existJurisdictionalUnit = true
				objectModelLedger[i].Mrid = dto.JurisdictionalUnit
			}
			if objectModelLedger[i].Name == "ChipManufacturerName" {
				existChipManufacturerName = true
				objectModelLedger[i].Mrid = dto.ChipManufacturerName
			}
			if objectModelLedger[i].Name == "ManufactureDate" {
				existManufactureDate = true
				objectModelLedger[i].Mrid = dto.ManufactureDate
			}
		}
		if !existJurisdictionalUnit {
			objectModelLedger = append(objectModelLedger, &common.ModelXML{
				Name:     "JurisdictionalUnit",
				Desc:     "管辖单位",
				DataType: "string",
				Mrid:     dto.JurisdictionalUnit,
			})
		}
		if !existChipManufacturerName {
			objectModelLedger = append(objectModelLedger, &common.ModelXML{
				Name:     "ChipManufacturerName",
				Desc:     "芯片厂家名",
				DataType: "string",
				Mrid:     dto.ChipManufacturerName,
			})
		}
		if !existManufactureDate {
			objectModelLedger = append(objectModelLedger, &common.ModelXML{
				Name:     "ManufactureDate",
				Desc:     "出厂日期",
				DataType: "string",
				Mrid:     dto.ManufactureDate,
			})
		}
	}
	if objectModelLedger != nil && len(objectModelLedger) > 0 {
		if equipmentOld.LedgerCase != nil && *equipmentOld.LedgerCase != "" {
			// 创建ledgerMap
			ledgerMap := make(map[string]*common.ModelXML)
			for _, model := range objectModelLedger {
				ledgerMap[model.Name] = model
			}

			// 解析旧的台账
			err := i.xmlUtil.ParseXMLToModel(*equipmentOld.LedgerCase, &smalltypeOld)
			if err != nil {
				return false, errors.WithCode(code.ErrBusinessCode, "解析旧台账失败")
			}

			// 获取旧的台账属性列表
			objectModelLedgerOld := smalltypeOld.ObjectModelLedger
			ledgerMapOld := make(map[string]*common.ModelXML)
			for _, model := range objectModelLedgerOld {
				ledgerMapOld[model.Name] = model
			}

			// 更新台账属性
			for key := range ledgerMap {
				if oldModel, exists := ledgerMapOld[key]; exists {
					// 保持ModelIndex不变，只更新其他属性
					ledgerMap[key].ModelIndex = oldModel.ModelIndex
					ledgerMapOld[key] = ledgerMap[key]
				} else {
					// 如果是新增的属性，设置ModelIndex
					// 这里可以给新增的属性分配一个合适的ModelIndex
					maxIndex := 0
					for _, model := range ledgerMapOld {
						if model.ModelIndex > maxIndex {
							maxIndex = model.ModelIndex
						}
					}
					ledgerMap[key].ModelIndex = int(int32(maxIndex + 1))
					ledgerMapOld[key] = ledgerMap[key]
				}
			}

			// 更新后按照ModelIndex排序，防止乱序
			var objectModelLedgerNew []*common.ModelXML
			for _, model := range ledgerMapOld {
				objectModelLedgerNew = append(objectModelLedgerNew, model)
			}

			// 按ModelIndex排序
			sort.Slice(objectModelLedgerNew, func(i, j int) bool {
				return objectModelLedgerNew[i].ModelIndex < objectModelLedgerNew[j].ModelIndex
			})

			// 更新smalltypeOld中的台账模型
			smalltypeOld.ObjectModelLedger = objectModelLedgerNew

			// 生成新的台账
			newLedgerStr, err := i.xmlUtil.TypeLedgerModel(&smalltypeOld)
			if err != nil {
				return false, errors.WithCode(code.ErrBusinessCode, "生成新台账失败")
			}
			newLedger = newLedgerStr
		} else {
			// 生成新的台账
			smalltypeOld.ObjectModelLedger = objectModelLedger
			newLedgerStr, _ := i.xmlUtil.TypeLedgerModel(&smalltypeOld)
			newLedger = newLedgerStr
		}
	} else {
		return false, errors.WithCode(code.ErrBusinessCode, "台账属性不能为空")
	}
	if newLedger != "" {
		i.srv.Store().GetGORMDB().Model(&tbaseequipment.TBaseEquipment{}).Where("mrid = ?", mrid).Update("ledger_case", newLedger)
	}
	return true, nil
}

func (i iotLedgerService) GetHomeFeederStatic(c *gin.Context, feederMrid string, stationMrid string) (*iot_api.IotFeederStaticVO, error) {
	//20002 配电融合终端 20003 配电控制终端 20004 智能馈线终端 20005 智能站所终端
	equipmentTypeIds := []int32{20002, 20003, 20004, 20005}
	var equipments []*tbaseequipment.TBaseEquipment
	var feederMridList []string
	var feeders []*tbasefeeder.TBaseFeeder
	query := i.srv.Store().GetGORMDB().Model(&tbaseequipment.TBaseEquipment{}).Where("equipment_type IN ?", equipmentTypeIds)
	queryFeeder := i.srv.Store().GetGORMDB().Model(&tbasefeeder.TBaseFeeder{})
	if feederMrid != "" {
		query = query.Where("feeder_mrid = ?", feederMrid)
	}
	if stationMrid != "" {
		query = query.Where("station_mrid = ?", stationMrid)
		queryFeeder = queryFeeder.Where("station_mrid = ?", stationMrid)
	}
	query.Find(&equipments)
	queryFeeder.Find(&feeders)
	for _, f := range feeders {
		feederMridList = append(feederMridList, f.Mrid)
	}
	var baseFeederLineInstallationPlans []*tbasefeederlineinstallationplan.TBaseFeederLineInstallationPlan
	i.srv.Store().GetGORMDB().Model(&tbasefeederlineinstallationplan.TBaseFeederLineInstallationPlan{}).Where("feeder_mrid IN ?", feederMridList).Find(&baseFeederLineInstallationPlans)
	var scuCnt int64
	var ftuCnt int64
	var dtuCnt int64
	var qy1683Cnt int64
	if len(baseFeederLineInstallationPlans) > 0 {
		for _, plan := range baseFeederLineInstallationPlans {
			scuCnt += *plan.ScuCnt
			ftuCnt += *plan.FtuCnt
			dtuCnt += *plan.DtuCnt
			qy1683Cnt += *plan.Qy1683Cnt
		}
	}
	equipmentMap := make(map[int64][]*tbaseequipment.TBaseEquipment)
	var keys []string
	for _, equipmentTemp := range equipments {
		equipmentMap[*equipmentTemp.EquipmentType] = append(equipmentMap[*equipmentTemp.EquipmentType], equipmentTemp)
		keys = append(keys, equipmentTemp.Mrid+iot_device)
	}
	var scuNum int64
	var ftuNum int64
	var dtuNum int64
	var qy1683Num int64
	var scuOnlineNum int64
	var ftuOnlineNum int64
	var dtuOnlineNum int64
	var qy1683OnlineNum int64
	valueMap, _ := utils.PipGetData2Map(c, i.redisCli.Client, keys)
	for equipmentType, equipmentTemps := range equipmentMap {
		if equipmentType == 20002 && len(equipmentTemps) > 0 {
			scuNum = int64(len(equipmentTemps))
			for _, equipmentT := range equipmentTemps {
				deviceKey := iot_device + equipmentT.Mrid
				if status, exists := valueMap[deviceKey]; exists {
					if status == "1" {
						scuOnlineNum++
					}
				}
			}
		}
		if equipmentType == 20004 && len(equipmentTemps) > 0 {
			ftuNum = int64(len(equipmentTemps))
			for _, equipmentT := range equipmentTemps {
				deviceKey := iot_device + equipmentT.Mrid
				if status, exists := valueMap[deviceKey]; exists {
					if status == "1" {
						ftuOnlineNum++
					}
				}
			}
		}
		if equipmentType == 20005 && len(equipmentTemps) > 0 {
			dtuNum = int64(len(equipmentTemps))
			for _, equipmentT := range equipmentTemps {
				deviceKey := iot_device + equipmentT.Mrid
				if status, exists := valueMap[deviceKey]; exists {
					if status == "1" {
						dtuOnlineNum++
					}
				}
			}
		}
		if equipmentType == 20003 && len(equipmentTemps) > 0 {
			qy1683Num = int64(len(equipmentTemps))
			for _, equipmentT := range equipmentTemps {
				deviceKey := iot_device + equipmentT.Mrid
				if status, exists := valueMap[deviceKey]; exists {
					if status == "1" {
						qy1683OnlineNum++
					}
				}
			}
		}
	}
	iotFeederStaticVO := &iot_api.IotFeederStaticVO{
		ScuOnlineNum:     scuOnlineNum,
		ScuOfflineNum:    scuNum - scuOnlineNum,
		FtuOnlineNum:     ftuOnlineNum,
		FtuOfflineNum:    ftuNum - ftuOnlineNum,
		DtuOnlineNum:     dtuOnlineNum,
		DtuOfflineNum:    dtuNum - dtuOnlineNum,
		Qy1683Num:        qy1683Num,
		Qy1683OnlineNum:  qy1683OnlineNum,
		Qy1683OfflineNum: qy1683Num - qy1683OnlineNum,
		ScuPlanNum:       scuCnt,
		FtuPlanNum:       ftuCnt,
		DtuPlanNum:       dtuCnt,
	}
	return iotFeederStaticVO, nil
}

func (i iotLedgerService) BatchDeleteEdgeEquipments(c *gin.Context, list []string) (bool, error) {
	i.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).Where("parent_mrid IN ?", list).Update("parent_mrid", nil)
	res, _ := i.srv.Store().EquipmentRepository().BatchDelete(c, list)
	if res {
		i.srv.BaseScadaService().SetSaveOrUpdateTmpRedis(c, list, scada_api.DEL.GetOperation(), scada_api.UPDATE_EQUIPMENT.GetKey(), scada_api.TABLE_EQUIPMENT.GetTableName())
	}
	return res, nil
}

func (i iotLedgerService) TerminalAccountExportExcel(c *gin.Context, dto iot_api.ListEdgeEquipmentFilterDTO) ([]*iot_api.IotEquipmentVO, error) {
	equipmentTypes, _ := i.srv.EquipmentTypeService().GetEquipmentTypeIds(c, 2)
	var equipmentTypeIds []int32
	for _, equipmentType := range equipmentTypes {
		equipmentTypeIds = append(equipmentTypeIds, equipmentType.ID)
	}
	var iotEquipmentVOs []*iot_api.IotEquipmentVO
	// 构建查询
	query := i.srv.Store().GetGORMDB().WithContext(c).Table("t_base_equipment as equipment").
		Select(`
			equipment.mrid,equipment.name,equipment.region_mrid,equipment.subregion_mrid,equipment.feeder_mrid,equipment.alias_name,equipment.description,equipment.path_name,equipment.path_alias_name,equipment.equipment_type,equipment.aggregate,
			equipment.normally_service_flag,equipment."model",equipment.manufacturer,equipment.madein,equipment.production_num,equipment.production_date,equipment.phyasset_id,
			equipment.position_x,equipment.position_y,equipment.station_mrid,equipment.voltage_level_mrid,equipment.bay_mrid,equipment.cabinet_mrid,
			equipment.profession_type,equipment.fw_check_flag,equipment.prefix,equipment.parent_mrid,equipment.system_type,equipment.fw_mrid,
			equipment.area_mrid,equipment.equipment_smalltype,equipment.power_area_mrid,equipment.power_grid_mrid,equipment.power_grid_unit_mrid,
			equipment.radio_area_mrid,equipment.electricity_user_mrid,equipment.voltage_base_mrid,equipment.rtu_mrid,equipment.operation_status,equipment.convergence_model,
			equipment.operation_time,equipment.down_time,equipment.object_case_flag,equipment.ledger_case_flag,equipment.master,equipment.ip,equipment.mainboard_manufacturer,equipment.manage_unit,
			equipment.chip_serial_num,equipment.sn_id,equipment.active,equipment.esn,equipment.created_at,equipment.updated_at,equipment.debug_state,equipment.parent_node,equipment.superior_unit_equip_id,equipment.main_transformer_id,equipment.asset_id,
			et.name as equipment_type_description,
			est.alias_name as equipment_small_type_alias_name,
			est.name as equipment_small_type_description`).
		Joins("LEFT JOIN t_base_equipment AS equipment_parent ON equipment.parent_mrid = equipment_parent.mrid").
		Joins("LEFT JOIN t_base_equipment_type et ON equipment.equipment_type = et.id").
		Joins("LEFT JOIN t_base_equipment_smalltype est ON equipment.equipment_smalltype = est.id").
		Order("equipment.mrid DESC")

	// 根据设备类型过滤
	if len(equipmentTypeIds) > 0 {
		query = query.Where("equipment.equipment_type IN ?", equipmentTypeIds)
	}

	// 添加其他过滤条件
	if dto.StationMrid != "" {
		query = query.Where("equipment.station_mrid = ?", dto.StationMrid)
	}

	if dto.SubregionMrid != "" {
		query = query.Where("equipment.subregion_mrid = ?", dto.SubregionMrid)
	}

	if dto.RadioAreaMrid != "" {
		query = query.Where("equipment.radio_area_mrid = ?", dto.RadioAreaMrid)
	}

	if dto.FeederMrid != "" {
		query = query.Where("equipment.feeder_mrid = ?", dto.FeederMrid)
	}

	if dto.EquipmentType != nil {
		query = query.Where("equipment.equipment_type = ?", *dto.EquipmentType)
	}

	if dto.EquipmentSubType != nil {
		query = query.Where("equipment.equipment_smalltype = ?", *dto.EquipmentSubType)
	}

	if dto.Keyword != "" {
		keyword := "%" + dto.Keyword + "%"
		query = query.Where("equipment.name LIKE ? ", keyword)
	}

	if dto.DebugState != "" {
		query = query.Where("equipment.debug_state = ?", dto.DebugState)
	}

	if dto.SnId != "" {
		query = query.Where("equipment.sn_id = ?", dto.SnId)
	}

	// 执行查询
	err := query.Find(&iotEquipmentVOs).Error
	if err != nil {
		return nil, err
	}
	var keys []string
	for _, iotEquipmentVO := range iotEquipmentVOs {
		keys = append(keys, iot_device+iotEquipmentVO.Mrid)
	}
	valueMap, _ := utils.PipGetData2Map(c, i.redisCli.Client, keys)
	// 处理设备在线状态和调试状态
	for _, iotEquipmentInfo := range iotEquipmentVOs {
		// 默认设置为离线
		iotEquipmentInfo.ActiveDescription = "离线"

		// 检查Redis中的设备状态
		deviceKey := iot_device + iotEquipmentInfo.Mrid
		if status, exists := valueMap[deviceKey]; exists {
			if status == "1" {
				active := true
				iotEquipmentInfo.Active = &active
				iotEquipmentInfo.ActiveDescription = "在线"
			}
		}

		// 处理调试状态
		switch iotEquipmentInfo.DebugState {
		case "DEBUGGING":
			iotEquipmentInfo.DebugState = "调试中"
		case "DEBUGGED":
			iotEquipmentInfo.DebugState = "投运"
		}
	}
	return iotEquipmentVOs, nil
}

func (i iotLedgerService) GetEdgeEquipmentConfig(c *gin.Context, mrid string) (iot_api.IotEquipmentConfigVO, error) {
	var iotEquipmentConfigVO iot_api.IotEquipmentConfigVO
	legderCase := ""
	equipmentEntity := tbaseequipment.TBaseEquipment{}
	i.srv.Store().GetGORMDB().WithContext(c).Model(&equipmentEntity).Where("mrid = ?", mrid).First(&equipmentEntity)
	if equipmentEntity.Mrid == "" {
		return iotEquipmentConfigVO, errors.WithCode(code.ErrBusinessCode, "设备不存在")
	}
	if equipmentEntity.LedgerCase != nil {
		legderCase = *equipmentEntity.LedgerCase
	} else {
		return iotEquipmentConfigVO, errors.WithCode(code.ErrBusinessCode, "设备台账模板不存在")
	}
	// 解析XML
	var xmlTypeDto common.XmlTypeDto
	if err := i.xmlUtil.ParseXMLToModel(legderCase, &xmlTypeDto); err != nil {
		return iotEquipmentConfigVO, errors.Wrap(err, "解析设备台账XML失败")
	}
	// 默认显示明文二维码信息(防止去台账取有取不到的情况)
	var applyEncryptQrcode = false
	// 默认不开启加密通道(防止去台账取有取不到的情况)
	var enableEncryptChannel = false
	var object string
	var keyRules string
	var getUrl string
	var gatewayId string
	var hostIp string
	var hostPort int
	var clientId string
	var username string
	var password string
	var iotHostIp string
	var iotHostPort int
	var localPort int
	var iotUsername string
	var iotPassword string
	var fileTransferType string
	// 如果台账模型不为空，则遍历其中的项目并设置相应值
	if xmlTypeDto.ObjectModelLedger != nil {
		for _, item := range xmlTypeDto.ObjectModelLedger {
			name := item.Name
			value := item.Mrid

			switch name {
			case "iotHostPort":
				if intValue, err := strconv.Atoi(value); err == nil {
					iotHostPort = intValue
				}
			case "hostPort":
				if intValue, err := strconv.Atoi(value); err == nil {
					hostPort = intValue
				}
			case "fileTransferType":
				fileTransferType = value
			case "localPort":
				if intValue, err := strconv.Atoi(value); err == nil {
					localPort = intValue
				}
			case "applyEncryptQrcode":
				if value == "1" {
					applyEncryptQrcode = true
				}
			case "enableEncryptChannel":
				if value == "1" {
					enableEncryptChannel = true
				}
			case "keyRule":
				keyRules = value
			case "object":
				object = value
			case "getUrl":
				getUrl = value
			case "gatewayId":
				gatewayId = value
			case "hostIp":
				hostIp = value
			case "clientId":
				clientId = value
			case "username":
				username = value
			case "password":
				password = value
			case "iotHostIp":
				iotHostIp = value
			case "iotUsername":
				iotUsername = value
			case "iotPassword":
				iotPassword = value
			default:
				break
			}
		}
	}
	// 如果启用了二维码加密，则生成密文
	// 准备明文数据
	originHostPortStr := strconv.Itoa(hostPort)
	if enableEncryptChannel {
		hostPort = localPort
		iotHostPort = localPort
	}
	iotMqttManagementChannelState := 0
	iotEquipmentConfigVO.IotMqttManagementChannelState = &iotMqttManagementChannelState
	iotEquipmentConfigVO.Object = object
	iotEquipmentConfigVO.KeyRules = keyRules
	iotEquipmentConfigVO.GetUrl = getUrl
	iotEquipmentConfigVO.GatewayId = gatewayId
	iotEquipmentConfigVO.HostIp = hostIp
	iotEquipmentConfigVO.HostPort = &hostPort
	iotEquipmentConfigVO.ClientId = clientId
	iotEquipmentConfigVO.Username = username
	iotEquipmentConfigVO.Password = password
	iotEquipmentConfigVO.IotHostIp = iotHostIp
	iotEquipmentConfigVO.IotHostPort = &iotHostPort
	iotEquipmentConfigVO.IotUsername = iotUsername
	iotEquipmentConfigVO.IotPassword = iotPassword
	iotEquipmentConfigVO.ApplyEncryptQrcode = &applyEncryptQrcode
	iotEquipmentConfigVO.LocalPort = &localPort
	if applyEncryptQrcode {
		// 拼接明文，用"|"分隔
		plaintext := strings.Join([]string{hostIp, originHostPortStr, strconv.Itoa(localPort), clientId, username, password, fileTransferType, gatewayId, object, keyRules, getUrl}, "|")
		ciphertext := encryptQrcodePlaintextBySm4(plaintext)

		// 设置加密相关字段
		iotEquipmentConfigVO.Plaintext = "unused"
		iotEquipmentConfigVO.Ciphertext = ciphertext
	} else {
		// 判断一下这个设备是什么SCU,FTU还是DTU
		iotMqttManagementChannelStateStr := ""
		var equipmentSmallType tbaseequipmentsmalltype.TBaseEquipmentSmalltype
		i.srv.Store().GetGORMDB().WithContext(c).Model(&equipmentSmallType).Where("id = ?", equipmentEntity.EquipmentSmalltype).First(&equipmentSmallType)
		if equipmentSmallType.AliasName == "SCU" || equipmentSmallType.AliasName == "SCU-2A" {
			iotMqttManagementChannelStateStr = "MQTT文件传输通道状态:"
		} else {
			iotMqttManagementChannelStateStr = "MQTT管理通道状态:"
		}
		plaintext := strings.Join([]string{"主站IP:" + iotHostIp, "主站端口:" + originHostPortStr, "USERNAME:" + iotUsername, "PASSWORD:" + iotPassword, iotMqttManagementChannelStateStr + strconv.Itoa(iotMqttManagementChannelState), "OBJECT:" + object, "KEYRULES:" + keyRules, "GetURL:" + getUrl, "GATEWAYID:" + gatewayId, "CLIENTID:" + clientId}, "|")
		iotEquipmentConfigVO.Plaintext = plaintext
		iotEquipmentConfigVO.Ciphertext = "unused"
	}
	return iotEquipmentConfigVO, nil
}
func encryptQrcodePlaintextBySm4(plaintext string) string {
	key := "XDbbB4YkSq8G472Q"
	keyBytes := []byte(key)
	decodeString := []byte(plaintext)
	userNamePlainText, err := sm4.Sm4Ecb(keyBytes, decodeString, true)
	if err != nil {
		println(err)
	}
	base64Str := base64.StdEncoding.EncodeToString(userNamePlainText)
	return base64Str
}

// 解密函数
func decrypt(cipherText, secret string) (string, error) {
	key := []byte(secret)
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	cipherBytes, err := hex.DecodeString(cipherText)
	if err != nil {
		return "", err
	}
	if len(cipherBytes) < aes.BlockSize {
		return "", errors.New("cipher text is too short")
	}
	iv := cipherBytes[:aes.BlockSize]
	cipherBytes = cipherBytes[aes.BlockSize:]
	cfb := cipher.NewCFBDecrypter(block, iv)
	cfb.XORKeyStream(cipherBytes, cipherBytes)
	return string(cipherBytes), nil
}
func (i iotLedgerService) PutEquipmentIntoOperation(c *gin.Context, mrid string) (bool, error) {
	updateTime := time.Now().UnixMilli()
	i.srv.Store().GetGORMDB().WithContext(c).Table("t_base_equipment").Where("mrid = ?", mrid).Update("debug_state", DEBUGGED).Update("operation_time", updateTime).Update("updated_at", updateTime)
	return true, nil
}

func (i iotLedgerService) UpdateEquipmentInfo(c *gin.Context, dto equipment.UpdateEquipmentDTO) (bool, error) {
	equipmentNew := dto.Equipment
	var equipmentOld tbaseequipment.TBaseEquipment
	i.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).Where("mrid = ?", equipmentNew.Mrid).First(&equipmentOld)
	if equipmentOld.Mrid == "" {
		return false, errors.WithCode(code.ErrBusinessCode, "设备不存在")
	}
	addPointFlag := dto.AddPointFlag
	if equipmentNew.RtuMrid != nil && equipmentNew.RtuMrid != equipmentOld.RtuMrid {
		addPointFlag = true
	}
	objectCase := ""
	var smalltypeDto equipment.BaseEquipmentSmalltypeDTO
	if equipmentNew.EquipmentType != nil && equipmentNew.EquipmentSmalltype != nil {
		var baseEquipmentSmalltype *tbaseequipmentsmalltype.TBaseEquipmentSmalltype
		i.srv.Store().GetGORMDB().WithContext(c).Model(&baseEquipmentSmalltype).
			Where("mrid = ?", equipmentNew.EquipmentSmalltype).First(&baseEquipmentSmalltype)
		if baseEquipmentSmalltype == nil {
			return false, errors.WithCode(code.ErrBusinessCode, "设备小类不存在")
		}
		if baseEquipmentSmalltype.ObjectModel != "" {
			objectCase = baseEquipmentSmalltype.ObjectModel
		}
	} else {
		objectCase = *equipmentOld.ObjectCase
	}
	if objectCase != "" {
		equipmentNew.ObjectCase = &objectCase
		_ = i.xmlUtil.ParseXMLToModel(objectCase, &smalltypeDto.XmlTypeDto)
	}
	// 指定更新台账模板
	if len(dto.ObjectModelLedger) > 0 {
		if equipmentOld.LedgerCase != nil && *equipmentOld.LedgerCase != "" {
			// 更新需要更新的属性
			objectModelLedger := dto.ObjectModelLedger
			// 创建新的ledgerMap
			ledgerMap := make(map[string]*common.ModelXML)
			for _, model := range objectModelLedger {
				ledgerMap[model.Name] = model
			}

			// 创建一个临时结构体用于解析旧的台账
			var smalltypeOld common.XmlTypeDto
			err := i.xmlUtil.ParseXMLToModel(*equipmentOld.LedgerCase, &smalltypeOld)
			if err != nil {
				return false, errors.WithCode(code.ErrBusinessCode, "解析旧台账失败")
			}

			// 获取旧的台账属性列表
			objectModelLedgerOld := smalltypeOld.ObjectModelLedger
			ledgerMapOld := make(map[string]*common.ModelXML)
			for _, model := range objectModelLedgerOld {
				ledgerMapOld[model.Name] = model
			}

			// 更新台账属性
			for key := range ledgerMap {
				if oldModel, exists := ledgerMapOld[key]; exists {
					// 保持ModelIndex不变，只更新其他属性
					ledgerMap[key].ModelIndex = oldModel.ModelIndex
					ledgerMapOld[key] = ledgerMap[key]
				} else {
					// 如果是新增的属性，设置ModelIndex
					// 这里可以给新增的属性分配一个合适的ModelIndex
					maxIndex := 0
					for _, model := range ledgerMapOld {
						if model.ModelIndex > maxIndex {
							maxIndex = model.ModelIndex
						}
					}
					ledgerMap[key].ModelIndex = int(int32(maxIndex + 1))
					ledgerMapOld[key] = ledgerMap[key]
				}
			}

			// 更新后按照ModelIndex排序，防止乱序
			var objectModelLedgerNew []*common.ModelXML
			for _, model := range ledgerMapOld {
				objectModelLedgerNew = append(objectModelLedgerNew, model)
			}

			// 按ModelIndex排序
			sort.Slice(objectModelLedgerNew, func(i, j int) bool {
				return objectModelLedgerNew[i].ModelIndex < objectModelLedgerNew[j].ModelIndex
			})

			// 更新smalltypeOld中的台账模型
			smalltypeOld.ObjectModelLedger = objectModelLedgerNew

			// 生成新的台账Case
			newLedgerCase, err := i.xmlUtil.TypeLedgerModel(&smalltypeOld)
			if err != nil {
				return false, errors.WithCode(code.ErrBusinessCode, "生成新台账失败")
			}
			equipmentNew.LedgerCase = &newLedgerCase
		} else {
			log.Info("设备未查询到台账模板=>" + equipmentOld.Mrid + ", 设备名称: " + equipmentOld.Name)
		}
	} else {
		log.Info("无需更新新台账模板=>" + equipmentOld.Mrid + ", 设备名称: " + equipmentOld.Name)
	}
	if equipmentNew.Name == "" {
		equipmentNew.Name = equipmentOld.Name
	}
	if equipmentNew.StationMrid == "" {
		equipmentNew.StationMrid = equipmentOld.StationMrid
	}
	result, _ := i.srv.Store().EquipmentRepository().UpdateEquipment(c, &equipmentNew)
	i.srv.BaseScadaService().SetStringSaveOrUpdateTmpRedis(c, equipmentNew.Mrid, scada_api.EDIT.GetOperation(), scada_api.UPDATE_EQUIPMENT.GetKey(), scada_api.TABLE_EQUIPMENT.GetTableName())
	if addPointFlag {
		go func() {
			addEquipmentAndCase := equipment.AddEquipmentAndCase{
				AddPointFlag:              &addPointFlag,
				BaseEquipmentSmalltypeDto: smalltypeDto,
				Equipment:                 equipmentNew,
			}
			autoAddPoint, _ := i.srv.EquipmentService().AutoAddAcqScadaSync(c, addEquipmentAndCase)
			if !autoAddPoint {
				log.Info("自动添加设备点表失败=>" + equipmentNew.Mrid)
			}
		}()
	}
	return result, nil
}

func (i iotLedgerService) EdgeEquipmentsByMrid(c *gin.Context, mrid string) (iot_api.IotEquipmentVO, error) {
	var iotEquipmentVO iot_api.IotEquipmentVO
	err := i.srv.Store().GetGORMDB().WithContext(c).Table("t_base_equipment as equipment").
		Select(`
			equipment.mrid,equipment.name,equipment.region_mrid,equipment.subregion_mrid,equipment.feeder_mrid,equipment.alias_name,equipment.description,equipment.path_name,equipment.path_alias_name,equipment.equipment_type,equipment.aggregate,
			equipment.normally_service_flag,equipment."model",equipment.manufacturer,equipment.madein,equipment.production_num,equipment.production_date,equipment.phyasset_id,
			equipment.position_x,equipment.position_y,equipment.station_mrid,equipment.voltage_level_mrid,equipment.bay_mrid,equipment.cabinet_mrid,
			equipment.profession_type,equipment.fw_check_flag,equipment.prefix,equipment.parent_mrid,equipment.system_type,equipment.fw_mrid,
			equipment.area_mrid,equipment.equipment_smalltype,equipment.power_area_mrid,equipment.power_grid_mrid,equipment.power_grid_unit_mrid,
			equipment.radio_area_mrid,equipment.electricity_user_mrid,equipment.voltage_base_mrid,equipment.rtu_mrid,equipment.operation_status,equipment.convergence_model,
			equipment.operation_time,equipment.down_time,equipment.object_case_flag,equipment.ledger_case_flag,equipment.master,equipment.ip,equipment.mainboard_manufacturer,equipment.manage_unit,
			equipment.chip_serial_num,equipment.sn_id,equipment.active,equipment.esn,equipment.created_at,equipment.updated_at,equipment.debug_state,equipment.parent_node,equipment.superior_unit_equip_id,equipment.main_transformer_id,equipment.asset_id,
			equipment_parent.name as parent_name,
			et.name as equipment_type_description,
			station.name AS station_name,
			feeder.name AS feeder_name,
			baseRadioArea.name AS radio_area_name,
			est.alias_name as equipment_small_type_alias_name,
			est.name as equipment_small_type_description`).
		Joins("LEFT JOIN t_base_equipment AS equipment_parent ON equipment.parent_mrid = equipment_parent.mrid").
		Joins("LEFT JOIN t_base_equipment_type et ON equipment.equipment_type = et.id").
		Joins("LEFT JOIN t_base_equipment_smalltype est ON equipment.equipment_smalltype = est.id").
		Joins("LEFT JOIN t_base_station AS station ON equipment.station_mrid = station.mrid").
		Joins("LEFT JOIN t_base_feeder AS feeder ON equipment.feeder_mrid = feeder.mrid").
		Joins("LEFT JOIN t_base_radio_area AS baseRadioArea ON equipment.radio_area_mrid = baseRadioArea.mrid").
		Where("equipment.mrid = ?", mrid).
		First(&iotEquipmentVO).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return iotEquipmentVO, errors.WithCode(code.ErrBusinessCode, "未找到对应的边缘设备")
		}
	}
	// 从Redis获取设备在线状态
	deviceActiveKey := "iot_api:device:active:" + iotEquipmentVO.Mrid
	deviceActiveStatus, err := i.redisCli.Client.Get(c, deviceActiveKey).Result()
	if err == nil {
		if deviceActiveStatus == "1" {
			iotEquipmentVO.Active = func() *bool { b := true; return &b }()
			iotEquipmentVO.ActiveDescription = "在线"
		} else {
			iotEquipmentVO.Active = func() *bool { b := false; return &b }()
			iotEquipmentVO.ActiveDescription = "离线"
		}
	} else {
		// Redis中没有该设备的状态，默认为离线
		iotEquipmentVO.Active = func() *bool { b := false; return &b }()
		iotEquipmentVO.ActiveDescription = "离线"
	}
	return iotEquipmentVO, nil
}

func (i iotLedgerService) ListEdgeEquipmentsByFilter(c *gin.Context, dto iot_api.ListEdgeEquipmentFilterDTO) (*iot_api.IotEquipmentInfoVO, error) {
	equipmentTypes, _ := i.srv.EquipmentTypeService().GetEquipmentTypeIds(c, 2)
	var equipmentTypeIds []int32
	for _, equipmentType := range equipmentTypes {
		equipmentTypeIds = append(equipmentTypeIds, equipmentType.ID)
	}
	iotEquipmentInfoVO := iot_api.IotEquipmentInfoVO{}
	var iotEquipmentInfos []iot_api.IotEquipmentInfo
	// 构建查询
	query := i.srv.Store().GetGORMDB().WithContext(c).Table("t_base_equipment as equipment").
		Select(`
			equipment.mrid,equipment.name,equipment.region_mrid,equipment.subregion_mrid,equipment.feeder_mrid,equipment.alias_name,equipment.description,equipment.path_name,equipment.path_alias_name,equipment.equipment_type,equipment.aggregate,
			equipment.normally_service_flag,equipment."model",equipment.manufacturer,equipment.madein,equipment.production_num,equipment.production_date,equipment.phyasset_id,
			equipment.position_x,equipment.position_y,equipment.station_mrid,equipment.voltage_level_mrid,equipment.bay_mrid,equipment.cabinet_mrid,
			equipment.profession_type,equipment.prefix,equipment.parent_mrid,equipment.system_type,equipment.fw_mrid,
			equipment.area_mrid,equipment.equipment_smalltype,equipment.power_area_mrid,equipment.power_grid_mrid,equipment.power_grid_unit_mrid,
			equipment.radio_area_mrid,equipment.electricity_user_mrid,equipment.voltage_base_mrid,equipment.rtu_mrid,equipment.operation_status,equipment.convergence_model,
			equipment.operation_time,equipment.down_time,equipment.object_case_flag,equipment.ledger_case_flag,equipment.master,equipment.ip,equipment.mainboard_manufacturer,equipment.manage_unit,
			equipment.chip_serial_num,equipment.sn_id,equipment.active,equipment.esn,equipment.created_at,equipment.updated_at,equipment.debug_state,equipment.parent_node,equipment.superior_unit_equip_id,equipment.main_transformer_id,equipment.asset_id,
			equipment_parent.name as parent_name,
			est.alias_name as equipment_small_type_alias_name,
			et.name as equipment_type_description,
			est.name as equipment_small_type_description`).
		Joins("LEFT JOIN t_base_equipment AS equipment_parent ON equipment.parent_mrid = equipment_parent.mrid").
		Joins("LEFT JOIN t_base_equipment_type et ON equipment.equipment_type = et.id").
		Joins("LEFT JOIN t_base_equipment_smalltype est ON equipment.equipment_smalltype = est.id").
		Order("equipment.mrid DESC")
	// 根据DTO条件添加WHERE子句
	if len(equipmentTypeIds) > 0 {
		query = query.Where("equipment.equipment_type IN ?", equipmentTypeIds)
	}

	if dto.StationMrid != "" {
		query = query.Where("equipment.station_mrid = ?", dto.StationMrid)
	}

	if dto.SubregionMrid != "" {
		query = query.Where("equipment.subregion_mrid = ?", dto.SubregionMrid)
	}

	if dto.RadioAreaMrid != "" {
		query = query.Where("equipment.radio_area_mrid = ?", dto.RadioAreaMrid)
	}

	if dto.FeederMrid != "" {
		query = query.Where("equipment.feeder_mrid = ?", dto.FeederMrid)
	}

	if dto.EquipmentType != nil {
		query = query.Where("equipment.equipment_type = ?", *dto.EquipmentType)
	}

	if dto.EquipmentSubType != nil {
		query = query.Where("equipment.equipment_smalltype = ?", *dto.EquipmentSubType)
	}

	if dto.Keyword != "" {
		keyword := "%" + dto.Keyword + "%"
		query = query.Where("equipment.name LIKE ? ", keyword)
	}

	if dto.DebugState != "" {
		if dto.DebugState == DEBUGGING {
			query = query.Where("equipment.debug_state = ? or equipment.debug_state = '' or equipment.debug_state is null", dto.DebugState)
		} else {
			query = query.Where("equipment.debug_state = ?", dto.DebugState)
		}
	}

	if dto.SnId != "" {
		query = query.Where("equipment.sn_id = ?", dto.SnId)
	}

	// 执行查询
	err := query.Find(&iotEquipmentInfos).Error
	if err != nil {
		return &iot_api.IotEquipmentInfoVO{}, err
	}
	if len(iotEquipmentInfos) == 0 {
		return &iot_api.IotEquipmentInfoVO{}, errors.WithCode(code.ErrBusinessCode, "No data found")
	}
	var keys []string
	var timeKeys []string
	for _, iotEquipmentInfo := range iotEquipmentInfos {
		keys = append(keys, iot_device+iotEquipmentInfo.Mrid)
		timeKeys = append(timeKeys, iot_device_time+iotEquipmentInfo.Mrid)
	}
	valueMap, _ := utils.PipGetData2Map(c, i.redisCli.Client, keys)
	timeValueMap, _ := utils.HPipGetData2Map(c, i.redisCli.Client, timeKeys)
	// 根据在线状态对设备进行分类
	var activeIotEquipmentInfos []iot_api.IotEquipmentInfo
	var inactiveIotEquipmentInfos []iot_api.IotEquipmentInfo

	for i := range iotEquipmentInfos {
		// 检查设备在线状态
		deviceKey := iot_device + iotEquipmentInfos[i].Mrid
		if val, exists := valueMap[deviceKey]; exists {
			if val == "1" {
				// 在线
				iotEquipmentInfos[i].Active = func() *bool { b := true; return &b }()
				iotEquipmentInfos[i].ActiveDescription = "在线"
				activeIotEquipmentInfos = append(activeIotEquipmentInfos, iotEquipmentInfos[i])
			} else {
				// 离线
				iotEquipmentInfos[i].ActiveDescription = "离线"
				inactiveIotEquipmentInfos = append(inactiveIotEquipmentInfos, iotEquipmentInfos[i])
			}
		} else {
			// 离线
			iotEquipmentInfos[i].ActiveDescription = "离线"
			inactiveIotEquipmentInfos = append(inactiveIotEquipmentInfos, iotEquipmentInfos[i])
		}

		// 设置最后活跃时间
		timeKey := iot_device_time + iotEquipmentInfos[i].Mrid
		if timeMap, exists := timeValueMap[timeKey]; exists {
			if lastActiveTime, hasTime := timeMap["lastActivityTime"]; hasTime {
				iotEquipmentInfos[i].LastActiveTime = lastActiveTime
			}
		}
	}

	// 组装分页数据
	totalCount := len(iotEquipmentInfos)
	iotEquipmentInfoVO.TotalCount = int64(totalCount)

	// 根据激活状态筛选设备
	if dto.Active != nil {
		if *dto.Active == 1 {
			iotEquipmentInfos = activeIotEquipmentInfos
		} else if *dto.Active == 0 {
			iotEquipmentInfos = inactiveIotEquipmentInfos
		}
	}

	// 计算分页起始索引
	pageNumber := int64(1)
	pageSize := int64(10)
	if dto.PageNumber != nil && *dto.PageNumber > 0 {
		pageNumber = *dto.PageNumber
	}
	if dto.PageSize != nil && *dto.PageSize > 0 {
		pageSize = *dto.PageSize
	}

	startIndex := (pageNumber - 1) * pageSize
	endIndex := startIndex + pageSize

	if startIndex > int64(len(iotEquipmentInfos)) {
		startIndex = int64(len(iotEquipmentInfos))
	}
	if endIndex > int64(len(iotEquipmentInfos)) {
		endIndex = int64(len(iotEquipmentInfos))
	}

	if startIndex < endIndex {
		iotEquipmentInfos = iotEquipmentInfos[startIndex:endIndex]
	} else {
		iotEquipmentInfos = []iot_api.IotEquipmentInfo{}
	}
	iotEquipmentInfoVO.IotEquipmentInfo = iotEquipmentInfos
	return &iotEquipmentInfoVO, nil
}
