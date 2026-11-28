package businesstext

import "git.utapp.cn/das-go/internal/pkg/messages"

const (
	BlackStartMicrogridRequired      messages.Key = "config.alarm.producer.black_start.microgrid_required"
	BlackStartFeederRequired         messages.Key = "config.alarm.producer.black_start.feeder_required"
	GridConnectionControllerRequired messages.Key = "config.alarm.producer.black_start.grid_controller_required"
	GridConnectionMicrogridRequired  messages.Key = "config.alarm.producer.black_start.grid_microgrid_required"
	GridConnectionFeederRequired     messages.Key = "config.alarm.producer.black_start.grid_feeder_required"
	BlackStartPointFallback          messages.Key = "config.alarm.producer.black_start.point_fallback"
)

var blackstartDefinitions = []messages.BusinessDefinition{
	{Key: BlackStartMicrogridRequired},
	{Key: BlackStartFeederRequired},
	{Key: GridConnectionControllerRequired},
	{Key: GridConnectionMicrogridRequired},
	{Key: GridConnectionFeederRequired},
	{Key: BlackStartPointFallback},
}
