package accounts

import (
	"context"
	"regexp"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"eventsnap/api/internal/apperr"
	"eventsnap/api/internal/auth"
	"eventsnap/api/internal/mongostore"
)

type tenantDoc struct {
	ID                string `bson:"_id"`
	Type              string `bson:"type"`
	OwnerUserID       string `bson:"owner_user_id"`
	Plan              string `bson:"plan"`
	MaxEvents         int    `bson:"max_events"`
	PhotosPerGuest    int    `bson:"photos_per_guest"`
	VideosPerGuest    int    `bson:"videos_per_guest"`
	PhotoMaxMB        int    `bson:"photo_max_mb"`
	VideoMaxMB        int    `bson:"video_max_mb"`
	EventCapGB        int    `bson:"event_cap_gb"`
	RetentionDays     int    `bson:"retention_days"`
	WindowDays        int    `bson:"window_days"`
	LiveWallMax       int    `bson:"live_wall_max"`
	BypassCompression bool   `bson:"bypass_compression"`
}

func toTenantDoc(t Tenant) tenantDoc {
	return tenantDoc{
		ID: t.ID, Type: t.Type, OwnerUserID: t.OwnerUserID, Plan: t.Plan,
		MaxEvents: t.MaxEvents, PhotosPerGuest: t.PhotosPerGuest, VideosPerGuest: t.VideosPerGuest,
		PhotoMaxMB: t.PhotoMaxMB, VideoMaxMB: t.VideoMaxMB, EventCapGB: t.EventCapGB,
		RetentionDays: t.RetentionDays, WindowDays: t.WindowDays, LiveWallMax: t.LiveWallMax,
		BypassCompression: t.BypassCompression,
	}
}

func (d tenantDoc) tenant() Tenant {
	return Tenant{
		ID: d.ID, Type: d.Type, OwnerUserID: d.OwnerUserID, Plan: d.Plan,
		Entitlements: Entitlements{
			MaxEvents: d.MaxEvents, PhotosPerGuest: d.PhotosPerGuest, VideosPerGuest: d.VideosPerGuest,
			PhotoMaxMB: d.PhotoMaxMB, VideoMaxMB: d.VideoMaxMB, EventCapGB: d.EventCapGB,
			RetentionDays: d.RetentionDays, WindowDays: d.WindowDays, LiveWallMax: d.LiveWallMax,
		},
		Flags: Flags{BypassCompression: d.BypassCompression},
	}
}

// userDoc is a users document. EmailLower holds the lowercased email under
// a unique index (one email, one user); it is omitted when the email is empty.
// Identities ([{issuer, subject, provider}]) are written only by AddIdentity.
type userDoc struct {
	ID          string    `bson:"_id"`
	TenantID    string    `bson:"tenant_id"`
	Email       string    `bson:"email"`
	EmailLower  string    `bson:"email_lower,omitempty"`
	DisplayName string    `bson:"display_name"`
	Role        string    `bson:"role"`
	CreatedAt   time.Time `bson:"created_at"`
}

type identityDoc struct {
	Issuer   string `bson:"issuer"`
	Subject  string `bson:"subject"`
	Provider string `bson:"provider"`
}

func toUserDoc(u User) userDoc {
	return userDoc{ID: u.ID, TenantID: u.TenantID, Email: u.Email, EmailLower: normalizeEmail(u.Email), DisplayName: u.DisplayName, Role: string(u.Role), CreatedAt: u.CreatedAt}
}

func (d userDoc) user() User {
	return User{ID: d.ID, TenantID: d.TenantID, Email: d.Email, DisplayName: d.DisplayName, Role: auth.Role(d.Role), CreatedAt: d.CreatedAt}
}

type mongoRepo struct {
	tenants, users *mongo.Collection
}

