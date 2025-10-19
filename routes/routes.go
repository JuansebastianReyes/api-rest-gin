package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/JuansebastianReyes/api-rest-gin.git/controllers"
)

func RegisterRoutes(r *gin.Engine) {
	albumsGroup := r.Group("/albums")
	{
		albumsGroup.GET("/", controllers.GetAlbums)
		albumsGroup.GET("/:id", controllers.GetAlbumByID)
		albumsGroup.POST("/", controllers.PostAlbums)
		albumsGroup.PUT("/:id", controllers.PutAlbum)
	}
}