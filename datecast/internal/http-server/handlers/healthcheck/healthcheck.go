
package healthcheck

import (
	"context"
	"net/http"
	"time"

	"github.com/go-chi/render"
)

type Dependency interface {
	Ping(context.Context) error
}

// New reports readiness of both storage backends.
// @Summary Проверка доступности PostgreSQL и Redis
// @Tags system
// @Produce json
// @Success 200 {object} map[string]string "status: ok"
// @Failure 503 {object} map[string]string "status: unavailable"
// @Router /health [get]
func New(dependencies ...Dependency) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		for _, dep := range dependencies {
			if err := dep.Ping(ctx); err != nil {
				render.Status(r, http.StatusServiceUnavailable)
				render.JSON(w, r, map[string]string{"status": "unavailable"})
				return
			}
		}
		render.JSON(w, r, map[string]string{"status": "ok"})
	}
}
