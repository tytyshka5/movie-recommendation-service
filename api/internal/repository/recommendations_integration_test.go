//go:build integration

package repository

import (
	"context"
	"os"
	"testing"

	"movie-recommendation-service/api/internal/config"
)

func TestPostgresRepositoryIntegration(t *testing.T) {
	cfg := config.DBConfig{
		Host:     getTestEnv("DB_HOST", "localhost"),
		Port:     getTestEnv("DB_PORT", "5432"),
		Name:     getTestEnv("DB_NAME", "recommendation_db"),
		User:     getTestEnv("DB_USER", "admin"),
		Password: getTestEnv("DB_PASSWORD", "admin"),
	}

	repo, err := NewPostgres(context.Background(), cfg)
	if err != nil {
		t.Fatalf("connect postgres: %v", err)
	}
	defer repo.Close()

	history, err := repo.GetUserHistory(1)
	if err != nil {
		t.Fatalf("get user history: %v", err)
	}
	if len(history) == 0 {
		t.Fatal("expected seeded user history")
	}

	popular, err := repo.GetPopularMovies(5)
	if err != nil {
		t.Fatalf("get popular movies: %v", err)
	}
	if len(popular) == 0 {
		t.Fatal("expected popular movies")
	}
}

func getTestEnv(key string, fallback string) string {
	value, exists := os.LookupEnv(key)
	if !exists || value == "" {
		return fallback
	}

	return value
}
