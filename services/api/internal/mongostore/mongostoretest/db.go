// Package mongostoretest gives tests a fresh MongoDB database per test.
package mongostoretest

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"

	"eventsnap/api/internal/mongostore"
)

// URI returns the MongoDB URI for tests (MONGO_TEST_URI), or "" when unset. It is
// the one place test code reads that variable.
func URI() string { return os.Getenv("MONGO_TEST_URI") }

// DB returns a uniquely named database, dropped on cleanup. It skips the test
// when MONGO_TEST_URI is unset.
func DB(t *testing.T) *mongo.Database {
	t.Helper()
	uri := URI()
	if uri == "" {
		t.Skip("MONGO_TEST_URI not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client, err := mongostore.Connect(ctx, uri)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	db := client.Database("es_test_" + hex.EncodeToString(b))
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = db.Drop(ctx)
		_ = client.Disconnect(ctx)
	})
	return db
}
