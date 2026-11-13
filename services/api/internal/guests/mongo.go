package guests

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"eventsnap/api/internal/apperr"
)

type sessionID struct {
	EventID     string `bson:"e"`
	DeviceToken string `bson:"d"`
}

type sessionDoc struct {
	ID          sessionID `bson:"_id"`
	SessionID   string    `bson:"sessionId"`
	TenantID    string    `bson:"tenantId"`
	DisplayName string    `bson:"displayName"`
	PhotoCount  int       `bson:"photoCount"`
	VideoCount  int       `bson:"videoCount"`
	LastSeenAt  time.Time `bson:"lastSeenAt"`
}

// attemptDoc is one PIN counter: the times of the recent tries, and a lock.
type attemptDoc struct {
	ID          string      `bson:"_id"`
	Tries       []time.Time `bson:"tries"`
	LockedUntil time.Time   `bson:"lockedUntil"`
	Blocked     bool        `bson:"blocked"`
}

type mongoRepo struct {
	sessions, attempts *mongo.Collection
}

// NewMongoRepo returns a Repo backed by the guest_sessions and pin_attempts
// collections of db. Every limit check is one atomic document operation.
func NewMongoRepo(db *mongo.Database) (Repo, error) {
	m := &mongoRepo{sessions: db.Collection("guest_sessions"), attempts: db.Collection("pin_attempts")}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	// TTL index: expiresAt is past the window and any lock, so old counters are removed.
	_, err := m.attempts.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "expiresAt", Value: 1}},
		Options: options.Index().SetExpireAfterSeconds(0),
	})
	if err != nil {
		return nil, err
	}
	return m, nil
}

func sid(eventID, token string) sessionID { return sessionID{EventID: eventID, DeviceToken: token} }

func notFound() error { return apperr.New(apperr.NotFound, "session not found") }

func countField(video bool) string {
	if video {
		return "videoCount"
	}
	return "photoCount"
}

func (m *mongoRepo) Get(ctx context.Context, eventID, token string) (Session, error) {
	var d sessionDoc
	err := m.sessions.FindOne(ctx, bson.M{"_id": sid(eventID, token)}).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return Session{}, notFound()
	}
	if err != nil {
		return Session{}, err
	}
	return Session{
		ID: d.SessionID, EventID: eventID, TenantID: d.TenantID, DeviceToken: token,
		DisplayName: d.DisplayName, PhotoCount: d.PhotoCount, VideoCount: d.VideoCount,
		LastSeenAt: d.LastSeenAt,
	}, nil
}

// Put upserts the session. Counts are only written on insert, so a rejoin
// never overwrites counters that Reserve and Release are moving.
func (m *mongoRepo) Put(ctx context.Context, s Session) error {
	return retryDup(func() error {
		_, err := m.sessions.UpdateOne(ctx, bson.M{"_id": sid(s.EventID, s.DeviceToken)}, bson.M{
			"$set": bson.M{
				"sessionId": s.ID, "tenantId": s.TenantID,
				"displayName": s.DisplayName, "lastSeenAt": s.LastSeenAt,
			},
			"$setOnInsert": bson.M{"photoCount": s.PhotoCount, "videoCount": s.VideoCount},
		}, options.UpdateOne().SetUpsert(true))
		return err
	})
}

func (m *mongoRepo) exists(ctx context.Context, eventID, token string) (bool, error) {
	n, err := m.sessions.CountDocuments(ctx, bson.M{"_id": sid(eventID, token)})
	return n > 0, err
}

func (m *mongoRepo) IncrementCounts(ctx context.Context, eventID, token string, photos, videos int) error {
	res, err := m.sessions.UpdateOne(ctx, bson.M{"_id": sid(eventID, token)},
		bson.M{"$inc": bson.M{"photoCount": photos, "videoCount": videos}})
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return notFound()
	}
	return nil
}

func (m *mongoRepo) Reserve(ctx context.Context, eventID, token string, video bool, limit int) error {
	f := countField(video)
	res, err := m.sessions.UpdateOne(ctx,
		bson.M{"_id": sid(eventID, token), f: bson.M{"$lt": limit}},
		bson.M{"$inc": bson.M{f: 1}})
	if err != nil {
		return err
	}
	if res.MatchedCount > 0 {
		return nil
	}
	ok, err := m.exists(ctx, eventID, token)
	if err != nil {
		return err
	}
	switch {
	case !ok:
		return notFound()
	case video:
		return apperr.New(apperr.GuestVideoLimit, "you have used all your videos")
	default:
		return apperr.New(apperr.GuestPhotoLimit, "you have used all your photos")
	}
}

func (m *mongoRepo) Release(ctx context.Context, eventID, token string, video bool) error {
	f := countField(video)
	res, err := m.sessions.UpdateOne(ctx,
		bson.M{"_id": sid(eventID, token), f: bson.M{"$gt": 0}},
		bson.M{"$inc": bson.M{f: -1}})
	if err != nil {
		return err
	}
	if res.MatchedCount > 0 {
		return nil
	}
	ok, err := m.exists(ctx, eventID, token)
	if err != nil {
		return err
	}
	if !ok {
		return notFound()
	}
	return nil // already at zero: floor
}

