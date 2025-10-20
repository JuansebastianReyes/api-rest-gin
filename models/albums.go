package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Album struct {
	ID       bson.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	Title    string        `json:"title" bson:"title"`
	Artist   string        `json:"artist" bson:"artist"`
	Year     int           `json:"year" bson:"year"`
	CreateAt time.Time     `bson:"created_at" json:"created_at"`
	UpdateAt time.Time     `bson:"updated_at" json:"updated_at"`
}

// AlbumRequest representa los datos de entrada para crear un álbum
type AlbumRequest struct {
	Title  string `json:"title" binding:"required"`
	Artist string `json:"artist" binding:"required"`
	Year   int    `json:"year" binding:"required"`
}

// NewAlbum crea una nueva instancia de Album con fechas inicializadas
func NewAlbum(title, artist string, year int) Album {
	now := time.Now()
	return Album{
		Title:    title,
		Artist:   artist,
		Year:     year,
		CreateAt: now,
		UpdateAt: now,
	}
}

// NewAlbumFromRequest crea un Album a partir de un AlbumRequest
func NewAlbumFromRequest(req AlbumRequest) Album {
	return NewAlbum(req.Title, req.Artist, req.Year)
}

// UpdateAlbumFromRequest actualiza un álbum existente con nuevos datos y actualiza la fecha updated_at
func UpdateAlbumFromRequest(existingAlbum Album, req AlbumRequest) Album {
	existingAlbum.Title = req.Title
	existingAlbum.Artist = req.Artist
	existingAlbum.Year = req.Year
	existingAlbum.UpdateAt = time.Now()
	return existingAlbum
}

type Albums []*Album
