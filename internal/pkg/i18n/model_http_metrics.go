package i18n

import (
	"sync"

	"github.com/prometheus/client_golang/prometheus"
)

type modelTransportDiagnostics interface {
	ModelTransportDiagnostics() map[string]any
}

var modelHTTPReasons = [...]string{"local_validation", "capability", "invalid_output", "cancelled", "timeout", "rate_limited", "http_error", "server_error", "network", "unknown"}

type modelHTTPSource struct {
	service string
	source  modelTransportDiagnostics
}

type modelHTTPTotals struct {
	requests, failures float64
	reasons            map[string]float64
}

type modelHTTPCollector struct {
	mu      sync.Mutex
	active  map[*modelHTTPSource]struct{}
	retired map[string]*modelHTTPTotals
	descs   [6]*prometheus.Desc
}

func newModelHTTPCollector() *modelHTTPCollector {
	c := &modelHTTPCollector{active: make(map[*modelHTTPSource]struct{}), retired: make(map[string]*modelHTTPTotals)}
	for i, name := range []string{"in_flight", "waiting", "limit", "requests_total", "failures_total", "failures_by_reason_total"} {
		labels := []string{"service", "role"}
		if i == 5 {
			labels = append(labels, "reason")
		}
		c.descs[i] = prometheus.NewDesc("das_i18n_model_http_"+name, "Model HTTP transport "+name+"; separate from translation batch counters.", labels, nil)
	}
	return c
}

var processModelHTTPMetrics = newModelHTTPCollector()
var registerModelHTTPMetrics sync.Once

func registerModelHTTPDiagnostics(service string, translator Translator) func() {
	d, ok := translator.(modelTransportDiagnostics)
	if !ok {
		return nil
	}
	registerModelHTTPMetrics.Do(func() { prometheus.MustRegister(processModelHTTPMetrics) })
	return processModelHTTPMetrics.attach(service, d)
}

func (c *modelHTTPCollector) attach(service string, d modelTransportDiagnostics) func() {
	source := &modelHTTPSource{service: service, source: d}
	c.mu.Lock()
	c.active[source] = struct{}{}
	if c.retired[service] == nil {
		c.retired[service] = &modelHTTPTotals{reasons: make(map[string]float64)}
	}
	c.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			c.mu.Lock()
			defer c.mu.Unlock()
			value := source.source.ModelTransportDiagnostics()
			total := c.retired[service]
			total.requests += modelMetricNumber(value["requests"])
			total.failures += modelMetricNumber(value["failures"])
			for reason, count := range modelMetricReasons(value) {
				total.reasons[reason] += count
			}
			delete(c.active, source)
		})
	}
}

func (c *modelHTTPCollector) Describe(out chan<- *prometheus.Desc) {
	for _, d := range c.descs {
		out <- d
	}
}

func (c *modelHTTPCollector) Collect(out chan<- prometheus.Metric) {
	// No engine locks are acquired by the transport's scalar snapshot. Keep
	// retirement and observation together so counters cannot be counted twice.
	c.mu.Lock()
	defer c.mu.Unlock()
	values := make(map[string][5]float64)
	reasons := make(map[string]map[string]float64)
	for service, total := range c.retired {
		values[service] = [5]float64{0, 0, 0, total.requests, total.failures}
		reasons[service] = make(map[string]float64)
		for reason, count := range total.reasons {
			reasons[service][reason] = count
		}
	}
	for source := range c.active {
		data := source.source.ModelTransportDiagnostics()
		v := values[source.service]
		for i, key := range []string{"inFlight", "waiting", "limit", "requests", "failures"} {
			v[i] += modelMetricNumber(data[key])
		}
		values[source.service] = v
		for reason, count := range modelMetricReasons(data) {
			reasons[source.service][reason] += count
		}
	}
	for service, v := range values {
		for i, value := range v {
			kind := prometheus.GaugeValue
			if i >= 3 {
				kind = prometheus.CounterValue
			}
			out <- prometheus.MustNewConstMetric(c.descs[i], kind, value, service, "provider")
		}
		for _, reason := range modelHTTPReasons {
			out <- prometheus.MustNewConstMetric(c.descs[5], prometheus.CounterValue, reasons[service][reason], service, "provider", reason)
		}
	}
}

func modelMetricNumber(value any) float64 {
	switch n := value.(type) {
	case int:
		return float64(n)
	case int64:
		return float64(n)
	case uint64:
		return float64(n)
	case float64:
		return n
	default:
		return 0
	}
}

func modelMetricReasons(data map[string]any) map[string]float64 {
	out := make(map[string]float64)
	if values, ok := data["failuresByReason"].(map[string]uint64); ok {
		for _, reason := range modelHTTPReasons {
			out[reason] = float64(values[reason])
		}
	}
	return out
}
