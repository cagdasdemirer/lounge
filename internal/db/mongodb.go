package db

import (
	"context"
	"time"

	"github.com/cagdasdemirer/lounge/internal"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.uber.org/zap"
)

type MongoDB struct {
	client   *mongo.Client
	database *mongo.Database
	logger   *zap.Logger
}

func NewMongoDB(logger *zap.Logger) (*MongoDB, error) {
	// Get MongoDB URI
	mongoURI, err := internal.GetMongoURI()
	if err != nil {
		logger.Error("Failed to get MongoDB URI", zap.Error(err))
		return nil, err
	}

	// Set client options
	clientOptions := options.Client().ApplyURI(mongoURI)
	clientOptions.SetConnectTimeout(10 * time.Second)
	clientOptions.SetServerSelectionTimeout(10 * time.Second)
	clientOptions.SetMaxPoolSize(100)
	clientOptions.SetMinPoolSize(10)

	// Connect to MongoDB
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		logger.Error("Failed to connect to MongoDB", zap.Error(err))
		return nil, err
	}

	// Ping the database
	if err := client.Ping(ctx, nil); err != nil {
		logger.Error("Failed to ping MongoDB", zap.Error(err))
		return nil, err
	}

	// Get database
	database := client.Database("lounge")

	logger.Info("Connected to MongoDB successfully",
		zap.String("database", "lounge"))

	return &MongoDB{
		client:   client,
		database: database,
		logger:   logger,
	}, nil
}

func (m *MongoDB) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return m.client.Disconnect(ctx)
}

func (m *MongoDB) GetCollection(name string) *mongo.Collection {
	return m.database.Collection(name)
}
