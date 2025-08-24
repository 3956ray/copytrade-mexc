package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Follower struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name      string             `bson:"name" json:"name"`
	ApiKey    string             `bson:"api_key" json:"apiKey"`
	ApiSecret string             `bson:"api_secret" json:"apiSecret"`
	OpenType  int                `bson:"open_type" json:"openType"` // 1 isolated 2 cross
	Leverage  int                `bson:"leverage" json:"leverage"`
	Percent   float64            `bson:"percent" json:"percent"`
	CreatedAt time.Time          `bson:"created_at" json:"createdAt"`
}