package adminware

import (
	"kekehaha/urlshortener/internal/lib/api/contextkeys"
	"kekehaha/urlshortener/internal/lib/api/response"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/render"
)

func New(log *slog.Logger) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			const op = "middleware.admin.New"

			log = log.With(slog.String("op", op), slog.String("request_id", middleware.GetReqID(r.Context())))

			ctx := r.Context()

			userRole, ok := ctx.Value(contextkeys.UserRoleKey).(string)
			if !ok {
				log.Error("role not found")

				render.Status(r, http.StatusUnauthorized)
				render.JSON(w, r, response.Error("Unauthorized"))

				return
			}

			if userRole != "admin" {
				log.Error("user not admin", slog.String("role", userRole))

				render.Status(r, http.StatusInternalServerError)
				render.JSON(w, r, response.Error("internal server error"))

				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
