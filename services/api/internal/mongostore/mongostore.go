// Package mongostore connects to MongoDB.
package mongostore

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"eventsnap/api/internal/apperr"
)

// Connect opens a client for uri and pings it, giving up after 10 seconds.
func Connect(ctx context.Context, uri string) (*mongo.Client, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	client, err := mongo.Connect(options.Client().ApplyURI(uri).SetTimeout(10 * time.Second))
	if err != nil {
		return nil, err
	}
	if err := client.Ping(ctx, nil); err != nil {
		_ = client.Disconnect(context.Background())
		return nil, err
	}
	return client, nil
}

// NotFoundIfNoDocuments maps mongo.ErrNoDocuments to an apperr.NotFound with msg
// and passes every other error (and nil) through.
func NotFoundIfNoDocuments(err error, msg string) error {
	if errors.Is(err, mongo.ErrNoDocuments) {
		return apperr.New(apperr.NotFound, msg)
	}
	return err
}

// MatchedOrNotFound returns an apperr.NotFound with msg when res matched no document.
func MatchedOrNotFound(res *mongo.UpdateResult, msg string) error {
	if res.MatchedCount == 0 {
		return apperr.New(apperr.NotFound, msg)
	}
	return nil
}

// EnsureIndexes creates the indexes on coll (idempotent), giving up after 10 seconds.
func EnsureIndexes(coll *mongo.Collection, models ...mongo.IndexModel) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, err := coll.Indexes().CreateMany(ctx, models)
	return err
}
