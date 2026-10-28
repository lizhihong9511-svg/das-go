package scanner

import "go/token"

// Exact response locations only. In particular a common model's Name field
// does not authorize its other query, editing, cloning or control endpoints.
type devicePageField struct {
	route, path, source, structure, member, resource, field string
}

var devicePageFields = []devicePageField{
	{"/config/base/equipment/pageOneNew", "data[*].name", "api/equipment/equipment_vo.go", "EquipmentPageVO", "Name", "t_base_equipment", "name"},
	{"/config/base/equipment/pageOneNew", "data[*].parentName", "api/equipment/equipment_vo.go", "EquipmentPageVO", "ParentName", "t_base_equipment", "name"},
	// FiveValueDate is a display projection of YX/YC/YK/SET/DD. Its logical
	// identity deliberately does not pretend all five originate in t_scada_yx.
	{"/common/dataquery/realtime/getEquipmentFiveValue", "data[*].name", "api/dataquery_api/realtime_data.go", "FiveValueDate", "Name", "equipment_five_value", "name"},
	{"/common/dataquery/realtime/getEquipmentFiveValue", "data[*].type", "api/dataquery_api/realtime_data.go", "FiveValueDate", "Type", "equipment_five_value", "type_description"},
	{"/config/base/equipmentType/list", "data[*].name", "model/das-yfk/tbaseequipmenttype/t_base_equipment_type.gen.go", "TBaseEquipmentType", "Name", "t_base_equipment_type", "name"},
	{"/acq/rtu/listExcept12", "data[*].name", "model/das-yfk-acq/tacqrtu/t_acq_rtu.gen.go", "TacqRtu", "Name", "t_acq_rtu", "name"},
	{"/config/base/station/list", "data[*].name", "model/das-yfk/tbasestation/t_base_station.gen.go", "TBaseStation", "Name", "t_base_station", "name"},
	{"/config/base/feeder/list", "data[*].name", "model/das-yfk/tbasefeeder/t_base_feeder.gen.go", "TBaseFeeder", "Name", "t_base_feeder", "name"},
	{"/config/base/baseRadioArea/list", "data[*].name", "model/das-yfk/tbaseradioarea/t_base_radio_area.gen.go", "TBaseRadioArea", "Name", "t_base_radio_area", "name"},
}

func legacyDevicePageIdentity(r Route, path string, src *source, pos token.Pos) (string, string, bool) {
	if r.ServiceCode != "das-config-server" || r.HTTPMethod != "GET" || (r.Behavior != "QUERY" && r.Behavior != "EDIT_QUERY") || src == nil {
		return "", "", false
	}
	for _, entry := range devicePageFields {
		if r.RoutePattern == entry.route && path == entry.path && src.rel == "internal/das-config-server/"+entry.source && declaredStructField(src, entry.structure, entry.member, pos) {
			return entry.resource, entry.field, true
		}
	}
	return "", "", false
}
