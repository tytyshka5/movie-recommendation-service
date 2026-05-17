package model

type RecommendationItem struct {
	MovieID      int     `json:"movie_id"`
	Title        string  `json:"title,omitempty"`
	Score        float64 `json:"score"`
	RankPosition int     `json:"rank_position"`
}

type MovieScoreItem struct {
	MovieID      int     `json:"movie_id"`
	Title        string  `json:"title,omitempty"`
	Score        float64 `json:"score"`
	RankPosition int     `json:"-"`
}

type RecommendationsResponse struct {
	UserID int                  `json:"user_id"`
	Source string               `json:"source"`
	Items  []RecommendationItem `json:"items"`
}

type GenerateRecommendationsRequest struct {
	UserID int `json:"user_id"`
	Limit  int `json:"limit"`
}

type GenerateRecommendationsResponse struct {
	Status string               `json:"status"`
	UserID int                  `json:"user_id"`
	Items  []RecommendationItem `json:"items"`
}

type SimilarMoviesResponse struct {
	MovieID int              `json:"movie_id"`
	Source  string           `json:"source"`
	Items   []MovieScoreItem `json:"items"`
}

type UserHistoryResponse struct {
	UserID int           `json:"user_id"`
	Items  []Interaction `json:"items"`
}

type StatusResponse struct {
	Status string `json:"status"`
}

type TrainModelResponse struct {
	Status               string `json:"status"`
	Message              string `json:"message"`
	UsersProcessed       int    `json:"users_processed"`
	RecommendationsSaved int    `json:"recommendations_saved"`
	SimilarMoviesSaved   int    `json:"similar_movies_saved"`
}
