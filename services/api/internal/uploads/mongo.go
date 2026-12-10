package uploads

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"eventsnap/api/internal/apperr"
	"eventsnap/api/internal/mongostore"
)

type uploadDoc struct {
	ID            string    `bson:"_id"`
	TenantID      string    `bson:"tenantId"`
	EventID       string    `bson:"eventId"`
	DeviceToken   string    `bson:"deviceToken"`
	Kind          string    `bson:"kind"`
	Key           string    `bson:"key"`
	ContentType   string    `bson:"contentType"`
	DeclaredBytes int64     `bson:"declaredBytes"`
	SizeBytes     int64     `bson:"sizeBytes"`
	Status        string    `bson:"status"`
	CreatedAt     time.Time `bson:"createdAt"`
	ClaimedAt     time.Time `bson:"claimedAt,omitempty"`
	ThumbKey      string    `bson:"thumbKey,omitempty"`
}

func toDoc(u Upload) uploadDoc {
	return uploadDoc{ID: u.ID, TenantID: u.TenantID, EventID: u.EventID, DeviceToken: u.DeviceToken,
		Kind: string(u.Kind), Key: u.Key, ContentType: u.ContentType, DeclaredBytes: u.DeclaredBytes,
		SizeBytes: u.SizeBytes, Status: string(u.Status), CreatedAt: u.CreatedAt.Truncate(time.Millisecond),
		ClaimedAt: truncMs(u.ClaimedAt), ThumbKey: u.ThumbKey}
}

// truncMs drops sub-millisecond precision (Mongo stores milliseconds); zero stays zero.
func truncMs(t time.Time) time.Time {
	if t.IsZero() {
		return time.Time{}
	}
	return t.Truncate(time.Millisecond)
}

func (d uploadDoc) upload() Upload {
	return Upload{ID: d.ID, TenantID: d.TenantID, EventID: d.EventID, DeviceToken: d.DeviceToken,
		Kind: Kind(d.Kind), Key: d.Key, ContentType: d.ContentType, DeclaredBytes: d.DeclaredBytes,
		SizeBytes: d.SizeBytes, Status: Status(d.Status), CreatedAt: d.CreatedAt, ClaimedAt: d.ClaimedAt, ThumbKey: d.ThumbKey}
}

type mongoRepo struct {
	col *mongo.Collection
}

// NewMongoRepo returns a Repo backed by the uploads collection of db. It creates the
// indexes ListReady and the per-event lookups use.
func NewMongoRepo(db *mongo.Database) (Repo, error) {
	m := &mongoRepo{col: db.Collection("uploads")}
	err := mongostore.EnsureIndexes(m.col,
		mongo.IndexModel{Keys: bson.D{{Key: "eventId", Value: 1}, {Key: "status", Value: 1}, {Key: "createdAt", Value: -1}, {Key: "_id", Value: -1}}},
		mongo.IndexModel{Keys: bson.D{{Key: "tenantId", Value: 1}, {Key: "eventId", Value: 1}}},
	)
	if err != nil {
		return nil, err
	}
	return m, nil
}

func notFound() error { return apperr.New(apperr.NotFound, "upload not found") }

func eq(k string, v any) bson.E { return bson.E{Key: k, Value: v} }

func in(vals ...Status) bson.D {
	a := bson.A{}
	for _, v := range vals {
		a = append(a, string(v))
	}
	return bson.D{{Key: "$in", Value: a}}
}

func idFilter(eventID, uploadID string) bson.D {
	return bson.D{eq("_id", uploadID), eq("eventId", eventID)}
}

func (m *mongoRepo) Insert(ctx context.Context, u Upload) error {
	_, err := m.col.InsertOne(ctx, toDoc(u))
	return err
}

func (m *mongoRepo) Get(ctx context.Context, eventID, uploadID string) (Upload, error) {
	var d uploadDoc
	err := m.col.FindOne(ctx, idFilter(eventID, uploadID)).Decode(&d)
	if err != nil {
		return Upload{}, mongostore.NotFoundIfNoDocuments(err, "upload not found")
	}
	return d.upload(), nil
}

