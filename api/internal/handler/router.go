package handler

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"movie-recommendation-service/api/internal/model"
	"movie-recommendation-service/api/internal/service"
)

func NewRouter(
	healthService *service.HealthService,
	recommendationService *service.RecommendationService,
	movieService *service.MovieService,
	userService *service.UserService,
	modelTrainingService *service.ModelTrainingService,
	log *slog.Logger,
) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)

	router := gin.New()
	router.HandleMethodNotAllowed = true
	router.Use(gin.Recovery())
	router.Use(requestLogger(log))

	healthHandler := NewHealthHandler(healthService, log)
	recommendationHandler := NewRecommendationHandler(recommendationService, log)
	movieHandler := NewMovieHandler(movieService, log)
	userHandler := NewUserHandler(userService, log)
	operationsHandler := NewOperationsHandler(modelTrainingService, recommendationService, log)

	router.GET("/health", healthHandler.Health)
	router.GET("/recommendations/:user_id", recommendationHandler.GetRecommendations)
	router.GET("/movies/similar/:movie_id", movieHandler.GetSimilarMovies)
	router.GET("/users/:user_id/history", userHandler.GetHistory)
	router.POST("/model/train", operationsHandler.TrainModel)
	router.POST("/recommendations/generate", operationsHandler.GenerateRecommendations)

	router.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, model.ErrorResponse{Error: "route not found"})
	})

	router.NoMethod(func(c *gin.Context) {
		c.JSON(http.StatusMethodNotAllowed, model.ErrorResponse{Error: "method not allowed"})
	})

	return router
}

func requestLogger(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		log.Info(
			"http request",
			slog.String("method", c.Request.Method),
			slog.String("path", c.Request.URL.Path),
			slog.Int("status", c.Writer.Status()),
			slog.Duration("duration", time.Since(start)),
		)
	}
}
