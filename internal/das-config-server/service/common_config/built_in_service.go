package common_config

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/equipment"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasebay"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseprofessiontype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tcalculation"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadadd"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadaset"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadasettype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayc"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayk"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayx"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tstatisticscfg"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"github.com/gin-gonic/gin"
	"strconv"
)

type builtInService struct {
	srv      srv_interface.Service
	redisCli *redis.Redis
	xmlUtil  common.XmlModelUtil
}

func NewBuiltInService(srv srv_interface.Service) srv_interface.BuiltInService {
	redisCli, _ := datasource.GetRedisManager().GetClient("DB0")
	return &builtInService{
		srv:      srv,
		redisCli: redisCli,
		xmlUtil:  common.XmlModelUtil{},
	}
}

const (
	T_DT_YX         = "t_dt_yx:"
	T_DT_YC         = "t_dt_yc:"
	T_DT_YK         = "t_dt_yk:"
	T_DT_SET        = "t_dt_set:"
	T_DT_STATISTICS = "t_dt_statistics:"
	T_DT_CALC       = "t_dt_calc:"
)

func (b builtInService) ScadaPage(c *gin.Context, dto api.ScadaPageDTO) (interface{}, int, error) {
	query := b.srv.Store().GetGORMDB().WithContext(c)
	/*
			根据点类型代码查询对应的表
		    YX(1, "遥信"),
		    YC(2, "遥测"),
		    YK(3, "遥控"),
		    DD(4, "电度"),
		    SET(5, "设置点"),
		    LOGICAL(6, "逻辑计算点"),
		    STATISTIC(7, "统计点");
	*/
	if dto.PointTypeCode == 1 {
		query = query.Model(&tscadayx.TScadaYx{})
	} else if dto.PointTypeCode == 2 {
		query = query.Model(&tscadayc.TScadaYc{})
	} else if dto.PointTypeCode == 3 {
		query = query.Model(&tscadayk.TScadaYk{})
	} else if dto.PointTypeCode == 4 {
		query = query.Model(&tscadadd.TScadaDd{})
	} else if dto.PointTypeCode == 5 {
		query = query.Model(&tscadaset.TScadaSet{})
	} else if dto.PointTypeCode == 6 {
		query = query.Model(&tcalculation.TCalculation{})
	} else if dto.PointTypeCode == 7 {
		query = query.Model(&tstatisticscfg.TStatisticsCfg{})
	}
	if dto.StationMrid != "" {
		query = query.Where("station_mrid = ?", dto.StationMrid)
	}
	if dto.EquipmentMrid != "" {
		query = query.Where("equipment_mrid = ?", dto.EquipmentMrid)
	}
	if dto.Name != "" {
		query = query.Where("name like ?", "%"+dto.Name+"%")
	}
	var total int64
	var vo []*api.ScadaPageVO
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}
	//查询数据
	pageConf := gormutil.GetLimitAndOffset(dto.Page, dto.Rows)
	if err := query.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("mrid desc").
		Find(&vo).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}
	return vo, int(total), nil
}

func (b builtInService) SetTypeList(c *gin.Context) ([]*tscadasettype.TScadaSetType, error) {
	var list []*tscadasettype.TScadaSetType
	query := b.srv.Store().GetGORMDB().WithContext(c).Model(&tscadasettype.TScadaSetType{})
	query.Find(&list)
	return list, query.Error
}

func (b builtInService) BayList(c *gin.Context, stationMrid string, voltageLevelMrid string, name string) ([]*tbasebay.TBaseBay, error) {
	var list []*tbasebay.TBaseBay
	query := b.srv.Store().GetGORMDB().WithContext(c).Model(&tbasebay.TBaseBay{})
	if stationMrid != "" {
		query = query.Where("station_mrid = ?", stationMrid)
	}
	if voltageLevelMrid != "" {
		query = query.Where("voltage_level_mrid = ?", voltageLevelMrid)
	}
	if name != "" {
		query = query.Where("name like ?", "%"+name+"%")
	}
	query.Find(&list)
	return list, query.Error
}

func (b builtInService) List(c *gin.Context, name string) ([]*tbaseprofessiontype.TBaseProfessionType, error) {
	var list []*tbaseprofessiontype.TBaseProfessionType
	query := b.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseprofessiontype.TBaseProfessionType{})
	if name != "" {
		query = query.Where("name like ?", "%"+name+"%")
	}
	query.Find(&list)
	return list, query.Error
}

