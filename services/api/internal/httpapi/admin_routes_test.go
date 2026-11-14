package httpapi_test

import (
	"encoding/json"
	"strings"
	"testing"
)

func (r resp) jsonList(t *testing.T) []map[string]any {
	t.Helper()
	var l []map[string]any
	if err := json.Unmarshal(r.body, &l); err != nil {
		t.Fatalf("body is not a JSON array: %v\n%s", err, r.body)
	}
	return l
}

func TestAdminPlansListsPresetsForAdminOnly(t *testing.T) {
	a := newAPI(t)
	plans := a.mustStatus(a.do("dev-admin", "GET", "/api/admin/plans", ""), 200).jsonList(t)
	if len(plans) != 3 || plans[0]["id"] != "free" || plans[1]["id"] != "pro" || plans[2]["id"] != "premium" {
		t.Fatalf("plans = %v", plans)
	}
	pro := plans[1]["entitlements"].(map[string]any)
	if pro["maxEvents"] != float64(5) || pro["videoMaxMb"] != float64(150) || pro["liveWallMax"] != float64(200) {
		t.Fatalf("pro = %v", pro)
	}
	a.wantError(a.do("dev-client", "GET", "/api/admin/plans", ""), 403, "forbidden")
	a.wantError(a.do("", "GET", "/api/admin/plans", ""), 401, "unauthenticated")
}

func TestAdminTenantsListsClientTenantsWithOwnerAndUsage(t *testing.T) {
	a := newAPI(t)
	a.mustStatus(a.do(client, "GET", "/api/me", ""), 200)
	a.createEvent(client, validEvent)
	a.mustStatus(a.do("dev-admin", "GET", "/api/me", ""), 200)

	list := a.mustStatus(a.do("dev-admin", "GET", "/api/admin/tenants", ""), 200).jsonList(t)
	if len(list) != 1 {
		t.Fatalf("tenants = %v, want only the client tenant", list)
	}
	tn := list[0]
	if tn["id"] != "t-dev-client" || tn["ownerEmail"] != "client@eventsnap.local" || tn["plan"] != "free" || tn["eventsUsed"] != float64(1) {
		t.Fatalf("tenant = %v", tn)
	}
	if tn["entitlements"].(map[string]any)["maxEvents"] != float64(2) {
		t.Fatalf("entitlements = %v", tn["entitlements"])
	}
	a.wantError(a.do(client, "GET", "/api/admin/tenants", ""), 403, "forbidden")
}

func TestAdminPatchEntitlementsPresetShowsOnTenantMe(t *testing.T) {
	a := newAPI(t)
	a.mustStatus(a.do(client, "GET", "/api/me", ""), 200)
	r := a.mustStatus(a.do("dev-admin", "PATCH", "/api/admin/tenants/t-dev-client/entitlements", `{"plan":"pro"}`), 200).json(t)
	if r["plan"] != "pro" || r["entitlements"].(map[string]any)["maxEvents"] != float64(5) {
		t.Fatalf("patched = %v", r)
	}
	me := a.mustStatus(a.do(client, "GET", "/api/me", ""), 200).json(t)
	if me["tenant"].(map[string]any)["plan"] != "pro" || me["entitlements"].(map[string]any)["photosPerGuest"] != float64(50) {
		t.Fatalf("me = %v", me)
	}
}

func TestAdminPatchEntitlementsCustomStoresValues(t *testing.T) {
	a := newAPI(t)
	a.mustStatus(a.do(client, "GET", "/api/me", ""), 200)
	body := `{"plan":"custom","entitlements":{"maxEvents":7,"photosPerGuest":33,"videosPerGuest":4,"photoMaxMb":40,"videoMaxMb":500,"eventCapGb":12,"retentionDays":200,"windowDays":45,"liveWallMax":99}}`
	r := a.mustStatus(a.do("dev-admin", "PATCH", "/api/admin/tenants/t-dev-client/entitlements", body), 200).json(t)
	if r["plan"] != "custom" || r["entitlements"].(map[string]any)["photoMaxMb"] != float64(40) {
		t.Fatalf("patched = %v", r)
	}
}

