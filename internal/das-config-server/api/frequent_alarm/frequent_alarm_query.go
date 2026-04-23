package frequent_alarm

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_frequent_alarm"
)

type PageResult struct {
	Records []t_frequent_alarm.TFrequentAlarm `json:"records"`
	Page    int                               `json:"page"`
	Size    int                               `json:"size"`
	Total   int64                             `json:"total"`
}