// NewMongoRepo returns a Repo backed by the tenants and users collections of db.
// It backfills email_lower on users written before it existed, then ensures
// the unique indexes on email_lower and on (identities.issuer, identities.subject).
func NewMongoRepo(db *mongo.Database) (Repo, error) {
	m := &mongoRepo{tenants: db.Collection("tenants"), users: db.Collection("users")}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	backfill := mongo.Pipeline{{{Key: "$set", Value: bson.M{"email_lower": bson.M{"$toLower": bson.M{"$trim": bson.M{"input": "$email"}}}}}}}
	if _, err := m.users.UpdateMany(ctx, bson.M{"email_lower": bson.M{"$exists": false}, "email": bson.M{"$type": "string", "$gt": ""}}, backfill); err != nil {
		return nil, err
	}
	err := mongostore.EnsureIndexes(m.users,
		mongo.IndexModel{
			Keys:    bson.D{{Key: "email_lower", Value: 1}},
			Options: options.Index().SetUnique(true).SetPartialFilterExpression(bson.M{"email_lower": bson.M{"$type": "string"}}),
		},
		mongo.IndexModel{
			Keys:    bson.D{{Key: "identities.issuer", Value: 1}, {Key: "identities.subject", Value: 1}},
			Options: options.Index().SetUnique(true).SetPartialFilterExpression(bson.M{"identities.subject": bson.M{"$exists": true}}),
		},
	)
	if err != nil {
		return nil, err
	}
	return m, nil
}

func (m *mongoRepo) GetTenant(ctx context.Context, id string) (Tenant, error) {
	var d tenantDoc
	if err := m.tenants.FindOne(ctx, bson.M{"_id": id}).Decode(&d); err != nil {
		return Tenant{}, mongostore.NotFoundIfNoDocuments(err, "tenant not found")
	}
	return d.tenant(), nil
}

func (m *mongoRepo) PutTenant(ctx context.Context, t Tenant) error {
	_, err := m.tenants.ReplaceOne(ctx, bson.M{"_id": t.ID}, toTenantDoc(t), options.Replace().SetUpsert(true))
	return err
}

func (m *mongoRepo) GetUser(ctx context.Context, id string) (User, error) {
	var d userDoc
	if err := m.users.FindOne(ctx, bson.M{"_id": id}).Decode(&d); err != nil {
		return User{}, mongostore.NotFoundIfNoDocuments(err, "user not found")
	}
	return d.user(), nil
}

// PutUser upserts the user's fields, keeping its linked identities.
func (m *mongoRepo) PutUser(ctx context.Context, u User) error {
	set, err := fieldsWithoutID(toUserDoc(u))
	if err != nil {
		return err
	}
	update := bson.M{"$set": set}
	if normalizeEmail(u.Email) == "" {
		update["$unset"] = bson.M{"email_lower": ""}
	}
	_, err = m.users.UpdateOne(ctx, bson.M{"_id": u.ID}, update, options.UpdateOne().SetUpsert(true))
	return err
}

// fieldsWithoutID marshals doc and drops its _id.
func fieldsWithoutID(doc any) (bson.D, error) {
	raw, err := bson.Marshal(doc)
	if err != nil {
		return nil, err
	}
	var fields bson.D
	if err := bson.Unmarshal(raw, &fields); err != nil {
		return nil, err
	}
	out := bson.D{}
	for _, f := range fields {
		if f.Key != "_id" {
			out = append(out, f)
		}
	}
	return out, nil
}

// ensure inserts doc if absent and decodes the stored document into out.
func ensure(ctx context.Context, c *mongo.Collection, id string, doc any, out any) error {
	set, err := fieldsWithoutID(doc)
	if err != nil {
		return err
	}
	opts := options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After)
	return c.FindOneAndUpdate(ctx, bson.M{"_id": id}, bson.M{"$setOnInsert": set}, opts).Decode(out)
}

func (m *mongoRepo) EnsureTenant(ctx context.Context, t Tenant) (Tenant, error) {
	var d tenantDoc
	if err := ensure(ctx, m.tenants, t.ID, toTenantDoc(t), &d); err != nil {
		return Tenant{}, err
	}
	return d.tenant(), nil
}

// EnsureUser inserts u unless its ID exists. When the unique email_lower index
// rejects it, another user holds the email and that user is returned.
func (m *mongoRepo) EnsureUser(ctx context.Context, u User) (User, error) {
	for attempt := 0; ; attempt++ {
		var d userDoc
		err := ensure(ctx, m.users, u.ID, toUserDoc(u), &d)
		if err == nil {
			return d.user(), nil
		}
		if !mongo.IsDuplicateKeyError(err) || attempt > 0 {
			return User{}, err
		}
		// A duplicate on email_lower: the holder of the email wins. A duplicate
		// on _id (a concurrent upsert of the same ID) is retried once.
		if normalizeEmail(u.Email) != "" {
			if cur, err := m.UserByEmail(ctx, u.Email); err == nil {
				return cur, nil
			} else if !isNotFound(err) {
				return User{}, err
			}
		}
	}
}

