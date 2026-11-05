package i18n

import (
	"context"
	"sync/atomic"
	"time"
)

// Fixed labels only: no source text, IDs, routes or per-request samples are
// stored in production metrics.
var modelStageNames = [...]string{"queue", "precheck", "http", "save", "reread"}

type modelStageTiming struct {
	count  atomic.Uint64
	nanos  atomic.Uint64
	errors atomic.Uint64
}

type modelDiagnostics struct {
	stages [len(modelStageNames)]modelStageTiming
}

type modelObservation struct {
	Stage string
	Nanos uint64
	Err   error
}

type modelObserverContextKey struct{}

// withModelObserver is solely for isolated acceptance tooling. Callbacks may
// execute concurrently and must remain safe until their shared jobs complete.
func withModelObserver(ctx context.Context, observe func(modelObservation)) context.Context {
	return context.WithValue(ctx, modelObserverContextKey{}, observe)
}

func (m *synchronousModel) recordStage(ctx context.Context, stage string, started time.Time, err error) {
	nanos := uint64(time.Since(started))
	for i, name := range modelStageNames {
		if name == stage {
			counter := &m.metrics.stages[i]
			counter.count.Add(1)
			counter.nanos.Add(nanos)
			if err != nil {
				counter.errors.Add(1)
			}
			break
		}
	}
	// Retain the legacy cumulative fields, now including canceled queue waits.
	switch stage {
	case "queue":
		m.queueNanos.Add(nanos)
	case "http":
		m.modelNanos.Add(nanos)
	case "save":
		m.saveNanos.Add(nanos)
	}
	if observe, ok := ctx.Value(modelObserverContextKey{}).(func(modelObservation)); ok && observe != nil {
		observe(modelObservation{Stage: stage, Nanos: nanos, Err: err})
	}
}

func (m *modelDiagnostics) status() map[string]any {
	stages := make(map[string]any, len(modelStageNames))
	for i, name := range modelStageNames {
		counter := &m.stages[i]
		stages[name] = map[string]uint64{"count": counter.count.Load(), "nanos": counter.nanos.Load(), "errors": counter.errors.Load()}
	}
	return stages
}
