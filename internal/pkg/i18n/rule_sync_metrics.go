package i18n

import (
	"context"
	"errors"
	"log"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
)

var ruleSyncResults = [...]string{"updated", "not_modified", "error"}
var ruleSyncReasons = [...]string{"timeout", "cancelled", "network", "catalog_changed", "rule_version_changed", "invalid_response", "unauthorized", "forbidden", "unavailable", "other"}

type ruleSyncMetricTotals struct {
	results      map[string]uint64
	failures     map[string]uint64
	lastSuccess  int64
	lastFailures map[string]int64
}

// The process collector retains only scalar totals per service. It never holds
// a diagnostics instance or an engine callback after an instance is closed.
type ruleSyncMetricsCollector struct {
	mu     sync.Mutex
	totals map[string]*ruleSyncMetricTotals
	descs  [4]*prometheus.Desc
}

func newRuleSyncMetricsCollector() *ruleSyncMetricsCollector {
	return &ruleSyncMetricsCollector{totals: make(map[string]*ruleSyncMetricTotals), descs: [4]*prometheus.Desc{
		prometheus.NewDesc("das_i18n_rule_sync_attempts_total", "Rule synchronization attempts by fixed result.", []string{"service", "result"}, nil),
		prometheus.NewDesc("das_i18n_rule_sync_failures_total", "Failed rule synchronization attempts by fixed reason.", []string{"service", "reason"}, nil),
		prometheus.NewDesc("das_i18n_rule_sync_last_success_timestamp_seconds", "Unix time of the last successful rule synchronization, including not-modified checks.", []string{"service"}, nil),
		prometheus.NewDesc("das_i18n_rule_sync_last_failure_timestamp_seconds", "Unix time of the last failed rule synchronization by fixed reason.", []string{"service", "reason"}, nil),
	}}
}

var processRuleSyncMetrics = newRuleSyncMetricsCollector()
var registerRuleSyncMetrics sync.Once

func (c *ruleSyncMetricsCollector) Describe(out chan<- *prometheus.Desc) {
	for _, desc := range c.descs {
		out <- desc
	}
}

func (c *ruleSyncMetricsCollector) Collect(out chan<- prometheus.Metric) {
	c.mu.Lock()
	totals := make(map[string]ruleSyncMetricTotals, len(c.totals))
	for service, original := range c.totals {
		copy := *original
		copy.results, copy.failures, copy.lastFailures = make(map[string]uint64), make(map[string]uint64), make(map[string]int64)
		for result, count := range original.results {
			copy.results[result] = count
		}
		for reason, count := range original.failures {
			copy.failures[reason] = count
		}
		for reason, at := range original.lastFailures {
			copy.lastFailures[reason] = at
		}
		totals[service] = copy
	}
	c.mu.Unlock()
	for service, values := range totals {
		for _, result := range ruleSyncResults {
			out <- prometheus.MustNewConstMetric(c.descs[0], prometheus.CounterValue, float64(values.results[result]), service, result)
		}
		out <- prometheus.MustNewConstMetric(c.descs[2], prometheus.GaugeValue, float64(values.lastSuccess), service)
		for _, reason := range ruleSyncReasons {
			out <- prometheus.MustNewConstMetric(c.descs[1], prometheus.CounterValue, float64(values.failures[reason]), service, reason)
			out <- prometheus.MustNewConstMetric(c.descs[3], prometheus.GaugeValue, float64(values.lastFailures[reason]), service, reason)
		}
	}
}

type ruleSyncDiagnostics struct {
	mu                  sync.Mutex
	service             string
	collector           *ruleSyncMetricsCollector
	results             map[string]uint64
	failures            map[string]uint64
	consecutiveFailures uint64
	lastSuccessAt       int64
	lastFailureAt       int64
	lastFailureReason   string
	logWindows          map[string]usageLogWindow
	readyLogs           map[string]uint64
	wake                chan struct{}
	stop                chan struct{}
	done                chan struct{}
	workerStarted       bool
	closed              bool
	now                 func() time.Time
	logf                func(string, ...any)
}

func newRuleSyncDiagnostics(service string) *ruleSyncDiagnostics {
	registerRuleSyncMetrics.Do(func() { prometheus.MustRegister(processRuleSyncMetrics) })
	return processRuleSyncMetrics.newDiagnostics(service)
}

