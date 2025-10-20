package services

import (
	"github.com/JuansebastianReyes/api-rest-gin.git/models"
	albumRepository "github.com/JuansebastianReyes/api-rest-gin.git/repositories"
)

func CreateAlbum(album models.Album) (models.Album, error) {
	createdAlbum, err := albumRepository.CreateAlbum(album)

	if err != nil {
		return models.Album{}, err
	}

	return createdAlbum, nil
}

func GetAllAlbums() (models.Albums, error) {
	albums, err := albumRepository.GetAllAlbums()
	if err != nil {
		return nil, err
	}
	return albums, nil
}

func GetAlbumByID(id string) (models.Album, error) {
	album, err := albumRepository.GetAlbumByID(id)
	if err != nil {
		return models.Album{}, err
	}
	return *album, nil
}

func UpdateAlbum(id string, albumRequest models.AlbumRequest) (models.Album, error) {
	// verifica si album existe si no devuelve error
	existingAlbum, err := albumRepository.GetAlbumByID(id)
	if err != nil {
		return models.Album{}, err
	}

	// Actualizar el álbum con los nuevos datos y la fecha updated_at
	updatedAlbum := models.UpdateAlbumFromRequest(*existingAlbum, albumRequest)

	err = albumRepository.UpdateAlbum(id, updatedAlbum)
	if err != nil {
		return models.Album{}, err
	}

	// Obtener el álbum actualizado de la base de datos para retornarlo
	finalAlbum, err := albumRepository.GetAlbumByID(id)
	if err != nil {
		return models.Album{}, err
	}

	return *finalAlbum, nil
}
