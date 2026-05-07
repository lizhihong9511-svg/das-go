package constant_cache

import (
	"context"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipmentsmalltype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipmenttype"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"sync"
)

const (
	solarPower           = "SolarPower"       // 光伏能
	windTurbine          = "WindTurbine"      // 风机
	energyStorage        = "EnergyStorage"    // 储能
	chargingGun          = "ChargingGun"      // 充电枪
	smartMeasuringSwitch = "Monitor"          // 智能计量开关
	powerTransformer     = "PowerTransformer" // 变压器
	biogasPower          = "BiogasPower"      // 沼气
	commBoard            = "CommBoard"        // 柔直通信板
	commBoardYQ          = "CommBoard-YQ"     // 柔直通信板-园区
	smartGateway         = "SmartGateway"     // 智能网关
	smartCommunity       = "PMCCB"            // 智慧小区
	breakerHY            = "BreakerHY"        // 塑壳开关1A-2
	breakerMD            = "BreakerMD"        // 塑壳开关1A-1
)

// AliasNameConstant 设备类型别名常量管理类
type aliasNameConstant struct {
	// 设备大类ID（从t_base_equipment_type获取）
	StorageType          int64
	WindType             int64
	SolarType            int64
	ChargingGunType      int64
	PowerTransformerType int64
	BiogasPowerType      int64
	CommBoardType        int64
	CommBoardYQType      int64
	SmartGatewayType     int64

	// 设备小类ID（从t_base_equipment_smalltype获取）
	SmartMeasuringSwitchType int64
	SmartCommunityType       int64
	BreakerHYType            int64
	BreakerMDType            int64

	once sync.Once
}

var (
	aliasNameInstance *aliasNameConstant
	aliasNameOnce     sync.Once
)

// GetAliasNameConstant 获取单例实例
func GetAliasNameConstant() *aliasNameConstant {
	aliasNameOnce.Do(func() {
		aliasNameInstance = &aliasNameConstant{}
		err := aliasNameInstance.init(context.Background())
		if err != nil {
			log.Errorf("aliasNameInstance 初始化错误:%+v", err)
			return
		}
	})
	return aliasNameInstance
}

// Init 初始化设备类型ID映射
func (a *aliasNameConstant) init(ctx context.Context) error {
	var initErr error
	a.once.Do(func() {
		db, err := datasource.GetDataSourceManager().GetInstance("config")
		if err != nil {
			initErr = err
			log.Errorf("获取数据库实例失败: %v", err)
			return
		}
		// 查询设备大类
		var baseEquipmentTypes []*tbaseequipmenttype.TBaseEquipmentType
		if err := db.WithContext(ctx).
			Model(&tbaseequipmenttype.TBaseEquipmentType{}).
			Select("id", "alias_name").
			Find(&baseEquipmentTypes).Error; err != nil {
			initErr = err
			log.Errorf("查询设备大类失败: %v", err)
			return
		}

		// 构建大类别名映射
		alisNameMap := make(map[string]int64)
		for _, item := range baseEquipmentTypes {
			if item.AliasName != "" {
				alisNameMap[item.AliasName] = int64(item.ID)
			}
		}

		// 查询设备小类
		var baseEquipmentSmallTypes []*tbaseequipmentsmalltype.TBaseEquipmentSmalltype
		if err := db.WithContext(ctx).
			Model(&tbaseequipmentsmalltype.TBaseEquipmentSmalltype{}).
			Select("id", "alias_name").
			Find(&baseEquipmentSmallTypes).Error; err != nil {
			initErr = err
			log.Errorf("查询设备小类失败: %v", err)
			return
		}

		// 构建小类别名映射
		smallTypeMap := make(map[string]int64)
		for _, item := range baseEquipmentSmallTypes {
			if item.AliasName != "" {
				smallTypeMap[item.AliasName] = item.ID
			}
		}

		// 赋值设备大类ID
		a.StorageType = alisNameMap[energyStorage]
		a.WindType = alisNameMap[windTurbine]
		a.SolarType = alisNameMap[solarPower]
		a.ChargingGunType = alisNameMap[chargingGun]
		a.PowerTransformerType = alisNameMap[powerTransformer]
		a.BiogasPowerType = alisNameMap[biogasPower]
		a.CommBoardType = alisNameMap[commBoard]
		a.CommBoardYQType = alisNameMap[commBoardYQ]
		a.SmartGatewayType = alisNameMap[smartGateway]

		// 赋值设备小类ID
		a.SmartMeasuringSwitchType = smallTypeMap[smartMeasuringSwitch]
		a.SmartCommunityType = smallTypeMap[smartCommunity]
		a.BreakerHYType = smallTypeMap[breakerHY]
		a.BreakerMDType = smallTypeMap[breakerMD]

		log.Infof("AliasNameConstant 初始化成功")
		log.Infof("  储能类型ID: %d", a.StorageType)
		log.Infof("  光伏类型ID: %d", a.SolarType)
		log.Infof("  风机类型ID: %d", a.WindType)
		log.Infof("  充电枪类型ID: %d", a.ChargingGunType)
		log.Infof("  配变类型ID: %d", a.PowerTransformerType)
		log.Infof("  智能开关类型ID: %d", a.SmartMeasuringSwitchType)
		log.Infof("  塑壳开关HY类型ID: %d", a.BreakerHYType)
		log.Infof("  塑壳开关MD类型ID: %d", a.BreakerMDType)
	})

	return initErr
}