func TestAdminPatchEntitlementsBadValuesAreInvalidRequest(t *testing.T) {
	a := newAPI(t)
	a.mustStatus(a.do(client, "GET", "/api/me", ""), 200)
	const path = "/api/admin/tenants/t-dev-client/entitlements"
	a.wantError(a.do("dev-admin", "PATCH", path,
		`{"plan":"custom","entitlements":{"maxEvents":7,"photosPerGuest":33,"videosPerGuest":4,"photoMaxMb":500,"videoMaxMb":500,"eventCapGb":12,"retentionDays":200,"windowDays":45,"liveWallMax":99}}`), 400, "invalid_request")
	a.wantError(a.do("dev-admin", "PATCH", path, `{"plan":"custom"}`), 400, "invalid_request")
	a.wantError(a.do("dev-admin", "PATCH", path, `{"plan":"gold"}`), 400, "invalid_request")
}

func TestAdminPatchEntitlementsGuards(t *testing.T) {
	a := newAPI(t)
	a.mustStatus(a.do(client, "GET", "/api/me", ""), 200)
	a.mustStatus(a.do("dev-admin", "GET", "/api/me", ""), 200)
	a.wantError(a.do(client, "PATCH", "/api/admin/tenants/t-dev-client/entitlements", `{"plan":"pro"}`), 403, "forbidden")
	a.wantError(a.do("dev-admin", "PATCH", "/api/admin/tenants/t-platform/entitlements", `{"plan":"pro"}`), 403, "forbidden")
	a.wantError(a.do("dev-admin", "PATCH", "/api/admin/tenants/t-nope/entitlements", `{"plan":"pro"}`), 404, "not_found")
}

func TestAdminPatchCustomWithAnyMissingKeyIsInvalidRequestAndLeavesTenantUnchanged(t *testing.T) {
	all := map[string]string{"maxEvents": "7", "photosPerGuest": "33", "videosPerGuest": "4", "photoMaxMb": "40",
		"videoMaxMb": "500", "eventCapGb": "12", "retentionDays": "200", "windowDays": "45", "liveWallMax": "99"}
	for missing := range all {
		t.Run(missing, func(t *testing.T) {
			a := newAPI(t)
			a.mustStatus(a.do(client, "GET", "/api/me", ""), 200)
			var parts []string
			for k, v := range all {
				if k != missing {
					parts = append(parts, `"`+k+`":`+v)
				}
			}
			body := `{"plan":"custom","entitlements":{` + strings.Join(parts, ",") + `}}`
			a.wantError(a.do("dev-admin", "PATCH", "/api/admin/tenants/t-dev-client/entitlements", body), 400, "invalid_request")
			me := a.mustStatus(a.do(client, "GET", "/api/me", ""), 200).json(t)
			if me["tenant"].(map[string]any)["plan"] != "free" || me["entitlements"].(map[string]any)["maxEvents"] != float64(2) {
				t.Fatalf("tenant changed: %v", me)
			}
		})
	}
}

func TestAdminPatchPresetPlanWithValuesIsInvalidRequest(t *testing.T) {
	a := newAPI(t)
	a.mustStatus(a.do(client, "GET", "/api/me", ""), 200)
	body := `{"plan":"pro","entitlements":{"maxEvents":7,"photosPerGuest":33,"videosPerGuest":4,"photoMaxMb":40,"videoMaxMb":500,"eventCapGb":12,"retentionDays":200,"windowDays":45,"liveWallMax":99}}`
	a.wantError(a.do("dev-admin", "PATCH", "/api/admin/tenants/t-dev-client/entitlements", body), 400, "invalid_request")
	me := a.mustStatus(a.do(client, "GET", "/api/me", ""), 200).json(t)
	if me["tenant"].(map[string]any)["plan"] != "free" {
		t.Fatalf("tenant changed: %v", me)
	}
}
