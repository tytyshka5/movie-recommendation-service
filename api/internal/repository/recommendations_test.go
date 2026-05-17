package repository

import (
	"errors"
	"testing"

	"movie-recommendation-service/api/internal/model"
)

func TestNormalizeLimit(t *testing.T) {
	tests := []struct {
		name  string
		input int
		want  int
	}{
		{name: "default for zero", input: 0, want: 10},
		{name: "default for negative", input: -1, want: 10},
		{name: "keeps valid limit", input: 25, want: 25},
		{name: "caps large limit", input: 500, want: 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := normalizeLimit(tt.input); got != tt.want {
				t.Fatalf("normalizeLimit(%d) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}

func TestRepositoryMethodsReturnInitializationError(t *testing.T) {
	repo := &Postgres{}

	tests := []struct {
		name string
		run  func() error
	}{
		{name: "GetUserHistory", run: func() error {
			_, err := repo.GetUserHistory(1)
			return err
		}},
		{name: "GetRecommendationsByUserID", run: func() error {
			_, err := repo.GetRecommendationsByUserID(1, 10)
			return err
		}},
		{name: "GetSimilarMovies", run: func() error {
			_, err := repo.GetSimilarMovies(1, 10)
			return err
		}},
		{name: "GetPopularMovies", run: func() error {
			_, err := repo.GetPopularMovies(10)
			return err
		}},
		{name: "SaveRecommendations", run: func() error {
			return repo.SaveRecommendations(1, []model.RecommendationItem{{MovieID: 1, Score: 0.9, RankPosition: 1}})
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.run()
			if !errors.Is(err, ErrRepositoryNotInitialized) {
				t.Fatalf("got %v, want %v", err, ErrRepositoryNotInitialized)
			}
		})
	}
}

func TestSaveRecommendationsAllowsEmptyItemsWithoutDatabase(t *testing.T) {
	repo := &Postgres{}

	if err := repo.SaveRecommendations(1, nil); err != nil {
		t.Fatalf("got %v, want nil", err)
	}
}
