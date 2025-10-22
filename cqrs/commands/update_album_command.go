package commands

import (
	"time"

	"github.com/JuansebastianReyes/api-rest-gin.git/models"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// UpdateAlbumCommand representa el comando para actualizar un álbum
type UpdateAlbumCommand struct {
	ID     string `json:"id" binding:"required"`
	Title  string `json:"title" binding:"required"`
	Artist string `json:"artist" binding:"required"`
	Year   int    `json:"year" binding:"required"`
}

// UpdateAlbumResult representa el resultado del comando
type UpdateAlbumResult struct {
	ID       bson.ObjectID `json:"id" bson:"_id,omitempty"`
	Title    string        `json:"title" bson:"title"`
	Artist   string        `json:"artist" bson:"artist"`
	Year     int           `json:"year" bson:"year"`
	CreateAt time.Time     `json:"created_at" bson:"created_at"`
	UpdateAt time.Time     `json:"updated_at" bson:"updated_at"`
}

// ToAlbumUpdate convierte el comando a un modelo Album para actualización
func (cmd UpdateAlbumCommand) ToAlbumUpdate(existingAlbum models.Album) models.Album {
	return models.Album{
		ID:       existingAlbum.ID,
		Title:    cmd.Title,
		Artist:   cmd.Artist,
		Year:     cmd.Year,
		CreateAt: existingAlbum.CreateAt, // Mantiene la fecha de creación original
		UpdateAt: time.Now(),             // Actualiza la fecha de modificación
	}
}

// FromAlbumUpdate convierte un modelo Album a UpdateAlbumResult
func FromAlbumUpdate(album models.Album) UpdateAlbumResult {
	return UpdateAlbumResult{
		ID:       album.ID,
		Title:    album.Title,
		Artist:   album.Artist,
		Year:     album.Year,
		CreateAt: album.CreateAt,
		UpdateAt: album.UpdateAt,
	}
}
