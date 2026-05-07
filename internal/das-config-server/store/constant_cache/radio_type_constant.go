package constant_cache

import (
	"context"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseradioareatype"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"sync"
)

// 台区类型别名常量（包内使用，不导出）
const (
	smartStationRoom       = "SmartStationRoom"       // 智能站房
	softStraightAliasName  = "CommBoardArea"          // 柔直台区
	smartStationSwitchRoom = "SmartStationSwitchRoom" // 智能站房开闭所
)

// RadioTypeConstant 台区类型常量管理类
type RadioTypeConstant struct {
	// 台区类型ID
	SmartStationRoomType       int64
	SoftStraightType           int64
	SmartStationSwitchRoomType int64

	// 需要排除的特殊台区类型ID列表
	BaseEquipmentTypeIds []int64

	once sync.Once
}

var (
	radioTypeInstance *RadioTypeConstant
	radioTypeOnce     sync.Once
)

// GetRadioTypeConstant 获取单例实例
func GetRadioTypeConstant() *RadioTypeConstant {
	radioTypeOnce.Do(func() {
		radioTypeInstance = &RadioTypeConstant{
			BaseEquipmentTypeIds: make([]int64, 0),
		}
		err := radioTypeInstance.init(context.Background())
		if err != nil {
			log.Errorf("radioTypeInstance 初始化错误:%+v", err)
			return
		}
	})
	return radioTypeInstance
}

// Init 初始化台区类型ID映射
func (r *RadioTypeConstant) init(ctx context.Context) error {
	var initErr error

	r.once.Do(func() {
		db, err := datasource.GetDataSourceManager().GetInstance("config")
		if err != nil {
			initErr = err
			log.Errorf("获取数据库实例失败: %v", err)
			return
		}

		// 查询所有台区类型
		var baseRadioAreaTypes []*tbaseradioareatype.TBaseRadioAreaType
		if err := db.WithContext(ctx).
			Model(&tbaseradioareatype.TBaseRadioAreaType{}).
			Select("id", "alias_name").
			Find(&baseRadioAreaTypes).Error; err != nil {
			initErr = err
			log.Errorf("查询台区类型失败: %v", err)
			return
		}

		// 构建别名映射
		alisNameMap := make(map[string]int64)
		for _, item := range baseRadioAreaTypes {
			if item.AliasName != "" {
				alisNameMap[item.AliasName] = int64(item.ID)
			}
		}
		// 赋值并添加到排除列表
		if softStraightType, exists := alisNameMap[softStraightAliasName]; exists {
			r.SoftStraightType = softStraightType
			r.BaseEquipmentTypeIds = append(r.BaseEquipmentTypeIds, softStraightType)
			log.Infof("柔直台区类型ID: %d", softStraightType)
		}

		if smartStationRoomType, exists := alisNameMap[smartStationRoom]; exists {
			r.SmartStationRoomType = smartStationRoomType
			r.BaseEquipmentTypeIds = append(r.BaseEquipmentTypeIds, smartStationRoomType)
			log.Infof("智能站房类型ID: %d", smartStationRoomType)
		}

		if smartStationSwitchRoomType, exists := alisNameMap[smartStationSwitchRoom]; exists {
			r.SmartStationSwitchRoomType = smartStationSwitchRoomType
			r.BaseEquipmentTypeIds = append(r.BaseEquipmentTypeIds, smartStationSwitchRoomType)
			log.Infof("智能站房开闭所类型ID: %d", smartStationSwitchRoomType)
		}

		log.Infof("RadioTypeConstant 初始化成功，排除的台区类型数量: %d", len(r.BaseEquipmentTypeIds))
	})

	return initErr
}