func (b builtInService) ListPointInfoByDevices(c *gin.Context, data api.ObjectDataDTO) ([]*api.DeviceObject, error) {
	devicesObjectDTOs := data.Data
	if devicesObjectDTOs == nil || len(devicesObjectDTOs) == 0 {
		return nil, nil
	}
	var result []*api.DeviceObject
	for _, devicesObjectDTO := range devicesObjectDTOs {
		mrid := devicesObjectDTO.Mrid
		var keys []string
		if mrid != "" {
			if len(devicesObjectDTO.Digitals) > 0 {
				for _, digital := range devicesObjectDTO.Digitals {
					keys = append(keys, "t_dt_yx:"+mrid+":"+digital)
				}
			}
			if len(devicesObjectDTO.Analogs) > 0 {
				for _, analog := range devicesObjectDTO.Analogs {
					keys = append(keys, "t_dt_yc:"+mrid+":"+analog)
				}
			}
			if len(devicesObjectDTO.Controls) > 0 {
				for _, control := range devicesObjectDTO.Controls {
					keys = append(keys, "t_dt_yk:"+mrid+":"+control)
				}
			}
			if len(devicesObjectDTO.SetPoints) > 0 {
				for _, setPoint := range devicesObjectDTO.SetPoints {
					keys = append(keys, "t_dt_set:"+mrid+":"+setPoint)
				}
			}
			if len(devicesObjectDTO.Statics) > 0 {
				for _, staticPoint := range devicesObjectDTO.Statics {
					keys = append(keys, "t_dt_statistics:"+mrid+":"+staticPoint)
				}
			}
			if len(devicesObjectDTO.Calculations) > 0 {
				for _, calculation := range devicesObjectDTO.Calculations {
					keys = append(keys, "t_dt_calc:"+mrid+":"+calculation)
				}
			}
		}
		valueMap, _ := utils.HPipGetData2Map(c, b.redisCli.Client, keys)
		var res api.DeviceObject
		digitalPoints := make([]api.DeviceObjectPoint, 0)
		analogPoints := make([]api.DeviceObjectPoint, 0)
		controlPoints := make([]api.DeviceObjectPoint, 0)
		setPointPoints := make([]api.DeviceObjectPoint, 0)
		staticPoints := make([]api.DeviceObjectPoint, 0)
		calculationPoints := make([]api.DeviceObjectPoint, 0)
		ledgers := make([]api.Ledger, 0)
		// 处理遥信点
		if len(devicesObjectDTO.Digitals) > 0 {
			for _, digital := range devicesObjectDTO.Digitals {
				digitalPoint := api.DeviceObjectPoint{
					Mrid:     mrid + ":" + digital,
					AttrName: digital,
				}
				digitalKey := T_DT_YX + mrid + ":" + digital
				if isValidData(valueMap, digitalKey) {
					if value, err := strconv.Atoi(valueMap[digitalKey]["value"]); err == nil {
						digitalPoint.Value = float64(value)
					}
					if quality, err := strconv.Atoi(valueMap[digitalKey]["quality"]); err == nil {
						digitalPoint.Quality = int64(quality)
					}
				}
				digitalPoints = append(digitalPoints, digitalPoint)
			}
		}
		if len(devicesObjectDTO.Analogs) > 0 {
			for _, analog := range devicesObjectDTO.Analogs {
				analogPoint := api.DeviceObjectPoint{
					Mrid:     mrid + ":" + analog,
					AttrName: analog,
				}
				analogKey := T_DT_YC + mrid + ":" + analog
				if isValidData(valueMap, analogKey) {
					if value, err := strconv.ParseFloat(valueMap[analogKey]["value"], 64); err == nil {
						analogPoint.Value = value
					}
					if quality, err := strconv.Atoi(valueMap[analogKey]["quality"]); err == nil {
						analogPoint.Quality = int64(quality)
					}
				}
				analogPoints = append(analogPoints, analogPoint)
			}
		}
		if len(devicesObjectDTO.Controls) > 0 {
			for _, control := range devicesObjectDTO.Controls {
				controlPoint := api.DeviceObjectPoint{
					Mrid:     mrid + ":" + control,
					AttrName: control,
				}
				controlKey := T_DT_YK + mrid + ":" + control
				if isValidData(valueMap, controlKey) {
					if value, err := strconv.ParseFloat(valueMap[controlKey]["value"], 64); err == nil {
						controlPoint.Value = value
					}
					if quality, err := strconv.Atoi(valueMap[controlKey]["quality"]); err == nil {
						controlPoint.Quality = int64(quality)
					}
				}
				controlPoints = append(controlPoints, controlPoint)
			}
		}
		if len(devicesObjectDTO.SetPoints) > 0 {
			for _, setPoint := range devicesObjectDTO.SetPoints {
				setPointPoint := api.DeviceObjectPoint{
					Mrid:     mrid + ":" + setPoint,
					AttrName: setPoint,
				}
				setPointKey := T_DT_SET + mrid + ":" + setPoint
				if isValidData(valueMap, setPointKey) {
					if value, err := strconv.ParseFloat(valueMap[setPointKey]["value"], 64); err == nil {
						setPointPoint.Value = value
					}
					if quality, err := strconv.Atoi(valueMap[setPointKey]["quality"]); err == nil {
						setPointPoint.Quality = int64(quality)
					}
				}
				setPointPoints = append(setPointPoints, setPointPoint)
			}
		}
		if len(devicesObjectDTO.Statics) > 0 {
			for _, staticPoint := range devicesObjectDTO.Statics {
				staticPointPoint := api.DeviceObjectPoint{
					Mrid:     mrid + ":" + staticPoint,
					AttrName: staticPoint,
				}
				staticPointKey := T_DT_STATISTICS + mrid + ":" + staticPoint
				if isValidData(valueMap, staticPointKey) {
					if value, err := strconv.ParseFloat(valueMap[staticPointKey]["value"], 64); err == nil {
						staticPointPoint.Value = value
					}
					if quality, err := strconv.Atoi(valueMap[staticPointKey]["quality"]); err == nil {
						staticPointPoint.Quality = int64(quality)
					}
				}
				staticPoints = append(staticPoints, staticPointPoint)
			}
		}
		if len(devicesObjectDTO.Calculations) > 0 {
			for _, calculation := range devicesObjectDTO.Calculations {
				calculationPoint := api.DeviceObjectPoint{
					Mrid:     mrid + ":" + calculation,
					AttrName: calculation,
				}
				calculationKey := T_DT_CALC + mrid + ":" + calculation
				if isValidData(valueMap, calculationKey) {
					if value, err := strconv.ParseFloat(valueMap[calculationKey]["value"], 64); err == nil {
						calculationPoint.Value = value
					}
					if quality, err := strconv.Atoi(valueMap[calculationKey]["quality"]); err == nil {
						calculationPoint.Quality = int64(quality)
					}
				}
				calculationPoints = append(calculationPoints, calculationPoint)
			}
		}
		if len(devicesObjectDTO.Ledger) > 0 {
			equipmentEntity, _ := b.srv.Store().EquipmentRepository().GetById(c, mrid)
			if equipmentEntity != nil {
				for _, ledger := range devicesObjectDTO.Ledger {
					ledgerInfo := b.getLedgerInfo(*equipmentEntity.LedgerCase, ledger)
					ledgers = append(ledgers, ledgerInfo)
				}
			}
		}
		res = api.DeviceObject{
			Mrid:         mrid,
			Digitals:     digitalPoints,
			Analogs:      analogPoints,
			Controls:     controlPoints,
			SetPoints:    setPointPoints,
			Statics:      staticPoints,
			Calculations: calculationPoints,
			Ledger:       ledgers,
		}
		result = append(result, &res)
	}
	return result, nil
}

func (b builtInService) getLedgerInfo(ledgerCase, ledger string) api.Ledger {
	var ledgerInfo api.Ledger
	var baseEquipmentSmalltypeDto equipment.BaseEquipmentSmalltypeDTO
	_ = b.xmlUtil.ParseXMLToModel(ledgerCase, &baseEquipmentSmalltypeDto.XmlTypeDto)
	if baseEquipmentSmalltypeDto.ObjectModelLedger != nil && len(baseEquipmentSmalltypeDto.ObjectModelLedger) > 0 {
		for _, temp := range baseEquipmentSmalltypeDto.ObjectModelLedger {
			if temp.Name == ledger {
				ledgerInfo.Value = temp.Mrid
				ledgerInfo.Name = temp.Name
				ledgerInfo.Desc = temp.Desc
				ledgerInfo.ModelIndex = temp.ModelIndex
			}
		}
	}
	return ledgerInfo
}

// isValidData 检查数据是否有效（质量码为1且值不为空）
func isValidData(valueMap map[string]map[string]string, key string) bool {
	if valueMap == nil {
		return false
	}
	if data, exists := valueMap[key]; exists {
		if quality, exists := data["quality"]; exists && quality == "1" {
			return true
		}
	}
	return false
}
