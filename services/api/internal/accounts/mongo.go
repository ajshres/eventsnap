package accounts

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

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

type userDoc struct {
	ID          string    `bson:"_id"`
	TenantID    string    `bson:"tenant_id"`
	Email       string    `bson:"email"`
	DisplayName string    `bson:"display_name"`
	Role        string    `bson:"role"`
	CreatedAt   time.Time `bson:"created_at"`
}

func toUserDoc(u User) userDoc {
	return userDoc{ID: u.ID, TenantID: u.TenantID, Email: u.Email, DisplayName: u.DisplayName, Role: string(u.Role), CreatedAt: u.CreatedAt}
}

func (d userDoc) user() User {
	return User{ID: d.ID, TenantID: d.TenantID, Email: d.Email, DisplayName: d.DisplayName, Role: auth.Role(d.Role), CreatedAt: d.CreatedAt}
}

type mongoRepo struct {
	tenants, users *mongo.Collection
}

// NewMongoRepo returns a Repo backed by the tenants and users collections of db.
func NewMongoRepo(db *mongo.Database) (Repo, error) {
	return &mongoRepo{tenants: db.Collection("tenants"), users: db.Collection("users")}, nil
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

func (m *mongoRepo) PutUser(ctx context.Context, u User) error {
	_, err := m.users.ReplaceOne(ctx, bson.M{"_id": u.ID}, toUserDoc(u), options.Replace().SetUpsert(true))
	return err
}

// ensure inserts doc if absent and decodes the stored document into out.
func ensure(ctx context.Context, c *mongo.Collection, id string, doc any, out any) error {
	raw, err := bson.Marshal(doc)
	if err != nil {
		return err
	}
	var fields bson.D
	if err := bson.Unmarshal(raw, &fields); err != nil {
		return err
	}
	set := bson.D{}
	for _, f := range fields {
		if f.Key != "_id" {
			set = append(set, f)
		}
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

func (m *mongoRepo) EnsureUser(ctx context.Context, u User) (User, error) {
	var d userDoc
	if err := ensure(ctx, m.users, u.ID, toUserDoc(u), &d); err != nil {
		return User{}, err
	}
	return d.user(), nil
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
