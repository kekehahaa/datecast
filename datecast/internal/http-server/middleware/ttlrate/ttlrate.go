package ttlrate

import (
	"context"
	"kekehaha/urlshortener/internal/lib/api/headers"
	"kekehaha/urlshortener/internal/lib/api/logger/sl"
	"kekehaha/urlshortener/internal/lib/api/response"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/render"
)

type CheckLimit interface {
	CheckRateLimit(ctx context.Context, ipAddress string, limit int, expire time.Duration) (bool, error)
}

func New(log *slog.Logger, storage CheckLimit, limit int, expire time.Duration) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			const op = "middleware.ttlrate.New"

			log = log.With(slog.String("op", op), slog.String("request_id", middleware.GetReqID(r.Context())))

			clientIP, err := headers.GetIP(r)
			if err != nil {
				log.Error("failed to get client ip-address", sl.Err(err))

				render.Status(r, http.StatusInternalServerError)
				render.JSON(w, r, response.Error("server error"))

				return
			}

			allowed, err := storage.CheckRateLimit(r.Context(), clientIP, limit, expire*time.Second)
			if err != nil {
				log.Error("Rate limiter error", sl.Err(err))

				render.Status(r, http.StatusInternalServerError)
				render.JSON(w, r, response.Error("server error"))

				return
			}

			if !allowed {
				log.Error("too many requests", slog.String("ip-address", clientIP))

				render.Status(r, http.StatusTooManyRequests)
				render.JSON(w, r, response.Error("too many requests"))

				return
			}

			log.Info("request from client", slog.String("ip-address", clientIP))

			next.ServeHTTP(w, r)
		})
	}
}
