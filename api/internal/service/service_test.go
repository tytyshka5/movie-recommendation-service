package service

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"movie-recommendation-service/api/internal/model"
)

func TestRecommendationServiceReturnsCacheHit(t *testing.T) {
	repo := &fakeRecommendationRepo{}
	cache := &fakeRecommendationCache{
		hit: true,
		recommendations: []model.RecommendationItem{
			{MovieID: 1, Score: 0.9, RankPosition: 1},
			{MovieID: 2, Score: 0.8, RankPosition: 2},
		},
	}

	service := NewRecommendationService(repo, cache, slog.Default())
	response, err := service.GetRecommendations(10, 1)
	if err != nil {
		t.Fatalf("GetRecommendations() error = %v", err)
	}

	if response.Source != "redis" {
		t.Fatalf("source = %q, want redis", response.Source)
	}
	if len(response.Items) != 1 {
		t.Fatalf("items len = %d, want 1", len(response.Items))
	}
	if repo.recommendationsCalls != 0 {
		t.Fatalf("repo recommendations calls = %d, want 0", repo.recommendationsCalls)
	}
}

func TestRecommendationServiceReturnsPostgresHitOnCacheMiss(t *testing.T) {
	repo := &fakeRecommendationRepo{
		recommendations: []model.RecommendationItem{
			{MovieID: 3, Score: 0.95, RankPosition: 1},
			{MovieID: 4, Score: 0.85, RankPosition: 2},
		},
	}
	cache := &fakeRecommendationCache{hit: false}

	service := NewRecommendationService(repo, cache, slog.Default())
	response, err := service.GetRecommendations(10, 1)
	if err != nil {
		t.Fatalf("GetRecommendations() error = %v", err)
	}

	if response.Source != "postgres" {
		t.Fatalf("source = %q, want postgres", response.Source)
	}
	if len(response.Items) != 1 || response.Items[0].MovieID != 3 {
		t.Fatalf("unexpected postgres items: %#v", response.Items)
	}
	if repo.recommendationsCalls != 1 {
		t.Fatalf("repo recommendations calls = %d, want 1", repo.recommendationsCalls)
	}
	if !cache.setCalled {
		t.Fatal("expected postgres recommendations to be cached")
	}
}

func TestRecommendationServiceFallsBackToPopularMovies(t *testing.T) {
	repo := &fakeRecommendationRepo{
		popular: []model.MovieScoreItem{{MovieID: 9, Score: 4.8, RankPosition: 1}},
	}
	cache := &fakeRecommendationCache{}

	service := NewRecommendationService(repo, cache, slog.Default())
	response, err := service.GetRecommendations(10, 10)
	if err != nil {
		t.Fatalf("GetRecommendations() error = %v", err)
	}

	if response.Source != "fallback" {
		t.Fatalf("source = %q, want fallback", response.Source)
	}
	if len(response.Items) != 1 || response.Items[0].MovieID != 9 {
		t.Fatalf("unexpected fallback items: %#v", response.Items)
	}
	if !cache.setCalled {
		t.Fatal("expected fallback recommendations to be cached")
	}
}

func TestRecommendationServiceReturnsRepositoryError(t *testing.T) {
	expectedErr := errors.New("db failed")
	service := NewRecommendationService(&fakeRecommendationRepo{recommendationsErr: expectedErr}, &fakeRecommendationCache{}, slog.Default())

	_, err := service.GetRecommendations(10, 10)
	if !errors.Is(err, expectedErr) {
		t.Fatalf("err = %v, want %v", err, expectedErr)
	}
}

