package main

import (
	"log"
	"os"
	"time"

	"github.com/ShrutiTokekar/refundly/db"
	"github.com/ShrutiTokekar/refundly/handlers"
	"github.com/ShrutiTokekar/refundly/middleware"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment")
	}

	if err := db.Init(); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := db.InitRedis(); err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}

	if err := db.Migrate(); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	r := gin.Default()

	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.LimitRequestSize(1 << 20))

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "refundly"})
	})

	api := r.Group("/api/v1")
	api.Use(middleware.RequireAPIKey())
	api.Use(middleware.RateLimit(60, time.Minute))
	{
		api.POST("/returns/score", handlers.ScoreReturn)
		api.GET("/users/:id/history", handlers.GetUserHistory)
		api.GET("/analytics/flagged", handlers.GetFlaggedReturns)
		api.GET("/analytics/summary", handlers.GetAnalyticsSummary)
		api.POST("/returns/:id/approve", handlers.ApproveReturn)
		api.POST("/returns/:id/reject", handlers.RejectReturn)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Refundly running on :%s", port)
	r.Run(":" + port)
}
