
package httpserver

import (
	"log/slog"
	"net/http"
	"time"

	"kekehaha/urlshortener/internal/clients/openmeteo"
	"kekehaha/urlshortener/internal/config"
	"kekehaha/urlshortener/internal/http-server/handlers/admin"
	"kekehaha/urlshortener/internal/http-server/handlers/healthcheck"
	"kekehaha/urlshortener/internal/http-server/handlers/oauth/refreshtoken"
	"kekehaha/urlshortener/internal/http-server/handlers/user/login"
	"kekehaha/urlshortener/internal/http-server/handlers/user/signup"
	weatherhandler "kekehaha/urlshortener/internal/http-server/handlers/weather"
	"kekehaha/urlshortener/internal/http-server/middleware/adminware"
	"kekehaha/urlshortener/internal/http-server/middleware/auth"
	"kekehaha/urlshortener/internal/http-server/middleware/logger"
	"kekehaha/urlshortener/internal/http-server/middleware/ttlrate"
	"kekehaha/urlshortener/internal/storage/gormsql"
	"kekehaha/urlshortener/internal/storage/redis"

	_ "kekehaha/urlshortener/cmd/datecast/docs"

	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
	"github.com/prometheus/client_golang/prometheus"
	httpSwagger "github.com/swaggo/http-swagger"
)

func NewRouter(log *slog.Logger,
	redisStorage *redis.Storage,
	postgresStorage *gormsql.Storage,
	authCfg *config.AuthConfig) http.Handler {

	router := chi.NewRouter()

	router.Use(middleware.RequestID)

	reg := prometheus.NewRegistry()
	scrape, instrument := metrics(reg, router)
	provider := openmeteo.New(log, redisStorage, reg, &http.Client{Timeout: 3 * time.Second})
	weather := weatherhandler.New(log, provider, time.Now)

	router.Use(instrument)
	router.Use(recoverPanics(reg, log))

	router.Get("/health", healthcheck.New(postgresStorage, redisStorage))
	router.Get("/metrics", scrape.ServeHTTP)
	router.Get("/swagger/*", httpSwagger.WrapHandler)

	router.Group(func(api chi.Router) {
		api.Use(logger.New(log))

		api.Use(ttlrate.New(log, redisStorage, 100, time.Minute))

		api.Route("/auth", func(r chi.Router) {
			r.Use(auth.New(log, redisStorage, postgresStorage, authCfg.JWTSecretKey))

			r.Get("/weather/forecast", weather.Forecast)
			r.Get("/weather/recommendation", weather.Recommendation)
			r.Get("/weather/best-time", weather.BestTime)
			r.Get("/weather/outfit", weather.Outfit)

			r.Get("/oauth/refreshtoken", refreshtoken.New(log, postgresStorage, redisStorage))

			r.With(adminware.New(log)).Get("/admin/stats/{alias}", admin.New(log))
		})

		api.Post("/user/signup", signup.New(log, postgresStorage, postgresStorage, authCfg.AccessTokenTTL, authCfg.RefreshTokenTTL, authCfg.JWTSecretKey))
		api.Post("/user/login", login.New(log, postgresStorage, postgresStorage, authCfg.AccessTokenTTL, authCfg.RefreshTokenTTL, authCfg.JWTSecretKey))
	})

	return router
}