func (m *mongoRepo) findUser(ctx context.Context, filter bson.M) (User, error) {
	var d userDoc
	if err := m.users.FindOne(ctx, filter).Decode(&d); err != nil {
		return User{}, mongostore.NotFoundIfNoDocuments(err, "user not found")
	}
	return d.user(), nil
}

func (m *mongoRepo) UserByIdentity(ctx context.Context, issuer, subject string) (User, error) {
	return m.findUser(ctx, bson.M{"identities": bson.M{"$elemMatch": bson.M{"issuer": issuer, "subject": subject}}})
}

func (m *mongoRepo) UserByEmail(ctx context.Context, email string) (User, error) {
	email = normalizeEmail(email)
	if email == "" {
		return User{}, apperr.New(apperr.NotFound, "user not found")
	}
	return m.findUser(ctx, bson.M{"email_lower": email})
}

// AddIdentity links id to the user. Linking the same identity again is a
// no-op; the unique index refuses an identity linked to another user.
func (m *mongoRepo) AddIdentity(ctx context.Context, userID string, id Identity) error {
	key := bson.M{"issuer": id.Issuer, "subject": id.Subject}
	res, err := m.users.UpdateOne(ctx,
		bson.M{"_id": userID, "identities": bson.M{"$not": bson.M{"$elemMatch": key}}},
		bson.M{"$push": bson.M{"identities": identityDoc{Issuer: id.Issuer, Subject: id.Subject, Provider: id.Provider}}})
	if err != nil {
		return err
	}
	if res.MatchedCount == 1 {
		return nil
	}
	// Nothing matched: the user is missing, or already holds the identity.
	_, err = m.GetUser(ctx, userID)
	return err
}

func (m *mongoRepo) ListTenants(ctx context.Context) ([]Tenant, error) {
	cur, err := m.tenants.Find(ctx, bson.M{"type": "personal"}, options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}))
	if err != nil {
		return nil, err
	}
	var docs []tenantDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, err
	}
	out := make([]Tenant, 0, len(docs))
	for _, d := range docs {
		out = append(out, d.tenant())
	}
	return out, nil
}

func (m *mongoRepo) SearchTenants(ctx context.Context, q TenantQuery) ([]Tenant, int, error) {
	pipe := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"type": "personal"}}},
		{{Key: "$lookup", Value: bson.M{"from": m.users.Name(), "localField": "owner_user_id", "foreignField": "_id", "as": "owner"}}},
		{{Key: "$set", Value: bson.M{"owner": bson.M{"$first": "$owner"}}}},
	}
	if q.Q != "" {
		re := bson.Regex{Pattern: regexp.QuoteMeta(q.Q), Options: "i"}
		pipe = append(pipe, bson.D{{Key: "$match", Value: bson.M{"$or": bson.A{
			bson.M{"owner.email": re}, bson.M{"owner.display_name": re},
		}}}})
	}
	pipe = append(pipe,
		bson.D{{Key: "$set", Value: bson.M{"sort_email": bson.M{"$toLower": bson.M{"$ifNull": bson.A{"$owner.email", ""}}}}}},
		bson.D{{Key: "$facet", Value: bson.M{
			"items": bson.A{
				bson.M{"$sort": bson.D{{Key: "sort_email", Value: 1}, {Key: "_id", Value: 1}}},
				bson.M{"$skip": (q.Page - 1) * q.PageSize},
				bson.M{"$limit": q.PageSize},
				bson.M{"$project": bson.M{"owner": 0, "sort_email": 0}},
			},
			"total": bson.A{bson.M{"$count": "n"}},
		}}},
	)
	cur, err := m.tenants.Aggregate(ctx, pipe)
	if err != nil {
		return nil, 0, err
	}
	var res []struct {
		Items []tenantDoc `bson:"items"`
		Total []struct {
			N int `bson:"n"`
		} `bson:"total"`
	}
	if err := cur.All(ctx, &res); err != nil {
		return nil, 0, err
	}
	if len(res) == 0 {
		return []Tenant{}, 0, nil
	}
	total := 0
	if len(res[0].Total) > 0 {
		total = res[0].Total[0].N
	}
	out := make([]Tenant, 0, len(res[0].Items))
	for _, d := range res[0].Items {
		out = append(out, d.tenant())
	}
	return out, total, nil
}
