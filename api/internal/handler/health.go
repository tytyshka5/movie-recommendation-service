package handler

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"movie-recommendation-service/api/internal/model"
	"movie-recommendation-service/api/internal/service"
)

type HealthHandler struct {
	healthService *service.HealthService
	log           *slog.Logger
}

func NewHealthHandler(healthService *service.HealthService, log *slog.Logger) *HealthHandler {
	return &HealthHandler{
		healthService: healthService,
		log:           log,
	}
}

func (h *HealthHandler) Health(c *gin.Context) {
	if err := h.healthService.Check(c.Request.Context()); err != nil {
		h.log.Error("health check failed", slog.String("error", err.Error()))
		c.JSON(http.StatusServiceUnavailable, model.ErrorResponse{Error: "service unavailable"})
		return
	}

	c.JSON(http.StatusOK, model.HealthResponse{Status: "ok"})
}
