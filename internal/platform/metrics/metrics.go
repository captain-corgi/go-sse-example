// Package metrics provides platform-level metrics functionality.
// This implements a Prometheus-compatible metrics emitter for observability (F07).
package metrics

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
)

// atomicFloat64 provides atomic operations for float64 values.
type atomicFloat64 struct {
	v uint64
}

// newAtomicFloat64 creates a new atomic float64.
func newAtomicFloat64() *atomicFloat64 {
	return &atomicFloat64{}
}

// Load returns the current value atomically.
func (f *atomicFloat64) Load() float64 {
	return math.Float64frombits(atomic.LoadUint64(&f.v))
}

// Store stores a value atomically.
func (f *atomicFloat64) Store(v float64) {
	atomic.StoreUint64(&f.v, math.Float64bits(v))
}

// Add adds a value to the current value atomically.
func (f *atomicFloat64) Add(v float64) float64 {
	for {
		old := f.Load()
		new := old + v
		if atomic.CompareAndSwapUint64(&f.v, math.Float64bits(old), math.Float64bits(new)) {
			return new
		}
	}
}

// MetricsEmitter implements the application layer MetricsEmitter interface.
// It provides Prometheus-compatible metrics with counter, gauge, and histogram types.
type MetricsEmitter struct {
	mu        sync.RWMutex
	counters   map[string]*atomicFloat64
	gauges     map[string]*atomicFloat64
	histograms map[string]*Histogram
}

// NewMetricsEmitter creates a new MetricsEmitter.
func NewMetricsEmitter() *MetricsEmitter {
	return &MetricsEmitter{
		counters:   make(map[string]*atomicFloat64),
		gauges:     make(map[string]*atomicFloat64),
		histograms: make(map[string]*Histogram),
	}
}

// EmitCounter increments a counter metric.
func (m *MetricsEmitter) EmitCounter(_ context.Context, name string, value float64, tags map[string]string) error {
	key := m.metricKey(name, tags)

	m.mu.Lock()
	defer m.mu.Unlock()

	counter, exists := m.counters[key]
	if !exists {
		counter = newAtomicFloat64()
		m.counters[key] = counter
	}

	counter.Add(value)
	return nil
}

// EmitGauge sets a gauge metric to a specific value.
func (m *MetricsEmitter) EmitGauge(_ context.Context, name string, value float64, tags map[string]string) error {
	key := m.metricKey(name, tags)

	m.mu.Lock()
	defer m.mu.Unlock()

	gauge, exists := m.gauges[key]
	if !exists {
		gauge = newAtomicFloat64()
		m.gauges[key] = gauge
	}

	gauge.Store(value)
	return nil
}

// EmitHistogram records a value in a histogram distribution.
// This implementation uses a simple bucket-based histogram.
func (m *MetricsEmitter) EmitHistogram(_ context.Context, name string, value float64, tags map[string]string) error {
	key := m.metricKey(name, tags)

	m.mu.Lock()
	defer m.mu.Unlock()

	hist, exists := m.histograms[key]
	if !exists {
		hist = NewHistogram(defaultBuckets())
		m.histograms[key] = hist
	}

	hist.Observe(value)
	return nil
}

// metricKey creates a unique key for a metric with tags.
func (m *MetricsEmitter) metricKey(name string, tags map[string]string) string {
	if len(tags) == 0 {
		return name
	}

	var parts []string
	parts = append(parts, name)

	// Sort tags for consistent keys
	for k, v := range tags {
		parts = append(parts, k+"="+v)
	}

	return strings.Join(parts, ",")
}

// metricName extracts the base metric name from a keyed metric.
func metricName(key string) string {
	if idx := strings.Index(key, ","); idx != -1 {
		return key[:idx]
	}
	return key
}

// metricTags extracts tags from a keyed metric.
func metricTags(key string) map[string]string {
	tags := make(map[string]string)
	idx := strings.Index(key, ",")
	if idx == -1 {
		return tags
	}

	parts := strings.Split(key[idx+1:], ",")
	for _, part := range parts {
		if kv := strings.SplitN(part, "=", 2); len(kv) == 2 {
			tags[kv[0]] = kv[1]
		}
	}
	return tags
}

// PrometheusHandler returns an http.Handler that exposes metrics in Prometheus format.
func (m *MetricsEmitter) PrometheusHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		m.writePrometheusMetrics(w)
	})
}

// writePrometheusMetrics writes all metrics in Prometheus text format.
func (m *MetricsEmitter) writePrometheusMetrics(w http.ResponseWriter) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// Write counters
	for key, counter := range m.counters {
		name := prometheusName(metricName(key))
		tags := metricTags(key)
		value := counter.Load()

		m.writeMetricHelp(w, name+"_total", "Counter metric")
		m.writeMetricLine(w, name+"_total", tags, value)
	}

	// Write gauges
	for key, gauge := range m.gauges {
		name := prometheusName(metricName(key))
		tags := metricTags(key)
		value := gauge.Load()

		m.writeMetricHelp(w, name, "Gauge metric")
		m.writeMetricLine(w, name, tags, value)
	}

	// Write histograms
	for key, hist := range m.histograms {
		name := prometheusName(metricName(key))
		tags := metricTags(key)

		m.writeHistogram(w, name, tags, hist)
	}
}

