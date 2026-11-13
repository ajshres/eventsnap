package events

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"eventsnap/api/internal/apperr"
)

type eventDoc struct {
	ID                  string    `bson:"_id"`
	TenantID            string    `bson:"tenantId"`
	Slug                string    `bson:"slug"`
	PreviousSlugs       []string  `bson:"previousSlugs"`
	Slugs               []string  `bson:"slugs"` // Slug plus PreviousSlugs; unique across events
	Name                string    `bson:"name"`
	Type                string    `bson:"type"`
	EventDate           time.Time `bson:"eventDate"`
	WelcomeMessage      string    `bson:"welcomeMessage"`
	AccentColor         string    `bson:"accentColor"`
	PinHash             string    `bson:"pinHash"`
	WindowStart         time.Time `bson:"windowStart"`
	WindowEnd           time.Time `bson:"windowEnd"`
	ExpiresAt           time.Time `bson:"expiresAt"`
	Status              string    `bson:"status"`
	GuestGalleryVisible bool      `bson:"guestGalleryVisible"`
	StorageBytes        int64     `bson:"storageBytes"`
	UploadCount         int       `bson:"uploadCount"`
	CreatedAt           time.Time `bson:"createdAt"`
	ManuallyClosed      bool      `bson:"manuallyClosed"`
	Disabled            bool      `bson:"disabled"`
	Version             int64     `bson:"version"`
}

func toEventDoc(e Event) eventDoc {
	prev := e.PreviousSlugs
	if prev == nil {
		prev = []string{}
	}
	return eventDoc{
		ID: e.ID, TenantID: e.TenantID, Slug: e.Slug, PreviousSlugs: prev,
		Slugs: append([]string{e.Slug}, prev...), Name: e.Name, Type: string(e.Type),
		EventDate: e.EventDate, WelcomeMessage: e.WelcomeMessage, AccentColor: e.AccentColor,
		PinHash: e.PinHash, WindowStart: e.WindowStart, WindowEnd: e.WindowEnd, ExpiresAt: e.ExpiresAt,
		Status: string(e.Status), GuestGalleryVisible: e.GuestGalleryVisible, StorageBytes: e.StorageBytes,
		UploadCount: e.UploadCount, CreatedAt: e.CreatedAt, ManuallyClosed: e.ManuallyClosed, Disabled: e.Disabled,
		Version: e.Version,
	}
}

func (d eventDoc) event() Event {
	var prev []string
	if len(d.PreviousSlugs) > 0 {
		prev = d.PreviousSlugs
	}
	return Event{
		ID: d.ID, TenantID: d.TenantID, Slug: d.Slug, Name: d.Name, Type: Type(d.Type),
		EventDate: d.EventDate, WelcomeMessage: d.WelcomeMessage, AccentColor: d.AccentColor,
		PinHash: d.PinHash, WindowStart: d.WindowStart, WindowEnd: d.WindowEnd, ExpiresAt: d.ExpiresAt,
		Status: Status(d.Status), GuestGalleryVisible: d.GuestGalleryVisible, StorageBytes: d.StorageBytes,
		UploadCount: d.UploadCount, CreatedAt: d.CreatedAt, ManuallyClosed: d.ManuallyClosed,
		Disabled: d.Disabled, PreviousSlugs: prev, Version: d.Version,
	}
}

type mongoRepo struct {
	client         *mongo.Client
	events, guards *mongo.Collection
}

// NewMongoRepo returns a Repo backed by the events collection of db. It creates
// the indexes it needs (idempotent): a unique index over every slug an event has
// held, and (tenantId, status) for listing and counting.
func NewMongoRepo(db *mongo.Database) (Repo, error) {
	m := &mongoRepo{client: db.Client(), events: db.Collection("events"), guards: db.Collection("event_guards")}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, err := m.events.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "slugs", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "tenantId", Value: 1}, {Key: "status", Value: 1}}},
	})
	if err != nil {
		return nil, err
	}
	return m, nil
}

func activeFilter(tenantID string) bson.M {
	return bson.M{"tenantId": tenantID, "status": bson.M{"$ne": string(StatusDeleted)}}
}

func slugErr(err error) error {
	if mongo.IsDuplicateKeyError(err) {
		return ErrSlugTaken
	}
	return err
}

func (m *mongoRepo) Insert(ctx context.Context, e Event) error {
	return m.InsertWithinLimit(ctx, e, 0)
}

// InsertWithinLimit runs count-then-insert in a transaction that first bumps
// the tenant's guard document. Two concurrent transactions for one tenant both
// write the guard, so one gets a write conflict and the driver retries it; the
// retry sees the other's insert in its count.
func (m *mongoRepo) InsertWithinLimit(ctx context.Context, e Event, maxActive int) error {
	// Create the guard outside the transaction, so concurrent first inserts do
	// not race on its upsert.
	_, err := m.guards.UpdateOne(ctx, bson.M{"_id": e.TenantID},
		bson.M{"$setOnInsert": bson.M{"seq": int64(0)}}, options.UpdateOne().SetUpsert(true))
	if err != nil && !mongo.IsDuplicateKeyError(err) {
		return err
	}
	sess, err := m.client.StartSession()
	if err != nil {
		return err
	}
	defer sess.EndSession(ctx)
	_, err = sess.WithTransaction(ctx, func(ctx context.Context) (any, error) {
		if _, err := m.guards.UpdateOne(ctx, bson.M{"_id": e.TenantID}, bson.M{"$inc": bson.M{"seq": 1}}); err != nil {
			return nil, err
		}
		if maxActive > 0 {
			n, err := m.events.CountDocuments(ctx, activeFilter(e.TenantID))
			if err != nil {
				return nil, err
			}
			if n >= int64(maxActive) {
				return nil, apperr.New(apperr.EventLimitReached, "event limit reached")
			}
		}
		doc := toEventDoc(e)
		doc.Version = 1
		_, err := m.events.InsertOne(ctx, doc)
		return nil, err
	})
	return slugErr(err)
}

