package accounts_test

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"eventsnap/api/internal/accounts"
	"eventsnap/api/internal/apperr"
	"eventsnap/api/internal/auth"
)

// Seam: (*Service).ResolveIdentity(ctx, accounts.Identity) (auth.Principal, error), built with
// accounts.New(repo, counter, now, accounts.WithAdmins(emails), accounts.WithIDs(gen)).
// Provider names are Cognito's: "Google", "Facebook", "Outlook" (ADR 0019).
// An unknown provider is apperr.Unauthenticated; an untrusted or missing email is apperr.EmailRequired.

func newResolver(t *testing.T, admins ...string) (*accounts.Service, accounts.Repo) {
	t.Helper()
	repo := accounts.NewMemoryRepo()
	var n atomic.Int64
	gen := func() string { return fmt.Sprintf("id-%d", n.Add(1)) }
	svc := accounts.New(repo, fakeCounter{}, func() time.Time { return t0 }, accounts.WithAdmins(admins), accounts.WithIDs(gen))
	return svc, repo
}

func google(sub, email string, verified bool) accounts.Identity {
	return accounts.Identity{Issuer: "https://cognito.test/pool", Subject: sub, Provider: "Google", Email: email, EmailVerified: verified}
}

func outlook(sub, email string) accounts.Identity {
	return accounts.Identity{Issuer: "https://cognito.test/pool", Subject: sub, Provider: "Outlook", Email: email}
}

func TestResolveIdentityFirstGoogleSignInCreatesUserAndFreeTenant(t *testing.T) {
	ctx := context.Background()
	svc, repo := newResolver(t)

	p, err := svc.ResolveIdentity(ctx, google("g-1", "  Ann@Example.COM ", true))
	if err != nil {
		t.Fatal(err)
	}
	if p.UserID == "" || p.TenantID == "" || p.Email != "ann@example.com" || p.Role != auth.RoleClient {
		t.Fatalf("principal = %+v", p)
	}
	u, err := repo.GetUser(ctx, p.UserID)
	if err != nil || u.TenantID != p.TenantID || u.Email != "ann@example.com" {
		t.Fatalf("user = %+v, err %v", u, err)
	}
	tn, err := repo.GetTenant(ctx, p.TenantID)
	if err != nil || tn.Type != "personal" || tn.Plan != "free" || tn.OwnerUserID != p.UserID || tn.Entitlements != freeSeed {
		t.Fatalf("tenant = %+v, err %v", tn, err)
	}
}

func TestResolveIdentityKnownIdentityReturnsSameUserWithoutNewTenant(t *testing.T) {
	ctx := context.Background()
	svc, repo := newResolver(t)
	first, err := svc.ResolveIdentity(ctx, google("g-1", "ann@example.com", true))
	if err != nil {
		t.Fatal(err)
	}
	// Even if the provider later sends no verified email, a known identity still resolves.
	again, err := svc.ResolveIdentity(ctx, google("g-1", "ann@example.com", false))
	if err != nil {
		t.Fatal(err)
	}
	if again != first {
		t.Fatalf("second = %+v, want %+v", again, first)
	}
	tenants, _ := repo.ListTenants(ctx)
	if len(tenants) != 1 {
		t.Fatalf("tenants = %d, want 1", len(tenants))
	}
}

func TestResolveIdentityLinksTrustedEmailToExistingUser(t *testing.T) {
	ctx := context.Background()
	svc, repo := newResolver(t)
	first, err := svc.ResolveIdentity(ctx, google("g-1", "ann@example.com", true))
	if err != nil {
		t.Fatal(err)
	}
	// Outlook is trusted regardless of the flag; email case differs.
	linked, err := svc.ResolveIdentity(ctx, outlook("o-1", "ANN@example.com"))
	if err != nil {
		t.Fatal(err)
	}
	if linked != first {
		t.Fatalf("linked = %+v, want %+v", linked, first)
	}
	// The Outlook identity now resolves on its own, without an email.
	alone, err := svc.ResolveIdentity(ctx, outlook("o-1", ""))
	if err != nil || alone != first {
		t.Fatalf("alone = %+v, err %v, want %+v", alone, err, first)
	}
	tenants, _ := repo.ListTenants(ctx)
	if len(tenants) != 1 {
		t.Fatalf("tenants = %d, want 1", len(tenants))
	}
}

