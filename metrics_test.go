package main

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func TestHTTPMetrics(t *testing.T) {
	mux := newMux()
	get := func(path string) string {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != http.StatusOK {
			t.Fatalf("%s returned %d", path, w.Code)
		}
		return w.Body.String()
	}

	// Create the root handler's samples before measuring the next request.
	get("/")
	before := get("/metrics")
	body := get("/not-a-route?key=value")
	after := get("/metrics")
	if strings.Contains(after, "not-a-route") {
		t.Error("metrics exposed the request path instead of the registered pattern")
	}
	for sample, want := range map[string]float64{
		`slowserver_http_requests_total{handler="/",method="get"}`:    1,
		`slowserver_http_request_duration_seconds_count{handler="/"}`: 1,
		`slowserver_http_response_size_bytes_sum{handler="/"}`:        float64(len(body)),
	} {
		if got := sampleValue(t, after, sample) - sampleValue(t, before, sample); got != want {
			t.Errorf("%s increased by %v, want %v", sample, got, want)
		}
	}
	for sample, want := range map[string]float64{
		`slowserver_http_requests_in_flight{handler="/metrics"}`: 1,
		`slowserver_http_requests_in_flight{handler="/"}`:        0,
	} {
		if got := sampleValue(t, after, sample); got != want {
			t.Errorf("%s = %v, want %v", sample, got, want)
		}
	}
}

func sampleValue(t *testing.T, scrape, sample string) float64 {
	t.Helper()
	for line := range strings.SplitSeq(scrape, "\n") {
		if value, ok := strings.CutPrefix(line, sample+" "); ok {
			n, err := strconv.ParseFloat(value, 64)
			if err != nil {
				t.Fatal(err)
			}
			return n
		}
	}
	t.Fatalf("missing sample %s", sample)
	return 0
}
