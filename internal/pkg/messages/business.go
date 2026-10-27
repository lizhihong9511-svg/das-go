package messages

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"git.utapp.cn/das-go/internal/pkg/locale"
)

// Key identifies a fixed business prompt independently of the public numeric
// response code. Keys are internal and are never added to response JSON.
type Key string

const (
	BalanceCourtsIDRequired           Key = "dispatch.balance.courts_id_required"
	BalanceNetworkAreaIDRequired      Key = "dispatch.balance.network_area_id_required"
	BalanceAreaTypeRequired           Key = "dispatch.balance.area_type_required"
	BalanceAreaIDRequired             Key = "dispatch.balance.area_id_required"
	BalanceManageIDRequired           Key = "dispatch.balance.manage_id_required"
	BalanceConfigQueryFailed          Key = "dispatch.balance.config_query_failed"
	BalanceHistoryQueryFailed         Key = "dispatch.balance.history_query_failed"
	EquipmentQueryParametersInvalid   Key = "config.equipment.query_parameters_invalid"
	EquipmentListQueryFailed          Key = "config.equipment.list_query_failed"
	EquipmentDetailQueryFailed        Key = "config.equipment.detail_query_failed"
	BasicHistoryParametersInvalid     Key = "basic.history.parameters_invalid"
	BasicHistoryIDRequired            Key = "basic.history.id_required"
	BasicHistorySubregionRequired     Key = "basic.history.subregion_required"
	BasicHistoryQueryFailed           Key = "basic.history.query_failed"
	BasicTagGraphIDRequired           Key = "basic.tag.graph_id_required"
	BasicTagDeviceIDRequired          Key = "basic.tag.device_id_required"
	BasicTagGraphQueryFailed          Key = "basic.tag.graph_query_failed"
	BasicTagDeviceQueryFailed         Key = "basic.tag.device_query_failed"
	FaultRecoveryParametersInvalid    Key = "fault.recovery.parameters_invalid"
	FaultRecoveryPageQueryFailed      Key = "fault.recovery.page_query_failed"
	FaultRecoveryExecutingQueryFailed Key = "fault.recovery.executing_query_failed"
	FaultExecuteAutomatic             Key = "fault.execute.automatic"
	FaultExecuteManual                Key = "fault.execute.manual"
	FaultExecuteUnknown               Key = "fault.execute.unknown"
	GraphQueryParametersInvalid       Key = "graph.query.parameters_invalid"
	GraphIDRequired                   Key = "graph.query.id_required"
	GraphIDInvalid                    Key = "graph.query.id_invalid"
	GraphNotFound                     Key = "graph.query.not_found"
	GraphPageQueryFailed              Key = "graph.query.page_failed"
	GraphListQueryFailed              Key = "graph.query.list_failed"
	GraphDetailQueryFailed            Key = "graph.query.detail_failed"
	GraphVersionQueryFailed           Key = "graph.query.version_failed"
	GraphDirectoryQueryFailed         Key = "graph.query.directory_failed"
	GraphStatusNotGenerated           Key = "graph.status.not_generated"
	GraphStatusCleaning               Key = "graph.status.cleaning"
	GraphStatusChangingVersion        Key = "graph.status.changing_version"
	GraphStatusGenerating             Key = "graph.status.generating"
	GraphStatusSucceeded              Key = "graph.status.succeeded"
	GraphStatusFailed                 Key = "graph.status.failed"
	GraphStatusUnknown                Key = "graph.status.unknown"
	GraphDrawFeeder                   Key = "graph.draw.feeder"
	GraphDrawLowVoltageAreas          Key = "graph.draw.low_voltage_areas"
	GraphDrawSubstation               Key = "graph.draw.substation"
	GraphDrawSystem                   Key = "graph.draw.system"
	GraphDrawUserLowVoltageAreas      Key = "graph.draw.user_low_voltage_areas"
	GraphDrawFeedLowVoltageAreasUser  Key = "graph.draw.feed_low_voltage_areas_user"
	GraphDrawGeo                      Key = "graph.draw.geo"
	GraphDrawTie                      Key = "graph.draw.tie"
	GraphDrawUnknown                  Key = "graph.draw.unknown"
	ForecastQueryParametersInvalid    Key = "forecast.query.parameters_invalid"
	ForecastIDRequired                Key = "forecast.query.id_required"
	ForecastMonthRequired             Key = "forecast.query.month_required"
	ForecastMonthInvalid              Key = "forecast.query.month_invalid"
	ForecastTimeRequired              Key = "forecast.query.time_required"
	ForecastStartTimeInvalid          Key = "forecast.query.start_time_invalid"
	ForecastEndTimeInvalid            Key = "forecast.query.end_time_invalid"
	ForecastTimeRangeReversed         Key = "forecast.query.time_range_reversed"
	ForecastModelDetailQueryFailed    Key = "forecast.model.detail_query_failed"
	ForecastModelPageQueryFailed      Key = "forecast.model.page_query_failed"
	ForecastDataDetailQueryFailed     Key = "forecast.data.detail_query_failed"
	ForecastDataListQueryFailed       Key = "forecast.data.list_query_failed"
	ForecastDataStatisticsFailed      Key = "forecast.data.statistics_failed"
	ForecastWeatherQueryFailed        Key = "forecast.weather.query_failed"
	ForecastAccuracyQueryFailed       Key = "forecast.accuracy.query_failed"
)

