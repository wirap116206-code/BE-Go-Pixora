package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/wira/photo-gallery/backend/handlers"
)

func PhotoRoutes(router *gin.RouterGroup) {
	router.POST("/", handlers.UploadPhoto)
	router.GET("/", handlers.GetAllPhotos)
	router.GET("/:id", handlers.GetPhotoByID)
	router.PATCH("/:id", handlers.UpdatePhoto)
	router.DELETE("/:id", handlers.DeletePhoto)
	router.PUT("/:id/image", handlers.ReplacePhotoImage)

}
