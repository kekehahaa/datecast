// @title           Datecast API
// @version         1.0
// @description     Datecast API
// @termsOfService  http://swagger.io/terms/

// @host      localhost:8080
// @BasePath  /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Введите токен в формате: Bearer {token}

package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"kekehaha/urlshortener/internal/config"
	"kekehaha/urlshortener/internal/lib/api/logger/handlers/slogpretty"
	"kekehaha/urlshortener/internal/lib/api/logger/sl"
	"kekehaha/urlshortener/internal/storage/gormsql"
	"kekehaha/urlshortener/internal/storage/redis"
)

const (
	envLocal = "local"
	envDev   = "dev"
	envProd  = "prod"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var wg sync.WaitGroup

	cfg := config.MustLoad()

	log := setupLogger(cfg.Env)

	redisStorage, err := redis.New(cfg.RedisDB.Addr, cfg.RedisDB.Password, cfg.RedisDB.User,
		cfg.RedisDB.DB, cfg.RedisDB.MaxRetries, cfg.RedisDB.DialTimeout, cfg.RedisDB.Timeout, cfg.RedisDB.Protocol)
	if err != nil {
		log.Error("failed to connect to database", sl.Err(err))
		os.Exit(1)
	}
	defer redisStorage.Close()

	mysqlStorage, err := gormsql.New(cfg.GormDB.DBTitle, cfg.GormDB.User, cfg.GormDB.Password,
		cfg.GormDB.Addr, cfg.GormDB.Port, cfg.GormDB.DB)
	if err != nil {
		log.Error("failed to connect to database", sl.Err(err))
		os.Exit(1)
	}

	srv := &http.Server{
		Addr:         cfg.HTTP_Server.Address,
		Handler:      routes(log, redisStorage, mysqlStorage, &cfg.Auth),
		IdleTimeout:  cfg.HTTP_Server.Idle_Timeout,
		ReadTimeout:  cfg.HTTP_Server.Timeout,
		WriteTimeout: cfg.HTTP_Server.Timeout,
	}

	log.Info("Starting application",
		slog.String("Env", cfg.Env),
		slog.String("Port", cfg.HTTP_Server.Address))

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("server failed", sl.Err(err))
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	<-stop

	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(ctx, 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("HTTP shutdown error: %v", sl.Err(err))
	}

	wg.Wait()
	sqlDB, _ := mysqlStorage.GetSQLDB()
	if sqlDB != nil {
		sqlDB.Close()
	}

	log.Error("Server stopped")
}

func setupLogger(env string) *slog.Logger {
	var log *slog.Logger

	switch env {
	case envLocal:
		log = setupPrettySlog()
	case envDev:
		log = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	case envProd:
		log = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	}

	return log
}

func setupPrettySlog() *slog.Logger {
	opts := slogpretty.PrettyHandlerOptions{
		SlogOpts: &slog.HandlerOptions{
			Level: slog.LevelDebug,
		},
	}

	handler := opts.NewPrettyHandler(os.Stdout)

	return slog.New(handler)
}
