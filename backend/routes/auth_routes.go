package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/wira/photo-gallery/backend/handlers"
	"github.com/wira/photo-gallery/backend/middleware"
)

func AuthRoutes(router *gin.RouterGroup) {
	router.POST("/register", handlers.Register)
	router.POST("/login", handlers.Login)

	router.GET("/me", middleware.AuthMiddleware(), handlers.GetMe)
	router.POST("/logout", middleware.AuthMiddleware(), handlers.Logout)
}
