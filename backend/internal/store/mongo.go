package store

import (
	"context"
	"errors"
	"time"

	"copytrade_mexc/backend/internal/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type MongoStore struct {
	client *mongo.Client
	db     *mongo.Database
}

func NewMongoStore(ctx context.Context, uri, dbName string) (*MongoStore, error) {
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil { return nil, err }
	if err := client.Ping(ctx, nil); err != nil { return nil, err }
	return &MongoStore{client: client, db: client.Database(dbName)}, nil
}

func (m *MongoStore) Close(ctx context.Context) error {
	return m.client.Disconnect(ctx)
}

func (m *MongoStore) followersCol() *mongo.Collection { return m.db.Collection("followers") }

func (m *MongoStore) CreateFollower(ctx context.Context, f *models.Follower) error {
	if f == nil { return errors.New("nil follower") }
	f.CreatedAt = time.Now()
	res, err := m.followersCol().InsertOne(ctx, f)
	if err != nil { return err }
	if oid, ok := res.InsertedID.(primitive.ObjectID); ok {
		f.ID = oid
	}
	return nil
}

func (m *MongoStore) ListFollowers(ctx context.Context) ([]models.Follower, error) {
	cur, err := m.followersCol().Find(ctx, bson.M{})
	if err != nil { return nil, err }
	defer cur.Close(ctx)
	var out []models.Follower
	for cur.Next(ctx) {
		var f models.Follower
		if err := cur.Decode(&f); err != nil { return nil, err }
		out = append(out, f)
	}
	return out, cur.Err()
}