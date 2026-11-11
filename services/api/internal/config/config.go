// Package config reads every setting from the environment.
package config

import (
	"os"
	"strings"

	"eventsnap/api/internal/uploads"
)

// Config holds every setting read from the environment.
type Config struct {
	AppEnv      string
	MongoURI    string
	SMTPAddr    string
	PublicURL   string
	AdminEmails []string
	Uploads     uploads.Config
	// TrustProxy makes the API use the first X-Forwarded-For hop as the client IP.
	TrustProxy bool
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func publicURL(appEnv string) string {
	fallback := ""
	if appEnv == "local" {
		fallback = "http://localhost:5174"
	}
	return strings.TrimRight(env("PUBLIC_URL", fallback), "/")
}

// adminEmails is the server-side admin allowlist (ADMIN_EMAILS, comma separated).
func adminEmails(appEnv string) []string {
	raw := os.Getenv("ADMIN_EMAILS")
	if raw == "" && appEnv == "local" {
		raw = "admin@eventsnap.local"
	}
	var out []string
	for _, e := range strings.Split(raw, ",") {
		if e = strings.TrimSpace(e); e != "" {
			out = append(out, e)
		}
	}
	return out
}

// Load reads the configuration from environment variables.
func Load() Config {
	appEnv := env("APP_ENV", "local")
	return Config{
		AppEnv:      appEnv,
		MongoURI:    env("MONGO_URI", "mongodb://mongo:27017/eventsnap"),
		SMTPAddr:    env("SMTP_ADDR", "mailpit:1025"),
		PublicURL:   publicURL(appEnv),
		AdminEmails: adminEmails(appEnv),
		TrustProxy:  env("TRUST_PROXY", "false") == "true",
		Uploads: uploads.Config{
			Bucket:           env("S3_BUCKET", "eventsnap-media"),
			Region:           env("S3_REGION", "garage"),
			AccessKey:        os.Getenv("S3_ACCESS_KEY"),
			SecretKey:        os.Getenv("S3_SECRET_KEY"),
			InternalEndpoint: env("S3_ENDPOINT_INTERNAL", "http://garage:3900"),
			PublicEndpoint:   env("S3_ENDPOINT_PUBLIC", "http://localhost:3900"),
		},
	}
}
