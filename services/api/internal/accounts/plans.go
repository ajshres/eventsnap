package accounts

import "eventsnap/api/internal/auth"

// Plan seed values, copied onto a tenant at creation and never read at
// enforcement time.
var (
	freeSeed = Entitlements{
		MaxEvents: 2, PhotosPerGuest: 20, VideosPerGuest: 5, PhotoMaxMB: 15, VideoMaxMB: 50,
		EventCapGB: 5, RetentionDays: 90, WindowDays: 30, LiveWallMax: 50,
	}
	platformSeed = Entitlements{
		MaxEvents: 0, PhotosPerGuest: 20, VideosPerGuest: 5, PhotoMaxMB: 15, VideoMaxMB: 150,
		EventCapGB: 25, RetentionDays: 365, WindowDays: 90, LiveWallMax: 0,
	}
)

func newTenant(p auth.Principal) Tenant {
	t := Tenant{ID: p.TenantID, OwnerUserID: p.UserID, Type: "personal", Plan: "free", Entitlements: freeSeed}
	if p.Role == auth.RoleAdmin {
		t.Type, t.Plan, t.Entitlements = "platform", "platform", platformSeed
	}
	return t
}
