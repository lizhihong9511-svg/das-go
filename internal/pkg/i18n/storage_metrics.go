package i18n

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"sync/atomic"
	"time"
)

// Only fixed stages and purposes are counted. Text, translation IDs and routes
// never become metric labels, and production does not retain request samples.
var storageStageNames = [...]string{"acquire", "setup", "query", "collect", "apply", "lookup"}
var storageFailureNames = [...]string{"request_cancelled", "read_timeout", "busy_locked", "other"}

type storageTiming struct {
	count  atomic.Uint64
	nanos  atomic.Uint64
	errors atomic.Uint64
}

type storageDiagnostics struct {
	stages               [2][len(storageStageNames)]storageTiming
	failures             [len(storageFailureNames)]atomic.Uint64
	connectionInitCount  atomic.Uint64
	connectionInitErrors atomic.Uint64
	connectionInitNanos  atomic.Uint64
}

type storageObservation struct {
	Purpose string
	Stage   string
	Nanos   uint64
	Err     error
}

type storageObserverContextKey struct{}

// Under load the runtime's cancellation timer may run after the clock deadline.
// A finished query must not become a successful response solely for that reason.
func storageContextError(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if deadline, ok := ctx.Deadline(); ok && !time.Now().Before(deadline) {
		return context.DeadlineExceeded
	}
	return nil
}

// withStorageObserver is used by isolated acceptance tests. No production
// request installs an observer or allocates per-request histogram samples.
func withStorageObserver(ctx context.Context, observe func(storageObservation)) context.Context {
	return context.WithValue(ctx, storageObserverContextKey{}, observe)
}

func (e *Engine) recordStorageStage(ctx context.Context, purpose, stage string, started time.Time, err error) {
	role := 0
	if purpose == "writer" {
		role = 1
	}
	nanos := uint64(time.Since(started))
	for i, name := range storageStageNames {
		if name == stage {
			counter := &e.storageMetrics.stages[role][i]
			counter.count.Add(1)
			counter.nanos.Add(nanos)
			if err != nil {
				counter.errors.Add(1)
			}
			break
		}
	}
	if observe, ok := ctx.Value(storageObserverContextKey{}).(func(storageObservation)); ok && observe != nil {
		observe(storageObservation{Purpose: purpose, Stage: stage, Nanos: nanos, Err: err})
	}
}

func (e *Engine) recordReadFailure(parent context.Context, err error) {
	if err == nil {
		return
	}
	category := storageFailureClass(err)
	if parent.Err() != nil {
		category = "request_cancelled"
	}
	for i, name := range storageFailureNames {
		if category == name {
			e.storageMetrics.failures[i].Add(1)
			return
		}
	}
}

type storagePoolStatus struct {
	MaxOpen   int   `json:"maxOpen"`
	Open      int   `json:"open"`
	InUse     int   `json:"inUse"`
	Idle      int   `json:"idle"`
	WaitCount int64 `json:"waitCount"`
	WaitNanos int64 `json:"waitNanos"`
}

func storagePoolStats(pool *sql.DB) storagePoolStatus {
	if pool == nil {
		return storagePoolStatus{}
	}
	s := pool.Stats()
	return storagePoolStatus{MaxOpen: s.MaxOpenConnections, Open: s.OpenConnections, InUse: s.InUse, Idle: s.Idle, WaitCount: s.WaitCount, WaitNanos: int64(s.WaitDuration)}
}

func (e *Engine) storageStatus() map[string]any {
	roles := make(map[string]any, 2)
	for role, purpose := range []string{"response", "writer"} {
		stages := make(map[string]any, len(storageStageNames))
		for i, name := range storageStageNames {
			counter := &e.storageMetrics.stages[role][i]
			stages[name] = map[string]uint64{"count": counter.count.Load(), "nanos": counter.nanos.Load(), "errors": counter.errors.Load()}
		}
		roles[purpose] = stages
	}
	failures := make(map[string]uint64, len(storageFailureNames))
	for i, name := range storageFailureNames {
		failures[name] = e.storageMetrics.failures[i].Load()
	}
	var writer *sql.DB
	if e.db != nil {
		writer, _ = e.db.DB()
	}
	var reader *sql.DB
	if e.readPool != nil {
		reader = e.readPool.sql
	}
	return map[string]any{
		"readPoolEnabled": reader != nil, "reader": storagePoolStats(reader), "writer": storagePoolStats(writer),
		"stages": roles, "readFailures": failures,
		"connectionInitCount":  e.storageMetrics.connectionInitCount.Load(),
		"connectionInitErrors": e.storageMetrics.connectionInitErrors.Load(),
		"connectionInitNanos":  e.storageMetrics.connectionInitNanos.Load(),
	}
}

// Avoid accidentally reporting a technical error string as a metric label.
func storageFailureClass(err error) string {
	if err == nil {
		return ""
	}
	if errors.Is(err, context.Canceled) {
		return "request_cancelled"
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "read_timeout"
	}
	if rulePublicationBusy(err) || strings.Contains(strings.ToLower(err.Error()), "database is locked") {
		return "busy_locked"
	}
	return "other"
}
