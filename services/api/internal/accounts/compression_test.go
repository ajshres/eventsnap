package accounts_test

import (
	"context"
	"testing"

	"eventsnap/api/internal/accounts"
	"eventsnap/api/internal/apperr"
)

// TR-16: clients compress unless flagged; the platform tenant always bypasses,
// computed in code and never stored.
func TestCompressionByTenant(t *testing.T) {
	ctx := context.Background()
	svc, repo := newSvc(t)

	if _, err := svc.Ensure(ctx, client); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Ensure(ctx, admin); err != nil {
		t.Fatal(err)
	}

	if got, err := svc.Compression(ctx, "t-dev-client"); err != nil || got != "standard" {
		t.Errorf("client = %q, %v; want standard", got, err)
	}

	flagged, err := repo.GetTenant(ctx, "t-dev-client")
	if err != nil {
		t.Fatal(err)
	}
	flagged.Flags = accounts.Flags{BypassCompression: true}
	if err := repo.PutTenant(ctx, flagged); err != nil {
		t.Fatal(err)
	}
	if got, err := svc.Compression(ctx, "t-dev-client"); err != nil || got != "bypass" {
		t.Errorf("flagged client = %q, %v; want bypass", got, err)
	}

	plat, err := repo.GetTenant(ctx, "t-dev-admin")
	if err != nil {
		t.Fatal(err)
	}
	if plat.Flags.BypassCompression {
		t.Fatal("precondition: platform tenant must have no stored bypass flag")
	}
	if got, err := svc.Compression(ctx, "t-dev-admin"); err != nil || got != "bypass" {
		t.Errorf("platform = %q, %v; want bypass", got, err)
	}

	if _, err := svc.Compression(ctx, "t-nobody"); apperr.CodeOf(err) != apperr.NotFound {
		t.Errorf("unknown tenant code = %q, want not_found", apperr.CodeOf(err))
	}
}
