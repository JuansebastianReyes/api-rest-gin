package handlers

import (
	"github.com/JuansebastianReyes/api-rest-gin.git/cqrs/queries"
	repository "github.com/JuansebastianReyes/api-rest-gin.git/repositories"
)

// GetAlbumByIDHandler maneja la consulta de obtener un álbum por ID
type GetAlbumByIDHandler struct {
	readRepository repository.AlbumReadRepository
}

// NewGetAlbumByIDHandler crea una nueva instancia del handler
func NewGetAlbumByIDHandler() *GetAlbumByIDHandler {
	return &GetAlbumByIDHandler{
		readRepository: repository.NewAlbumReadRepository(),
	}
}

// Handle ejecuta la consulta de obtener un álbum por ID
func (h *GetAlbumByIDHandler) Handle(query queries.GetAlbumByIDQuery) (queries.GetAlbumByIDResult, error) {
	// Ejecutar la operación de lectura
	album, err := h.readRepository.GetAlbumByID(query.ID)
	if err != nil {
		return queries.GetAlbumByIDResult{}, err
	}

	// Convertir modelo de dominio a DTO de respuesta
	result := queries.GetAlbumByIDResult{
		ID:       album.ID,
		Title:    album.Title,
		Artist:   album.Artist,
		Year:     album.Year,
		CreateAt: album.CreateAt,
		UpdateAt: album.UpdateAt,
	}

	return result, nil
}
