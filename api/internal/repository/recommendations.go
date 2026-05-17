package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"movie-recommendation-service/api/internal/model"
)

const repositoryTimeout = 5 * time.Second

var ErrRepositoryNotInitialized = errors.New("repository is not initialized")

func (p *Postgres) GetUserHistory(userID int) ([]model.Interaction, error) {
	if err := p.ensurePool(); err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), repositoryTimeout)
	defer cancel()

	rows, err := p.pool.Query(ctx, `
		SELECT
			id,
			user_id,
			movie_id,
			interaction_type,
			score::float8,
			created_at
		FROM user_interactions
		WHERE user_id = $1
		ORDER BY created_at DESC, id DESC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("query user history: %w", err)
	}
	defer rows.Close()

	items := make([]model.Interaction, 0)
	for rows.Next() {
		var item model.Interaction
		if err := rows.Scan(
			&item.ID,
			&item.UserID,
			&item.MovieID,
			&item.InteractionType,
			&item.Score,
			&item.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan user history: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate user history: %w", err)
	}

	return items, nil
}

func (p *Postgres) GetRecommendationsByUserID(userID int, limit int) ([]model.RecommendationItem, error) {
	if err := p.ensurePool(); err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), repositoryTimeout)
	defer cancel()

	rows, err := p.pool.Query(ctx, `
		SELECT
			r.movie_id,
			m.title,
			r.score::float8,
			r.rank
		FROM recommendations r
		JOIN movies m ON m.id = r.movie_id
		WHERE r.user_id = $1
		ORDER BY r.rank ASC, r.score DESC, r.movie_id ASC
		LIMIT $2
	`, userID, normalizeLimit(limit))
	if err != nil {
		return nil, fmt.Errorf("query recommendations: %w", err)
	}
	defer rows.Close()

	items, err := scanRecommendationItems(rows)
	if err != nil {
		return nil, fmt.Errorf("scan recommendations: %w", err)
	}

	return items, nil
}

func (p *Postgres) GetSimilarMovies(movieID int, limit int) ([]model.MovieScoreItem, error) {
	if err := p.ensurePool(); err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), repositoryTimeout)
	defer cancel()

	rows, err := p.pool.Query(ctx, `
		SELECT
			sm.similar_movie_id,
			m.title,
			sm.score::float8,
			sm.rank
		FROM similar_movies sm
		JOIN movies m ON m.id = sm.similar_movie_id
		WHERE sm.movie_id = $1
		ORDER BY sm.rank ASC, sm.score DESC, sm.similar_movie_id ASC
		LIMIT $2
	`, movieID, normalizeLimit(limit))
	if err != nil {
		return nil, fmt.Errorf("query similar movies: %w", err)
	}
	defer rows.Close()

	items, err := scanMovieScoreItems(rows)
	if err != nil {
		return nil, fmt.Errorf("scan similar movies: %w", err)
	}

	return items, nil
}

func (p *Postgres) GetPopularMovies(limit int) ([]model.MovieScoreItem, error) {
	if err := p.ensurePool(); err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), repositoryTimeout)
	defer cancel()

	rows, err := p.pool.Query(ctx, `
		SELECT
			m.id,
			m.title,
			AVG(ui.score)::float8 AS score,
			(ROW_NUMBER() OVER (
				ORDER BY COUNT(ui.id) DESC, AVG(ui.score) DESC, m.id ASC
			))::int AS rank
		FROM movies m
		JOIN user_interactions ui ON ui.movie_id = m.id
		GROUP BY m.id, m.title
		ORDER BY COUNT(ui.id) DESC, AVG(ui.score) DESC, m.id ASC
		LIMIT $1
	`, normalizeLimit(limit))
	if err != nil {
		return nil, fmt.Errorf("query popular movies: %w", err)
	}
	defer rows.Close()

	items, err := scanMovieScoreItems(rows)
	if err != nil {
		return nil, fmt.Errorf("scan popular movies: %w", err)
	}

	return items, nil
}

func (p *Postgres) SaveRecommendations(userID int, items []model.RecommendationItem) error {
	if len(items) == 0 {
		return nil
	}

	if err := p.ensurePool(); err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), repositoryTimeout)
	defer cancel()

	tx, err := p.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin save recommendations transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	for index, item := range items {
		rank := item.RankPosition
		if rank <= 0 {
			rank = index + 1
		}

		_, err := tx.Exec(ctx, `
			INSERT INTO recommendations (
				user_id,
				movie_id,
				score,
				rank,
				model_version,
				generated_at
			)
			VALUES ($1, $2, $3, $4, 'api', now())
			ON CONFLICT (user_id, movie_id, model_version)
			DO UPDATE SET
				score = EXCLUDED.score,
				rank = EXCLUDED.rank,
				generated_at = EXCLUDED.generated_at
		`, userID, item.MovieID, item.Score, rank)
		if err != nil {
			return fmt.Errorf("save recommendation movie_id=%d: %w", item.MovieID, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit save recommendations transaction: %w", err)
	}

	return nil
}

func (p *Postgres) ensurePool() error {
	if p == nil || p.pool == nil {
		return ErrRepositoryNotInitialized
	}

	return nil
}

func normalizeLimit(limit int) int {
	if limit <= 0 {
		return 10
	}

	if limit > 100 {
		return 100
	}

	return limit
}

func scanRecommendationItems(rows pgx.Rows) ([]model.RecommendationItem, error) {
	items := make([]model.RecommendationItem, 0)
	for rows.Next() {
		var item model.RecommendationItem
		if err := rows.Scan(&item.MovieID, &item.Title, &item.Score, &item.RankPosition); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return items, nil
}

func scanMovieScoreItems(rows pgx.Rows) ([]model.MovieScoreItem, error) {
	items := make([]model.MovieScoreItem, 0)
	for rows.Next() {
		var item model.MovieScoreItem
		if err := rows.Scan(&item.MovieID, &item.Title, &item.Score, &item.RankPosition); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return items, nil
}
