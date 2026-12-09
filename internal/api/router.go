package api

import (
	"time"

	"tsdb-go/internal/storage"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// SetupRouter creates and configures the Gin router
func SetupRouter(store storage.Store) *gin.Engine {
	// Set Gin mode (can be set via GIN_MODE env var)
	// gin.SetMode(gin.ReleaseMode)

	router := gin.Default()

	// CORS configuration
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Create handler
	handler := NewHandler(store)

	// Routes
	router.GET("/", handler.GetDashboard)
	router.GET("/health", handler.GetHealth)
	router.GET("/series", handler.ListSeries)
	router.POST("/series", handler.CreateSeries)
	router.POST("/points", handler.InsertPoints)
	router.GET("/series/:name", handler.GetSeriesRange)
	router.POST("/query", handler.ExecuteQuery)

	return router
}
