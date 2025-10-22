package commands

import (
	"time"

	"github.com/JuansebastianReyes/api-rest-gin.git/models"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// CreateAlbumCommand representa el comando para crear un álbum
type CreateAlbumCommand struct {
	Title  string `json:"title" binding:"required"`
	Artist string `json:"artist" binding:"required"`
	Year   int    `json:"year" binding:"required"`
}

// CreateAlbumResult representa el resultado del comando
type CreateAlbumResult struct {
	ID       bson.ObjectID `json:"id" bson:"_id,omitempty"`
	Title    string        `json:"title" bson:"title"`
	Artist   string        `json:"artist" bson:"artist"`
	Year     int           `json:"year" bson:"year"`
	CreateAt time.Time     `json:"created_at" bson:"created_at"`
	UpdateAt time.Time     `json:"updated_at" bson:"updated_at"`
}

// ToAlbum convierte el comando a un modelo Album
func (cmd CreateAlbumCommand) ToAlbum() models.Album {
	now := time.Now()
	return models.Album{
		Title:    cmd.Title,
		Artist:   cmd.Artist,
		Year:     cmd.Year,
		CreateAt: now,
		UpdateAt: now,
	}
}

// FromAlbum convierte un modelo Album a CreateAlbumResult
func FromAlbum(album models.Album) CreateAlbumResult {
	return CreateAlbumResult{
		ID:       album.ID,
		Title:    album.Title,
		Artist:   album.Artist,
		Year:     album.Year,
		CreateAt: album.CreateAt,
		UpdateAt: album.UpdateAt,
	}
}
