package db

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"comics-search/images/config"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type imageDoc struct {
	ID    int    `bson:"_id"`
	Image []byte `bson:"image"`
}

type Storage struct {
	log        *slog.Logger
	client     *mongo.Client
	collection *mongo.Collection
}

func New(log *slog.Logger, cfg config.DB) (*Storage, error) {
	if cfg.Address == "" || cfg.DatabaseName == "" || cfg.CollectionName == "" {
		return nil, errors.New("mongodb address, database_name, and collection_name are required")
	}

	clientOptions := options.Client().ApplyURI(cfg.Address)
	if cfg.Timeout > 0 {
		clientOptions.SetConnectTimeout(cfg.Timeout)
	}

	ctx := context.Background()
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	if err := client.Ping(ctx, nil); err != nil {
		defer func() {
			if cerr := client.Disconnect(ctx); cerr != nil {
				fmt.Printf("failed to disconnect MongoDB client after ping error: %v\n", cerr)
			}
		}()
		return nil, fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	collection := client.Database(cfg.DatabaseName).Collection(cfg.CollectionName)

	return &Storage{
		log:        log,
		client:     client,
		collection: collection,
	}, nil
}

func (s *Storage) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := s.client.Disconnect(ctx); err != nil {
		return fmt.Errorf("failed to disconnect from mongodb: %w", err)
	}

	return nil
}

func (s *Storage) Save(ctx context.Context, id int, image []byte) error {
	opts := options.Replace().SetUpsert(true)
	doc := imageDoc{
		ID:    id,
		Image: image,
	}

	_, err := s.collection.ReplaceOne(ctx, bson.M{"_id": id}, doc, opts)
	if err != nil {
		return fmt.Errorf("failed to save image to mongo: %w", err)
	}

	return nil
}

func (s *Storage) Get(ctx context.Context, id int) ([]byte, error) {
	var doc imageDoc

	err := s.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&doc)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, fmt.Errorf("image with id %d not found", id)
		}
		return nil, fmt.Errorf("failed to get image from mongo: %w", err)
	}

	return doc.Image, nil
}
