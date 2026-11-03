package history_store

import (
	"errors"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/options"
)

// ErrExpiredPartition is permanent: retrying must not recreate retired data.
var ErrExpiredPartition = errors.New("历史记录所属分区已超过保留期限")
var ErrStoreClosed = errors.New("历史存储已关闭")

type retentionPolicy struct {
	enabled bool
	months  int
}

func newRetentionPolicy(cfg options.HistoryRetentionConfig) (retentionPolicy, error) {
	if err := cfg.Validate(); err != nil {
		return retentionPolicy{}, err
	}
	return retentionPolicy{enabled: cfg.Enabled, months: cfg.KeepMonths()}, nil
}

// cutoff uses local calendar months, clamping month-end dates rather than
// normalizing e.g. February 29 into March. Midnight keeps at least N months.
func (p retentionPolicy) cutoff(now time.Time) time.Time {
	year, month, day := now.Date()
	months := int64(year)*12 + int64(month) - 1 - int64(p.months)
	if months < 12 {
		return time.Date(1, 1, 1, 0, 0, 0, 0, now.Location())
	}
	year, month = int(months/12), time.Month(months%12+1)
	lastDay := time.Date(year, month+1, 0, 0, 0, 0, 0, now.Location()).Day()
	if day > lastDay {
		day = lastDay
	}
	return time.Date(year, month, day, 0, 0, 0, 0, now.Location())
}
