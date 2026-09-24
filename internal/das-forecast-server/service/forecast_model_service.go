package service

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-forecast-server/api"
	"git.utapp.cn/das-go/internal/das-forecast-server/utils"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"time"

	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/tbaseforecastmodel"
	"git.utapp.cn/das-go/internal/das-forecast-server/service/srv_interface"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type forecastModelService struct {
	srv srv_interface.Server
}

func newForecastModelService(srv srv_interface.Server) srv_interface.ForecastModelService {
	return &forecastModelService{
		srv: srv,
	}
}

func (f forecastModelService) Add(context *gin.Context, t *tbaseforecastmodel.TBaseForecastModel) (bool, error) {
	//给id赋值使用zTz1Rk1bS4T格式，确保唯一性
	t.ID = utils.GenerateID()
	t.CreateTime = time.Now().Format("2006-01-02 15:04:05")
	err := f.srv.Store().GetGORMDB().WithContext(context).Create(t).Error
	if err != nil {
		return false, err
	}
	return true, nil
}

// Delete 按 ID 物理删除预测模型
func (f forecastModelService) Delete(context *gin.Context, id string) (bool, error) {
	if id == "" {
		return false, errors.WithCode(code.ErrBusinessCode, "id不能为空")
	}
	err := f.srv.Store().GetGORMDB().WithContext(context).
		Where("id = ?", id).
		Delete(&tbaseforecastmodel.TBaseForecastModel{}).Error
	if err != nil {
		return false, err
	}
	return true, nil
}

// Update 按 ID 更新预测模型字段（先校验存在，再整行更新）
func (f forecastModelService) Update(context *gin.Context, t *tbaseforecastmodel.TBaseForecastModel) (bool, error) {
	if t == nil || t.ID == "" {
		return false, errors.WithCode(code.ErrBusinessCode, "id不能为空")
	}
	db := f.srv.Store().GetGORMDB().WithContext(context)

	var existing tbaseforecastmodel.TBaseForecastModel
	if err := db.Where("id = ?", t.ID).First(&existing).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, errors.WithCode(code.ErrBusinessCode, "预测模型不存在")
		}
		return false, err
	}
	// 只覆盖可更新字段，避免传入 id 覆盖主键
	existing.ModelName = t.ModelName
	existing.Description = t.Description
	existing.Mrid = t.Mrid
	existing.Status = t.Status
	if t.Status == "Apply" {
		existing.ApplyTime = time.Now().Format("2006-01-02 15:04:05")
	}
	if err := db.Save(&existing).Error; err != nil {
		return false, err
	}
	return true, nil
}

// Get 按 ID 查询单条预测模型
func (f forecastModelService) Get(context *gin.Context, id string) (*tbaseforecastmodel.TBaseForecastModel, error) {
	if id == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "id不能为空")
	}
	var out tbaseforecastmodel.TBaseForecastModel
	err := f.srv.Store().GetGORMDB().WithContext(context).
		Where("id = ?", id).
		First(&out).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &out, nil
}

// GetByMrid 按 Mrid 查询预测模型。
//
// 多条命中时优先取 status='Apply' 的；都没有则按 create_time asc 取最早一条。
// 用于预测定时任务按业务标识 (mrid) 拿 model_type / algorithm_type。
func (f forecastModelService) GetByMrid(context *gin.Context, mrid string) (*tbaseforecastmodel.TBaseForecastModel, error) {
	if mrid == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "mrid不能为空")
	}
	db := f.srv.Store().GetGORMDB().WithContext(context).
		Where("mrid = ?", mrid)
	// 优先取 Apply。
	var out tbaseforecastmodel.TBaseForecastModel
	err := db.Where("status = ?", "Apply").
		Order("create_time asc").
		First(&out).Error
	if err == nil {
		return &out, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	// 无 Apply 时回退到最早一条。
	if err := db.Order("create_time asc").First(&out).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &out, nil
}

func (f forecastModelService) Page(context *gin.Context, dto api.ModelQueryPageDTO) ([]*tbaseforecastmodel.TBaseForecastModel, int64, error) {
	var out []*tbaseforecastmodel.TBaseForecastModel
	query := f.srv.Store().GetGORMDB().WithContext(context)
	if dto.ModelName != "" {
		query = query.Where("model_name LIKE ?", "%"+dto.ModelName+"%")
	}
	if dto.ModelType != "" {
		query = query.Where("model_type = ?", dto.ModelType)
	}
	if dto.Status != "" {
		query = query.Where("status = ?", dto.Status)
	}
	if dto.AlgorithmType != "" {
		query = query.Where("algorithm_type = ?", dto.AlgorithmType)
	}
	if dto.StartTime != "" {
		query = query.Where("create_time >= ?", dto.StartTime)
	}
	if dto.EndTime != "" {
		query = query.Where("create_time <= ?", dto.EndTime)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}
	//查询数据
	pageConf := gormutil.GetLimitAndOffset(dto.Page, dto.Rows)
	if err := query.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("mrid desc").
		Find(&out).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}
	return out, total, nil
}
