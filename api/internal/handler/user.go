package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"movie-recommendation-service/api/internal/model"
	"movie-recommendation-service/api/internal/service"
)

type UserHandler struct {
	service *service.UserService
	log     *slog.Logger
}

func NewUserHandler(service *service.UserService, log *slog.Logger) *UserHandler {
	return &UserHandler{
		service: service,
		log:     log,
	}
}

func (h *UserHandler) GetHistory(c *gin.Context) {
	userID, ok := parsePositiveIntParam(c, "user_id", "invalid user id")
	if !ok {
		return
	}

	response, err := h.service.GetHistory(userID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (h *UserHandler) handleError(c *gin.Context, err error) {
	if errors.Is(err, service.ErrInvalidUserID) {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: "invalid user id"})
		return
	}

	h.log.Error("user service failed", slog.String("error", err.Error()))
	c.JSON(http.StatusInternalServerError, model.ErrorResponse{Error: "internal server error"})
}
