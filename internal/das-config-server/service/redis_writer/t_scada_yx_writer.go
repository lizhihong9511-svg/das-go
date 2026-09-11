package redis_writer

import (
	"context"
	"fmt"

	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayx"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"gorm.io/gorm"
)

// TScadaYxWriter 遥信配置+遥信实时数据Writer
type TScadaYxWriter struct {
	*RealTimeWriter
}

// NewTScadaYxWriter 创建遥信Writer
func NewTScadaYxWriter(db *gorm.DB, redisCli *redis.Redis) *TScadaYxWriter {
	// 遥信实时数据初始化字段
	initFields := map[string]interface{}{
		"value":         0,
		"collect_value": 0,
		"quality":       0,
		"time_stamp":    0,
		"d1to0_count":   0,
		"d0to1_count":   0,
		"digit1_count":  0,
		"digit0_count":  0,
		"status":        0,
		"alarm_value":   0,
		"alarm_level":   0,
		"alarm_type":    0,
	}

	// 额外补充字段；InitFields中的缺失字段由通用Writer自动补齐。
	missingFields := map[string]interface{}{}

	cfg := RealTimeTableConfig{
		ConfigTableName:    "t_scada_yx",
		ConfigIndexKey:     "keys_t_scada_yx",
		RealTimeTableName:  "t_dt_yx",
		RealTimeIndexKey:   "keys_t_dt_yx",
		PrimaryKey:         "mrid",
		InitFields:         initFields,
		MissingFieldsCheck: missingFields,
	}

	return &TScadaYxWriter{
		RealTimeWriter: NewRealTimeWriter(db, redisCli, cfg, &tscadayx.TScadaYx{}),
	}
}

// TableName 获取表名
func (w *TScadaYxWriter) TableName() string {
	return "t_scada_yx"
}

// OverWrite 全量覆盖写入
func (w *TScadaYxWriter) OverWrite(ctx context.Context) error {
	if err := w.RealTimeWriter.OverWrite(ctx); err != nil {
		return fmt.Errorf("遥信全量同步失败: %w", err)
	}
	return nil
}

// CheckSecondIndex 检查二级索引
func (w *TScadaYxWriter) CheckSecondIndex(ctx context.Context) bool {
	configKeys, err := w.querySecondIndex(ctx, "keys_t_scada_yx")
	if err != nil {
		loggerFromContext(ctx).Warnf("查询遥信配置二级索引失败: %v", err)
		return false
	}

	rtKeys, err := w.querySecondIndex(ctx, "keys_t_dt_yx")
	if err != nil {
		loggerFromContext(ctx).Warnf("查询遥信实时数据二级索引失败: %v", err)
		return false
	}

	if len(configKeys) != len(rtKeys) {
		loggerFromContext(ctx).Warnf("遥信二级索引不一致: 配置表=%d, 实时表=%d", len(configKeys), len(rtKeys))
		return false
	}

	loggerFromContext(ctx).Infof("遥信二级索引检查通过: 配置表=%d, 实时表=%d", len(configKeys), len(rtKeys))
	return true
}
