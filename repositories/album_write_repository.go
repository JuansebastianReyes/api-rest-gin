package repository

import (
	"context"
	"time"

	"github.com/JuansebastianReyes/api-rest-gin.git/database"
	"github.com/JuansebastianReyes/api-rest-gin.git/models"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// AlbumWriteRepository maneja las operaciones de escritura (comandos)
type AlbumWriteRepository interface {
	CreateAlbum(album models.Album) (models.Album, error)
	UpdateAlbum(id string, album models.Album) (models.Album, error)
}

type albumWriteRepository struct{}

// NewAlbumWriteRepository crea una nueva instancia del repositorio de escritura
func NewAlbumWriteRepository() AlbumWriteRepository {
	return &albumWriteRepository{}
}

// getWriteCollection obtiene la colección para operaciones de escritura
func (r *albumWriteRepository) getWriteCollection() *mongo.Collection {
	return database.GetDBCollection("albums")
}

// CreateAlbum inserta un nuevo álbum en la base de datos
func (r *albumWriteRepository) CreateAlbum(album models.Album) (models.Album, error) {
	collection := r.getWriteCollection()
	if collection == nil {
		return models.Album{}, mongo.ErrClientDisconnected
	}

	// Establecer timestamps
	album.CreateAt = time.Now()
	album.UpdateAt = time.Now()

	result, err := collection.InsertOne(context.TODO(), album)
	if err != nil {
		return models.Album{}, err
	}

	// Asignar el ID generado
	album.ID = result.InsertedID.(bson.ObjectID)
	return album, nil
}

// UpdateAlbum actualiza un álbum existente en la base de datos
func (r *albumWriteRepository) UpdateAlbum(id string, album models.Album) (models.Album, error) {
	collection := r.getWriteCollection()
	if collection == nil {
		return models.Album{}, mongo.ErrClientDisconnected
	}

	// Convertir string ID a ObjectID
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return models.Album{}, err
	}

	// Actualizar timestamp
	album.UpdateAt = time.Now()

	// Crear filtro y actualización
	filter := bson.M{"_id": objectID}
	update := bson.M{
		"$set": bson.M{
			"title":     album.Title,
			"artist":    album.Artist,
			"year":      album.Year,
			"update_at": album.UpdateAt,
		},
	}

	// Ejecutar actualización
	_, err = collection.UpdateOne(context.TODO(), filter, update)
	if err != nil {
		return models.Album{}, err
	}

	// Obtener el álbum actualizado
	var updatedAlbum models.Album
	err = collection.FindOne(context.TODO(), filter).Decode(&updatedAlbum)
	if err != nil {
		return models.Album{}, err
	}

	return updatedAlbum, nil
}
