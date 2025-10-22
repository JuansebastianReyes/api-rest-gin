package handlers

import (
	"github.com/JuansebastianReyes/api-rest-gin.git/cqrs/queries"
	"github.com/JuansebastianReyes/api-rest-gin.git/models"
	repository "github.com/JuansebastianReyes/api-rest-gin.git/repositories"
)

// GetAllAlbumsHandler maneja la consulta de obtener todos los álbumes
type GetAllAlbumsHandler struct {
	readRepository repository.AlbumReadRepository
}

// NewGetAllAlbumsHandler crea una nueva instancia del handler
func NewGetAllAlbumsHandler() *GetAllAlbumsHandler {
	return &GetAllAlbumsHandler{
		readRepository: repository.NewAlbumReadRepository(),
	}
}

// Handle ejecuta la consulta de obtener todos los álbumes
func (h *GetAllAlbumsHandler) Handle(query queries.GetAllAlbumsQuery) (queries.GetAllAlbumsResult, error) {
	// Ejecutar la operación de lectura
	albums, err := h.readRepository.GetAllAlbums()
	if err != nil {
		return queries.GetAllAlbumsResult{}, err
	}

	// Convertir modelos de dominio a DTOs de respuesta
	albumResults := make([]queries.AlbumQueryResult, len(albums))
	for i, album := range albums {
		albumResults[i] = convertToAlbumQueryResult(album)
	}

	// Crear resultado de la consulta
	result := queries.GetAllAlbumsResult{
		Albums: albumResults,
		Total:  len(albumResults),
	}

	return result, nil
}

// convertToAlbumQueryResult convierte un modelo Album a AlbumQueryResult
func convertToAlbumQueryResult(album models.Album) queries.AlbumQueryResult {
	return queries.AlbumQueryResult{
		ID:       album.ID,
		Title:    album.Title,
		Artist:   album.Artist,
		Year:     album.Year,
		CreateAt: album.CreateAt,
		UpdateAt: album.UpdateAt,
	}
}
