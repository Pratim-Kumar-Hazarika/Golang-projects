package database

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/x/mongo/driver/mongocrypt/options"
)

func DBInstance() *mongo.Client {
	err := godotenv.Load("../../.env")
	if err != nil {
		log.Fatal("Error loading the .env variable")
	}
	MongoDb := os.Getenv("MONGO_DB")
	clientOptions := options.Client().ApplyURI(MongoDb)

	// Connect to MongoDB (Driver v2)
	client, err := mongo.Connect(clientOptions)
	if err != nil {
		log.Fatal("MongoDB connection error:", err)
	}

	// Verify MongoDB connection
	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	err = client.Ping(ctx, nil)
	if err != nil {
		log.Fatal("MongoDB ping failed:", err)
	}

	fmt.Println("MongoDB connected successfully")

	return client
}

var Client *mongo.Client = DBInstance()

func OpenCollection(client *mongo.Client, collectionName string) *mongo.Collection {
	var collection *mongo.Collection = client.Database("cluster0").Collection(collectionName)
	return collection
}