func (m *mongoRepo) Get(ctx context.Context, tenantID, id string) (Event, error) {
	f := activeFilter(tenantID)
	f["_id"] = id
	return m.findOne(ctx, f)
}

func (m *mongoRepo) findOne(ctx context.Context, f bson.M) (Event, error) {
	var d eventDoc
	if err := m.events.FindOne(ctx, f).Decode(&d); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return Event{}, notFound()
		}
		return Event{}, err
	}
	return d.event(), nil
}

func (m *mongoRepo) List(ctx context.Context, tenantID string) ([]Event, error) {
	cur, err := m.events.Find(ctx, activeFilter(tenantID), options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}, {Key: "_id", Value: 1}}))
	if err != nil {
		return nil, err
	}
	var docs []eventDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, err
	}
	var out []Event
	for _, d := range docs {
		out = append(out, d.event())
	}
	return out, nil
}

func (m *mongoRepo) Update(ctx context.Context, e Event) error {
	d := toEventDoc(e)
	// The editable fields; storageBytes, uploadCount, _id, tenantId and createdAt are never set.
	set := bson.M{
		"slug": d.Slug, "previousSlugs": d.PreviousSlugs, "slugs": d.Slugs, "name": d.Name, "type": d.Type,
		"eventDate": d.EventDate, "welcomeMessage": d.WelcomeMessage, "accentColor": d.AccentColor,
		"pinHash": d.PinHash, "windowStart": d.WindowStart, "windowEnd": d.WindowEnd, "expiresAt": d.ExpiresAt,
		"status": d.Status, "guestGalleryVisible": d.GuestGalleryVisible, "manuallyClosed": d.ManuallyClosed,
		"disabled": d.Disabled,
	}
	// Version 0 means the stored document has no version field (written before
	// versions existed); any other value must match the stored one.
	f := bson.M{"_id": e.ID, "tenantId": e.TenantID, "status": bson.M{"$ne": string(StatusDeleted)}}
	if e.Version == 0 {
		f["version"] = bson.M{"$exists": false}
	} else {
		f["version"] = e.Version
	}
	set["version"] = e.Version + 1
	res, err := m.events.UpdateOne(ctx, f, bson.M{"$set": set})
	if err != nil {
		return slugErr(err)
	}
	if res.MatchedCount > 0 {
		return nil
	}
	exists := activeFilter(e.TenantID)
	exists["_id"] = e.ID
	n, err := m.events.CountDocuments(ctx, exists)
	if err != nil {
		return err
	}
	if n == 0 {
		return notFound()
	}
	return ErrConflict
}

func (m *mongoRepo) CountActive(ctx context.Context, tenantID string) (int, error) {
	n, err := m.events.CountDocuments(ctx, activeFilter(tenantID))
	return int(n), err
}

func (m *mongoRepo) BySlug(ctx context.Context, slug string) (Event, error) {
	return m.findOne(ctx, bson.M{"slugs": slug, "status": bson.M{"$ne": string(StatusDeleted)}})
}

func (m *mongoRepo) incStorage(ctx context.Context, tenantID, id string, delta int64) error {
	res, err := m.events.UpdateOne(ctx, bson.M{"_id": id, "tenantId": tenantID}, bson.M{"$inc": bson.M{"storageBytes": delta}})
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return notFound()
	}
	return nil
}

func (m *mongoRepo) AddStorage(ctx context.Context, tenantID, id string, delta int64) error {
	return m.incStorage(ctx, tenantID, id, delta)
}

// AddStorageWithinCap is one conditional update: it matches only while the
// stored total leaves room for bytes, so concurrent calls cannot pass the cap.
func (m *mongoRepo) AddStorageWithinCap(ctx context.Context, tenantID, id string, bytes, capBytes int64) error {
	res, err := m.events.UpdateOne(ctx,
		bson.M{"_id": id, "tenantId": tenantID, "status": bson.M{"$ne": string(StatusDeleted)}, "storageBytes": bson.M{"$lte": capBytes - bytes}},
		bson.M{"$inc": bson.M{"storageBytes": bytes}})
	if err != nil {
		return err
	}
	if res.MatchedCount > 0 {
		return nil
	}
	n, err := m.events.CountDocuments(ctx, bson.M{"_id": id, "tenantId": tenantID, "status": bson.M{"$ne": string(StatusDeleted)}})
	if err != nil {
		return err
	}
	if n == 0 {
		return notFound()
	}
	return apperr.New(apperr.EventFull, "this event has run out of storage")
}

// RemoveStorage subtracts bytes; like the memory repo it does not clamp at zero.
func (m *mongoRepo) RemoveStorage(ctx context.Context, tenantID, id string, bytes int64) error {
	return m.incStorage(ctx, tenantID, id, -bytes)
}
