package businesstext

import "git.utapp.cn/das-go/internal/pkg/messages"

const (
	AutoBalanceInvalidSOC               messages.Key = "config.alarm.producer.auto_balance.invalid_soc"
	AutoBalanceGridSignalUnavailable    messages.Key = "config.alarm.producer.auto_balance.grid_signal_unavailable"
	AutoBalanceGridConnected            messages.Key = "config.alarm.producer.auto_balance.grid_connected"
	AutoBalanceNoEligibleStorage        messages.Key = "config.alarm.producer.auto_balance.no_eligible_storage"
	SOCMaintenanceGridSignalUnavailable messages.Key = "config.alarm.producer.auto_balance.maintenance_grid_signal_unavailable"
	SOCMaintenanceIslanded              messages.Key = "config.alarm.producer.auto_balance.maintenance_islanded"
)

var autobalanceDefinitions = []messages.BusinessDefinition{
	{Key: AutoBalanceInvalidSOC},
	{Key: AutoBalanceGridSignalUnavailable},
	{Key: AutoBalanceGridConnected},
	{Key: AutoBalanceNoEligibleStorage},
	{Key: SOCMaintenanceGridSignalUnavailable},
	{Key: SOCMaintenanceIslanded},
}