func retryDup(op func() error) error {
	err := op()
	if mongo.IsDuplicateKeyError(err) {
		err = op()
	}
	return err
}

func (m *mongoRepo) Failures(ctx context.Context, key string) (int, time.Time, error) {
	var d attemptDoc
	err := m.attempts.FindOne(ctx, bson.M{"_id": key}).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return 0, time.Time{}, nil
	}
	if err != nil {
		return 0, time.Time{}, err
	}
	return len(d.Tries), d.LockedUntil, nil
}

// slideWindow is the pipeline stage that drops tries with now - t >= window
// (as the memory repo does), clears a lock only once it has passed (an
// active lock is kept), and drops fields of the old fixed-window shape.
func slideWindow(now time.Time, window time.Duration) bson.D {
	return bson.D{{Key: "$set", Value: bson.M{
		"tries": bson.M{"$filter": bson.M{
			"input": bson.M{"$ifNull": bson.A{"$tries", bson.A{}}},
			"as":    "t",
			"cond":  bson.M{"$gt": bson.A{"$$t", now.Add(-window)}},
		}},
		"lockedUntil": bson.M{"$cond": bson.A{bson.M{"$gt": bson.A{"$lockedUntil", now}}, "$lockedUntil", "$$REMOVE"}},
		"count":       "$$REMOVE",
		"windowStart": "$$REMOVE",
	}}}
}

func (m *mongoRepo) upsertAttempt(ctx context.Context, key string, pipeline mongo.Pipeline) (attemptDoc, error) {
	var d attemptDoc
	err := retryDup(func() error {
		return m.attempts.FindOneAndUpdate(ctx, bson.M{"_id": key}, pipeline,
			options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After)).Decode(&d)
	})
	return d, err
}

// ReserveAttempt slides the window, then in the same atomic update either
// refuses (locked, or limit tries already in the window; nothing counted) or
// appends now. The tries array never grows past limit.
func (m *mongoRepo) ReserveAttempt(ctx context.Context, key string, now time.Time, window time.Duration, limit int) (int, error) {
	now = now.UTC()
	pipeline := mongo.Pipeline{
		slideWindow(now, window),
		{{Key: "$set", Value: bson.M{"blocked": bson.M{"$or": bson.A{
			bson.M{"$gt": bson.A{"$lockedUntil", now}},
			bson.M{"$gte": bson.A{bson.M{"$size": "$tries"}, limit}},
		}}}}},
		{{Key: "$set", Value: bson.M{"tries": bson.M{"$cond": bson.A{
			"$blocked",
			"$tries",
			bson.M{"$slice": bson.A{bson.M{"$concatArrays": bson.A{"$tries", bson.A{now}}}, -limit}},
		}}}}},
		// expiresAt keeps the later of its old value and now + window; a refund leaves it alone.
		{{Key: "$set", Value: bson.M{"expiresAt": bson.M{"$max": bson.A{"$expiresAt", now.Add(window)}}}}},
	}
	d, err := m.upsertAttempt(ctx, key, pipeline)
	if err != nil {
		return 0, err
	}
	if d.Blocked {
		return 0, apperr.New(apperr.PinLocked, "too many attempts, try again later")
	}
	return len(d.Tries), nil
}

// RefundAttempt removes the newest try; a key with no tries is left alone.
func (m *mongoRepo) RefundAttempt(ctx context.Context, key string) error {
	_, err := m.attempts.UpdateOne(ctx, bson.M{"_id": key, "tries.0": bson.M{"$exists": true}},
		bson.M{"$pop": bson.M{"tries": 1}})
	return err
}

func (m *mongoRepo) RecordFailure(ctx context.Context, key string, now time.Time, window time.Duration) (int, error) {
	now = now.UTC()
	pipeline := mongo.Pipeline{
		slideWindow(now, window),
		{{Key: "$set", Value: bson.M{"tries": bson.M{"$concatArrays": bson.A{"$tries", bson.A{now}}}}}},
		// expiresAt keeps the later of its old value and try + window.
		{{Key: "$set", Value: bson.M{"expiresAt": bson.M{"$max": bson.A{"$expiresAt", now.Add(window)}}}}},
	}
	d, err := m.upsertAttempt(ctx, key, pipeline)
	return len(d.Tries), err
}

func (m *mongoRepo) LockUntil(ctx context.Context, key string, until time.Time) error {
	until = until.UTC()
	return retryDup(func() error {
		// $max keeps the later of expiresAt and the lock end, in the same update.
		_, err := m.attempts.UpdateOne(ctx, bson.M{"_id": key},
			bson.M{"$set": bson.M{"lockedUntil": until}, "$max": bson.M{"expiresAt": until}},
			options.UpdateOne().SetUpsert(true))
		return err
	})
}

func (m *mongoRepo) ClearFailures(ctx context.Context, key string) error {
	_, err := m.attempts.DeleteOne(ctx, bson.M{"_id": key})
	return err
}
