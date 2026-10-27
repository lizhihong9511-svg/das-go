package i18n

import (
	"log"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
)

// Reasons are bounded independently of remote errors, translation IDs and text.
var usageFailureReasons = [...]string{"timeout", "network", "database", "queue_full", "ack_missing", "ack_invalid", "bad_request", "forbidden", "protocol", "shutdown", "other"}

type usageMetricLabels struct{ service, role string }
type usageMetricTotals struct {
	dropped, rejectedBatches, rejectedItems, ackFailures uint64
	failures                                             map[string]uint64
	lastSuccess                                          int64
	lastFailures                                         map[string]int64
}

type usageMetricsCollector struct {
	mu     sync.Mutex
	active map[*usageDiagnostics]struct{}
	totals map[usageMetricLabels]*usageMetricTotals
	descs  [8]*prometheus.Desc
}

func newUsageMetricsCollector() *usageMetricsCollector {
	c := &usageMetricsCollector{active: make(map[*usageDiagnostics]struct{}), totals: make(map[usageMetricLabels]*usageMetricTotals)}
	for i, item := range []struct {
		name, help string
		reason     bool
	}{
		{"pending", "Distinct translation usage IDs awaiting submission, including in-flight IDs.", false},
		{"dropped_events_total", "Local observations dropped because the pending buffer is full.", false},
		{"rejected_batches_total", "Incoming usage batches rejected because the provider buffer is full.", false},
		{"rejected_items_total", "Distinct usage IDs in rejected incoming batches; the consumer retains them.", false},
		{"flush_failures_total", "Failed usage submission or SQLite flush rounds by fixed reason.", true},
		{"ack_failures_total", "Missing or invalid usage reception acknowledgments.", false},
		{"last_success_timestamp_seconds", "Unix time of the most recent successful usage submission or SQLite flush.", false},
		{"last_failure_timestamp_seconds", "Unix time of the most recent failed usage round by fixed reason.", true},
	} {
		labels := []string{"service", "role"}
		if item.reason {
			labels = append(labels, "reason")
		}
		c.descs[i] = prometheus.NewDesc("das_i18n_usage_"+item.name, item.help, labels, nil)
	}
	return c
}

var processUsageMetrics = newUsageMetricsCollector()
var registerUsageMetrics sync.Once

func (c *usageMetricsCollector) Describe(out chan<- *prometheus.Desc) {
	for _, desc := range c.descs {
		out <- desc
	}
}

func (c *usageMetricsCollector) Collect(out chan<- prometheus.Metric) {
	c.mu.Lock()
	active := make([]*usageDiagnostics, 0, len(c.active))
	for d := range c.active {
		active = append(active, d)
	}
	totals := make(map[usageMetricLabels]usageMetricTotals, len(c.totals))
	for labels, original := range c.totals {
		copy := *original
		copy.failures, copy.lastFailures = make(map[string]uint64), make(map[string]int64)
		for reason, count := range original.failures {
			copy.failures[reason] = count
		}
		for reason, at := range original.lastFailures {
			copy.lastFailures[reason] = at
		}
		totals[labels] = copy
	}
	c.mu.Unlock()
	// Pending callbacks may lock a usage buffer. Never call them under a
	// collector or diagnostics lock, including when scrapes race with Close.
	pending := make(map[usageMetricLabels]int)
	for _, d := range active {
		pending[d.labels] += d.pendingCount()
	}
	for labels, t := range totals {
		values := []float64{float64(pending[labels]), float64(t.dropped), float64(t.rejectedBatches), float64(t.rejectedItems), 0, float64(t.ackFailures), float64(t.lastSuccess)}
		for i, value := range values {
			if i == 4 {
				continue
			}
			kind := prometheus.CounterValue
			if i == 0 || i == 6 {
				kind = prometheus.GaugeValue
			}
			out <- prometheus.MustNewConstMetric(c.descs[i], kind, value, labels.service, labels.role)
		}
		for _, reason := range usageFailureReasons {
			out <- prometheus.MustNewConstMetric(c.descs[4], prometheus.CounterValue, float64(t.failures[reason]), labels.service, labels.role, reason)
			out <- prometheus.MustNewConstMetric(c.descs[7], prometheus.GaugeValue, float64(t.lastFailures[reason]), labels.service, labels.role, reason)
		}
	}
}

