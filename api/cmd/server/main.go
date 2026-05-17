package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"movie-recommendation-service/api/internal/cache"
	"movie-recommendation-service/api/internal/config"
	"movie-recommendation-service/api/internal/handler"
	"movie-recommendation-service/api/internal/logger"
	"movie-recommendation-service/api/internal/repository"
	"movie-recommendation-service/api/internal/service"
)

func main() {
	log := logger.New()

	cfg, err := config.Load()
	if err != nil {
		log.Error("failed to load config", slog.String("error", err.Error()))
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	postgres, err := repository.NewPostgres(ctx, cfg.DB)
	if err != nil {
		log.Error("failed to connect to postgres", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer postgres.Close()

	redisClient, err := cache.NewRedis(ctx, cfg.Redis)
	if err != nil {
		log.Warn("redis is unavailable; continuing without cache", slog.String("error", err.Error()))
	}
	defer redisClient.Close()

	healthService := service.NewHealthService(postgres, redisClient)
	recommendationService := service.NewRecommendationService(postgres, redisClient, log)
	movieService := service.NewMovieService(postgres, redisClient, log)
	userService := service.NewUserService(postgres)
	modelTrainingService := service.NewModelTrainingService(cfg.ML.ServiceURL)
	router := handler.NewRouter(
		healthService,
		recommendationService,
		movieService,
		userService,
		modelTrainingService,
		log,
	)

	server := &http.Server{
		Addr:              fmt.Sprintf(":%s", cfg.API.Port),
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("starting recommendation-api", slog.String("addr", server.Addr))
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	shutdownCh := make(chan os.Signal, 1)
	signal.Notify(shutdownCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-shutdownCh:
		log.Info("shutdown signal received", slog.String("signal", sig.String()))
	case err := <-errCh:
		if err != nil {
			log.Error("server failed", slog.String("error", err.Error()))
			os.Exit(1)
		}
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Error("failed to shutdown server gracefully", slog.String("error", err.Error()))
		os.Exit(1)
	}

	log.Info("recommendation-api stopped")
}
