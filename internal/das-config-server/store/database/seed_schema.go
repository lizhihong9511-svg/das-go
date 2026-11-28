package database

import (
	"database/sql"
	"reflect"
	"regexp"
	"strconv"
	"strings"

	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_history_operate"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipmentsmalltype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipmenttype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasefeedertype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseline"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseradioareatype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasesubregiontype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/teconomicstrategyinfo"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tiotequipmentstatusrecord"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tmapinfo"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadamultistateyx"
	dameng "github.com/godoes/gorm-dameng"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

var dmGeneratedIndex = regexp.MustCompile(`(?i)(?:^|;)(?:unique)?index:(INDEX[0-9]+)(?:[,;]|$)`)

// MigrateSchema applies the Config table models for the open database.
func MigrateSchema(db *gorm.DB) error {
	models := MigrationModelsFor(db)
	dialect, ok := db.Dialector.(*dameng.Dialector)
	if !ok {
		return db.AutoMigrate(models...)
	}
	// The generated model tags include catalog-assigned DM index names.
	// Use the existing connection pool with an isolated GORM schema cache
	// so adjusting those tags for DDL also works on a fresh schema.
	driverConfig := *dialect.Config
	driverConfig.Conn = db.ConnPool
	migrationDB, err := gorm.Open(dameng.New(driverConfig), &gorm.Config{
		NamingStrategy:                           db.NamingStrategy,
		Logger:                                   db.Logger,
		DisableAutomaticPing:                     true,
		DisableForeignKeyConstraintWhenMigrating: db.DisableForeignKeyConstraintWhenMigrating,
	})
	if err != nil {
		return err
	}
	for _, model := range models {
		statement := &gorm.Statement{DB: migrationDB}
		if err := statement.Parse(model); err != nil {
			return err
		}
		aliases := make(map[string]string)
		for _, field := range statement.Schema.Fields {
			tag := field.Tag.Get("gorm")
			index := dmGeneratedIndex.FindStringSubmatch(tag)
			if len(index) == 0 {
				continue
			}
			name := index[1]
			alias, found := aliases[name]
			if !found {
				alias = name
				if !migrationDB.Migrator().HasIndex(model, name) {
					alias = "idx_" + strings.ToLower(name)
				}
				aliases[name] = alias
			}
			field.Tag = reflect.StructTag("gorm:" + strconv.Quote(strings.Replace(tag, name, alias, 1)))
		}
	}
	return migrationDB.AutoMigrate(models...)
}

// The generated API model exposes raw bytes, while the published MySQL and
// DM schemas store line length as DECIMAL(15,4).
type serverLineSchema struct {
	tbaseline.TBaseLine
	LineLength *float64 `gorm:"column:line_length;type:decimal(15,4);default:3.0000;comment:线路长度"`
}

// MigrationModelsFor supplies column types needed by the server databases
// without changing the generated API and SQLite models.
func MigrationModelsFor(db *gorm.DB) []interface{} {
	models := MigrationModels()
	dialect := db.Dialector.Name()
	if dialect == "mysql" || dialect == "dm" {
		for i, m := range models {
			switch m.(type) {
			case *tbaseequipmenttype.TBaseEquipmentType:
				models[i] = &equipmentTypeSeedSchema{}
			case *tbaseequipmentsmalltype.TBaseEquipmentSmalltype:
				models[i] = &equipmentSmalltypeSeedSchema{}
			case *tbaseradioareatype.TBaseRadioAreaType:
				models[i] = &radioAreaTypeSeedSchema{}
			case *tbasesubregiontype.TBaseSubregionType:
				models[i] = &subregionTypeSeedSchema{}
			case *tmapinfo.TMapInfo:
				models[i] = &mapInfoSeedSchema{}
			case *tbasefeedertype.TBaseFeederType:
				models[i] = &feederTypeSeedSchema{}
			case *tbaseline.TBaseLine:
				models[i] = &serverLineSchema{}
			case *teconomicstrategyinfo.TEconomicStrategyInfo:
				models[i] = &strategyInfoSchema{}
			case *tiotequipmentstatusrecord.TIotEquipmentStatusRecord:
				models[i] = &iotStatusSchema{}
			case *tscadamultistateyx.TScadaMultiStateYx:
				models[i] = &multiStateYxSchema{}
			case *t_history_operate.THistoryOperate:
				if dialect == "dm" {
					models[i] = &dmHistoryOperateSchema{}
				}
			}
		}
	}
	return models
}

type dmHistoryOperateSchema struct {
	t_history_operate.THistoryOperate
	Id int64 `gorm:"column:id;primaryKey;autoIncrement:false;type:bigint;not null;comment:记录ID"`
}

// Long seed values exceed both the regular TEXT capacity in MySQL and
// the unbounded Go string's default VARCHAR size in the DM driver.
type seedText string

func (seedText) GormDBDataType(db *gorm.DB, _ *schema.Field) string {
	if db.Dialector.Name() == "dm" {
		return "CLOB"
	}
	return "LONGTEXT"
}

type equipmentTypeSeedSchema struct {
	tbaseequipmenttype.TBaseEquipmentType
	ObjectModel *seedText `gorm:"column:object_model"`
	LedgerModel *seedText `gorm:"column:ledger_model"`
}

type equipmentSmalltypeSeedSchema struct {
	tbaseequipmentsmalltype.TBaseEquipmentSmalltype
	ObjectModel *seedText `gorm:"column:object_model"`
	LedgerModel *seedText `gorm:"column:ledger_model"`
}

type radioAreaTypeSeedSchema struct {
	tbaseradioareatype.TBaseRadioAreaType
	ObjectModel *seedText `gorm:"column:object_model"`
}

type subregionTypeSeedSchema struct {
	tbasesubregiontype.TBaseSubregionType
	ObjectModel *seedText `gorm:"column:object_model;comment:对象模型(xml)"`
}

type mapInfoSeedSchema struct {
	tmapinfo.TMapInfo
	JSONValue *seedText `gorm:"column:json_value;comment:json值"`
}

type feederTypeSeedSchema struct {
	tbasefeedertype.TBaseFeederType
	ObjectModel *seedText `gorm:"column:object_model"`
}

// The existing SQL schema sizes the strings that participate in unique keys.
type strategyInfoSchema struct {
	teconomicstrategyinfo.TEconomicStrategyInfo
	StrategyID *string `gorm:"column:strategy_id;size:100;comment:策略id"`
}

type iotStatusSchema struct {
	Mrid            string         `gorm:"column:mrid;primaryKey;autoIncrement:false"`
	DeviceMrid      sql.NullString `gorm:"column:device_mrid"`
	RtuMrid         sql.NullString `gorm:"column:rtu_mrid"`
	Status          sql.NullInt64  `gorm:"column:status"`
	DeviceName      sql.NullString `gorm:"column:device_name"`
	DeviceSn        sql.NullString `gorm:"column:device_sn"`
	DeviceType      sql.NullInt64  `gorm:"column:device_type"`
	DeviceSmallType sql.NullInt64  `gorm:"column:device_small_type"`
	DeviceIP        sql.NullString `gorm:"column:device_ip;size:255;uniqueIndex:t_iot_equipment_status_record_device_ip_index"`
	ErrCode         sql.NullInt64  `gorm:"column:err_code"`
	ErrDesc         sql.NullString `gorm:"column:err_desc"`
	Source          sql.NullString `gorm:"column:source"`
	CreateTime      sql.NullInt64  `gorm:"column:create_time;autoCreateTime;<-:create"`
	ChannelType     sql.NullInt64  `gorm:"column:channel_type"`
	StationMrid     sql.NullString `gorm:"column:station_mrid;size:255;uniqueIndex:idx_iot_status_location,priority:1"`
	FeederMrid      sql.NullString `gorm:"column:feeder_mrid;size:255;uniqueIndex:idx_iot_status_location,priority:2"`
	RadioAreaMrid   sql.NullString `gorm:"column:radio_area_mrid;size:255;uniqueIndex:idx_iot_status_location,priority:3"`
}

func (*iotStatusSchema) TableName() string {
	return tiotequipmentstatusrecord.TableNameTIotEquipmentStatusRecord
}

type multiStateYxSchema struct {
	tscadamultistateyx.TScadaMultiStateYx
	StationMrid   string         `gorm:"column:station_mrid;size:64;not null;comment:所属厂站号"`
	EquipmentMrid sql.NullString `gorm:"column:equipment_mrid;size:64;comment:所属设备"`
}
