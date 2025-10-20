package controllers

// importa model para usar el struct de album
import (
	"net/http"

	"github.com/JuansebastianReyes/api-rest-gin.git/models"
	"github.com/JuansebastianReyes/api-rest-gin.git/services"
	"github.com/gin-gonic/gin"
)

func CreateAlbum(c *gin.Context) {
	var album models.Album
	req := models.AlbumRequest{}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	album, err := services.CreateAlbum(models.NewAlbumFromRequest(req))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, album)
}

func GetAllAlbums(c *gin.Context) {
	albums, err := services.GetAllAlbums()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, albums)
}

func GetAlbumByID(c *gin.Context) {
	id := c.Param("id")
	album, err := services.GetAlbumByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, album)
}

func UpdateAlbum(c *gin.Context) {
	id := c.Param("id")
	req := models.AlbumRequest{}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	updatedAlbum, err := services.UpdateAlbum(id, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, updatedAlbum)
}