type usageLogWindow struct {
	last  time.Time
	count uint64
}
type usageLogNotice struct {
	reason string
	count  uint64
}

// Each diagnostics instance owns its runtime counters. The process collector
// keeps only cumulative scalar totals after Close, never the engine callbacks.
type usageDiagnostics struct {
	mu                sync.Mutex
	labels            usageMetricLabels
	collector         *usageMetricsCollector
	pending           func() int
	dropped           *atomic.Uint64
	rejectedBatches   uint64
	rejectedItems     uint64
	flushFailures     uint64
	ackFailures       uint64
	failures          map[string]uint64
	lastSuccessAt     int64
	lastFailureAt     int64
	lastFailureReason string
	logWindows        map[string]usageLogWindow
	readyLogs         map[string]uint64
	logWake           chan struct{}
	closed            bool
	now               func() time.Time
	logf              func(string, ...any)
}

func newUsageDiagnostics(service, role string, pending func() int, dropped *atomic.Uint64) *usageDiagnostics {
	registerUsageMetrics.Do(func() { prometheus.MustRegister(processUsageMetrics) })
	return processUsageMetrics.newDiagnostics(service, role, pending, dropped)
}

func (c *usageMetricsCollector) newDiagnostics(service, role string, pending func() int, dropped *atomic.Uint64) *usageDiagnostics {
	if role != "provider" && role != "consumer" {
		role = "other"
	}
	if dropped == nil {
		dropped = &atomic.Uint64{}
	}
	d := &usageDiagnostics{labels: usageMetricLabels{service, role}, collector: c, pending: pending, dropped: dropped, failures: make(map[string]uint64), logWindows: make(map[string]usageLogWindow), readyLogs: make(map[string]uint64), logWake: make(chan struct{}, 1), now: time.Now, logf: log.Printf}
	c.mu.Lock()
	c.active[d] = struct{}{}
	if c.totals[d.labels] == nil {
		c.totals[d.labels] = &usageMetricTotals{failures: make(map[string]uint64), lastFailures: make(map[string]int64)}
	}
	c.mu.Unlock()
	return d
}

func usageFailureReason(reason string) string {
	for _, allowed := range usageFailureReasons {
		if allowed == reason {
			return reason
		}
	}
	return "other"
}

func (d *usageDiagnostics) failure(reason string) {
	reason = usageFailureReason(reason)
	d.mu.Lock()
	if d.closed {
		d.mu.Unlock()
		return
	}
	now := d.now()
	d.flushFailures++
	d.failures[reason]++
	d.lastFailureAt, d.lastFailureReason = now.Unix(), reason
	ack := reason == "ack_missing" || reason == "ack_invalid"
	if ack {
		d.ackFailures++
	}
	d.noticeLocked(now, reason, 1)
	d.mu.Unlock()
	d.collector.mu.Lock()
	t := d.collector.totals[d.labels]
	t.failures[reason]++
	t.lastFailures[reason] = max(t.lastFailures[reason], now.Unix())
	if ack {
		t.ackFailures++
	}
	d.collector.mu.Unlock()
}

func (d *usageDiagnostics) success() {
	d.mu.Lock()
	if d.closed {
		d.mu.Unlock()
		return
	}
	at := d.now().Unix()
	d.lastSuccessAt = at
	d.mu.Unlock()
	d.collector.mu.Lock()
	t := d.collector.totals[d.labels]
	t.lastSuccess = max(t.lastSuccess, at)
	d.collector.mu.Unlock()
}

