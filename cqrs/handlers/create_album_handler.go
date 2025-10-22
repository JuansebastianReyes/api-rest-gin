package handlers

import (
	"github.com/JuansebastianReyes/api-rest-gin.git/cqrs/commands"
	repository "github.com/JuansebastianReyes/api-rest-gin.git/repositories"
)

// CreateAlbumHandler maneja el comando de crear álbum
type CreateAlbumHandler struct {
	writeRepository repository.AlbumWriteRepository
}

// NewCreateAlbumHandler crea una nueva instancia del handler
func NewCreateAlbumHandler() *CreateAlbumHandler {
	return &CreateAlbumHandler{
		writeRepository: repository.NewAlbumWriteRepository(),
	}
}

// Handle ejecuta el comando de crear álbum
func (h *CreateAlbumHandler) Handle(cmd commands.CreateAlbumCommand) (commands.CreateAlbumResult, error) {
	// Convertir comando a modelo de dominio
	album := cmd.ToAlbum()

	// Ejecutar la operación de escritura
	createdAlbum, err := h.writeRepository.CreateAlbum(album)
	if err != nil {
		return commands.CreateAlbumResult{}, err
	}

	// Convertir resultado a DTO de respuesta
	result := commands.CreateAlbumResult{
		ID:       createdAlbum.ID,
		Title:    createdAlbum.Title,
		Artist:   createdAlbum.Artist,
		Year:     createdAlbum.Year,
		CreateAt: createdAlbum.CreateAt,
		UpdateAt: createdAlbum.UpdateAt,
	}

	return result, nil
}
