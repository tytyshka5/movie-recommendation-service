package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"movie-recommendation-service/api/internal/model"
	"movie-recommendation-service/api/internal/service"
)

type RecommendationHandler struct {
	service *service.RecommendationService
	log     *slog.Logger
}

func NewRecommendationHandler(service *service.RecommendationService, log *slog.Logger) *RecommendationHandler {
	return &RecommendationHandler{
		service: service,
		log:     log,
	}
}

func (h *RecommendationHandler) GetRecommendations(c *gin.Context) {
	userID, ok := parsePositiveIntParam(c, "user_id", "invalid user id")
	if !ok {
		return
	}

	limit, ok := parseLimitQuery(c)
	if !ok {
		return
	}

	response, err := h.service.GetRecommendations(userID, limit)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (h *RecommendationHandler) handleError(c *gin.Context, err error) {
	if errors.Is(err, service.ErrInvalidUserID) {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: "invalid user id"})
		return
	}

	h.log.Error("recommendation service failed", slog.String("error", err.Error()))
	c.JSON(http.StatusInternalServerError, model.ErrorResponse{Error: "internal server error"})
}
