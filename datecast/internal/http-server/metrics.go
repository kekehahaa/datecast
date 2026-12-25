
package httpserver

import (
	"log/slog"
	"net/http"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// metrics adds HTTP and runtime metrics to the server's registry.
// @Summary Метрики приложения и Go для Prometheus
// @Tags system
// @Produce plain
// @Success 200 {string} string
// @Router /metrics [get]
func metrics(reg *prometheus.Registry, router chi.Router) (http.Handler, func(http.Handler) http.Handler) {
	requests := prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "datecast_http_requests_total", Help: "HTTP requests by status code and method.",
	}, []string{"code", "method", "route"})
	duration := prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name: "datecast_http_request_duration_seconds", Help: "HTTP request duration in seconds.",
		Buckets: []float64{.001, .005, .01, .025, .05, .1, .25, .5, 1, 2, 4},
	}, []string{"route"})
	active := prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "datecast_http_in_flight", Help: "Requests currently being handled by route.",
	}, []string{"route"})
	reg.MustRegister(collectors.NewGoCollector(), collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}), requests, duration, active)
	return promhttp.HandlerFor(reg, promhttp.HandlerOpts{}), func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Resolve the template before dispatch so even in-flight requests use bounded labels.
			ctx := chi.NewRouteContext()
			route, method := "unmatched", "other"
			if router.Match(ctx, r.Method, r.URL.Path) {
				route, method = ctx.RoutePattern(), strings.ToLower(r.Method)
			}
			gauge := active.WithLabelValues(route)
			gauge.Inc()
			defer gauge.Dec()
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			start := time.Now()
			next.ServeHTTP(ww, r)
			duration.WithLabelValues(route).Observe(time.Since(start).Seconds())
			status := ww.Status()
			if status == 0 {
				status = http.StatusOK
			}
			requests.WithLabelValues(strconv.Itoa(status), method, route).Inc()
		})
	}
}

// Count handler panics separately from normal HTTP errors.
func recoverPanics(reg *prometheus.Registry, log *slog.Logger) func(http.Handler) http.Handler {
	panics := prometheus.NewCounter(prometheus.CounterOpts{
		Name: "datecast_http_panics_total", Help: "Panics during HTTP request handling.",
	})
	reg.MustRegister(panics)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if v := recover(); v != nil {
					if v == http.ErrAbortHandler {
						panic(v)
					}
					panics.Inc()
					log.Error("HTTP handler panic", "stack", string(debug.Stack()))
					w.WriteHeader(http.StatusInternalServerError)
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}
