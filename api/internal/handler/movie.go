package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"movie-recommendation-service/api/internal/model"
	"movie-recommendation-service/api/internal/service"
)

type MovieHandler struct {
	service *service.MovieService
	log     *slog.Logger
}

func NewMovieHandler(service *service.MovieService, log *slog.Logger) *MovieHandler {
	return &MovieHandler{
		service: service,
		log:     log,
	}
}

func (h *MovieHandler) GetSimilarMovies(c *gin.Context) {
	movieID, ok := parsePositiveIntParam(c, "movie_id", "invalid movie id")
	if !ok {
		return
	}

	limit, ok := parseLimitQuery(c)
	if !ok {
		return
	}

	response, err := h.service.GetSimilarMovies(movieID, limit)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (h *MovieHandler) handleError(c *gin.Context, err error) {
	if errors.Is(err, service.ErrInvalidMovieID) {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: "invalid movie id"})
		return
	}

	h.log.Error("movie service failed", slog.String("error", err.Error()))
	c.JSON(http.StatusInternalServerError, model.ErrorResponse{Error: "internal server error"})
}
