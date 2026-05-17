package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"movie-recommendation-service/api/internal/model"
	"movie-recommendation-service/api/internal/service"
)

type OperationsHandler struct {
	modelTrainingService  *service.ModelTrainingService
	recommendationService *service.RecommendationService
	log                   *slog.Logger
}

func NewOperationsHandler(
	modelTrainingService *service.ModelTrainingService,
	recommendationService *service.RecommendationService,
	log *slog.Logger,
) *OperationsHandler {
	return &OperationsHandler{
		modelTrainingService:  modelTrainingService,
		recommendationService: recommendationService,
		log:                   log,
	}
}

func (h *OperationsHandler) TrainModel(c *gin.Context) {
	h.runTraining(c)
}

func (h *OperationsHandler) GenerateRecommendations(c *gin.Context) {
	var request model.GenerateRecommendationsRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: "invalid request body"})
		return
	}

	if request.UserID <= 0 {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: "invalid user id"})
		return
	}
	if request.Limit < 0 {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: "invalid limit"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 130*time.Second)
	defer cancel()

	if _, err := h.modelTrainingService.TrainModel(ctx); err != nil {
		if errors.Is(err, service.ErrMLServiceUnavailable) {
			c.JSON(http.StatusServiceUnavailable, model.ErrorResponse{Error: "recommendation ml service unavailable"})
			return
		}

		h.log.Error("model training failed", slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{Error: "model training failed"})
		return
	}

	response, err := h.recommendationService.GenerateRecommendations(request.UserID, request.Limit)
	if err != nil {
		if errors.Is(err, service.ErrInvalidUserID) {
			c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: "invalid user id"})
			return
		}

		h.log.Error("generate recommendations failed", slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{Error: "internal server error"})
		return
	}

	c.JSON(http.StatusOK, response)
}

func (h *OperationsHandler) runTraining(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 130*time.Second)
	defer cancel()

	response, err := h.modelTrainingService.TrainModel(ctx)
	if err != nil {
		if errors.Is(err, service.ErrMLServiceUnavailable) {
			c.JSON(http.StatusServiceUnavailable, model.ErrorResponse{Error: "recommendation ml service unavailable"})
			return
		}

		h.log.Error("model training failed", slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{Error: "model training failed"})
		return
	}

	c.JSON(http.StatusOK, response)
}
