package service

import (
	"context"
	"fmt"
	"time"

	"movie-recommendation-service/api/internal/cache"
	"movie-recommendation-service/api/internal/repository"
)

type HealthService struct {
	postgres *repository.Postgres
	redis    *cache.Redis
}

func NewHealthService(postgres *repository.Postgres, redis *cache.Redis) *HealthService {
	return &HealthService{
		postgres: postgres,
		redis:    redis,
	}
}

func (s *HealthService) Check(ctx context.Context) error {
	checkCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	if err := s.postgres.Ping(checkCtx); err != nil {
		return fmt.Errorf("postgres health check failed: %w", err)
	}

	return nil
}