func (c *ruleSyncMetricsCollector) newDiagnostics(service string) *ruleSyncDiagnostics {
	d := &ruleSyncDiagnostics{service: service, collector: c, results: make(map[string]uint64), failures: make(map[string]uint64), logWindows: make(map[string]usageLogWindow), readyLogs: make(map[string]uint64), wake: make(chan struct{}, 1), stop: make(chan struct{}), done: make(chan struct{}), now: time.Now, logf: log.Printf}
	c.mu.Lock()
	if c.totals[service] == nil {
		c.totals[service] = &ruleSyncMetricTotals{results: make(map[string]uint64), failures: make(map[string]uint64), lastFailures: make(map[string]int64)}
	}
	c.mu.Unlock()
	return d
}

func ruleSyncFailureReason(err error) string {
	if errors.Is(err, context.DeadlineExceeded) {
		return "timeout"
	}
	if errors.Is(err, context.Canceled) {
		return "cancelled"
	}
	var protocol *SharedError
	if errors.As(err, &protocol) {
		switch protocol.Code {
		case "TRANSPORT_UNAVAILABLE":
			return "network"
		case "CATALOG_CHANGED":
			return "catalog_changed"
		case "RULE_VERSION_CHANGED":
			return "rule_version_changed"
		case "INVALID_RESPONSE":
			return "invalid_response"
		}
		switch {
		case protocol.Status == 401:
			return "unauthorized"
		case protocol.Status == 403:
			return "forbidden"
		case protocol.Status >= 500:
			return "unavailable"
		}
	}
	return "other"
}

func (d *ruleSyncDiagnostics) record(result string, err error) {
	reason := ""
	if err != nil || (result != "updated" && result != "not_modified") {
		result, reason = "error", ruleSyncFailureReason(err)
	}
	d.mu.Lock()
	if d.closed {
		d.mu.Unlock()
		return
	}
	now := d.now()
	d.results[result]++
	if result == "error" {
		d.failures[reason]++
		d.consecutiveFailures++
		d.lastFailureAt, d.lastFailureReason = now.Unix(), reason
		window := d.logWindows[reason]
		window.count++
		if window.last.IsZero() || now.Sub(window.last) >= time.Minute {
			d.readyLogs[reason] += window.count
			window.last, window.count = now, 0
			if !d.workerStarted {
				d.workerStarted = true
				go d.logLoop()
			}
			select {
			case d.wake <- struct{}{}:
			default:
			}
		}
		d.logWindows[reason] = window
	} else {
		d.lastSuccessAt, d.consecutiveFailures = now.Unix(), 0
	}
	d.mu.Unlock()
	d.collector.mu.Lock()
	totals := d.collector.totals[d.service]
	totals.results[result]++
	if result == "error" {
		totals.failures[reason]++
		totals.lastFailures[reason] = max(totals.lastFailures[reason], now.Unix())
	} else {
		totals.lastSuccess = max(totals.lastSuccess, now.Unix())
	}
	d.collector.mu.Unlock()
}

func (d *ruleSyncDiagnostics) logLoop() {
	defer close(d.done)
	for {
		select {
		case <-d.stop:
			d.emitLogs(true)
			return
		case <-d.wake:
			d.emitLogs(false)
		}
	}
}

func (d *ruleSyncDiagnostics) emitLogs(final bool) {
	d.mu.Lock()
	if final {
		for reason, window := range d.logWindows {
			d.readyLogs[reason] += window.count
		}
		d.logWindows = nil
	}
	ready := d.readyLogs
	d.readyLogs = make(map[string]uint64)
	d.mu.Unlock()
	for reason, count := range ready {
		if count > 0 {
			d.logf("国际化规则同步失败汇总 service=%s reason=%s count=%d", d.service, reason, count)
		}
	}
}

func (d *ruleSyncDiagnostics) status(enabled bool, bindings int, interval time.Duration, version string) gin.H {
	d.mu.Lock()
	defer d.mu.Unlock()
	results, failures := make(map[string]uint64), make(map[string]uint64)
	var attempts uint64
	for _, result := range ruleSyncResults {
		results[result] = d.results[result]
		attempts += d.results[result]
	}
	for _, reason := range ruleSyncReasons {
		failures[reason] = d.failures[reason]
	}
	return gin.H{"enabled": enabled, "bindings": bindings, "intervalSeconds": interval.Seconds(), "version": version, "refreshCount": attempts, "results": results, "failures": d.results["error"], "failuresByReason": failures, "consecutiveFailures": d.consecutiveFailures, "lastSuccessAt": d.lastSuccessAt, "lastFailureAt": d.lastFailureAt, "lastFailureReason": d.lastFailureReason}
}

func (d *ruleSyncDiagnostics) close() {
	d.mu.Lock()
	if !d.closed {
		d.closed = true
		close(d.stop)
	}
	started := d.workerStarted
	d.mu.Unlock()
	if started {
		<-d.done
	}
}
