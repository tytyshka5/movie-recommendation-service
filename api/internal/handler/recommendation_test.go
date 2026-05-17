package handler

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"movie-recommendation-service/api/internal/service"
)

func TestRecommendationHandlerInvalidUserID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	recommendationService := service.NewRecommendationService(nil, nil, slog.Default())
	handler := NewRecommendationHandler(recommendationService, slog.Default())

	router := gin.New()
	router.GET("/recommendations/:user_id", handler.GetRecommendations)

	request := httptest.NewRequest(http.MethodGet, "/recommendations/not-a-number", nil)
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}

	if response.Body.String() != `{"error":"invalid user id"}` {
		t.Fatalf("body = %q", response.Body.String())
	}
}