func TestResolveIdentityRejectsUntrustedSignIns(t *testing.T) {
	cases := []struct {
		name string
		id   accounts.Identity
		want apperr.Code
	}{
		{"google unverified", google("g-1", "ann@example.com", false), apperr.EmailRequired},
		{"google no email", google("g-1", "", true), apperr.EmailRequired},
		{"facebook without email", accounts.Identity{Issuer: "i", Subject: "f-1", Provider: "Facebook"}, apperr.EmailRequired},
		{"unknown provider", accounts.Identity{Issuer: "i", Subject: "s-1", Provider: "SAML", Email: "ann@example.com", EmailVerified: true}, apperr.Unauthenticated},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			svc, repo := newResolver(t)
			_, err := svc.ResolveIdentity(context.Background(), c.id)
			if apperr.CodeOf(err) != c.want {
				t.Fatalf("err = %v, want %s", err, c.want)
			}
			if tenants, _ := repo.ListTenants(context.Background()); len(tenants) != 0 {
				t.Fatalf("created %d tenants on a rejected sign-in", len(tenants))
			}
		})
	}
}

func TestResolveIdentityFacebookEmailIsTrusted(t *testing.T) {
	svc, _ := newResolver(t)
	p, err := svc.ResolveIdentity(context.Background(), accounts.Identity{Issuer: "i", Subject: "f-1", Provider: "Facebook", Email: "Bo@Example.com"})
	if err != nil || p.Email != "bo@example.com" || p.Role != auth.RoleClient {
		t.Fatalf("principal = %+v, err %v", p, err)
	}
}

func TestResolveIdentityUnverifiedEmailNeverLinksToExistingUser(t *testing.T) {
	ctx := context.Background()
	svc, repo := newResolver(t)
	victim, err := svc.ResolveIdentity(ctx, google("g-1", "ann@example.com", true))
	if err != nil {
		t.Fatal(err)
	}
	before, _ := repo.GetUser(ctx, victim.UserID)

	_, err = svc.ResolveIdentity(ctx, google("g-evil", "ann@example.com", false))
	if apperr.CodeOf(err) != apperr.EmailRequired {
		t.Fatalf("err = %v, want email_required", err)
	}
	after, _ := repo.GetUser(ctx, victim.UserID)
	if after != before {
		t.Fatalf("existing user changed: %+v -> %+v", before, after)
	}
	// The attacker identity was not linked: it still cannot sign in.
	if _, err := svc.ResolveIdentity(ctx, google("g-evil", "", false)); err == nil {
		t.Fatal("attacker identity resolved after a rejected sign-in")
	}
}

func TestResolveIdentityAdminOnlyFromAllowlist(t *testing.T) {
	ctx := context.Background()
	svc, repo := newResolver(t, "Boss@Example.com")

	p, err := svc.ResolveIdentity(ctx, google("g-admin", "boss@example.COM", true))
	if err != nil {
		t.Fatal(err)
	}
	if p.Role != auth.RoleAdmin || p.TenantID != "t-platform" || p.Email != "boss@example.com" {
		t.Fatalf("admin principal = %+v", p)
	}
	tn, err := repo.GetTenant(ctx, "t-platform")
	if err != nil || tn.Type != "platform" || tn.Plan != "platform" || tn.Entitlements != platformSeed {
		t.Fatalf("platform tenant = %+v, err %v", tn, err)
	}

	other, err := svc.ResolveIdentity(ctx, google("g-2", "ann@example.com", true))
	if err != nil || other.Role != auth.RoleClient || other.TenantID == "t-platform" {
		t.Fatalf("non-admin principal = %+v, err %v", other, err)
	}
}

func TestResolveIdentityConcurrentFirstSignInsWithOneEmailCreateOneUser(t *testing.T) {
	ctx := context.Background()
	svc, repo := newResolver(t)
	const n = 8
	var wg sync.WaitGroup
	got := make([]auth.Principal, n)
	errs := make([]error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got[i], errs[i] = svc.ResolveIdentity(ctx, accounts.Identity{
				Issuer: "https://cognito.test/pool", Subject: fmt.Sprintf("s-%d", i), Provider: "Outlook", Email: "Race@Example.com",
			})
		}()
	}
	wg.Wait()
	for i := 0; i < n; i++ {
		if errs[i] != nil {
			t.Fatalf("sign-in %d: %v", i, errs[i])
		}
		if got[i] != got[0] {
			t.Fatalf("sign-in %d = %+v, want %+v", i, got[i], got[0])
		}
	}
	if tenants, _ := repo.ListTenants(ctx); len(tenants) != 1 {
		t.Fatalf("tenants = %d, want 1", len(tenants))
	}
}
