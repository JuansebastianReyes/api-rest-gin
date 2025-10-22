package queries

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// GetAlbumByIDQuery representa la consulta para obtener un álbum por ID
type GetAlbumByIDQuery struct {
	ID string `json:"id" binding:"required"`
}

// GetAlbumByIDResult representa el resultado de la consulta
type GetAlbumByIDResult struct {
	ID       bson.ObjectID `json:"id" bson:"_id,omitempty"`
	Title    string        `json:"title" bson:"title"`
	Artist   string        `json:"artist" bson:"artist"`
	Year     int           `json:"year" bson:"year"`
	CreateAt time.Time     `json:"created_at" bson:"created_at"`
	UpdateAt time.Time     `json:"updated_at" bson:"updated_at"`
}
