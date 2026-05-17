package model

import "time"

type User struct {
	ID        int       `json:"id"`
	Username  string    `json:"username"`
	CreatedAt time.Time `json:"created_at"`
}

type Movie struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	Genres      []string  `json:"genres"`
	ReleaseYear int       `json:"release_year"`
	CreatedAt   time.Time `json:"created_at"`
}

type Interaction struct {
	ID              int       `json:"id"`
	UserID          int       `json:"user_id"`
	MovieID         int       `json:"movie_id"`
	InteractionType string    `json:"interaction_type"`
	Score           float64   `json:"score"`
	CreatedAt       time.Time `json:"created_at"`
}

type Recommendation struct {
	ID           int       `json:"id"`
	UserID       int       `json:"user_id"`
	MovieID      int       `json:"movie_id"`
	Score        float64   `json:"score"`
	Rank         int       `json:"rank"`
	ModelVersion string    `json:"model_version"`
	GeneratedAt  time.Time `json:"generated_at"`
}

type SimilarMovie struct {
	ID             int       `json:"id"`
	MovieID        int       `json:"movie_id"`
	SimilarMovieID int       `json:"similar_movie_id"`
	Score          float64   `json:"score"`
	Rank           int       `json:"rank"`
	ModelVersion   string    `json:"model_version"`
	GeneratedAt    time.Time `json:"generated_at"`
}
