package service

import (
	"context"
	"log/slog"
	"time"

	"movie-recommendation-service/api/internal/cache"
	"movie-recommendation-service/api/internal/model"
)

type RecommendationRepository interface {
	GetRecommendationsByUserID(userID int, limit int) ([]model.RecommendationItem, error)
	GetPopularMovies(limit int) ([]model.MovieScoreItem, error)
}

type RecommendationCache interface {
	GetRecommendations(ctx context.Context, userID int) ([]model.RecommendationItem, bool, error)
	SetRecommendations(ctx context.Context, userID int, items []model.RecommendationItem, ttl time.Duration) error
	DeleteRecommendations(ctx context.Context, userID int) error
}

type RecommendationService struct {
	repo  RecommendationRepository
	cache RecommendationCache
	log   *slog.Logger
}

func NewRecommendationService(repo RecommendationRepository, cache RecommendationCache, log *slog.Logger) *RecommendationService {
	return &RecommendationService{
		repo:  repo,
		cache: cache,
		log:   log,
	}
}

func (s *RecommendationService) GetRecommendations(userID int, limit int) (model.RecommendationsResponse, error) {
	if userID <= 0 {
		return model.RecommendationsResponse{}, ErrInvalidUserID
	}

	limit = normalizeLimit(limit)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if s.cache != nil {
		items, hit, err := s.cache.GetRecommendations(ctx, userID)
		if err != nil {
			s.logCacheWarning("get recommendations", err)
		} else if hit {
			return model.RecommendationsResponse{
				UserID: userID,
				Source: "redis",
				Items:  limitRecommendationItems(items, limit),
			}, nil
		}
	}

	items, err := s.repo.GetRecommendationsByUserID(userID, cacheFetchLimit)
	if err != nil {
		return model.RecommendationsResponse{}, err
	}

	if len(items) > 0 {
		s.setRecommendationsCache(ctx, userID, items)
		return model.RecommendationsResponse{
			UserID: userID,
			Source: "postgres",
			Items:  limitRecommendationItems(items, limit),
		}, nil
	}

	popularItems, err := s.repo.GetPopularMovies(cacheFetchLimit)
	if err != nil {
		return model.RecommendationsResponse{}, err
	}

	fallbackItems := recommendationItemsFromMovieScores(popularItems)
	s.setRecommendationsCache(ctx, userID, fallbackItems)

	return model.RecommendationsResponse{
		UserID: userID,
		Source: "fallback",
		Items:  limitRecommendationItems(fallbackItems, limit),
	}, nil
}

func (s *RecommendationService) GenerateRecommendations(userID int, limit int) (model.GenerateRecommendationsResponse, error) {
	if userID <= 0 {
		return model.GenerateRecommendationsResponse{}, ErrInvalidUserID
	}

	limit = normalizeLimit(limit)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if s.cache != nil {
		if err := s.cache.DeleteRecommendations(ctx, userID); err != nil {
			s.logCacheWarning("delete recommendations", err)
		}
	}

	items, err := s.repo.GetRecommendationsByUserID(userID, limit)
	if err != nil {
		return model.GenerateRecommendationsResponse{}, err
	}

	return model.GenerateRecommendationsResponse{
		Status: "ok",
		UserID: userID,
		Items:  items,
	}, nil
}

func (s *RecommendationService) setRecommendationsCache(ctx context.Context, userID int, items []model.RecommendationItem) {
	if s.cache == nil {
		return
	}

	if err := s.cache.SetRecommendations(ctx, userID, items, cache.DefaultTTL); err != nil {
		s.logCacheWarning("set recommendations", err)
	}
}

func (s *RecommendationService) logCacheWarning(operation string, err error) {
	if s.log == nil {
		return
	}

	s.log.Warn(
		"redis cache error; continuing with postgres",
		slog.String("operation", operation),
		slog.String("error", err.Error()),
	)
}

func recommendationItemsFromMovieScores(items []model.MovieScoreItem) []model.RecommendationItem {
	recommendations := make([]model.RecommendationItem, 0, len(items))
	for _, item := range items {
		recommendations = append(recommendations, model.RecommendationItem{
			MovieID:      item.MovieID,
			Title:        item.Title,
			Score:        item.Score,
			RankPosition: item.RankPosition,
		})
	}

	return recommendations
}

func limitRecommendationItems(items []model.RecommendationItem, limit int) []model.RecommendationItem {
	if limit <= 0 || len(items) <= limit {
		return items
	}

	return items[:limit]
}
