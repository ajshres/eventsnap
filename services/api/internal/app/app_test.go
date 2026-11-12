package app_test

import (
	"testing"

	"eventsnap/api/internal/app"
	"eventsnap/api/internal/config"
)

func TestBuildLocalConfigBuildsTheHandler(t *testing.T) {
	t.Setenv("APP_ENV", "local")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	h, err := app.Build(cfg)
	if err != nil || h == nil {
		t.Fatalf("Build = %v, %v", h, err)
	}
}
