package main

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// metrics creates a registry per server so tests and restarts share no state.
// @Summary Метрики приложения и Go для Prometheus
// @Tags system
// @Produce plain
// @Success 200 {string} string
// @Router /metrics [get]
func metrics() (http.Handler, func(http.Handler) http.Handler) {
	reg := prometheus.NewRegistry()
	requests := prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "datecast_http_requests_total", Help: "HTTP requests by status code and method.",
	}, []string{"code", "method"})
	duration := prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name: "datecast_http_request_duration_seconds", Help: "HTTP request duration in seconds.",
		Buckets: []float64{.001, .005, .01, .025, .05, .1, .25, .5, 1, 2, 4},
	}, nil)
	reg.MustRegister(collectors.NewGoCollector(), collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}), requests, duration)
	return promhttp.HandlerFor(reg, promhttp.HandlerOpts{}), func(next http.Handler) http.Handler {
		return promhttp.InstrumentHandlerCounter(requests, promhttp.InstrumentHandlerDuration(duration, next))
	}
}
