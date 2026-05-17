package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"movie-recommendation-service/api/internal/model"
)

var ErrMLServiceUnavailable = errors.New("recommendation ml service unavailable")

type ModelTrainingService struct {
	baseURL    string
	httpClient *http.Client
}

func NewModelTrainingService(baseURL string) *ModelTrainingService {
	return &ModelTrainingService{
		baseURL: strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{
			Timeout: 120 * time.Second,
		},
	}
}

func (s *ModelTrainingService) TrainModel(ctx context.Context) (model.TrainModelResponse, error) {
	if s == nil || s.baseURL == "" {
		return model.TrainModelResponse{}, ErrMLServiceUnavailable
	}

	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		s.baseURL+"/train",
		bytes.NewReader(nil),
	)
	if err != nil {
		return model.TrainModelResponse{}, fmt.Errorf("create ml train request: %w", err)
	}

	response, err := s.httpClient.Do(request)
	if err != nil {
		return model.TrainModelResponse{}, fmt.Errorf("%w: %v", ErrMLServiceUnavailable, err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return model.TrainModelResponse{}, fmt.Errorf("ml train failed with status %d", response.StatusCode)
	}

	var payload model.TrainModelResponse
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		return model.TrainModelResponse{}, fmt.Errorf("decode ml train response: %w", err)
	}

	return payload, nil
}
