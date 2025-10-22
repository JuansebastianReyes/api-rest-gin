package repository

import (
	"context"

	"github.com/JuansebastianReyes/api-rest-gin.git/database"
	"github.com/JuansebastianReyes/api-rest-gin.git/models"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// AlbumReadRepository maneja las operaciones de lectura (queries)
type AlbumReadRepository interface {
	GetAllAlbums() ([]models.Album, error)
	GetAlbumByID(id string) (models.Album, error)
}

type albumReadRepository struct{}

// NewAlbumReadRepository crea una nueva instancia del repositorio de lectura
func NewAlbumReadRepository() AlbumReadRepository {
	return &albumReadRepository{}
}

// getReadCollection obtiene la colección para operaciones de lectura
func (r *albumReadRepository) getReadCollection() *mongo.Collection {
	return database.GetDBCollection("albums")
}

// GetAllAlbums obtiene todos los álbumes de la base de datos
func (r *albumReadRepository) GetAllAlbums() ([]models.Album, error) {
	collection := r.getReadCollection()
	if collection == nil {
		return nil, mongo.ErrClientDisconnected
	}

	cursor, err := collection.Find(context.TODO(), bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())

	var albums []models.Album
	if err = cursor.All(context.TODO(), &albums); err != nil {
		return nil, err
	}

	return albums, nil
}

// GetAlbumByID obtiene un álbum específico por su ID
func (r *albumReadRepository) GetAlbumByID(id string) (models.Album, error) {
	collection := r.getReadCollection()
	if collection == nil {
		return models.Album{}, mongo.ErrClientDisconnected
	}

	// Convertir string ID a ObjectID
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return models.Album{}, err
	}

	var album models.Album
	err = collection.FindOne(context.TODO(), bson.M{"_id": objectID}).Decode(&album)
	if err != nil {
		return models.Album{}, err
	}

	return album, nil
}
