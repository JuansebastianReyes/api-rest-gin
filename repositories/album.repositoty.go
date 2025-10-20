package repository

import (
	"context"
	"fmt"

	"github.com/JuansebastianReyes/api-rest-gin.git/database"
	"github.com/JuansebastianReyes/api-rest-gin.git/models"
	"go.mongodb.org/mongo-driver/v2/bson"
)

var collection = database.GetDBCollection("albums")
var ctx = context.Background()

func CreateAlbum(album models.Album) (models.Album, error) {
	result, err := collection.InsertOne(ctx, album)
	if err != nil {
		return models.Album{}, err
	}

	// Asignar el ID generado por MongoDB al álbum
	if oid, ok := result.InsertedID.(bson.ObjectID); ok {
		album.ID = oid
	}

	return album, nil
}

func GetAllAlbums() (models.Albums, error) {
	var albums models.Albums
	cursor, err := collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	for cursor.Next(ctx) {
		var album models.Album
		if err := cursor.Decode(&album); err != nil {
			return nil, err
		}
		albums = append(albums, &album)
	}
	if err := cursor.Err(); err != nil {
		return nil, err
	}
	return albums, nil
}

func GetAlbumByID(id string) (*models.Album, error) {
	var album models.Album
	var err error

	// Convertir string ID a ObjectID
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, fmt.Errorf("invalid ID format: %v", err)
	}

	err = collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&album)
	if err != nil {
		return nil, err
	}
	return &album, nil
}

func UpdateAlbum(id string, album models.Album) error {

	// Convertir string ID a ObjectID
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return fmt.Errorf("invalid ID format: %v", err)
	}

	_, err = collection.UpdateOne(ctx, bson.M{"_id": objectID}, bson.M{"$set": album})
	if err != nil {
		return err
	}
	return nil
}
