package service

import (
	"context"
	"log/slog"
	"time"

	"movie-recommendation-service/api/internal/cache"
	"movie-recommendation-service/api/internal/model"
)

type MovieRepository interface {
	GetSimilarMovies(movieID int, limit int) ([]model.MovieScoreItem, error)
}

type MovieCache interface {
	GetSimilarMovies(ctx context.Context, movieID int) ([]model.MovieScoreItem, bool, error)
	SetSimilarMovies(ctx context.Context, movieID int, items []model.MovieScoreItem, ttl time.Duration) error
}

type MovieService struct {
	repo  MovieRepository
	cache MovieCache
	log   *slog.Logger
}

func NewMovieService(repo MovieRepository, cache MovieCache, log *slog.Logger) *MovieService {
	return &MovieService{
		repo:  repo,
		cache: cache,
		log:   log,
	}
}

func (s *MovieService) GetSimilarMovies(movieID int, limit int) (model.SimilarMoviesResponse, error) {
	if movieID <= 0 {
		return model.SimilarMoviesResponse{}, ErrInvalidMovieID
	}

	limit = normalizeLimit(limit)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if s.cache != nil {
		items, hit, err := s.cache.GetSimilarMovies(ctx, movieID)
		if err != nil {
			s.logCacheWarning("get similar movies", err)
		} else if hit {
			return model.SimilarMoviesResponse{
				MovieID: movieID,
				Source:  "redis",
				Items:   limitMovieScoreItems(items, limit),
			}, nil
		}
	}

	items, err := s.repo.GetSimilarMovies(movieID, cacheFetchLimit)
	if err != nil {
		return model.SimilarMoviesResponse{}, err
	}

	if s.cache != nil {
		if err := s.cache.SetSimilarMovies(ctx, movieID, items, cache.DefaultTTL); err != nil {
			s.logCacheWarning("set similar movies", err)
		}
	}

	return model.SimilarMoviesResponse{
		MovieID: movieID,
		Source:  "postgres",
		Items:   limitMovieScoreItems(items, limit),
	}, nil
}

func (s *MovieService) logCacheWarning(operation string, err error) {
	if s.log == nil {
		return
	}

	s.log.Warn(
		"redis cache error; continuing with postgres",
		slog.String("operation", operation),
		slog.String("error", err.Error()),
	)
}

func limitMovieScoreItems(items []model.MovieScoreItem, limit int) []model.MovieScoreItem {
	if limit <= 0 || len(items) <= limit {
		return items
	}

	return items[:limit]
}
