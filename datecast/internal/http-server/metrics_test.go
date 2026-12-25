
package httpserver

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi"
	"github.com/prometheus/client_golang/prometheus"
)

func TestRouteMetrics(t *testing.T) {
	router := chi.NewRouter()
	reg := prometheus.NewRegistry()
	scrape, instrument := metrics(reg, router)
	router.Use(instrument, recoverPanics(reg, slog.Default()))
	read := func() string {
		w := httptest.NewRecorder()
		scrape.ServeHTTP(w, httptest.NewRequest("GET", "/metrics", nil))
		return w.Body.String()
	}
	router.Route("/api", func(r chi.Router) {
		r.Get("/{id}", func(w http.ResponseWriter, r *http.Request) {
			if !strings.Contains(read(), `datecast_http_in_flight{route="/api/{id}"} 1`) {
				t.Error("active request not counted")
			}
			panic("test")
		})
	})
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("GET", "/api/private-value", nil))
	body := read()
	if w.Code != 500 || strings.Contains(body, "private-value") {
		t.Fatal("expected recovery and bounded route labels")
	}
	for _, want := range []string{
		`datecast_http_in_flight{route="/api/{id}"} 0`,
		`datecast_http_requests_total{code="500",method="get",route="/api/{id}"} 1`,
		"datecast_http_panics_total 1",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %s", want)
		}
	}
}
