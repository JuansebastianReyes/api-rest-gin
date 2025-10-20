package database

import (
	"context"
	"fmt"
	"log"

	"github.com/JuansebastianReyes/api-rest-gin.git/until"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

var MongoClient *mongo.Client

func ConnectDB() *mongo.Client {
	if MongoClient != nil {
		return MongoClient
	}

	// Obtener la URI de MongoDB desde las variables de entorno
	mongoURI := until.GetEnv("MONGODB_URI")
	if mongoURI == "" {
		log.Fatal("MONGODB_URI environment variable is not set")
	}

	// Use the SetServerAPIOptions() method to set the version of the Stable API on the client
	serverAPI := options.ServerAPI(options.ServerAPIVersion1)
	opts := options.Client().ApplyURI(mongoURI).SetServerAPIOptions(serverAPI)
	// Create a new client and connect to the server
	client, err := mongo.Connect(opts)
	if err != nil {
		panic(err)
	}

	// Send a ping to confirm a successful connection
	if err := client.Ping(context.TODO(), readpref.Primary()); err != nil {
		panic(err)
	}
	fmt.Println("Pinged your deployment. You successfully connected to MongoDB!")
	MongoClient = client
	return MongoClient
}

func GetDBCollection(collectionName string) *mongo.Collection {
	dbName := until.GetEnv("MONGO_DATABASE")
	if dbName == "" {
		log.Fatal("MONGO_DATABASE environment variable is not set")
	}

	client := ConnectDB()
	return client.Database(dbName).Collection(collectionName)
}
