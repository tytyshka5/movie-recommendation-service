package cache

import (
	"context"
	"errors"
	"testing"
	"time"

	"movie-recommendation-service/api/internal/model"
)

func TestCacheKeys(t *testing.T) {
	if got := recommendationsKey(42); got != "recommendations:42" {
		t.Fatalf("recommendationsKey() = %q", got)
	}

	if got := similarMoviesKey(99); got != "similar:99" {
		t.Fatalf("similarMoviesKey() = %q", got)
	}
}

func TestDefaultTTL(t *testing.T) {
	if DefaultTTL != 30*time.Minute {
		t.Fatalf("DefaultTTL = %v, want 30m", DefaultTTL)
	}
}

func TestGetRecommendationsUnavailable(t *testing.T) {
	var cache *Redis

	items, hit, err := cache.GetRecommendations(context.Background(), 1)
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("err = %v, want %v", err, ErrUnavailable)
	}
	if hit {
		t.Fatal("hit = true, want false")
	}
	if items != nil {
		t.Fatalf("items = %#v, want nil", items)
	}
}

func TestSetRecommendationsUnavailable(t *testing.T) {
	var cache *Redis

	err := cache.SetRecommendations(
		context.Background(),
		1,
		[]model.RecommendationItem{{MovieID: 10, Score: 0.9, RankPosition: 1}},
		0,
	)
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("err = %v, want %v", err, ErrUnavailable)
	}
}

func TestGetSimilarMoviesUnavailable(t *testing.T) {
	var cache *Redis

	items, hit, err := cache.GetSimilarMovies(context.Background(), 1)
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("err = %v, want %v", err, ErrUnavailable)
	}
	if hit {
		t.Fatal("hit = true, want false")
	}
	if items != nil {
		t.Fatalf("items = %#v, want nil", items)
	}
}

func TestSetSimilarMoviesUnavailable(t *testing.T) {
	var cache *Redis

	err := cache.SetSimilarMovies(
		context.Background(),
		1,
		[]model.MovieScoreItem{{MovieID: 10, Score: 0.9, RankPosition: 1}},
		0,
	)
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("err = %v, want %v", err, ErrUnavailable)
	}
}
