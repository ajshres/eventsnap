package accounts

import (
	"context"
	"fmt"
	"unicode/utf8"

	"eventsnap/api/internal/apperr"
	"eventsnap/api/internal/auth"
)

// TenantSummary is a client tenant as the admin sees it.
type TenantSummary struct {
	Tenant
	OwnerEmail string
	EventsUsed int
}

// Plans returns the plan presets in display order (ADR 0018).
func (s *Service) Plans() []Plan { return append([]Plan(nil), presets...) }

func requireAdmin(p auth.Principal) error {
	if p.Role != auth.RoleAdmin {
		return apperr.New(apperr.Forbidden, "admin role required")
	}
	return nil
}

// maxTenantPage bounds page so the Mongo skip (page-1)*pageSize cannot overflow.
const maxTenantPage = 100000

// ListTenants returns one page of client tenants, filtered by q, with owner email and active
// events. Admin only. Page defaults to 1 and PageSize to 25 (at most 100); Page is at most 100000; Q is at most 100 runes.
func (s *Service) ListTenants(ctx context.Context, p auth.Principal, q TenantQuery) (TenantPage, error) {
	if err := requireAdmin(p); err != nil {
		return TenantPage{}, err
	}
	if q.Page == 0 {
		q.Page = 1
	}
	if q.PageSize == 0 {
		q.PageSize = 25
	}
	if q.Page < 1 || q.Page > maxTenantPage || q.PageSize < 1 || q.PageSize > 100 || utf8.RuneCountInString(q.Q) > 100 {
		return TenantPage{}, apperr.New(apperr.InvalidRequest, "invalid search or paging")
	}
	tenants, total, err := s.repo.SearchTenants(ctx, q)
	if err != nil {
		return TenantPage{}, err
	}
	out := make([]TenantSummary, 0, len(tenants))
	for _, t := range tenants {
		sum, err := s.summarize(ctx, t)
		if err != nil {
			return TenantPage{}, err
		}
		out = append(out, sum)
	}
	return TenantPage{Items: out, Total: total, Page: q.Page, PageSize: q.PageSize}, nil
}

// GetTenant returns one client tenant's summary. Admin only; NotFound for unknown or non-client tenants.
func (s *Service) GetTenant(ctx context.Context, p auth.Principal, tenantID string) (TenantSummary, error) {
	if err := requireAdmin(p); err != nil {
		return TenantSummary{}, err
	}
	t, err := s.repo.GetTenant(ctx, tenantID)
	if err != nil {
		return TenantSummary{}, err
	}
	if t.Type != "personal" {
		return TenantSummary{}, apperr.New(apperr.NotFound, "tenant not found")
	}
	return s.summarize(ctx, t)
}

func (s *Service) summarize(ctx context.Context, t Tenant) (TenantSummary, error) {
	sum := TenantSummary{Tenant: t}
	if u, err := s.repo.GetUser(ctx, t.OwnerUserID); err == nil {
		sum.OwnerEmail = u.Email
	} else if !isNotFound(err) {
		return TenantSummary{}, err
	}
	used, err := s.counter.CountActive(ctx, t.ID)
	if err != nil {
		return TenantSummary{}, err
	}
	sum.EventsUsed = used
	return sum, nil
}

// SetEntitlements sets a client tenant's plan: a preset copies its values,
// "custom" stores the given values after range checks. Admin only.
func (s *Service) SetEntitlements(ctx context.Context, p auth.Principal, tenantID, plan string, custom *Entitlements) (TenantSummary, error) {
	if err := requireAdmin(p); err != nil {
		return TenantSummary{}, err
	}
	var ent Entitlements
	if plan == "custom" {
		if custom == nil {
			return TenantSummary{}, apperr.New(apperr.InvalidRequest, "custom plan needs all nine entitlements")
		}
		if err := validateCustom(*custom); err != nil {
			return TenantSummary{}, err
		}
		ent = *custom
	} else {
		if custom != nil {
			return TenantSummary{}, apperr.New(apperr.InvalidRequest, "entitlements are only accepted with the custom plan")
		}
		found := false
		for _, pr := range presets {
			if pr.ID == plan {
				ent, found = pr.Entitlements, true
			}
		}
		if !found {
			return TenantSummary{}, apperr.New(apperr.InvalidRequest, "unknown plan")
		}
	}
	t, err := s.repo.GetTenant(ctx, tenantID)
	if err != nil {
		return TenantSummary{}, err
	}
	if t.Type != "personal" {
		return TenantSummary{}, apperr.New(apperr.Forbidden, "only client tenants can be edited")
	}
	t.Plan, t.Entitlements = plan, ent
	if err := s.repo.PutTenant(ctx, t); err != nil {
		return TenantSummary{}, err
	}
	return s.summarize(ctx, t)
}

func validateCustom(e Entitlements) error {
	checks := []struct {
		name        string
		v, min, max int
	}{
		{"maxEvents", e.MaxEvents, 0, 1000},
		{"photosPerGuest", e.PhotosPerGuest, 1, 1000},
		{"videosPerGuest", e.VideosPerGuest, 0, 200},
		{"photoMaxMb", e.PhotoMaxMB, 1, 100},
		{"videoMaxMb", e.VideoMaxMB, 1, 2048},
		{"eventCapGb", e.EventCapGB, 1, 1000},
		{"retentionDays", e.RetentionDays, 1, 3650},
		{"windowDays", e.WindowDays, 1, 365},
		{"liveWallMax", e.LiveWallMax, 0, 10000},
	}
	for _, c := range checks {
		if c.v < c.min || c.v > c.max {
			return apperr.New(apperr.InvalidRequest, fmt.Sprintf("%s must be between %d and %d", c.name, c.min, c.max))
		}
	}
	return nil
}
