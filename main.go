package main

import (
	"diary-app/config"
	"diary-app/controllers"
	"diary-app/middlewares"
	"diary-app/models"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// Connect to Database
	config.ConnectDatabase()

	// Migrate Models
	config.DB.AutoMigrate(&models.User{}, &models.Diary{})

	r := gin.Default()

	// CORS Configuration
	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	r.Use(cors.New(config))

	// Public Routes
	public := r.Group("/api/auth")
	{
		public.POST("/register", controllers.Register)
		public.POST("/login", controllers.Login)
	}

	// Protected Routes
	protected := r.Group("/api/diaries")
	protected.Use(middlewares.JwtAuthMiddleware())
	{
		protected.POST("/", controllers.CreateDiary)
		protected.GET("/", controllers.FindDiaries)
		protected.GET("/:id", controllers.FindDiary)
		protected.PUT("/:id", controllers.UpdateDiary)
		protected.DELETE("/:id", controllers.DeleteDiary)
	}

	r.Run(":8081")
}
