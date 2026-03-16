package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize the database
	initDB()

	// Create Gin router
	router := gin.Default()

	// Add CORS middleware
	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// API Routes
	api := router.Group("/api")
	{
		// Feedback endpoints
		api.POST("/feedback", createFeedback)
		api.GET("/feedback", listFeedback)
		api.GET("/feedback/:id", getFeedback)
		api.PATCH("/feedback/:id", updateFeedback)
		api.DELETE("/feedback/:id", deleteFeedback)
	}

	// Serve frontend static files
	router.Static("/static", "./static")
	router.StaticFile("/", "./static/index.html")

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("🚀 Server starting on http://localhost:%s\n", port)
	log.Fatal(router.Run(":" + port))
}
