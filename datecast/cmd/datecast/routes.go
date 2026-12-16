package main

import (
	"log/slog"
	"net/http"
	"time"

	"kekehaha/urlshortener/internal/config"
	"kekehaha/urlshortener/internal/http-server/handlers/admin"
	healthcheck "kekehaha/urlshortener/internal/http-server/handlers/healtcheck"
	"kekehaha/urlshortener/internal/http-server/handlers/oauth/refreshtoken"
	"kekehaha/urlshortener/internal/http-server/handlers/user/login"
	"kekehaha/urlshortener/internal/http-server/handlers/user/signup"
	"kekehaha/urlshortener/internal/http-server/middleware/adminware"
	"kekehaha/urlshortener/internal/http-server/middleware/auth"
	"kekehaha/urlshortener/internal/http-server/middleware/logger"
	"kekehaha/urlshortener/internal/http-server/middleware/ttlrate"
	"kekehaha/urlshortener/internal/storage/gormsql"
	"kekehaha/urlshortener/internal/storage/redis"

	// _ "kekehaha/datecast/cmd/datecast/docs"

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
	router.Use(logger.New(log))
	router.Use(ttlrate.New(log, redisStorage, 100, time.Second*60))
	router.Use(middleware.Recoverer)
	router.Get("/health", healthcheck.New(log))

	router.Get("/swagger/*", httpSwagger.WrapHandler)

	router.Route("/auth", func(r chi.Router) {
		// Middleware
		r.Use(auth.New(log, redisStorage, mysqlStorage, authCfg.JWTSecretKey)) // auth middleware

		// GET
		r.Get("/oauth/refreshtoken", refreshtoken.New(log, mysqlStorage, redisStorage))

		// POST

		// DELETE

		// ADMIN
		r.Route("/", func(ar chi.Router) {
			// Middleware
			ar.Use(adminware.New(log))

			// GET
			ar.Get("/admin/stats/{alias}", admin.New(log))
		})
	})

	router.Route("/user", func(r chi.Router) {
		// Middleware

		// GET

		// POST
		r.Post("/signup", signup.New(log, mysqlStorage, mysqlStorage, authCfg.AccessTokenTTL, authCfg.RefreshTokenTTL, authCfg.JWTSecretKey))
		r.Post("/login", login.New(log, mysqlStorage, mysqlStorage, authCfg.AccessTokenTTL, authCfg.RefreshTokenTTL, authCfg.JWTSecretKey))
	})

	router.Route("/alias", func(r chi.Router) {
		// Middleware

		// GET

		// POST
	})

	return router
}
