package routes

import (
	"github.com/gin-gonic/gin"
	"url-shortener/handlers"
	"url-shortener/middleware"
)

func RegisterRoutes(r *gin.Engine){

	r.Use(middleware.CORSMiddleware())
	r.Use(gin.Logger())
	r.Use(gin.Recovery())


	api := r.Group("/api/v1")
	{
		api.POST("/shorten",
		middleware.RateLimitMiddleware(10),
		handlers.ShortenURL, 
	)
    
	api.GET("/stats/:shortCode", middleware.RateLimitMiddleware(30), handlers.GetURLStats)
	}

	r.GET("/:shortCode", middleware.RateLimitMiddleware(100), handlers.ExpandURL)

	r.GET("/health", func(c *gin.Context){
		c.JSON(200, gin.H{
			"status" : "ok",
			"service" : "url-shortener",
			"timestamp" : "2025-01-01T00:00:00Z",
		})
	})

}