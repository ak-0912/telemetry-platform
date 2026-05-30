package observability

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMetricsHandler(t *testing.T) {
	IncPublished()
	IncPublishError()
	IncValidationError()
	IncReaderError()
	ObservePublishLatencyNanos(1_000_000_000)
	ObserveQueueUtilization(0.5)

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	MetricsHandler().ServeHTTP(rr, req)

	body := rr.Body.String()
	for _, want := range []string{
		"telemetry_published_total",
		"telemetry_publish_errors_total",
		"telemetry_validation_errors_total",
		"telemetry_reader_errors_total",
		"telemetry_last_publish_latency_seconds",
		"telemetry_queue_utilization_ratio",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("body missing %q:\n%s", want, body)
		}
	}
}

func TestObserveQueueUtilizationClampsNegative(t *testing.T) {
	ObserveQueueUtilization(-1)
	rr := httptest.NewRecorder()
	MetricsHandler().ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if !strings.Contains(rr.Body.String(), "telemetry_queue_utilization_ratio 0.000") {
		t.Fatalf("body: %s", rr.Body.String())
	}
}
