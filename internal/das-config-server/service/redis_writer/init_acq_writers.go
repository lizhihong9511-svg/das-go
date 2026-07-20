package redis_writer

import (
	"context"

	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"gorm.io/gorm"
)

// InitAcqConfigWriters registers writers backed by the acq data source and Redis DB4.
func InitAcqConfigWriters(db *gorm.DB, redisCli *redis.Redis) *WriterRegistry {
	registry := NewWriterRegistry()
	factory := NewSimpleConfigWriterFactory(db, redisCli)

	registry.Register(NewRealTimeWriter(db, redisCli, RealTimeTableConfig{
		ConfigTableName:    "t_acq_yx",
		ConfigIndexKey:     "keys_t_acq_yx",
		RealTimeTableName:  "t_acq_yx_dt",
		RealTimeIndexKey:   "keys_t_acq_yx_dt",
		PrimaryKey:         "mrid",
		InitFields:         acqYxRealTimeInitFields(),
		MissingFieldsCheck: map[string]interface{}{},
	}, nil))
	registry.Register(NewRealTimeWriter(db, redisCli, RealTimeTableConfig{
		ConfigTableName:    "t_acq_yc",
		ConfigIndexKey:     "keys_t_acq_yc",
		RealTimeTableName:  "t_acq_yc_dt",
		RealTimeIndexKey:   "keys_t_acq_yc_dt",
		PrimaryKey:         "mrid",
		InitFields:         acqYcRealTimeInitFields(),
		MissingFieldsCheck: map[string]interface{}{},
	}, nil))
	registry.Register(NewRealTimeWriter(db, redisCli, RealTimeTableConfig{
		ConfigTableName:   "t_acq_dd",
		ConfigIndexKey:    "keys_t_acq_dd",
		RealTimeTableName: "t_acq_dd_dt",
		RealTimeIndexKey:  "keys_t_acq_dd_dt",
		PrimaryKey:        "mrid",
		InitFields: map[string]interface{}{
			"value":      0,
			"quality":    0,
			"time_stamp": 0,
		},
		MissingFieldsCheck: map[string]interface{}{
			"mrid":  "",
			"value": 0,
		},
	}, nil))

	for _, table := range []struct {
		name       string
		primaryKey string
	}{
		{"t_acq_rtu", "mrid"},
		{"t_acq_yk", "mrid"},
		{"t_acq_set", "mrid"},
		{"t_acq_fw", "mrid"},
		{"t_acq_protocol", "id"},
		{"t_acq_cch", "mrid"},
		//{"t_transmit_service_dd", "mrid"},
		//{"t_transmit_service_yx", "mrid"},
		//{"t_transmit_service_yc", "mrid"},
		//{"t_transmit_service_yk", "mrid"},
		//{"t_transmit_service_set", "mrid"},
		{"t_acq_node", "mrid"},
		{"t_acq_topic", "mrid"},
		{"t_transmit_cch", "mrid"},
		{"t_transmit_rtu", "mrid"},
		{"t_transmit_protocol", "id"},
		{"t_61850_rpt", "name"},
		{"t_61850_ied", "name"},
		{"t_61850_yx", "mrid"},
		{"t_61850_yc", "mrid"},
		{"t_61850_yk", "mrid"},
		{"t_61850_set", "mrid"},
	} {
		registry.Register(factory.CreateWriter(table.name, nil, table.primaryKey))
	}

	for _, tableName := range []string{
		"t_transmit_yc",
		"t_transmit_yx",
		"t_transmit_yk",
		"t_transmit_dd",
		"t_transmit_set",
		//"t_transmit_fw",
	} {
		// The legacy writer uses t_transmit_xx:<rtu_mrid>:<mrid>.
		registry.Register(factory.CreateWriterWithKeyFields(tableName, nil, "mrid", "rtu_mrid", "mrid"))
	}

	log.Infof("ACQ writers registered [tables=%d]", len(registry.ListTables()))
	return registry
}

// SyncAcqRealTimeRecord syncs one record through the ACQ writer registry.
func SyncAcqRealTimeRecord(ctx context.Context, db *gorm.DB, redisCli *redis.Redis, configTableName string, mrid string) error {
	return SyncAcqRealTimeRecords(ctx, db, redisCli, configTableName, []string{mrid})
}

// SyncAcqRealTimeRecords syncs records through the ACQ writer registry.
func SyncAcqRealTimeRecords(ctx context.Context, db *gorm.DB, redisCli *redis.Redis, configTableName string, mrids []string) error {
	return InitAcqConfigWriters(db, redisCli).SyncRealTimeRecords(ctx, configTableName, mrids)
}

func acqYxRealTimeInitFields() map[string]interface{} {
	return map[string]interface{}{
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
}

func acqYcRealTimeInitFields() map[string]interface{} {
	return map[string]interface{}{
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
}
