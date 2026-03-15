// Package metrics provides tests for the platform-level metrics functionality.
package metrics

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMetricsEmitter_EmitCounter(t *testing.T) {
	emitter := NewMetricsEmitter()

	ctx := context.Background()
	err := emitter.EmitCounter(ctx, "test.requests", 1, map[string]string{"method": "GET"})
	if err != nil {
		t.Fatalf("EmitCounter failed: %v", err)
	}

	err = emitter.EmitCounter(ctx, "test.requests", 1, map[string]string{"method": "GET"})
	if err != nil {
		t.Fatalf("EmitCounter failed: %v", err)
	}

	// Check that the counter was incremented
	emitter.mu.RLock()
	defer emitter.mu.RUnlock()

	key := emitter.metricKey("test.requests", map[string]string{"method": "GET"})
	counter, exists := emitter.counters[key]
	if !exists {
		t.Fatal("Counter not found")
	}
	if counter.Load() != 2 {
		t.Errorf("Expected counter value 2, got %v", counter.Load())
	}
}

func TestMetricsEmitter_EmitGauge(t *testing.T) {
	emitter := NewMetricsEmitter()

	ctx := context.Background()
	err := emitter.EmitGauge(ctx, "test.active", 5, nil)
	if err != nil {
		t.Fatalf("EmitGauge failed: %v", err)
	}

	err = emitter.EmitGauge(ctx, "test.active", 3, nil)
	if err != nil {
		t.Fatalf("EmitGauge failed: %v", err)
	}

	// Check that the gauge was set to the last value
	emitter.mu.RLock()
	defer emitter.mu.RUnlock()

	key := emitter.metricKey("test.active", nil)
	gauge, exists := emitter.gauges[key]
	if !exists {
		t.Fatal("Gauge not found")
	}
	if gauge.Load() != 3 {
		t.Errorf("Expected gauge value 3, got %v", gauge.Load())
	}
}

func TestMetricsEmitter_EmitHistogram(t *testing.T) {
	emitter := NewMetricsEmitter()

	ctx := context.Background()
	values := []float64{0.1, 0.5, 1.5, 5.0, 30.0}

	for _, v := range values {
		err := emitter.EmitHistogram(ctx, "test.duration", v, nil)
		if err != nil {
			t.Fatalf("EmitHistogram failed: %v", err)
		}
	}

	// Check that the histogram recorded values
	emitter.mu.RLock()
	defer emitter.mu.RUnlock()

	key := emitter.metricKey("test.duration", nil)
	hist, exists := emitter.histograms[key]
	if !exists {
		t.Fatal("Histogram not found")
	}

	if hist.Count() != int64(len(values)) {
		t.Errorf("Expected count %d, got %d", len(values), hist.Count())
	}

	expectedSum := 0.1 + 0.5 + 1.5 + 5.0 + 30.0
	if hist.Sum() != expectedSum {
		t.Errorf("Expected sum %v, got %v", expectedSum, hist.Sum())
	}
}

func TestMetricsEmitter_PrometheusHandler(t *testing.T) {
	emitter := NewMetricsEmitter()

	ctx := context.Background()
	emitter.EmitCounter(ctx, "streamrelay.stream.created", 1, map[string]string{"subject_id": "user1"})
	emitter.EmitGauge(ctx, "streamrelay.streams.active", 3, map[string]string{"state": "active"})
	emitter.EmitHistogram(ctx, "streamrelay.stream.duration", 150, nil)

	handler := emitter.PrometheusHandler()
	req := httptest.NewRequest("GET", "/metrics", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	contentType := w.Header().Get("Content-Type")
	if contentType != "text/plain; version=0.0.4; charset=utf-8" {
		t.Errorf("Expected Content-Type 'text/plain; version=0.0.4; charset=utf-8', got %s", contentType)
	}

	body := w.Body.String()
	if body == "" {
		t.Error("Expected non-empty response body")
	}

	// Check for expected metric names
	expectedMetrics := []string{
		"streamrelay_stream_created_total",
		"streamrelay_streams_active",
		"streamrelay_stream_duration",
	}
	for _, metric := range expectedMetrics {
		if !contains(body, metric) {
			t.Errorf("Expected metric %q in output", metric)
		}
	}
}

func TestMetricsEmitter_Tags(t *testing.T) {
	emitter := NewMetricsEmitter()

	ctx := context.Background()
	tags1 := map[string]string{"method": "GET", "status": "200"}
	tags2 := map[string]string{"method": "POST", "status": "201"}

	emitter.EmitCounter(ctx, "http.requests", 1, tags1)
	emitter.EmitCounter(ctx, "http.requests", 2, tags2)

	// Verify different tag sets create different metrics
	// by checking the Prometheus output contains both metrics
	handler := emitter.PrometheusHandler()
	req := httptest.NewRequest("GET", "/metrics", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	body := w.Body.String()
	// Should have metrics with both GET and POST methods
	if !contains(body, `method="GET"`) {
		t.Error("Expected metric with GET method")
	}
	if !contains(body, `method="POST"`) {
		t.Error("Expected metric with POST method")
	}
}

func TestHistogram_Buckets(t *testing.T) {
	hist := NewHistogram(defaultBuckets())

	values := []float64{0.001, 0.01, 0.1, 1.0, 10.0, 100.0}
	for _, v := range values {
		hist.Observe(v)
	}

	buckets := hist.Buckets()

	// Verify bucket counts - this is a cumulative histogram
	// Each bucket includes counts from all previous buckets
	// Buckets: 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10, 30, 60, 120, 300
	expectedCounts := []int64{1, 2, 2, 2, 3, 3, 3, 4, 4, 4, 5, 5, 5, 6, 6}
	for i, bucket := range buckets {
		if i >= len(expectedCounts) {
			break
		}
		if bucket.Count != expectedCounts[i] {
			t.Errorf("Bucket %v: expected count %d, got %d", bucket.UpperBound, expectedCounts[i], bucket.Count)
		}
	}

	if hist.Count() != 6 {
		t.Errorf("Expected count 6, got %d", hist.Count())
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > 0 && indexOf(s, substr) >= 0))
}

func indexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
