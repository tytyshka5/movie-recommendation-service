package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"

	"movie-recommendation-service/api/internal/config"
	"movie-recommendation-service/api/internal/model"
)

const DefaultTTL = 30 * time.Minute

var ErrUnavailable = errors.New("redis cache is unavailable")

type Redis struct {
	client *redis.Client
}

func NewRedis(ctx context.Context, cfg config.RedisConfig) (*Redis, error) {
	client := redis.NewClient(&redis.Options{
		Addr: cfg.Addr(),
	})

	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("ping redis: %w", err)
	}

	return &Redis{client: client}, nil
}

func (r *Redis) Ping(ctx context.Context) error {
	if r == nil || r.client == nil {
		return ErrUnavailable
	}

	return r.client.Ping(ctx).Err()
}

func (r *Redis) Close() error {
	if r == nil || r.client == nil {
		return nil
	}

	return r.client.Close()
}

func (r *Redis) GetRecommendations(ctx context.Context, userID int) ([]model.RecommendationItem, bool, error) {
	var items []model.RecommendationItem
	hit, err := r.getJSON(ctx, recommendationsKey(userID), &items)
	if err != nil {
		return nil, false, err
	}

	if items == nil {
		items = make([]model.RecommendationItem, 0)
	}

	return items, hit, nil
}

func (r *Redis) SetRecommendations(ctx context.Context, userID int, items []model.RecommendationItem, ttl time.Duration) error {
	return r.setJSON(ctx, recommendationsKey(userID), items, ttl)
}

func (r *Redis) DeleteRecommendations(ctx context.Context, userID int) error {
	return r.deleteKey(ctx, recommendationsKey(userID))
}

func (r *Redis) GetSimilarMovies(ctx context.Context, movieID int) ([]model.MovieScoreItem, bool, error) {
	var items []model.MovieScoreItem
	hit, err := r.getJSON(ctx, similarMoviesKey(movieID), &items)
	if err != nil {
		return nil, false, err
	}

	if items == nil {
		items = make([]model.MovieScoreItem, 0)
	}

	return items, hit, nil
}

func (r *Redis) SetSimilarMovies(ctx context.Context, movieID int, items []model.MovieScoreItem, ttl time.Duration) error {
	return r.setJSON(ctx, similarMoviesKey(movieID), items, ttl)
}

func (r *Redis) getJSON(ctx context.Context, key string, dst any) (bool, error) {
	if r == nil || r.client == nil {
		logCacheError("get", key, ErrUnavailable)
		return false, ErrUnavailable
	}

	value, err := r.client.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return false, nil
	}
	if err != nil {
		wrappedErr := fmt.Errorf("get redis key %q: %w", key, err)
		logCacheError("get", key, wrappedErr)
		return false, wrappedErr
	}

	if err := json.Unmarshal([]byte(value), dst); err != nil {
		wrappedErr := fmt.Errorf("decode redis key %q: %w", key, err)
		logCacheError("decode", key, wrappedErr)
		return false, wrappedErr
	}

	return true, nil
}

func (r *Redis) setJSON(ctx context.Context, key string, value any, ttl time.Duration) error {
	if r == nil || r.client == nil {
		logCacheError("set", key, ErrUnavailable)
		return ErrUnavailable
	}

	if ttl <= 0 {
		ttl = DefaultTTL
	}

	payload, err := json.Marshal(value)
	if err != nil {
		wrappedErr := fmt.Errorf("encode redis key %q: %w", key, err)
		logCacheError("encode", key, wrappedErr)
		return wrappedErr
	}

	if err := r.client.Set(ctx, key, payload, ttl).Err(); err != nil {
		wrappedErr := fmt.Errorf("set redis key %q: %w", key, err)
		logCacheError("set", key, wrappedErr)
		return wrappedErr
	}

	return nil
}

func (r *Redis) deleteKey(ctx context.Context, key string) error {
	if r == nil || r.client == nil {
		logCacheError("delete", key, ErrUnavailable)
		return ErrUnavailable
	}

	if err := r.client.Del(ctx, key).Err(); err != nil {
		wrappedErr := fmt.Errorf("delete redis key %q: %w", key, err)
		logCacheError("delete", key, wrappedErr)
		return wrappedErr
	}

	return nil
}

func recommendationsKey(userID int) string {
	return fmt.Sprintf("recommendations:%d", userID)
}

func similarMoviesKey(movieID int) string {
	return fmt.Sprintf("similar:%d", movieID)
}

func logCacheError(operation string, key string, err error) {
	slog.Warn(
		"redis cache error; falling back to postgres",
		slog.String("operation", operation),
		slog.String("key", key),
		slog.String("error", err.Error()),
	)
}
