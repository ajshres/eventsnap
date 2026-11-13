package mongostore_test

import (
	"context"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"eventsnap/api/internal/mongostore"
	"eventsnap/api/internal/mongostore/mongostoretest"
)

func TestConnectPingsAndCommitsATransaction(t *testing.T) {
	db := mongostoretest.DB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	client := db.Client()
	if err := client.Ping(ctx, nil); err != nil {
		t.Fatalf("ping: %v", err)
	}
	_ = mongostore.Connect // seam under test, used by the helper

	coll := db.Collection("tx")
	sess, err := client.StartSession()
	if err != nil {
		t.Fatal(err)
	}
	defer sess.EndSession(ctx)
	_, err = sess.WithTransaction(ctx, func(sc context.Context) (any, error) {
		return coll.InsertOne(sc, bson.M{"_id": "a", "n": 1})
	})
	if err != nil {
		t.Fatalf("transaction: %v", err)
	}
	var got bson.M
	if err := coll.FindOne(ctx, bson.M{"_id": "a"}).Decode(&got); err != nil && err != mongo.ErrNoDocuments {
		t.Fatal(err)
	} else if err != nil {
		t.Fatal("committed document not found")
	}
}
