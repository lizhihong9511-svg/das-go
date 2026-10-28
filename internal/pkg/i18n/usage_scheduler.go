package i18n

import (
	"context"
	"errors"
	"math/rand/v2"
	"sync"
	"sync/atomic"
	"time"
)

const usageFlushThreshold = 2000

type usageScheduleOptions struct {
	interval, budget, retryBase, retryMax, permanentRetry time.Duration
	jitter                                                func(time.Duration) time.Duration
}

// One worker owns the retry timer. Notifications cannot bypass backoff, and
// the buffer keeps in-flight identities until their acknowledgement succeeds.
type usageScheduler struct {
	wake    chan struct{}
	flushMu sync.Mutex
	pending func() int
	flush   func(context.Context) error
	diag    *usageDiagnostics
	role    string
	options usageScheduleOptions
}

func newUsageScheduler(service, role string, pending func() int, flush func(context.Context) error, dropped *atomic.Uint64) *usageScheduler {
	return &usageScheduler{
		wake: make(chan struct{}, 1), pending: pending, flush: flush, role: role,
		diag: newUsageDiagnostics(service, role, pending, dropped),
		options: usageScheduleOptions{
			interval: 5 * time.Minute, budget: 2 * time.Second,
			retryBase: time.Second, retryMax: 30 * time.Second, permanentRetry: 5 * time.Minute,
			jitter: func(d time.Duration) time.Duration { return time.Duration(float64(d) * (0.8 + rand.Float64()*0.4)) },
		},
	}
}

func (s *usageScheduler) signal() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

func (s *usageScheduler) submit(ctx context.Context) error {
	s.flushMu.Lock()
	defer s.flushMu.Unlock()
	if s.pending() == 0 {
		return nil
	}
	err := s.flush(ctx)
	if err != nil {
		reason, _ := classifyUsageFailure(err, s.role)
		s.diag.failure(reason)
	} else {
		s.diag.success()
	}
	return err
}

func classifyUsageFailure(err error, role string) (string, bool) {
	if errors.Is(err, context.DeadlineExceeded) {
		return "timeout", false
	}
	if errors.Is(err, context.Canceled) {
		return "shutdown", false
	}
	var protocol *SharedError
	if errors.As(err, &protocol) {
		switch protocol.Code {
		case "USAGE_ACK_MISSING":
			return "ack_missing", true
		case "USAGE_ACK_INVALID":
			return "ack_invalid", true
		case "USAGE_QUEUE_FULL":
			return "queue_full", false
		case "INVALID_RESPONSE":
			return "protocol", true
		}
		if protocol.Status == 400 {
			return "bad_request", true
		}
		if protocol.Status == 403 {
			return "forbidden", true
		}
	}
	if role == "provider" {
		return "database", false
	}
	return "network", false
}

func (s *usageScheduler) run(ctx context.Context) {
	ticker := time.NewTicker(s.options.interval)
	defer ticker.Stop()
	var retry *time.Timer
	var retryC <-chan time.Time
	defer func() {
		if retry != nil {
			retry.Stop()
		}
	}()
	delay := s.options.retryBase
	for {
		// During backoff keep at most one queued notification instead of
		// repeatedly consuming hot-response wakeups that cannot submit yet.
		var wakeC <-chan struct{} = s.wake
		if retryC != nil {
			wakeC = nil
		}
		select {
		case <-ctx.Done():
			return
		case <-s.diag.logWake:
			// Observations only queue a bounded log summary. Even logging I/O
			// stays off the successful response path and cannot bypass backoff.
			s.diag.emitLogs()
			continue
		case <-wakeC:
		case <-ticker.C:
			if retryC != nil {
				continue
			}
		case <-retryC:
			retryC = nil
		}
		if ctx.Err() != nil {
			return
		}
		if s.pending() == 0 {
			delay = s.options.retryBase
			continue
		}
		attempt, cancel := context.WithTimeout(ctx, s.options.budget)
		err := s.submit(attempt)
		cancel()
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			_, permanent := classifyUsageFailure(err, s.role)
			wait := delay
			if permanent {
				wait = s.options.permanentRetry
			} else {
				delay *= 2
				if delay > s.options.retryMax {
					delay = s.options.retryMax
				}
				if s.options.jitter != nil {
					wait = s.options.jitter(wait)
				}
			}
			retry = time.NewTimer(wait)
			retryC = retry.C
			continue
		}
		delay = s.options.retryBase
		if s.pending() >= usageFlushThreshold {
			s.signal()
		}
	}
}