var businessKeys = [...]Key{
	BalanceCourtsIDRequired,
	BalanceNetworkAreaIDRequired,
	BalanceAreaTypeRequired,
	BalanceAreaIDRequired,
	BalanceManageIDRequired,
	BalanceConfigQueryFailed,
	BalanceHistoryQueryFailed,
	EquipmentQueryParametersInvalid,
	EquipmentListQueryFailed,
	EquipmentDetailQueryFailed,
	BasicHistoryParametersInvalid,
	BasicHistoryIDRequired,
	BasicHistorySubregionRequired,
	BasicHistoryQueryFailed,
	BasicTagGraphIDRequired,
	BasicTagDeviceIDRequired,
	BasicTagGraphQueryFailed,
	BasicTagDeviceQueryFailed,
	FaultRecoveryParametersInvalid,
	FaultRecoveryPageQueryFailed,
	FaultRecoveryExecutingQueryFailed,
	FaultExecuteAutomatic,
	FaultExecuteManual,
	FaultExecuteUnknown,
	GraphQueryParametersInvalid,
	GraphIDRequired,
	GraphIDInvalid,
	GraphNotFound,
	GraphPageQueryFailed,
	GraphListQueryFailed,
	GraphDetailQueryFailed,
	GraphVersionQueryFailed,
	GraphDirectoryQueryFailed,
	GraphStatusNotGenerated,
	GraphStatusCleaning,
	GraphStatusChangingVersion,
	GraphStatusGenerating,
	GraphStatusSucceeded,
	GraphStatusFailed,
	GraphStatusUnknown,
	GraphDrawFeeder,
	GraphDrawLowVoltageAreas,
	GraphDrawSubstation,
	GraphDrawSystem,
	GraphDrawUserLowVoltageAreas,
	GraphDrawFeedLowVoltageAreasUser,
	GraphDrawGeo,
	GraphDrawTie,
	GraphDrawUnknown,
	ForecastQueryParametersInvalid,
	ForecastIDRequired,
	ForecastMonthRequired,
	ForecastMonthInvalid,
	ForecastTimeRequired,
	ForecastStartTimeInvalid,
	ForecastEndTimeInvalid,
	ForecastTimeRangeReversed,
	ForecastModelDetailQueryFailed,
	ForecastModelPageQueryFailed,
	ForecastDataDetailQueryFailed,
	ForecastDataListQueryFailed,
	ForecastDataStatisticsFailed,
	ForecastWeatherQueryFailed,
	ForecastAccuracyQueryFailed,
}

var businessCatalog map[string]map[Key]string

func loadBusinessCatalog() (map[string]map[Key]string, error) {
	loaded := make(map[string]map[Key]string, 2)
	for _, lang := range []string{locale.Chinese, locale.English} {
		data, err := resources.ReadFile("resources/business/" + lang + ".json")
		if err != nil {
			return nil, err
		}
		entries, err := decodeBusiness(data)
		if err != nil {
			return nil, fmt.Errorf("%s business resources: %w", lang, err)
		}
		if err := validateBusiness(entries); err != nil {
			return nil, fmt.Errorf("%s business resources: %w", lang, err)
		}
		loaded[lang] = entries
	}
	return loaded, nil
}

func decodeBusiness(data []byte) (map[Key]string, error) {
	d := json.NewDecoder(bytes.NewReader(data))
	first, err := d.Token()
	if err != nil || first != json.Delim('{') {
		return nil, fmt.Errorf("expected an object")
	}
	entries := make(map[Key]string)
	for d.More() {
		token, err := d.Token()
		if err != nil {
			return nil, err
		}
		name, ok := token.(string)
		if !ok || name == "" || strings.TrimSpace(name) != name {
			return nil, fmt.Errorf("invalid business message key")
		}
		key := Key(name)
		if _, exists := entries[key]; exists {
			return nil, fmt.Errorf("duplicate business message key %q", key)
		}
		var message string
		if err := d.Decode(&message); err != nil {
			return nil, err
		}
		if strings.TrimSpace(message) == "" {
			return nil, fmt.Errorf("empty business message for %q", key)
		}
		entries[key] = message
	}
	if _, err := d.Token(); err != nil {
		return nil, err
	}
	if _, err := d.Token(); err != io.EOF {
		return nil, fmt.Errorf("unexpected trailing business resource data")
	}
	return entries, nil
}

func validateBusiness(entries map[Key]string) error {
	if len(entries) != len(businessKeys) {
		return fmt.Errorf("business resources and declared keys differ")
	}
	for _, key := range businessKeys {
		if strings.TrimSpace(entries[key]) == "" {
			return fmt.Errorf("missing business message %q", key)
		}
	}
	return nil
}

// Business returns the fixed prompt without choosing or changing a numeric code.
func Business(key Key, lang string) (string, bool) {
	if lang != locale.English {
		lang = locale.Chinese
	}
	message, ok := businessCatalog[lang][key]
	return message, ok
}