// drop replaces the caller's usageDropped.Add, rather than counting it twice.
func (d *usageDiagnostics) drop(n uint64) {
	if n == 0 {
		return
	}
	d.mu.Lock()
	if d.closed {
		d.mu.Unlock()
		return
	}
	d.dropped.Add(n)
	d.noticeLocked(d.now(), "buffer_full", n)
	d.mu.Unlock()
	d.collector.mu.Lock()
	d.collector.totals[d.labels].dropped += n
	d.collector.mu.Unlock()
}

func (d *usageDiagnostics) reject(items int) {
	if items <= 0 {
		return
	}
	d.mu.Lock()
	if d.closed {
		d.mu.Unlock()
		return
	}
	d.rejectedBatches++
	d.rejectedItems += uint64(items)
	d.noticeLocked(d.now(), "queue_full", 1)
	d.mu.Unlock()
	d.collector.mu.Lock()
	t := d.collector.totals[d.labels]
	t.rejectedBatches++
	t.rejectedItems += uint64(items)
	d.collector.mu.Unlock()
}

func (d *usageDiagnostics) noticeLocked(now time.Time, reason string, n uint64) {
	window := d.logWindows[reason]
	window.count += n
	if window.last.IsZero() || now.Sub(window.last) >= time.Minute {
		d.readyLogs[reason] += window.count
		window.last, window.count = now, 0
		// The request path only updates bounded memory and signals a worker.
		// Slow log output never runs here and repeated events do not wake it.
		select {
		case d.logWake <- struct{}{}:
		default:
		}
	}
	d.logWindows[reason] = window
}

func (d *usageDiagnostics) emitLogs() {
	d.mu.Lock()
	ready := d.readyLogs
	if !d.closed {
		d.readyLogs = make(map[string]uint64)
	}
	d.mu.Unlock()
	for reason, count := range ready {
		d.logNotice(usageLogNotice{reason, count})
	}
}

func (d *usageDiagnostics) logNotice(notice usageLogNotice) {
	if notice.count > 0 {
		d.logf("国际化使用记录事件汇总 service=%s role=%s reason=%s count=%d", d.labels.service, d.labels.role, notice.reason, notice.count)
	}
}

func (d *usageDiagnostics) pendingCount() int {
	d.mu.Lock()
	pending, closed := d.pending, d.closed
	d.mu.Unlock()
	if closed || pending == nil {
		return 0
	}
	return pending()
}

func (d *usageDiagnostics) status() gin.H {
	d.mu.Lock()
	failures := make(map[string]uint64, len(usageFailureReasons))
	for _, reason := range usageFailureReasons {
		failures[reason] = d.failures[reason]
	}
	status := gin.H{"droppedEvents": d.dropped.Load(), "rejectedBatches": d.rejectedBatches, "rejectedItems": d.rejectedItems, "flushFailures": d.flushFailures, "ackFailures": d.ackFailures, "failuresByReason": failures, "lastSuccessAt": d.lastSuccessAt, "lastFailureAt": d.lastFailureAt, "lastFailureReason": d.lastFailureReason}
	d.mu.Unlock()
	status["pending"] = d.pendingCount()
	return status
}

func (d *usageDiagnostics) close() {
	d.mu.Lock()
	if d.closed {
		d.mu.Unlock()
		return
	}
	d.closed, d.pending = true, nil
	// Flush suppressed summaries at shutdown; runtime logs remain limited to
	// one line per instance/reason/minute regardless of observation volume.
	for reason, window := range d.logWindows {
		if window.count > 0 {
			d.readyLogs[reason] += window.count
		}
	}
	ready := d.readyLogs
	d.readyLogs = nil
	d.logWindows = nil
	d.mu.Unlock()
	d.collector.mu.Lock()
	delete(d.collector.active, d)
	d.collector.mu.Unlock()
	for reason, count := range ready {
		d.logNotice(usageLogNotice{reason, count})
	}
}
