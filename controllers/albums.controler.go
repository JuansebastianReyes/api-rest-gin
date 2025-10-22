package controllers

// importa model para usar el struct de album
import (
	"net/http"

	"github.com/JuansebastianReyes/api-rest-gin.git/cqrs/commands"
	"github.com/JuansebastianReyes/api-rest-gin.git/cqrs/handlers"
	"github.com/JuansebastianReyes/api-rest-gin.git/cqrs/queries"
	"github.com/gin-gonic/gin"
)

func CreateAlbum(c *gin.Context) {
	// Bind del comando
	var cmd commands.CreateAlbumCommand
	if err := c.ShouldBindJSON(&cmd); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Ejecutar comando a través del handler
	handler := handlers.NewCreateAlbumHandler()
	result, err := handler.Handle(cmd)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, result)
}

func GetAllAlbums(c *gin.Context) {
	// Crear query
	query := queries.GetAllAlbumsQuery{}

	// Ejecutar query a través del handler
	handler := handlers.NewGetAllAlbumsHandler()
	result, err := handler.Handle(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

func GetAlbumByID(c *gin.Context) {
	id := c.Param("id")
	
	// Crear query
	query := queries.GetAlbumByIDQuery{ID: id}

	// Ejecutar query a través del handler
	handler := handlers.NewGetAlbumByIDHandler()
	result, err := handler.Handle(query)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

func UpdateAlbum(c *gin.Context) {
	id := c.Param("id")
	
	// Bind del comando
	var cmd commands.UpdateAlbumCommand
	if err := c.ShouldBindJSON(&cmd); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	// Asignar el ID del parámetro de la URL
	cmd.ID = id

	// Ejecutar comando a través del handler
	handler := handlers.NewUpdateAlbumHandler()
	result, err := handler.Handle(cmd)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}
