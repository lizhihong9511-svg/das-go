package constant_cache

import (
	"context"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseelectricityusertype"
	"sync"

	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

const (
	electricityUser    = "ElectricityUser"    // 用电用户
	solarPowerUser     = "SolarPowerUser"     // 光伏用户
	energyStorageUser  = "EnergyStorageUser"  // 储能用户
	energyConsumerUser = "EnergyConsumerUser" // 负荷用户
	chargingGunUser    = "ChargingGunUser"    // 充电枪用户
	biogasUser         = "BiogasUser"         // 沼气用户
	windPowerUser      = "WindPowerUser"      // 风力用户
	commBoardUser      = "CommBoardUser"      // 柔直用户
)

// UserTypeConstant 用户类型别名常量管理类
type userTypeConstant struct {
	// 用户类型ID（从t_base_electricity_user_type获取）
	ElectricityUserTypeID    int64
	SolarPowerUserTypeID     int64
	EnergyStorageUserTypeID  int64
	EnergyConsumerUserTypeID int64
	ChargingGunUserTypeID    int64
	BiogasUserTypeID         int64
	WindPowerUserTypeID      int64
	CommBoardUserTypeID      int64
	// 用户类型描述映射
	userTypeDescMap map[int64]string

	once sync.Once
}

var (
	userTypeInstance *userTypeConstant
	userTypeOnce     sync.Once
)

// GetUserTypeConstant 获取单例实例
func GetUserTypeConstant() *userTypeConstant {
	userTypeOnce.Do(func() {
		userTypeInstance = &userTypeConstant{}
		err := userTypeInstance.init(context.Background())
		if err != nil {
			log.Errorf("userTypeInstance 初始化错误:%+v", err)
			return
		}
	})
	return userTypeInstance
}

// Init 初始化用户类型ID映射
func (u *userTypeConstant) init(ctx context.Context) error {
	var initErr error
	u.once.Do(func() {
		db, err := datasource.GetDataSourceManager().GetInstance("config")
		if err != nil {
			initErr = err
			log.Errorf("获取数据库实例失败: %v", err)
			return
		}

		// 查询用户类型
		var baseElectricityUserTypes []*tbaseelectricityusertype.TBaseElectricityUserType
		if err := db.WithContext(ctx).
			Model(&tbaseelectricityusertype.TBaseElectricityUserType{}).
			Select("id", "alias_name").
			Find(&baseElectricityUserTypes).Error; err != nil {
			initErr = err
			log.Errorf("查询用户类型失败: %v", err)
			return
		}

		// 构建别名映射
		aliasNameMap := make(map[string]int64)
		for _, item := range baseElectricityUserTypes {
			if item.AliasName != "" {
				aliasNameMap[item.AliasName] = int64(item.ID)
			}
		}

		// 赋值用户类型ID
		u.ElectricityUserTypeID = aliasNameMap[electricityUser]
		u.SolarPowerUserTypeID = aliasNameMap[solarPowerUser]
		u.EnergyStorageUserTypeID = aliasNameMap[energyStorageUser]
		u.EnergyConsumerUserTypeID = aliasNameMap[energyConsumerUser]
		u.ChargingGunUserTypeID = aliasNameMap[chargingGunUser]
		u.BiogasUserTypeID = aliasNameMap[biogasUser]
		u.WindPowerUserTypeID = aliasNameMap[windPowerUser]
		u.CommBoardUserTypeID = aliasNameMap[commBoardUser]

		u.userTypeDescMap[u.ElectricityUserTypeID] = "用电用户"
		u.userTypeDescMap[u.SolarPowerUserTypeID] = "光伏用户"
		u.userTypeDescMap[u.EnergyStorageUserTypeID] = "储能用户"
		u.userTypeDescMap[u.EnergyConsumerUserTypeID] = "负荷用户"
		u.userTypeDescMap[u.ChargingGunUserTypeID] = "充电枪用户"
		u.userTypeDescMap[u.WindPowerUserTypeID] = "风电用户"
		u.userTypeDescMap[u.BiogasUserTypeID] = "沼气用户"
		u.userTypeDescMap[u.CommBoardUserTypeID] = "柔直用户"

		log.Infof("UserTypeConstant 初始化成功")
		log.Infof("  用电用户类型ID: %d", u.ElectricityUserTypeID)
		log.Infof("  光伏用户类型ID: %d", u.SolarPowerUserTypeID)
		log.Infof("  储能用户类型ID: %d", u.EnergyStorageUserTypeID)
		log.Infof("  负荷用户类型ID: %d", u.EnergyConsumerUserTypeID)
		log.Infof("  充电枪用户类型ID: %d", u.ChargingGunUserTypeID)
		log.Infof("  沼气用户类型ID: %d", u.BiogasUserTypeID)
		log.Infof("  风力用户类型ID: %d", u.WindPowerUserTypeID)
		log.Infof("  柔直用户类型ID: %d", u.CommBoardUserTypeID)
	})

	return initErr
}

// GetUserTypeDesc 根据用户类型ID获取描述
func (u *userTypeConstant) GetUserTypeDesc(userTypeID int64) string {
	if desc, ok := u.userTypeDescMap[userTypeID]; ok {
		return desc
	}
	return ""
}
