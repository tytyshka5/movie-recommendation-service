package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"movie-recommendation-service/api/internal/model"
)

func parsePositiveIntParam(c *gin.Context, name string, errorMessage string) (int, bool) {
	value, err := strconv.Atoi(c.Param(name))
	if err != nil || value <= 0 {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: errorMessage})
		return 0, false
	}

	return value, true
}

func parseLimitQuery(c *gin.Context) (int, bool) {
	rawLimit := c.DefaultQuery("limit", "10")
	limit, err := strconv.Atoi(rawLimit)
	if err != nil || limit <= 0 {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: "invalid limit"})
		return 0, false
	}

	return limit, true
}
