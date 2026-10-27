package i18n

import (
	"context"
	"time"

	"gorm.io/gorm"
)

const maxPendingUsage = 10000

func (e *Engine) recordUsage(ids []uint64, at time.Time) {
	e.usageMu.Lock()
	if e.usageStopped {
		e.usageMu.Unlock()
		return
	}
	var dropped uint64
	for _, id := range ids {
		if id == 0 {
			continue
		}
		old, exists := e.usage[id]
		if !exists && len(e.usage) >= maxPendingUsage {
			dropped++
			continue
		}
		if at.After(old) {
			e.usage[id] = at
		}
	}
	pending := len(e.usage)
	e.usageMu.Unlock()
	if dropped > 0 {
		e.usageRunner.diag.drop(dropped)
	}
	if pending >= usageFlushThreshold {
		e.usageRunner.signal()
	}
}

func (e *Engine) usageLoop() {
	e.usageRunner.run(e.ctx)
}

func (e *Engine) pendingUsage() int {
	e.usageMu.Lock()
	defer e.usageMu.Unlock()
	return len(e.usage)
}

// acceptUsage is all-or-nothing: a 204 must never acknowledge dropped IDs.
func (e *Engine) acceptUsage(used map[uint64]time.Time) error {
	e.usageMu.Lock()
	if e.usageStopped {
		e.usageMu.Unlock()
		return sharedError(503, "USAGE_UNAVAILABLE")
	}
	additional := 0
	for id := range used {
		if _, exists := e.usage[id]; !exists {
			additional++
		}
	}
	if len(e.usage)+additional > maxPendingUsage {
		e.usageMu.Unlock()
		e.usageRunner.diag.reject(len(used))
		e.usageRunner.signal()
		return sharedError(503, "USAGE_QUEUE_FULL")
	}
	for id, at := range used {
		if at.After(e.usage[id]) {
			e.usage[id] = at
		}
	}
	e.usageMu.Unlock()
	// Remote consumers already aggregated their observations. Do not add a
	// second five-minute delay at the provider.
	e.usageRunner.signal()
	return nil
}

func (e *Engine) flushUsage(ctx context.Context) error {
	return e.usageRunner.submit(ctx)
}

func (e *Engine) persistUsage(ctx context.Context) error {
	e.usageMu.Lock()
	batch := make(map[uint64]time.Time, len(e.usage))
	for id, at := range e.usage {
		batch[id] = at
	}
	e.usageMu.Unlock()
	// At most 200 identities in one statement; GORM UpdateColumns deliberately
	// bypasses UpdatedAt hooks and does not change the internal content version.
	for len(batch) > 0 {
		if err := ctx.Err(); err != nil {
			return err
		}
		part := make(map[uint64]time.Time)
		ids := make([]uint64, 0, 200)
		for id, at := range batch {
			part[id] = at
			ids = append(ids, id)
			delete(batch, id)
			if len(ids) == 200 {
				break
			}
		}
		query := "CASE id"
		args := make([]any, 0, len(ids)*4)
		for _, id := range ids {
			query += " WHEN ? THEN CASE WHEN last_used_at IS NULL OR last_used_at < ? THEN ? ELSE last_used_at END"
			args = append(args, id, part[id], part[id])
		}
		query += " ELSE last_used_at END"
		if err := e.translationConnection(ctx, func(db *gorm.DB) error {
			return db.Model(&Translation{}).Where("id IN ?", ids).UpdateColumn("last_used_at", gorm.Expr(query, args...)).Error
		}); err != nil {
			return err
		}
		e.usageMu.Lock()
		for id, at := range part {
			if !e.usage[id].After(at) {
				delete(e.usage, id)
			}
		}
		e.usageMu.Unlock()
	}
	return nil
}
