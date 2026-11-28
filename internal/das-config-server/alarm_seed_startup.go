package das_config_server

import (
	"git.utapp.cn/das-go/internal/pkg/businesslang"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/das-go/internal/pkg/seedinit"
)

var seedBaselines = map[string]map[string][]string{
	"config": {
		"1.0.2": {"t_base_alarm_category", "t_base_alarm_level", "t_base_alarm_type", "t_base_electricity_user_type", "t_base_equipment_class", "t_base_equipment_smalltype", "t_base_equipment_type", "t_base_feeder_type", "t_base_mrid_type", "t_base_profession_type", "t_base_radio_area_type", "t_base_station_type", "t_base_subregion_type", "t_base_voltage_base", "t_map_info", "t_scada_set_type", "t_scada_yc_glossary", "t_scada_yc_type", "t_scada_yk_glossary", "t_scada_yk_type", "t_scada_yx_glossary", "t_scada_yx_type", "t_sys_setting", "t_sys_table"},
		"1.0.3": {"t_base_tag"},
	},
	"acq": {
		"1.0.1": {"t_acq_cch", "t_acq_node", "t_acq_protocol", "t_acq_rtu", "t_acq_syscfg", "t_sys_table", "t_transmit_protocol"},
	},
}

func loadSQLSeeds(source string) (*seedinit.Guard, bool, error) {
	config, err := datasource.GetDataSourceManager().GetDataSourceConfig(source)
	if err != nil {
		return nil, false, err
	}
	guard, err := seedinit.New(migrationFS, "migrations", source, string(config.DatabaseType), businesslang.Current(), seedBaselines[source])
	return guard, config.SqlMigrate, err
}
