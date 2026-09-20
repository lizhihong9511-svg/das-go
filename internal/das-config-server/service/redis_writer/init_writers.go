package redis_writer

import (
	"context"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadaykglossary"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayxglossary"

	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseaclinesection"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasealarmcategory"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasealarmlevel"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasealarmtype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasebay"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseelectricityuser"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipmentarea"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipmentattribute"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipmentclass"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipmentsmalltype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipmenttype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasefeeder"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseline"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasemridtype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasenode"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasepowerarea"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasepowergrid"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasepowergridunit"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseprofessiontype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseradioarea"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseregion"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasestation"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasestationtype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasesubregion"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasevoltagebase"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasevoltagelevel"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbatterysetting"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tcalculationycalarm"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tcalculationyxalarm"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadafw"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadamultistateyx"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadamultistateyxalarm"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadaset"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadasettype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadatag"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadatwoyk"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadatwoyx"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadaycalarm"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadaycglossary"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayctype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayk"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayktype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayxalarm"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayxtype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tstatisticscfgdefault"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tsyssetting"

	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"gorm.io/gorm"
)

// InitSimpleConfigWriters 初始化所有配置表的Writer
// 这个函数会在服务启动时调用,注册所有简单配置表和关联实时数据的Writer
func InitSimpleConfigWriters(db *gorm.DB, redisCli *redis.Redis) *WriterRegistry {
	registry := NewWriterRegistry()
	factory := NewSimpleConfigWriterFactory(db, redisCli)

	// ==================== 关联实时数据的Writer(需要先注册) ====================
	// 遥测配置+遥测实时数据
	registry.Register(NewTScadaYcWriter(db, redisCli))
	// 遥信配置+遥信实时数据
	registry.Register(NewTScadaYxWriter(db, redisCli))
	// 遥脉配置+遥脉实时数据
	registry.Register(NewTScadaDdWriter(db, redisCli))
	// 设备配置+设备实时数据
	registry.Register(NewTBaseEquipmentWriter(db, redisCli))
	// 计算点配置+计算点实时数据
	registry.Register(NewTCalculationWriter(db, redisCli))
	// 统计点配置+统计点实时数据
	registry.Register(NewTStatisticsCfgWriter(db, redisCli))

	// ==================== 简单配置表(无关联实时数据) ====================
	// 格式: factory.CreateWriter(表名, 模型实例, 主键字段名)

	// 基础配置表
	registry.Register(factory.CreateWriter("t_base_bay", &tbasebay.TBaseBay{}, "mrid"))
	registry.Register(factory.CreateWriter("t_base_equipment_attribute", &tbaseequipmentattribute.TBaseEquipmentAttribute{}, "mrid"))
	registry.Register(factory.CreateWriter("t_base_equipment_class", &tbaseequipmentclass.TBaseEquipmentClass{}, "id"))
	registry.Register(factory.CreateWriter("t_base_equipment_type", &tbaseequipmenttype.TBaseEquipmentType{}, "id"))
	registry.Register(factory.CreateWriter("t_base_mrid_type", &tbasemridtype.TBaseMridType{}, "id"))
	registry.Register(factory.CreateWriter("t_base_profession_type", &tbaseprofessiontype.TBaseProfessionType{}, "id"))
	registry.Register(factory.CreateWriter("t_base_region", &tbaseregion.TBaseRegion{}, "mrid"))
	registry.Register(factory.CreateWriter("t_base_station", &tbasestation.TBaseStation{}, "mrid"))
	registry.Register(factory.CreateWriter("t_base_station_type", &tbasestationtype.TBaseStationType{}, "id"))
	registry.Register(factory.CreateWriter("t_base_subregion", &tbasesubregion.TBaseSubregion{}, "mrid"))
	registry.Register(factory.CreateWriter("t_base_voltage_base", &tbasevoltagebase.TBaseVoltageBase{}, "id"))
	registry.Register(factory.CreateWriter("t_base_voltage_level", &tbasevoltagelevel.TBaseVoltageLevel{}, "mrid"))

	// SCADA配置表
	registry.Register(factory.CreateWriter("t_scada_yx_type", &tscadayxtype.TScadaYxType{}, "id"))
	registry.Register(factory.CreateWriter("t_scada_yc_type", &tscadayctype.TScadaYcType{}, "id"))
	registry.Register(factory.CreateWriter("t_scada_yk_type", &tscadayktype.TScadaYkType{}, "id"))
	registry.Register(factory.CreateWriter("t_scada_set", &tscadaset.TScadaSet{}, "mrid"))
	registry.Register(factory.CreateWriter("t_scada_set_type", &tscadasettype.TScadaSetType{}, "id"))
	registry.Register(factory.CreateWriter("t_scada_tag", &tscadatag.TScadaTag{}, "id"))

	// 告警配置表
	registry.Register(factory.CreateWriter("t_base_alarm_type", &tbasealarmtype.TBaseAlarmType{}, "id"))
	registry.Register(factory.CreateWriter("t_base_alarm_level", &tbasealarmlevel.TBaseAlarmLevel{}, "id"))
	registry.Register(factory.CreateWriter("t_base_alarm_category", &tbasealarmcategory.TBaseAlarmCategory{}, "id"))
	registry.Register(factory.CreateWriter("t_calculation_yc_alarm", &tcalculationycalarm.TCalculationYcAlarm{}, "mrid"))
	registry.Register(factory.CreateWriter("t_calculation_yx_alarm", &tcalculationyxalarm.TCalculationYxAlarm{}, "mrid"))

	// 词表和系统配置
	registry.Register(factory.CreateWriter("t_scada_yc_glossary", &tscadaycglossary.TScadaYcGlossary{}, "id"))
	registry.Register(factory.CreateWriter("t_scada_yx_glossary", &tscadayxglossary.TScadaYxGlossary{}, "id"))
	registry.Register(factory.CreateWriter("t_scada_yk_glossary", &tscadaykglossary.TScadaYkGlossary{}, "id"))
	registry.Register(factory.CreateWriter("t_sys_setting", &tsyssetting.TSysSetting{}, "code"))
	registry.Register(factory.CreateWriter("t_statistics_cfg_default", &tstatisticscfgdefault.TStatisticsCfgDefault{}, "id"))

	// 电池和多状态配置
	registry.Register(factory.CreateWriter("t_battery_setting", &tbatterysetting.TBatterySetting{}, "mrid"))
	registry.Register(factory.CreateWriter("t_scada_multi_state_yx", &tscadamultistateyx.TScadaMultiStateYx{}, "mrid"))
	registry.Register(factory.CreateWriter("t_scada_multi_state_yx_alarm", &tscadamultistateyxalarm.TScadaMultiStateYxAlarm{}, "mrid"))
	registry.Register(factory.CreateWriter("t_scada_two_yx", &tscadatwoyx.TScadaTwoYx{}, "mrid"))
	registry.Register(factory.CreateWriter("t_scada_two_yk", &tscadatwoyk.TScadaTwoYk{}, "mrid"))

	// 电网拓扑
	registry.Register(factory.CreateWriter("t_base_line", &tbaseline.TBaseLine{}, "mrid"))
	registry.Register(factory.CreateWriter("t_base_node", &tbasenode.TBaseNode{}, "mrid"))
	registry.Register(factory.CreateWriter("t_base_power_area", &tbasepowerarea.TBasePowerArea{}, "mrid"))
	registry.Register(factory.CreateWriter("t_base_power_grid", &tbasepowergrid.TBasePowerGrid{}, "mrid"))
	registry.Register(factory.CreateWriter("t_base_power_grid_unit", &tbasepowergridunit.TBasePowerGridUnit{}, "mrid"))

	// 用户和设备
	registry.Register(factory.CreateWriter("t_base_electricity_user", &tbaseelectricityuser.TBaseElectricityUser{}, "mrid"))
	registry.Register(factory.CreateWriter("t_base_ac_line_section", &tbaseaclinesection.TBaseAcLineSection{}, "mrid"))
	registry.Register(factory.CreateWriter("t_base_feeder", &tbasefeeder.TBaseFeeder{}, "mrid"))
	registry.Register(factory.CreateWriter("t_base_radio_area", &tbaseradioarea.TBaseRadioArea{}, "mrid"))
	registry.Register(factory.CreateWriter("t_base_equipment_smalltype", &tbaseequipmentsmalltype.TBaseEquipmentSmalltype{}, "id"))
	registry.Register(factory.CreateWriter("t_base_equipment_area", &tbaseequipmentarea.TBaseEquipmentArea{}, "mrid"))

	// 告警和实时数据
	registry.Register(factory.CreateWriter("t_scada_yc_alarm", &tscadaycalarm.TScadaYcAlarm{}, "mrid"))
	registry.Register(factory.CreateWriter("t_scada_fw", &tscadafw.TScadaFw{}, "mrid"))
	registry.Register(factory.CreateWriter("t_scada_yx_alarm", &tscadayxalarm.TScadaYxAlarm{}, "mrid"))
	registry.Register(factory.CreateWriter("t_scada_yk", &tscadayk.TScadaYk{}, "mrid"))

	log.Infof("Writer注册完成,共注册 %d 个表", len(registry.ListTables()))
	return registry
}

func SyncRealTimeRecord(ctx context.Context, db *gorm.DB, redisCli *redis.Redis, configTableName string, mrid string) error {
	return SyncRealTimeRecords(ctx, db, redisCli, configTableName, []string{mrid})
}

func SyncRealTimeRecords(ctx context.Context, db *gorm.DB, redisCli *redis.Redis, configTableName string, mrids []string) error {
	registry := InitSimpleConfigWriters(db, redisCli)
	return registry.SyncRealTimeRecords(ctx, configTableName, mrids)
}
