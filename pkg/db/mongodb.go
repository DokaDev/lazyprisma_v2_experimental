package db

import (
	"context"
	"fmt"

	// MongoDB driver will be added when implementing:
	// _ "go.mongodb.org/mongo-driver/mongo"
)

// MongoDBProvider implements Provider for MongoDB
// Note: MongoDB does NOT support Prisma migrations (prisma migrate)
// Only supports schema sync via "prisma db push"
type MongoDBProvider struct {
	// client *mongo.Client
	// database *mongo.Database
}

// NewMongoDBProvider creates a new MongoDB provider
func NewMongoDBProvider() *MongoDBProvider {
	return &MongoDBProvider{}
}

// Connect establishes a connection to MongoDB
func (p *MongoDBProvider) Connect(ctx context.Context, connectionURL string) error {
	// TODO: Implement MongoDB connection
	// client, err := mongo.Connect(ctx, options.Client().ApplyURI(connectionURL))
	// if err != nil {
	//     return fmt.Errorf("failed to connect: %w", err)
	// }
	// p.client = client
	// p.database = client.Database("your_database")

	return fmt.Errorf("MongoDB provider not implemented yet")
}

// Close closes the MongoDB connection
func (p *MongoDBProvider) Close() error {
	// if p.client != nil {
	//     return p.client.Disconnect(context.Background())
	// }
	return nil
}

// Ping checks if the connection is alive
func (p *MongoDBProvider) Ping(ctx context.Context) error {
	// if p.client == nil {
	//     return fmt.Errorf("database not connected")
	// }
	// return p.client.Ping(ctx, nil)

	return fmt.Errorf("MongoDB provider not implemented yet")
}

// GetMigrations returns empty slice since MongoDB doesn't support Prisma migrations
// MongoDB uses schema sync (db push) instead of migrations
func (p *MongoDBProvider) GetMigrations(ctx context.Context) ([]Migration, error) {
	// MongoDB does NOT have _prisma_migrations collection
	// Return empty slice, not an error
	return []Migration{}, nil
}

// GetProviderName returns the provider name
func (p *MongoDBProvider) GetProviderName() string {
	return "mongodb"
}

// SupportsMigrations returns false since MongoDB does NOT support Prisma migrations
// MongoDB only supports "prisma db push" for schema synchronization
func (p *MongoDBProvider) SupportsMigrations() bool {
	return false
}
