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
	ID           string    `bson:"_id"`
	TenantID     string    `bson:"tenantId"`
	EventID      string    `bson:"eventId"`
	Status       string    `bson:"status"`
	FileCount    int       `bson:"fileCount"`
	TotalBytes   int64     `bson:"totalBytes"`
	UploadIDs    []string  `bson:"uploadIds,omitempty"`
	SelectionKey string    `bson:"selectionKey,omitempty"`
	CreatedAt    time.Time `bson:"createdAt"`
	ExpireAt     time.Time `bson:"expireAt,omitempty"`
	NotifiedAt   time.Time `bson:"notifiedAt,omitempty"`
}

func (d jobDoc) job() Job {
	return Job{ID: d.ID, TenantID: d.TenantID, EventID: d.EventID, Status: Status(d.Status),
		FileCount: d.FileCount, TotalBytes: d.TotalBytes, UploadIDs: d.UploadIDs, SelectionKey: d.SelectionKey, CreatedAt: d.CreatedAt, ExpireAt: d.ExpireAt, NotifiedAt: d.NotifiedAt}
}

type mongoRepo struct {
	client *mongo.Client
	jobs   *mongo.Collection
	guards *mongo.Collection
}

// NewMongoRepo returns a Repo backed by the zip_jobs collection of db. It creates a
// partial unique index so an event has at most one pending or running job per selection.
func NewMongoRepo(db *mongo.Database) (Repo, error) {
	m := &mongoRepo{client: db.Client(), jobs: db.Collection("zip_jobs"), guards: db.Collection("zip_guards")}
	if err := dropLegacyActiveIndex(m.jobs); err != nil {
		return nil, err
	}
	// The second is a TTL index on expireAt: every job carries one (start + 15 min + 24 h, reset to 24 h after it finishes or fails).
	err := mongostore.EnsureIndexes(m.jobs,
		mongo.IndexModel{
			Keys: bson.D{{Key: "eventId", Value: 1}, {Key: "selectionKey", Value: 1}},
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

// legacyActiveIndex is the name of the old unique partial index on {eventId} (one active job per event).
const legacyActiveIndex = "eventId_1"

// dropLegacyActiveIndex drops that index when present, so several selections can be active per event.
// It matches the name and the exact key {eventId: 1}; a concurrent drop (IndexNotFound, code 27) is fine.
func dropLegacyActiveIndex(coll *mongo.Collection) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cur, err := coll.Indexes().List(ctx)
	if err != nil {
		var ce mongo.CommandError
		if errors.As(err, &ce) && ce.Code == 26 { // NamespaceNotFound: no collection yet
			return nil
		}
		return err
	}
	var specs []struct {
		Name   string `bson:"name"`
		Key    bson.D `bson:"key"`
		Unique bool   `bson:"unique"`
	}
	if err := cur.All(ctx, &specs); err != nil {
		return err
	}
	for _, sp := range specs {
		if sp.Name != legacyActiveIndex || !sp.Unique || len(sp.Key) != 1 || sp.Key[0].Key != "eventId" {
			continue
		}
		if err := coll.Indexes().DropOne(ctx, sp.Name); err != nil {
			var ce mongo.CommandError
			if errors.As(err, &ce) && ce.Code == 27 {
				return nil
			}
			return err
		}
	}
	return nil
}

func notFound() error { return apperr.New(apperr.NotFound, "zip job not found") }

func (m *mongoRepo) Insert(ctx context.Context, j Job) (Job, bool, error) {
	doc := jobDoc{ID: j.ID, TenantID: j.TenantID, EventID: j.EventID, Status: string(j.Status),
		FileCount: j.FileCount, TotalBytes: j.TotalBytes, UploadIDs: j.UploadIDs, SelectionKey: j.SelectionKey, CreatedAt: j.CreatedAt, ExpireAt: j.ExpireAt}
	for attempt := 0; attempt < 2; attempt++ {
		_, err := m.jobs.InsertOne(ctx, doc)
		if err == nil {
			return j, true, nil
		}
		if !mongo.IsDuplicateKeyError(err) {
			return Job{}, false, err
		}
		cur, ok, err := m.ActiveForSelection(ctx, j.EventID, j.SelectionKey)
		if err != nil {
			return Job{}, false, err
		}
		if ok {
			return cur, false, nil
		}
	}
	return Job{}, false, errors.New("zips: insert raced with an active job twice")
}

// InsertWithinCap runs lookup, count and insert in a transaction that first bumps the event's guard
// document, so concurrent starts for one event conflict and the driver retries the loser.
func (m *mongoRepo) InsertWithinCap(ctx context.Context, j Job, maxActive int, staleBefore time.Time) (Job, bool, error) {
	// Create the guard outside the transaction so concurrent first starts do not race on its upsert.
	_, err := m.guards.UpdateOne(ctx, bson.M{"_id": j.EventID},
		bson.M{"$setOnInsert": bson.M{"seq": int64(0)}}, options.UpdateOne().SetUpsert(true))
	if err != nil && !mongo.IsDuplicateKeyError(err) {
		return Job{}, false, err
	}
	sess, err := m.client.StartSession()
	if err != nil {
		return Job{}, false, err
	}
	defer sess.EndSession(ctx)
	type result struct {
		job     Job
		created bool
	}
	res, err := sess.WithTransaction(ctx, func(ctx context.Context) (any, error) {
		if _, err := m.guards.UpdateOne(ctx, bson.M{"_id": j.EventID}, bson.M{"$inc": bson.M{"seq": 1}}); err != nil {
			return nil, err
		}
		if cur, ok, err := m.ActiveForSelection(ctx, j.EventID, j.SelectionKey); err != nil {
			return nil, err
		} else if ok {
			return result{cur, false}, nil
		}
		n, err := m.jobs.CountDocuments(ctx, bson.D{{Key: "eventId", Value: j.EventID},
			{Key: "status", Value: bson.D{{Key: "$in", Value: bson.A{"pending", "running"}}}},
			{Key: "createdAt", Value: bson.D{{Key: "$gt", Value: staleBefore}}}})
		if err != nil {
			return nil, err
		}
		if n >= int64(maxActive) {
			return nil, apperr.New(apperr.InvalidRequest, "too many downloads in progress")
		}
		doc := jobDoc{ID: j.ID, TenantID: j.TenantID, EventID: j.EventID, Status: string(j.Status),
			FileCount: j.FileCount, TotalBytes: j.TotalBytes, UploadIDs: j.UploadIDs, SelectionKey: j.SelectionKey, CreatedAt: j.CreatedAt, ExpireAt: j.ExpireAt}
		if _, err := m.jobs.InsertOne(ctx, doc); err != nil {
			return nil, err
		}
		return result{j, true}, nil
	})
	if err != nil {
		if mongo.IsDuplicateKeyError(err) { // backstop: the unique index caught a same-selection job
			if cur, ok, gerr := m.ActiveForSelection(ctx, j.EventID, j.SelectionKey); gerr == nil && ok {
				return cur, false, nil
			}
		}
		return Job{}, false, err
	}
	r := res.(result)
	return r.job, r.created, nil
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

func (m *mongoRepo) ActiveForSelection(ctx context.Context, eventID, key string) (Job, bool, error) {
	keyMatch := bson.D{{Key: "selectionKey", Value: key}}
	if key == "" { // a missing field reads as the whole event
		keyMatch = bson.D{{Key: "selectionKey", Value: bson.D{{Key: "$in", Value: bson.A{"", nil}}}}}
	}
	filter := append(bson.D{{Key: "eventId", Value: eventID},
		{Key: "status", Value: bson.D{{Key: "$in", Value: bson.A{"pending", "running"}}}}}, keyMatch...)
	return m.one(ctx, filter)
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

func (m *mongoRepo) ListActive(ctx context.Context, eventID string) ([]Job, error) {
	cur, err := m.jobs.Find(ctx, bson.D{{Key: "eventId", Value: eventID},
		{Key: "status", Value: bson.D{{Key: "$in", Value: bson.A{"pending", "running"}}}}})
	if err != nil {
		return nil, err
	}
	var docs []jobDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, err
	}
	out := make([]Job, 0, len(docs))
	for _, d := range docs {
		out = append(out, d.job())
	}
	return out, nil
}
