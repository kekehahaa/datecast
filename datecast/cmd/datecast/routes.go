package main

import (
	"log/slog"
	"net/http"
	"time"

	"kekehaha/urlshortener/internal/config"
	"kekehaha/urlshortener/internal/http-server/handlers/admin"
	"kekehaha/urlshortener/internal/http-server/handlers/healthcheck"
	"kekehaha/urlshortener/internal/http-server/handlers/oauth/refreshtoken"
	"kekehaha/urlshortener/internal/http-server/handlers/user/login"
	"kekehaha/urlshortener/internal/http-server/handlers/user/signup"
	"kekehaha/urlshortener/internal/http-server/middleware/adminware"
	"kekehaha/urlshortener/internal/http-server/middleware/auth"
	"kekehaha/urlshortener/internal/http-server/middleware/logger"
	"kekehaha/urlshortener/internal/http-server/middleware/ttlrate"
	"kekehaha/urlshortener/internal/storage/gormsql"
	"kekehaha/urlshortener/internal/storage/redis"

	_ "kekehaha/urlshortener/cmd/datecast/docs"

	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
	httpSwagger "github.com/swaggo/http-swagger"
)

func routes(log *slog.Logger,
	redisStorage *redis.Storage,
	mysqlStorage *gormsql.Storage,
	authCfg *config.AuthConfig) http.Handler {

	router := chi.NewRouter()

	router.Use(middleware.RequestID)
	scrape, instrument := metrics()
	router.Use(instrument)
	router.Use(middleware.Recoverer)
	router.Get("/health", healthcheck.New(mysqlStorage, redisStorage))
	router.Get("/metrics", scrape.ServeHTTP)
	router.Get("/swagger/*", httpSwagger.WrapHandler)

	router.Group(func(api chi.Router) {
		api.Use(logger.New(log))
		api.Use(ttlrate.New(log, redisStorage, 100, time.Minute))
		api.Route("/auth", func(r chi.Router) {
			r.Use(auth.New(log, redisStorage, mysqlStorage, authCfg.JWTSecretKey))
			r.Get("/oauth/refreshtoken", refreshtoken.New(log, mysqlStorage, redisStorage))
			r.With(adminware.New(log)).Get("/admin/stats/{alias}", admin.New(log))
		})
		api.Post("/user/signup", signup.New(log, mysqlStorage, mysqlStorage, authCfg.AccessTokenTTL, authCfg.RefreshTokenTTL, authCfg.JWTSecretKey))
		api.Post("/user/login", login.New(log, mysqlStorage, mysqlStorage, authCfg.AccessTokenTTL, authCfg.RefreshTokenTTL, authCfg.JWTSecretKey))
	})

	return router
}