func (m *mongoRepo) Update(ctx context.Context, u Upload) error {
	res, err := m.col.ReplaceOne(ctx, idFilter(u.EventID, u.ID), toDoc(u))
	if err != nil {
		return err
	}
	return mongostore.MatchedOrNotFound(res, "upload not found")
}

// move applies update where filter matches. A miss is NotFound when the upload does
// not exist, otherwise (false, nil).
func (m *mongoRepo) move(ctx context.Context, eventID, uploadID string, filter bson.D, update bson.D) (bool, error) {
	res, err := m.col.UpdateOne(ctx, filter, update)
	if err != nil {
		return false, err
	}
	if res.MatchedCount == 1 {
		return true, nil
	}
	n, err := m.col.CountDocuments(ctx, idFilter(eventID, uploadID))
	if err != nil {
		return false, err
	}
	if n == 0 {
		return false, notFound()
	}
	return false, nil
}

func (m *mongoRepo) finish(ctx context.Context, eventID, uploadID string, set bson.D) (bool, error) {
	filter := append(idFilter(eventID, uploadID), eq("status", in(StatusPending, StatusCompleting)))
	return m.move(ctx, eventID, uploadID, filter, bson.D{
		{Key: "$set", Value: set}, {Key: "$unset", Value: bson.D{eq("claimedAt", "")}}})
}

func (m *mongoRepo) Claim(ctx context.Context, eventID, uploadID string, now time.Time, lease time.Duration) (bool, error) {
	now = now.Truncate(time.Millisecond)
	filter := append(idFilter(eventID, uploadID), bson.E{Key: "$or", Value: bson.A{
		bson.D{eq("status", string(StatusPending))},
		bson.D{eq("status", string(StatusCompleting)), eq("claimedAt", bson.D{{Key: "$lte", Value: now.Add(-lease)}})},
	}})
	return m.move(ctx, eventID, uploadID, filter, bson.D{{Key: "$set", Value: bson.D{
		eq("status", string(StatusCompleting)), eq("claimedAt", now)}}})
}

func (m *mongoRepo) Unclaim(ctx context.Context, eventID, uploadID string, claimedAt time.Time) (bool, error) {
	filter := append(idFilter(eventID, uploadID),
		eq("status", string(StatusCompleting)), eq("claimedAt", truncMs(claimedAt)))
	return m.move(ctx, eventID, uploadID, filter, bson.D{
		{Key: "$set", Value: bson.D{eq("status", string(StatusPending))}},
		{Key: "$unset", Value: bson.D{eq("claimedAt", "")}}})
}

func (m *mongoRepo) MarkReady(ctx context.Context, eventID, uploadID string, size int64) (bool, error) {
	return m.finish(ctx, eventID, uploadID, bson.D{eq("status", string(StatusReady)), eq("sizeBytes", size)})
}

func (m *mongoRepo) SetThumbKey(ctx context.Context, eventID, uploadID, key string) error {
	res, err := m.col.UpdateOne(ctx, idFilter(eventID, uploadID),
		bson.D{{Key: "$set", Value: bson.D{eq("thumbKey", key)}}})
	if err != nil {
		return err
	}
	return mongostore.MatchedOrNotFound(res, "upload not found")
}

func (m *mongoRepo) MarkDeleted(ctx context.Context, eventID, uploadID string) (bool, error) {
	return m.finish(ctx, eventID, uploadID, bson.D{eq("status", string(StatusDeleted))})
}

func (m *mongoRepo) scoped(tenantID, eventID, uploadID string, from bson.D) bson.D {
	return bson.D{eq("_id", uploadID), eq("eventId", eventID), eq("tenantId", tenantID), eq("status", from)}
}

