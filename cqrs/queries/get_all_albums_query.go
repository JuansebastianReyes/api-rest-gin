package queries

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// GetAllAlbumsQuery representa la consulta para obtener todos los álbumes
type GetAllAlbumsQuery struct {
	// Podríamos agregar filtros aquí en el futuro
	// Limit  int `json:"limit,omitempty"`
	// Offset int `json:"offset,omitempty"`
}

// AlbumQueryResult representa un álbum en el resultado de la consulta
type AlbumQueryResult struct {
	ID       bson.ObjectID `json:"id" bson:"_id,omitempty"`
	Title    string        `json:"title" bson:"title"`
	Artist   string        `json:"artist" bson:"artist"`
	Year     int           `json:"year" bson:"year"`
	CreateAt time.Time     `json:"created_at" bson:"created_at"`
	UpdateAt time.Time     `json:"updated_at" bson:"updated_at"`
}

// GetAllAlbumsResult representa el resultado de la consulta
type GetAllAlbumsResult struct {
	Albums []AlbumQueryResult `json:"albums"`
	Total  int                `json:"total"`
}
