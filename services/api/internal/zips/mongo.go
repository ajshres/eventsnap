package zips

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"eventsnap/api/internal/apperr"
	"eventsnap/api/internal/mongostore"
)

type jobDoc struct {
	ID         string    `bson:"_id"`
	TenantID   string    `bson:"tenantId"`
	EventID    string    `bson:"eventId"`
	Status     string    `bson:"status"`
	FileCount  int       `bson:"fileCount"`
	TotalBytes int64     `bson:"totalBytes"`
	CreatedAt  time.Time `bson:"createdAt"`
	ExpireAt   time.Time `bson:"expireAt,omitempty"`
	NotifiedAt time.Time `bson:"notifiedAt,omitempty"`
}

func (d jobDoc) job() Job {
	return Job{ID: d.ID, TenantID: d.TenantID, EventID: d.EventID, Status: Status(d.Status),
		FileCount: d.FileCount, TotalBytes: d.TotalBytes, CreatedAt: d.CreatedAt, ExpireAt: d.ExpireAt, NotifiedAt: d.NotifiedAt}
}

type mongoRepo struct {
	jobs *mongo.Collection
}

// NewMongoRepo returns a Repo backed by the zip_jobs collection of db. It creates a
// partial unique index so an event has at most one pending or running job.
func NewMongoRepo(db *mongo.Database) (Repo, error) {
	m := &mongoRepo{jobs: db.Collection("zip_jobs")}
	// The second is a TTL index on expireAt: every job carries one (start + 15 min + 24 h, reset to 24 h after it finishes or fails).
	err := mongostore.EnsureIndexes(m.jobs,
		mongo.IndexModel{
			Keys: bson.D{{Key: "eventId", Value: 1}},
			Options: options.Index().SetUnique(true).SetPartialFilterExpression(
				bson.D{{Key: "status", Value: bson.D{{Key: "$in", Value: bson.A{"pending", "running"}}}}}),
		},
		mongo.IndexModel{
			Keys:    bson.D{{Key: "expireAt", Value: 1}},
			Options: options.Index().SetExpireAfterSeconds(0),
		})
	if err != nil {
		return nil, err
	}
	return m, nil
}

func notFound() error { return apperr.New(apperr.NotFound, "zip job not found") }

func (m *mongoRepo) Insert(ctx context.Context, j Job) (Job, bool, error) {
	doc := jobDoc{ID: j.ID, TenantID: j.TenantID, EventID: j.EventID, Status: string(j.Status),
		FileCount: j.FileCount, TotalBytes: j.TotalBytes, CreatedAt: j.CreatedAt, ExpireAt: j.ExpireAt}
	for attempt := 0; attempt < 2; attempt++ {
		_, err := m.jobs.InsertOne(ctx, doc)
		if err == nil {
			return j, true, nil
		}
		if !mongo.IsDuplicateKeyError(err) {
			return Job{}, false, err
		}
		cur, ok, err := m.ActiveFor(ctx, j.EventID)
		if err != nil {
			return Job{}, false, err
		}
		if ok {
			return cur, false, nil
		}
	}
	return Job{}, false, errors.New("zips: insert raced with an active job twice")
}

func (m *mongoRepo) one(ctx context.Context, filter bson.D) (Job, bool, error) {
	var d jobDoc
	err := m.jobs.FindOne(ctx, filter).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return Job{}, false, nil
	}
	if err != nil {
		return Job{}, false, err
	}
	return d.job(), true, nil
}

func (m *mongoRepo) Get(ctx context.Context, tenantID, eventID, jobID string) (Job, error) {
	j, ok, err := m.one(ctx, bson.D{{Key: "_id", Value: jobID}, {Key: "tenantId", Value: tenantID}, {Key: "eventId", Value: eventID}})
	if err != nil {
		return Job{}, err
	}
	if !ok {
		return Job{}, notFound()
	}
	return j, nil
}

func (m *mongoRepo) GetByID(ctx context.Context, jobID string) (Job, error) {
	j, ok, err := m.one(ctx, bson.D{{Key: "_id", Value: jobID}})
	if err != nil {
		return Job{}, err
	}
	if !ok {
		return Job{}, notFound()
	}
	return j, nil
}

func (m *mongoRepo) ActiveFor(ctx context.Context, eventID string) (Job, bool, error) {
	return m.one(ctx, bson.D{{Key: "eventId", Value: eventID},
		{Key: "status", Value: bson.D{{Key: "$in", Value: bson.A{"pending", "running"}}}}})
}

func (m *mongoRepo) Transition(ctx context.Context, eventID, jobID string, from, to Status, expireAt time.Time) (bool, error) {
	set := bson.D{{Key: "status", Value: string(to)}}
	if !expireAt.IsZero() {
		set = append(set, bson.E{Key: "expireAt", Value: expireAt})
	}
	update := bson.D{{Key: "$set", Value: set}}
	res, err := m.jobs.UpdateOne(ctx,
		bson.D{{Key: "_id", Value: jobID}, {Key: "eventId", Value: eventID}, {Key: "status", Value: string(from)}},
		update)
	if err != nil {
		return false, err
	}
	if res.MatchedCount > 0 {
		return true, nil
	}
	if _, ok, err := m.one(ctx, bson.D{{Key: "_id", Value: jobID}, {Key: "eventId", Value: eventID}}); err != nil {
		return false, err
	} else if !ok {
		return false, notFound()
	}
	return false, nil
}

func (m *mongoRepo) ClaimNotify(ctx context.Context, eventID, jobID string) (bool, error) {
	res, err := m.jobs.UpdateOne(ctx,
		bson.D{{Key: "_id", Value: jobID}, {Key: "eventId", Value: eventID},
			{Key: "notifiedAt", Value: bson.D{{Key: "$exists", Value: false}}}},
		bson.D{{Key: "$set", Value: bson.D{{Key: "notifiedAt", Value: time.Now()}}}})
	if err != nil {
		return false, err
	}
	if res.MatchedCount > 0 {
		return true, nil
	}
	if _, ok, err := m.one(ctx, bson.D{{Key: "_id", Value: jobID}, {Key: "eventId", Value: eventID}}); err != nil {
		return false, err
	} else if !ok {
		return false, notFound()
	}
	return false, nil
}
