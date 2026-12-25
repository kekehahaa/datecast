
package admin

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/render"
)

// New returns the demonstration administrator response.
// @Summary Демонстрационный метод статистики для администратора
// @Tags admin
// @Security BearerAuth
// @Param alias path string true "Псевдоним"
// @Produce json
// @Success 200 {string} string "admin stats"
// @Failure 401 {object} response.Response
// @Failure 403 {object} response.Response
// @Failure 429 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /auth/admin/stats/{alias} [get]
func New(_ *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		render.JSON(w, r, "admin stats")
	}
}