// writeMetricLine writes a single metric line in Prometheus format.
func (m *MetricsEmitter) writeMetricLine(w http.ResponseWriter, name string, tags map[string]string, value float64) {
	w.Write([]byte(name))
	if len(tags) > 0 {
		w.Write([]byte("{"))
		first := true
		for k, v := range tags {
			if !first {
				w.Write([]byte(","))
			}
			fmt.Fprintf(w, `%s="%s"`, prometheusLabelName(k), prometheusLabelValue(v))
			first = false
		}
		w.Write([]byte("}"))
	}
	fmt.Fprintf(w, " %s\n", formatFloat(value))
}

// writeMetricHelp writes a HELP line for a metric.
func (m *MetricsEmitter) writeMetricHelp(w http.ResponseWriter, name, help string) {
	fmt.Fprintf(w, "# HELP %s %s\n", name, help)
	fmt.Fprintf(w, "# TYPE %s %s\n", name, inferType(name))
}

// writeHistogram writes a histogram in Prometheus format.
func (m *MetricsEmitter) writeHistogram(w http.ResponseWriter, name string, tags map[string]string, hist *Histogram) {
	buckets := hist.Buckets()
	sum := hist.Sum()
	count := hist.Count()

	// Write _bucket metrics
	for _, bucket := range buckets {
		mergedTags := make(map[string]string)
		for k, v := range tags {
			mergedTags[k] = v
		}
		mergedTags["le"] = formatFloat(bucket.UpperBound)

		m.writeMetricLine(w, name+"_bucket", mergedTags, float64(bucket.Count))
	}

	// Write +Inf bucket
	infTags := make(map[string]string)
	for k, v := range tags {
		infTags[k] = v
	}
	infTags["le"] = "+Inf"
	m.writeMetricLine(w, name+"_bucket", infTags, float64(count))

	// Write _sum and _count
	m.writeMetricLine(w, name+"_sum", tags, sum)
	m.writeMetricLine(w, name+"_count", tags, float64(count))
}

// prometheusName converts a metric name to Prometheus format.
// Dots are replaced with underscores.
func prometheusName(name string) string {
	return strings.ReplaceAll(name, ".", "_")
}

// prometheusLabelName converts a label name to Prometheus format.
func prometheusLabelName(name string) string {
	return strings.ReplaceAll(name, ".", "_")
}

// prometheusLabelValue escapes a label value for Prometheus.
func prometheusLabelValue(value string) string {
	value = strings.ReplaceAll(value, "\\", "\\\\")
	value = strings.ReplaceAll(value, "\"", "\\\"")
	value = strings.ReplaceAll(value, "\n", "\\n")
	return value
}

// formatFloat formats a float value for Prometheus output.
func formatFloat(f float64) string {
	return strconv.FormatFloat(f, 'f', -1, 64)
}

// inferType infers the metric type from its name suffix.
func inferType(name string) string {
	switch {
	case strings.HasSuffix(name, "_total"):
		return "counter"
	case strings.HasSuffix(name, "_bucket"):
		return "histogram"
	case strings.HasSuffix(name, "_sum"):
		return "histogram"
	case strings.HasSuffix(name, "_count"):
		return "histogram"
	default:
		return "gauge"
	}
}

// Histogram is a simple histogram implementation.
type Histogram struct {
	mu      sync.RWMutex
	buckets []Bucket
	sum     atomicFloat64
	count   atomic.Int64
}

// Bucket represents a histogram bucket with an upper bound and count.
type Bucket struct {
	UpperBound float64
	Count      int64
}

// NewHistogram creates a new Histogram with the given bucket boundaries.
func NewHistogram(boundaries []float64) *Histogram {
	buckets := make([]Bucket, len(boundaries)+1)
	for i, b := range boundaries {
		buckets[i] = Bucket{UpperBound: b}
	}
	// +Inf bucket is implicit
	return &Histogram{
		buckets: buckets,
	}
}

// defaultBuckets returns default histogram buckets (exponential).
func defaultBuckets() []float64 {
	return []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10, 30, 60, 120, 300}
}

// Observe records a value in the histogram.
func (h *Histogram) Observe(value float64) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.sum.Add(value)
	h.count.Add(1)

	for i := range h.buckets {
		if value <= h.buckets[i].UpperBound {
			h.buckets[i].Count++
		}
	}
}

// Buckets returns a snapshot of all buckets.
func (h *Histogram) Buckets() []Bucket {
	h.mu.RLock()
	defer h.mu.RUnlock()

	result := make([]Bucket, len(h.buckets))
	copy(result, h.buckets)
	return result
}

// Sum returns the sum of all observed values.
func (h *Histogram) Sum() float64 {
	return h.sum.Load()
}

// Count returns the number of observed values.
func (h *Histogram) Count() int64 {
	return h.count.Load()
}

// Verify MetricsEmitter implements the application layer interface
// The interface is defined in internal/application/streamrelay/usecases.go
var _ interface {
	EmitCounter(ctx context.Context, name string, value float64, tags map[string]string) error
	EmitGauge(ctx context.Context, name string, value float64, tags map[string]string) error
	EmitHistogram(ctx context.Context, name string, value float64, tags map[string]string) error
} = (*MetricsEmitter)(nil)
