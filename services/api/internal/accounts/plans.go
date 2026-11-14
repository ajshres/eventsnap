package accounts

import "eventsnap/api/internal/auth"

// Plan seed values, copied onto a tenant at creation and never read at
// enforcement time.
var (
	freeSeed = Entitlements{
		MaxEvents: 2, PhotosPerGuest: 20, VideosPerGuest: 5, PhotoMaxMB: 15, VideoMaxMB: 50,
		EventCapGB: 5, RetentionDays: 90, WindowDays: 30, LiveWallMax: 50,
	}
	proSeed = Entitlements{
		MaxEvents: 5, PhotosPerGuest: 50, VideosPerGuest: 10, PhotoMaxMB: 15, VideoMaxMB: 150,
		EventCapGB: 10, RetentionDays: 180, WindowDays: 60, LiveWallMax: 200,
	}
	premiumSeed = Entitlements{
		MaxEvents: 20, PhotosPerGuest: 100, VideosPerGuest: 20, PhotoMaxMB: 25, VideoMaxMB: 300,
		EventCapGB: 25, RetentionDays: 365, WindowDays: 90, LiveWallMax: 0,
	}
	platformSeed = Entitlements{
		MaxEvents: 0, PhotosPerGuest: 20, VideosPerGuest: 5, PhotoMaxMB: 15, VideoMaxMB: 150,
		EventCapGB: 25, RetentionDays: 365, WindowDays: 90, LiveWallMax: 0,
	}
)

// Plan is a named preset of all nine entitlements (ADR 0018).
type Plan struct {
	ID string
	Entitlements
}

// presets is the one table of plan presets, in display order.
var presets = []Plan{
	{ID: "free", Entitlements: freeSeed},
	{ID: "pro", Entitlements: proSeed},
	{ID: "premium", Entitlements: premiumSeed},
}

func newTenant(p auth.Principal) Tenant {
	t := Tenant{ID: p.TenantID, OwnerUserID: p.UserID, Type: "personal", Plan: presets[0].ID, Entitlements: presets[0].Entitlements}
	if p.Role == auth.RoleAdmin {
		t.Type, t.Plan, t.Entitlements = "platform", "platform", platformSeed
	}
	return t
}
