package main

import (
	"log"
	"os"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"github.com/wira/photo-gallery/backend/config"
	"github.com/wira/photo-gallery/backend/middleware"
	"github.com/wira/photo-gallery/backend/models"
	"github.com/wira/photo-gallery/backend/routes"
)

func main() {
	// Load environment variables
	err := godotenv.Load()
	if err != nil {
		log.Println(".env file not found, using environment variables")
	}

	// Connect to database and ImageKit
	config.ConnectDatabase()
	config.ConnectImageKit()

	// Database migration
	err = config.DB.AutoMigrate(
		&models.User{},
		&models.Photo{},
	)

	if err != nil {
		log.Fatal("Database migration failed:", err)
	}

	log.Println("Database migration berhasil!")

	// Initialize Gin
	router := gin.Default()

	// CORS Configuration
	router.Use(cors.New(cors.Config{
		AllowOrigins: []string{
			"http://localhost:3000",
			"http://127.0.0.1:3000",
			"https://fe-pixora-next.vercel.app",
		},
		AllowMethods: []string{
			"GET",
			"POST",
			"PUT",
			"PATCH",
			"DELETE",
			"OPTIONS",
		},
		AllowHeaders: []string{
			"Origin",
			"Content-Type",
			"Accept",
			"Authorization",
		},
		ExposeHeaders: []string{
			"Content-Length",
		},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Health Check
	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"success": true,
			"message": "Yeon API is running",
		})
	})

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"success": true,
			"message": "API is healthy",
		})
	})

	// API Routes
	api := router.Group("/api")

	// Auth Routes
	authRoutes := api.Group("/auth")
	routes.AuthRoutes(authRoutes)

	// Photo Routes
	photoRoutes := api.Group("/photos")
	photoRoutes.Use(middleware.AuthMiddleware())
	routes.PhotoRoutes(photoRoutes)

	// Server Configuration
	port := os.Getenv("PORT")

	if port == "" {
		port = "8080"
	}

	log.Printf("Server running on port %s", port)

	// Start Server
	log.Fatal(router.Run("0.0.0.0:" + port))
}
