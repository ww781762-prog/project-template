package main

import (
	"my-app/handlers"
	"my-app/middleware"
	"my-app/repository"
	"my-app/service"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func SetupRoutes() *gin.Engine {
	router := gin.Default()
	router.Use(middleware.CORSMiddleware())

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := router.Group("/api/v1")
	api.Use(middleware.APIKeyAuth())

	// --- Example 模块 ---
	exampleRepo := repository.NewExampleRepository(DB)
	exampleService := service.NewExampleService(exampleRepo)
	exampleHandler := handlers.NewExampleHandler(exampleService)

	examples := api.Group("/examples")
	examples.Use(middleware.SimpleRateLimit(60, time.Minute))
	{
		examples.GET("", exampleHandler.List)
		examples.GET("/:id", exampleHandler.GetByID)
		examples.POST("", exampleHandler.Create)
		examples.PUT("/:id", exampleHandler.Update)
		examples.DELETE("/:id", exampleHandler.Delete)
	}

	return router
}
