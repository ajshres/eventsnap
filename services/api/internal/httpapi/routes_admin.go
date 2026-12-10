package httpapi

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"eventsnap/api/internal/accounts"
	"eventsnap/api/internal/apperr"
)

func (s *server) adminRoutes(r chi.Router) {
	r.Use(s.authenticate)
	r.Get("/api/admin/plans", s.listPlans)
	r.Get("/api/admin/tenants", s.listTenants)
	r.Get("/api/admin/tenants/{tenantId}", s.getTenant)
	r.Patch("/api/admin/tenants/{tenantId}/entitlements", s.updateTenantEntitlements)
}

func toEntitlementsDTO(e accounts.Entitlements) entitlementsDTO {
	return entitlementsDTO{e.MaxEvents, e.PhotosPerGuest, e.VideosPerGuest, e.PhotoMaxMB, e.VideoMaxMB,
		e.EventCapGB, e.RetentionDays, e.WindowDays, e.LiveWallMax}
}

type adminTenantDTO struct {
	ID           string          `json:"id"`
	OwnerEmail   string          `json:"ownerEmail"`
	Plan         string          `json:"plan"`
	Entitlements entitlementsDTO `json:"entitlements"`
	EventsUsed   int             `json:"eventsUsed"`
}

func toAdminTenant(t accounts.TenantSummary) adminTenantDTO {
	return adminTenantDTO{ID: t.Tenant.ID, OwnerEmail: t.OwnerEmail, Plan: t.Plan,
		Entitlements: toEntitlementsDTO(t.Tenant.Entitlements), EventsUsed: t.EventsUsed}
}

func (s *server) listPlans(w http.ResponseWriter, r *http.Request) {
	if principal(r).Role != "admin" {
		writeError(w, apperr.New(apperr.Forbidden, "admin role required"))
		return
	}
	type planDTO struct {
		ID           string          `json:"id"`
		Entitlements entitlementsDTO `json:"entitlements"`
	}
	plans := s.accounts.Plans()
	out := make([]planDTO, 0, len(plans))
	for _, p := range plans {
		out = append(out, planDTO{p.ID, toEntitlementsDTO(p.Entitlements)})
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *server) getTenant(w http.ResponseWriter, r *http.Request) {
	if principal(r).Role != "admin" {
		writeError(w, apperr.New(apperr.Forbidden, "admin role required"))
		return
	}
	sum, err := s.accounts.GetTenant(r.Context(), principal(r), chi.URLParam(r, "tenantId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toAdminTenant(sum))
}

func (s *server) listTenants(w http.ResponseWriter, r *http.Request) {
	if principal(r).Role != "admin" {
		writeError(w, apperr.New(apperr.Forbidden, "admin role required"))
		return
	}
	query := accounts.TenantQuery{Q: r.URL.Query().Get("q"), Page: 1, PageSize: 25}
	for name, dst := range map[string]*int{"page": &query.Page, "pageSize": &query.PageSize} {
		v := r.URL.Query().Get(name)
		if v == "" {
			continue
		}
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			writeError(w, apperr.New(apperr.InvalidRequest, name+" must be a positive integer"))
			return
		}
		*dst = n
	}
	page, err := s.accounts.ListTenants(r.Context(), principal(r), query)
	if err != nil {
		writeError(w, err)
		return
	}
	items := make([]adminTenantDTO, 0, len(page.Items))
	for _, t := range page.Items {
		items = append(items, toAdminTenant(t))
	}
	writeJSON(w, http.StatusOK, struct {
		Items    []adminTenantDTO `json:"items"`
		Total    int              `json:"total"`
		Page     int              `json:"page"`
		PageSize int              `json:"pageSize"`
	}{items, page.Total, page.Page, page.PageSize})
}

// customEntitlementsIn has pointer fields so an absent key is told apart from 0.
type customEntitlementsIn struct {
	MaxEvents      *int `json:"maxEvents"`
	PhotosPerGuest *int `json:"photosPerGuest"`
	VideosPerGuest *int `json:"videosPerGuest"`
	PhotoMaxMB     *int `json:"photoMaxMb"`
	VideoMaxMB     *int `json:"videoMaxMb"`
	EventCapGB     *int `json:"eventCapGb"`
	RetentionDays  *int `json:"retentionDays"`
	WindowDays     *int `json:"windowDays"`
	LiveWallMax    *int `json:"liveWallMax"`
}

func (c customEntitlementsIn) entitlements() (accounts.Entitlements, error) {
	fields := []struct {
		name string
		v    *int
	}{
		{"maxEvents", c.MaxEvents}, {"photosPerGuest", c.PhotosPerGuest}, {"videosPerGuest", c.VideosPerGuest},
		{"photoMaxMb", c.PhotoMaxMB}, {"videoMaxMb", c.VideoMaxMB}, {"eventCapGb", c.EventCapGB},
		{"retentionDays", c.RetentionDays}, {"windowDays", c.WindowDays}, {"liveWallMax", c.LiveWallMax},
	}
	for _, f := range fields {
		if f.v == nil {
			return accounts.Entitlements{}, apperr.New(apperr.InvalidRequest, f.name+" is required")
		}
	}
	return accounts.Entitlements{MaxEvents: *c.MaxEvents, PhotosPerGuest: *c.PhotosPerGuest, VideosPerGuest: *c.VideosPerGuest,
		PhotoMaxMB: *c.PhotoMaxMB, VideoMaxMB: *c.VideoMaxMB, EventCapGB: *c.EventCapGB,
		RetentionDays: *c.RetentionDays, WindowDays: *c.WindowDays, LiveWallMax: *c.LiveWallMax}, nil
}

func (s *server) updateTenantEntitlements(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Plan         string                `json:"plan"`
		Entitlements *customEntitlementsIn `json:"entitlements"`
	}
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, err)
		return
	}
	var custom *accounts.Entitlements
	if in.Entitlements != nil {
		e, err := in.Entitlements.entitlements()
		if err != nil {
			writeError(w, err)
			return
		}
		custom = &e
	}
	t, err := s.accounts.SetEntitlements(r.Context(), principal(r), chi.URLParam(r, "tenantId"), in.Plan, custom)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toAdminTenant(t))
}
