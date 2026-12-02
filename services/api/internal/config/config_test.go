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
			t.Setenv("MONGO_URI", "mongodb://x/y")
			t.Setenv("OIDC_ISSUER", "https://issuer.example")
			t.Setenv("OIDC_CLIENT_ID", "client-1")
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
	t.Setenv("MONGO_URI", "mongodb://x/y")
	t.Setenv("OIDC_ISSUER", "https://issuer.example")
	t.Setenv("OIDC_CLIENT_ID", "client-1")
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

func TestLoadMongoURI(t *testing.T) {
	for _, env := range []string{"dev", "prod"} {
		t.Run(env+" without MONGO_URI is an error naming it", func(t *testing.T) {
			t.Setenv("APP_ENV", env)
			t.Setenv("MONGO_URI", "")
			t.Setenv("OIDC_ISSUER", "https://issuer.example")
			t.Setenv("OIDC_CLIENT_ID", "client-1")
			_, err := config.Load()
			if err == nil || !strings.Contains(err.Error(), "MONGO_URI") {
				t.Fatalf("err = %v, want an error naming MONGO_URI", err)
			}
		})
	}

	t.Run("local without MONGO_URI means memory", func(t *testing.T) {
		t.Setenv("APP_ENV", "local")
		t.Setenv("MONGO_URI", "")
		cfg, err := config.Load()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cfg.MongoURI != "" {
			t.Errorf("MongoURI = %q, want empty", cfg.MongoURI)
		}
	})

	for _, env := range []string{"local", "dev", "prod"} {
		t.Run(env+" keeps a set MONGO_URI", func(t *testing.T) {
			t.Setenv("APP_ENV", env)
			t.Setenv("MONGO_URI", "mongodb://db.example:27017/x")
			t.Setenv("OIDC_ISSUER", "https://issuer.example")
			t.Setenv("OIDC_CLIENT_ID", "client-1")
			cfg, err := config.Load()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if cfg.MongoURI != "mongodb://db.example:27017/x" {
				t.Errorf("MongoURI = %q", cfg.MongoURI)
			}
		})
	}
}

func TestLoadSMTP(t *testing.T) {
	t.Run("local defaults point at mailpit", func(t *testing.T) {
		t.Setenv("APP_ENV", "local")
		for _, k := range []string{"SMTP_HOST", "SMTP_PORT", "SMTP_USER", "SMTP_PASSWORD", "SMTP_FROM"} {
			t.Setenv(k, "")
		}
		cfg, err := config.Load()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cfg.SMTPHost != "mailpit" {
			t.Errorf("SMTPHost = %q, want mailpit", cfg.SMTPHost)
		}
		if cfg.SMTPPort != 1025 {
			t.Errorf("SMTPPort = %d, want 1025", cfg.SMTPPort)
		}
		if cfg.SMTPFrom != "EventSnap <no-reply@eventsnap.local>" {
			t.Errorf("SMTPFrom = %q", cfg.SMTPFrom)
		}
		if cfg.SMTPUser != "" || cfg.SMTPPassword != "" {
			t.Errorf("user/password = %q/%q, want empty", cfg.SMTPUser, cfg.SMTPPassword)
		}
	})

	t.Run("reads every SMTP variable", func(t *testing.T) {
		t.Setenv("APP_ENV", "prod")
		t.Setenv("MONGO_URI", "mongodb://x/y")
		t.Setenv("OIDC_ISSUER", "https://issuer.example")
		t.Setenv("OIDC_CLIENT_ID", "client-1")
		t.Setenv("SMTP_HOST", "smtp.gmail.com")
		t.Setenv("SMTP_PORT", "587")
		t.Setenv("SMTP_USER", "me@gmail.com")
		t.Setenv("SMTP_PASSWORD", "app-pass")
		t.Setenv("SMTP_FROM", "EventSnap <me@gmail.com>")
		cfg, err := config.Load()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cfg.SMTPHost != "smtp.gmail.com" || cfg.SMTPPort != 587 ||
			cfg.SMTPUser != "me@gmail.com" || cfg.SMTPPassword != "app-pass" ||
			cfg.SMTPFrom != "EventSnap <me@gmail.com>" {
			t.Errorf("got %q %d %q %q %q", cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser, cfg.SMTPPassword, cfg.SMTPFrom)
		}
	})
}

func TestLoadSMTPPortMustBeANumber(t *testing.T) {
	t.Setenv("APP_ENV", "local")
	t.Setenv("SMTP_PORT", "abc")
	_, err := config.Load()
	if err == nil || !strings.Contains(err.Error(), "SMTP_PORT") {
		t.Fatalf("err = %v, want an error naming SMTP_PORT", err)
	}
}

func TestLoadClientURL(t *testing.T) {
	t.Setenv("APP_ENV", "local")
	cases := map[string]struct{ set, want string }{
		"default":        {"", "http://localhost:5173"},
		"trailing slash": {"https://app.eventsnap.test/", "https://app.eventsnap.test"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			t.Setenv("CLIENT_URL", c.set)
			cfg, err := config.Load()
			if err != nil {
				t.Fatal(err)
			}
			if cfg.ClientURL != c.want {
				t.Fatalf("ClientURL = %q, want %q", cfg.ClientURL, c.want)
			}
		})
	}
}
