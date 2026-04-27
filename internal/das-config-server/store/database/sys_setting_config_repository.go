package database

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/common_config"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tsyssetting"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"strings"
)

type sysSettingConfigRepository struct {
	db *gorm.DB
}

func NewSysSettingConfigRepository(ds *datastore) store.SysSettingConfigRepository {
	return &sysSettingConfigRepository{
		db: ds.db,
	}
}

func (r *sysSettingConfigRepository) Add(c *gin.Context, setting tsyssetting.TSysSetting) (bool, error) {
	result := r.db.WithContext(c).Create(&setting)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *sysSettingConfigRepository) Update(c *gin.Context, setting tsyssetting.TSysSetting) (bool, error) {
	result := r.db.WithContext(c).Save(&setting)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *sysSettingConfigRepository) Delete(c *gin.Context, code string) (bool, error) {
	result := r.db.WithContext(c).Where("code = ?", code).Delete(&tsyssetting.TSysSetting{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *sysSettingConfigRepository) BatchDelete(c *gin.Context, list []string) (bool, error) {
	result := r.db.WithContext(c).Where("code in ?", list).Delete(&tsyssetting.TSysSetting{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *sysSettingConfigRepository) Page(c *gin.Context, dto common_config.SettingPageDTO) ([]*tsyssetting.TSysSetting, int, error) {
	var list []*tsyssetting.TSysSetting
	var total int64
	query := r.db.WithContext(c).Model(&tsyssetting.TSysSetting{})
	if dto.Code != "" {
		query = query.Where("code like ?", "%"+dto.Code+"%")
	}
	if dto.Groups != "" {
		query = query.Where("groups like ?", "%"+dto.Groups+"%")
	}
	if dto.Name != "" {
		query = query.Where("name like ?", "%"+dto.Name+"%")
	}
	if dto.Value != "" {
		query = query.Where("value like ?", "%"+dto.Value+"%")
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}
	//查询数据
	pageConf := gormutil.GetLimitAndOffset(dto.Page, dto.Rows)
	if err := query.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("sort asc").
		Order("code asc").
		Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}
	return list, int(total), nil
}

func (r *sysSettingConfigRepository) ListGroups(c *gin.Context) ([]*tsyssetting.TSysSetting, error) {
	var list []*tsyssetting.TSysSetting
	result := r.db.WithContext(c).
		Model(&tsyssetting.TSysSetting{}).
		Select("groups").
		Distinct(). // 去重，对应 group by
		Find(&list)
	if result.Error != nil {
		return nil, result.Error
	}

	// ===================== 在这里加：空组赋值为 "其他" =====================
	for _, setting := range list {
		if setting != nil && strings.TrimSpace(setting.Groups) == "" {
			setting.Groups = "其他"
		}
	}

	return list, nil
}