func TestRecommendationServiceGenerateRecommendationsClearsCacheAndReadsPostgres(t *testing.T) {
	repo := &fakeRecommendationRepo{
		recommendations: []model.RecommendationItem{{MovieID: 7, Score: 0.95, RankPosition: 1}},
	}
	cache := &fakeRecommendationCache{}

	service := NewRecommendationService(repo, cache, slog.Default())
	response, err := service.GenerateRecommendations(10, 10)
	if err != nil {
		t.Fatalf("GenerateRecommendations() error = %v", err)
	}

	if response.Status != "ok" {
		t.Fatalf("status = %q, want ok", response.Status)
	}
	if response.UserID != 10 {
		t.Fatalf("user_id = %d, want 10", response.UserID)
	}
	if len(response.Items) != 1 || response.Items[0].MovieID != 7 {
		t.Fatalf("unexpected items: %#v", response.Items)
	}
	if !cache.deleteCalled {
		t.Fatal("expected recommendations cache key to be deleted")
	}
}

func TestMovieServiceGetsPostgresAndSetsCache(t *testing.T) {
	repo := &fakeMovieRepo{
		items: []model.MovieScoreItem{{MovieID: 12, Score: 0.7, RankPosition: 1}},
	}
	cache := &fakeMovieCache{}

	service := NewMovieService(repo, cache, slog.Default())
	response, err := service.GetSimilarMovies(5, 10)
	if err != nil {
		t.Fatalf("GetSimilarMovies() error = %v", err)
	}

	if response.Source != "postgres" {
		t.Fatalf("source = %q, want postgres", response.Source)
	}
	if len(response.Items) != 1 || response.Items[0].MovieID != 12 {
		t.Fatalf("unexpected similar items: %#v", response.Items)
	}
	if !cache.setCalled {
		t.Fatal("expected similar movies to be cached")
	}
}

func TestUserServiceRejectsInvalidUserID(t *testing.T) {
	service := NewUserService(&fakeUserRepo{})

	_, err := service.GetHistory(0)
	if !errors.Is(err, ErrInvalidUserID) {
		t.Fatalf("err = %v, want %v", err, ErrInvalidUserID)
	}
}

type fakeRecommendationRepo struct {
	recommendations      []model.RecommendationItem
	recommendationsErr   error
	popular              []model.MovieScoreItem
	popularErr           error
	recommendationsCalls int
}

func (r *fakeRecommendationRepo) GetRecommendationsByUserID(int, int) ([]model.RecommendationItem, error) {
	r.recommendationsCalls++
	return r.recommendations, r.recommendationsErr
}

func (r *fakeRecommendationRepo) GetPopularMovies(int) ([]model.MovieScoreItem, error) {
	return r.popular, r.popularErr
}

type fakeRecommendationCache struct {
	hit             bool
	recommendations []model.RecommendationItem
	getErr          error
	setErr          error
	setCalled       bool
	deleteErr       error
	deleteCalled    bool
}

func (c *fakeRecommendationCache) GetRecommendations(context.Context, int) ([]model.RecommendationItem, bool, error) {
	return c.recommendations, c.hit, c.getErr
}

func (c *fakeRecommendationCache) SetRecommendations(context.Context, int, []model.RecommendationItem, time.Duration) error {
	c.setCalled = true
	return c.setErr
}

func (c *fakeRecommendationCache) DeleteRecommendations(context.Context, int) error {
	c.deleteCalled = true
	return c.deleteErr
}

type fakeMovieRepo struct {
	items []model.MovieScoreItem
	err   error
}

func (r *fakeMovieRepo) GetSimilarMovies(int, int) ([]model.MovieScoreItem, error) {
	return r.items, r.err
}

type fakeMovieCache struct {
	hit       bool
	items     []model.MovieScoreItem
	getErr    error
	setErr    error
	setCalled bool
}

func (c *fakeMovieCache) GetSimilarMovies(context.Context, int) ([]model.MovieScoreItem, bool, error) {
	return c.items, c.hit, c.getErr
}

func (c *fakeMovieCache) SetSimilarMovies(context.Context, int, []model.MovieScoreItem, time.Duration) error {
	c.setCalled = true
	return c.setErr
}

type fakeUserRepo struct {
	items []model.Interaction
	err   error
}

func (r *fakeUserRepo) GetUserHistory(int) ([]model.Interaction, error) {
	return r.items, r.err
}
