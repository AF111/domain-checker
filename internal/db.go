package internal

import (
	"context"
	"fmt"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

// DBCtx ctx
var DBCtx, _ = context.WithTimeout(context.Background(), 30*time.Second)
var _db *mongo.Database
var _dbClient *mongo.Client

// DBConnect create mongo client
func DBConnect() (*mongo.Database, *mongo.Client) {
	if _db != nil {
		return _db, _dbClient
	}

	dbConfig := Config.MongoDB

	clientOptions := options.Client().ApplyURI(fmt.Sprintf("mongodb+srv://%s:%s@%s/%s", dbConfig.User, dbConfig.Pass, dbConfig.Host, dbConfig.DBName))

	var err error

	//ctx := context.TODO()

	// Connect to MongoDB
	_dbClient, err = mongo.Connect(DBCtx, clientOptions)

	if err != nil {
		log.Fatal(err)
	}

	err = _dbClient.Ping(context.Background(), readpref.Primary())

	if err != nil {
		log.Fatal("Couldn't connect to the database", err)
	} else {
		log.Println("MongoDB Connected!")
	}

	_db = _dbClient.Database(dbConfig.DBName)

	return _db, _dbClient
}
