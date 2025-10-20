package routes

import (
	alumsControllers "github.com/JuansebastianReyes/api-rest-gin.git/controllers"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {
	albumsGroup := r.Group("/albums")
	{
		albumsGroup.GET("/", alumsControllers.GetAllAlbums)
		albumsGroup.GET("/:id", alumsControllers.GetAlbumByID)
		albumsGroup.POST("/", alumsControllers.CreateAlbum)
		albumsGroup.PUT("/:id", alumsControllers.UpdateAlbum)
	}
}