func (m *mongoRepo) findAndSet(ctx context.Context, filter bson.D, to Status, rd options.ReturnDocument) (Upload, error) {
	var d uploadDoc
	err := m.col.FindOneAndUpdate(ctx, filter,
		bson.D{{Key: "$set", Value: bson.D{eq("status", string(to))}}},
		options.FindOneAndUpdate().SetReturnDocument(rd)).Decode(&d)
	if err != nil {
		return Upload{}, mongostore.NotFoundIfNoDocuments(err, "upload not found")
	}
	return d.upload(), nil
}

func (m *mongoRepo) MarkHidden(ctx context.Context, tenantID, eventID, uploadID string, hidden bool) (Upload, error) {
	to := StatusReady
	if hidden {
		to = StatusHidden
	}
	return m.findAndSet(ctx, m.scoped(tenantID, eventID, uploadID, in(StatusReady, StatusHidden)), to, options.After)
}

func (m *mongoRepo) MarkDeletedFinished(ctx context.Context, tenantID, eventID, uploadID string) (Upload, error) {
	return m.findAndSet(ctx, m.scoped(tenantID, eventID, uploadID, in(StatusReady, StatusHidden)), StatusDeleted, options.Before)
}

func (m *mongoRepo) RestoreDeleted(ctx context.Context, tenantID, eventID, uploadID string, to Status) error {
	if to != StatusReady && to != StatusHidden {
		return notFound()
	}
	_, err := m.findAndSet(ctx, m.scoped(tenantID, eventID, uploadID, in(StatusDeleted)), to, options.After)
	return err
}

func (m *mongoRepo) CountReady(ctx context.Context, tenantID, eventID string) (photos, videos, guests int, err error) {
	match := bson.D{{Key: "$match", Value: bson.D{eq("tenantId", tenantID), eq("eventId", eventID), eq("status", in(StatusReady, StatusHidden))}}}
	cur, err := m.col.Aggregate(ctx, mongo.Pipeline{match,
		{{Key: "$group", Value: bson.D{eq("_id", "$kind"), eq("n", bson.D{{Key: "$sum", Value: 1}})}}}})
	if err != nil {
		return 0, 0, 0, err
	}
	var kinds []struct {
		Kind string `bson:"_id"`
		N    int    `bson:"n"`
	}
	if err := cur.All(ctx, &kinds); err != nil {
		return 0, 0, 0, err
	}
	for _, k := range kinds {
		if Kind(k.Kind) == KindVideo {
			videos += k.N
		} else {
			photos += k.N
		}
	}
	cur, err = m.col.Aggregate(ctx, mongo.Pipeline{match,
		{{Key: "$group", Value: bson.D{eq("_id", "$deviceToken")}}},
		{{Key: "$count", Value: "n"}}})
	if err != nil {
		return 0, 0, 0, err
	}
	var g []struct {
		N int `bson:"n"`
	}
	if err := cur.All(ctx, &g); err != nil {
		return 0, 0, 0, err
	}
	if len(g) > 0 {
		guests = g[0].N
	}
	return photos, videos, guests, nil
}

func (m *mongoRepo) ListReady(ctx context.Context, tenantID, eventID string, kind Kind, after ListCursor, limit int) ([]Upload, error) {
	filter := bson.D{eq("tenantId", tenantID), eq("eventId", eventID), eq("status", in(StatusReady, StatusHidden))}
	if kind != "" {
		filter = append(filter, eq("kind", string(kind)))
	}
	if !after.CreatedAt.IsZero() || after.ID != "" {
		t := after.CreatedAt.Truncate(time.Millisecond)
		filter = append(filter, bson.E{Key: "$or", Value: bson.A{
			bson.D{eq("createdAt", bson.D{{Key: "$lt", Value: t}})},
			bson.D{eq("createdAt", t), eq("_id", bson.D{{Key: "$lt", Value: after.ID}})},
		}})
	}
	opts := options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}, {Key: "_id", Value: -1}})
	if limit >= 0 {
		opts.SetLimit(int64(limit))
	}
	cur, err := m.col.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	var docs []uploadDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, err
	}
	var out []Upload
	for _, d := range docs {
		out = append(out, d.upload())
	}
	return out, nil
}
