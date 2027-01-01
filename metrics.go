package main

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	httpInFlight = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "slowserver_http_requests_in_flight",
		Help: "Number of requests currently being handled.",
	}, []string{"handler"})

	httpRequests = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "slowserver_http_requests_total",
		Help: "Number of requests whose handlers returned normally.",
	}, []string{"handler", "method"})

	httpDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name: "slowserver_http_request_duration_seconds",
		Help: "Time spent serving a request in seconds.",
		// Include the default five-minute /slow response.
		Buckets: []float64{0.005, 0.025, 0.1, 0.5, 1, 2.5, 5, 10, 30, 60, 120, 300, 600},
	}, []string{"handler"})

	httpResponseSize = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "slowserver_http_response_size_bytes",
		Help:    "Bytes written through the HTTP response writer after compression.",
		Buckets: prometheus.ExponentialBuckets(64, 4, 10),
	}, []string{"handler"})
)

func instrumentHandler(pattern string, h http.Handler) http.Handler {
	// Use the registered pattern so arbitrary paths share the root handler's metrics.
	labels := prometheus.Labels{"handler": pattern}
	h = promhttp.InstrumentHandlerResponseSize(httpResponseSize.MustCurryWith(labels), h)
	h = promhttp.InstrumentHandlerCounter(httpRequests.MustCurryWith(labels), h)
	h = promhttp.InstrumentHandlerDuration(httpDuration.MustCurryWith(labels), h)
	return promhttp.InstrumentHandlerInFlight(httpInFlight.With(labels), h)
}
