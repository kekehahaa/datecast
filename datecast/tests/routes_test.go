
package tests

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"kekehaha/urlshortener/internal/config"
	httpserver "kekehaha/urlshortener/internal/http-server"
	"kekehaha/urlshortener/internal/http-server/handlers/healthcheck"

	"github.com/go-chi/chi"
)

type probe struct{ err error }

func (p probe) Ping(context.Context) error { return p.err }

func TestReadiness(t *testing.T) {
	down := errors.New("private backend details")
	for _, tt := range []struct {
		name       string
		sql, redis error
		code       int
		status     string
	}{
		{"healthy", nil, nil, 200, "ok"},
		{"postgres down", down, nil, 503, "unavailable"},
		{"redis down", nil, down, 503, "unavailable"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			healthcheck.New(probe{tt.sql}, probe{tt.redis})(w, httptest.NewRequest("GET", "/health", nil))
			if w.Code != tt.code || strings.TrimSpace(w.Body.String()) != `{"status":"`+tt.status+`"}` {
				t.Fatalf("got %d %s", w.Code, w.Body.String())
			}
		})
	}
}

func TestSwaggerAndMetrics(t *testing.T) {
	h := httpserver.NewRouter(slog.Default(), nil, nil, &config.AuthConfig{})
	get := func(path string) string {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != http.StatusOK {
			t.Fatalf("%s: %d", path, w.Code)
		}
		return w.Body.String()
	}
	if !strings.Contains(get("/swagger/index.html"), "SwaggerUIBundle") {
		t.Fatal("missing Swagger UI")
	}
	var doc struct {
		Swagger string
		Host    string
		Paths   map[string]map[string]json.RawMessage
	}
	if err := json.Unmarshal([]byte(get("/swagger/doc.json")), &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Swagger != "2.0" || doc.Host != "" {
		t.Fatal("expected same-origin OpenAPI 2.0")
	}
	err := chi.Walk(h.(chi.Routes), func(method, path string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		if path != "/swagger/*" && doc.Paths[path][strings.ToLower(method)] == nil {
			t.Errorf("undocumented route %s %s", method, path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	body := get("/metrics")
	for _, metric := range []string{`datecast_http_requests_total{code="200",method="get",route="/swagger/*"} 2`, `datecast_http_request_duration_seconds_count{route="/swagger/*"} 2`, "go_goroutines "} {
		if !strings.Contains(body, metric) {
			t.Errorf("missing metric %q", metric)
		}
	}
}
