package redis_writer

import (
	"context"
	"fmt"

	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayc"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"gorm.io/gorm"
)

// TScadaYcWriter 遥测配置+遥测实时数据Writer
type TScadaYcWriter struct {
	*RealTimeWriter
}

// NewTScadaYcWriter 创建遥测Writer
func NewTScadaYcWriter(db *gorm.DB, redisCli *redis.Redis) *TScadaYcWriter {
	// 遥测实时数据初始化字段
	initFields := map[string]interface{}{
		"value":              0,
		"collect_value":      0,
		"quality":            0,
		"time_stamp":         0,
		"max_value_stat":     0,
		"max_time_stat":      0,
		"min_value_stat":     0,
		"min_time_stat":      0,
		"average_value_stat": 0,
		"reason_alarm_count": 0,
		"roalarm_count":      0,
		"reason_low_time":    0,
		"reason_high_time":   0,
		"limit1_alarm_count": 0,
		"limit1_low_count":   0,
		"limit1_high_count":  0,
		"limit2_alarm_count": 0,
		"limit2_low_count":   0,
		"limit2_high_count":  0,
		"limit3_alarm_count": 0,
		"limit3_low_count":   0,
		"limit3_high_count":  0,
		"join_flag":          0,
		"status":             0,
		"reset_flag":         0,
		"statistics_count":   0,
		"manset_flag":        0,
		"alarm_value":        0,
		"alarm_level":        0,
		"alarm_high2_flag":   0,
		"alarm_high1_flag":   0,
		"alarm_high3_flag":   0,
		"alarm_low1_flag":    0,
		"alarm_low2_flag":    0,
		"alarm_low3_flag":    0,
		"roc_alarm_count":    0,
		"alarm_type":         0,
	}

	// 额外补充字段；InitFields中的缺失字段由通用Writer自动补齐。
	missingFields := map[string]interface{}{}

	cfg := RealTimeTableConfig{
		ConfigTableName:    "t_scada_yc",
		ConfigIndexKey:     "keys_t_scada_yc",
		RealTimeTableName:  "t_dt_yc",
		RealTimeIndexKey:   "keys_t_dt_yc",
		PrimaryKey:         "mrid",
		InitFields:         initFields,
		MissingFieldsCheck: missingFields,
	}

	return &TScadaYcWriter{
		RealTimeWriter: NewRealTimeWriter(db, redisCli, cfg, &tscadayc.TScadaYc{}),
	}
}

// TableName 获取表名
func (w *TScadaYcWriter) TableName() string {
	return "t_scada_yc"
}

// OverWrite 全量覆盖写入
func (w *TScadaYcWriter) OverWrite(ctx context.Context) error {
	// 调用基类方法
	if err := w.RealTimeWriter.OverWrite(ctx); err != nil {
		return fmt.Errorf("遥测全量同步失败: %w", err)
	}
	return nil
}

// CheckSecondIndex 检查二级索引
func (w *TScadaYcWriter) CheckSecondIndex(ctx context.Context) bool {
	// 检查配置表和实时数据表的二级索引是否一致
	configKeys, err := w.querySecondIndex(ctx, "keys_t_scada_yc")
	if err != nil {
		loggerFromContext(ctx).Warnf("查询遥测配置二级索引失败: %v", err)
		return false
	}

	rtKeys, err := w.querySecondIndex(ctx, "keys_t_dt_yc")
	if err != nil {
		loggerFromContext(ctx).Warnf("查询遥测实时数据二级索引失败: %v", err)
		return false
	}

	// 简单检查数量是否一致
	if len(configKeys) != len(rtKeys) {
		loggerFromContext(ctx).Warnf("遥测二级索引不一致: 配置表=%d, 实时表=%d", len(configKeys), len(rtKeys))
		return false
	}

	loggerFromContext(ctx).Infof("遥测二级索引检查通过: 配置表=%d, 实时表=%d", len(configKeys), len(rtKeys))
	return true
}
