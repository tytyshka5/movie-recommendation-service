package service

import "movie-recommendation-service/api/internal/model"

type UserRepository interface {
	GetUserHistory(userID int) ([]model.Interaction, error)
}

type UserService struct {
	repo UserRepository
}

func NewUserService(repo UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) GetHistory(userID int) (model.UserHistoryResponse, error) {
	if userID <= 0 {
		return model.UserHistoryResponse{}, ErrInvalidUserID
	}

	items, err := s.repo.GetUserHistory(userID)
	if err != nil {
		return model.UserHistoryResponse{}, err
	}

	return model.UserHistoryResponse{
		UserID: userID,
		Items:  items,
	}, nil
}
