package config_test

import (
	"os"
	"strings"
	"testing"

	"eventsnap/api/internal/config"
)

func TestLoadAppEnv(t *testing.T) {
	t.Run("unset is an error", func(t *testing.T) {
		t.Setenv("APP_ENV", "")
		os.Unsetenv("APP_ENV")
		if _, err := config.Load(); err == nil {
			t.Fatal("expected error when APP_ENV is unset")
		}
	})

	t.Run("empty is an error", func(t *testing.T) {
		t.Setenv("APP_ENV", "")
		if _, err := config.Load(); err == nil {
			t.Fatal("expected error when APP_ENV is empty")
		}
	})

	t.Run("production names the allowed values", func(t *testing.T) {
		t.Setenv("APP_ENV", "production")
		_, err := config.Load()
		if err == nil {
			t.Fatal("expected error for APP_ENV=production")
		}
		for _, want := range []string{"local", "dev", "prod"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("error %q does not name %q", err, want)
			}
		}
	})

	for _, env := range []string{"local", "dev", "prod"} {
		t.Run(env+" succeeds", func(t *testing.T) {
			t.Setenv("APP_ENV", env)
			cfg, err := config.Load()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if cfg.AppEnv != env {
				t.Errorf("AppEnv = %q, want %q", cfg.AppEnv, env)
			}
		})
	}
}

func TestLoadProdHasNoDevAdminDefault(t *testing.T) {
	t.Setenv("APP_ENV", "prod")
	t.Setenv("ADMIN_EMAILS", "")
	os.Unsetenv("ADMIN_EMAILS")
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cfg.AdminEmails) != 0 {
		t.Errorf("AdminEmails = %v, want empty", cfg.AdminEmails)
	}
}
