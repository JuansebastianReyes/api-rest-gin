package handlers

import (
	"github.com/JuansebastianReyes/api-rest-gin.git/cqrs/commands"
	repository "github.com/JuansebastianReyes/api-rest-gin.git/repositories"
)

// UpdateAlbumHandler maneja el comando de actualizar álbum
type UpdateAlbumHandler struct {
	writeRepository repository.AlbumWriteRepository
	readRepository  repository.AlbumReadRepository
}

// NewUpdateAlbumHandler crea una nueva instancia del handler
func NewUpdateAlbumHandler() *UpdateAlbumHandler {
	return &UpdateAlbumHandler{
		writeRepository: repository.NewAlbumWriteRepository(),
		readRepository:  repository.NewAlbumReadRepository(),
	}
}

// Handle ejecuta el comando de actualizar álbum
func (h *UpdateAlbumHandler) Handle(cmd commands.UpdateAlbumCommand) (commands.UpdateAlbumResult, error) {
	// Obtener el álbum existente usando el repositorio de lectura
	existingAlbum, err := h.readRepository.GetAlbumByID(cmd.ID)
	if err != nil {
		return commands.UpdateAlbumResult{}, err
	}

	// Convertir comando a modelo de dominio actualizado
	updatedAlbum := cmd.ToAlbumUpdate(existingAlbum)
	updatedAlbum.CreateAt = existingAlbum.CreateAt // Mantener fecha de creación

	// Ejecutar la operación de escritura usando el repositorio de escritura
	finalAlbum, err := h.writeRepository.UpdateAlbum(cmd.ID, updatedAlbum)
	if err != nil {
		return commands.UpdateAlbumResult{}, err
	}

	// Convertir resultado a DTO de respuesta
	result := commands.UpdateAlbumResult{
		ID:       finalAlbum.ID,
		Title:    finalAlbum.Title,
		Artist:   finalAlbum.Artist,
		Year:     finalAlbum.Year,
		CreateAt: finalAlbum.CreateAt,
		UpdateAt: finalAlbum.UpdateAt,
	}

	return result, nil
}
