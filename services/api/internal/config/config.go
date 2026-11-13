// Package config reads every setting from the environment.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"eventsnap/api/internal/uploads"
)

// Config holds every setting read from the environment.
type Config struct {
	AppEnv       string
	Port         string
	MongoURI     string
	SMTPHost     string
	SMTPPort     int
	SMTPUser     string
	SMTPPassword string
	SMTPFrom     string
	PublicURL    string
	ClientURL    string // host app base URL, for links in emails
	AdminEmails  []string
	Uploads      uploads.Config
	// TrustProxy makes the API use the last non-empty X-Forwarded-For hop (the one the trusted proxy appends) as the client IP.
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

// Load reads the configuration from environment variables. APP_ENV is
// required and must be local, dev or prod.
func Load() (Config, error) {
	appEnv := os.Getenv("APP_ENV")
	switch appEnv {
	case "local", "dev", "prod":
	default:
		return Config{}, fmt.Errorf("APP_ENV must be one of local, dev, prod (got %q)", appEnv)
	}
	mongoURI := os.Getenv("MONGO_URI")
	if mongoURI == "" && appEnv != "local" {
		return Config{}, fmt.Errorf("MONGO_URI is required for APP_ENV=%s", appEnv)
	}
	smtpPort, err := strconv.Atoi(env("SMTP_PORT", "1025"))
	if err != nil {
		return Config{}, fmt.Errorf("SMTP_PORT must be a number: %w", err)
	}
	return Config{
		AppEnv:       appEnv,
		Port:         env("PORT", "8080"),
		MongoURI:     mongoURI,
		SMTPHost:     env("SMTP_HOST", "mailpit"),
		SMTPPort:     smtpPort,
		SMTPUser:     os.Getenv("SMTP_USER"),
		SMTPPassword: os.Getenv("SMTP_PASSWORD"),
		SMTPFrom:     env("SMTP_FROM", "EventSnap <no-reply@eventsnap.local>"),
		PublicURL:    publicURL(appEnv),
		ClientURL:    strings.TrimRight(env("CLIENT_URL", "http://localhost:5173"), "/"),
		AdminEmails:  adminEmails(appEnv),
		TrustProxy:   env("TRUST_PROXY", "false") == "true",
		Uploads: uploads.Config{
			Bucket:           env("S3_BUCKET", "eventsnap-media"),
			Region:           env("S3_REGION", "garage"),
			AccessKey:        os.Getenv("S3_ACCESS_KEY"),
			SecretKey:        os.Getenv("S3_SECRET_KEY"),
			InternalEndpoint: env("S3_ENDPOINT_INTERNAL", "http://garage:3900"),
			PublicEndpoint:   env("S3_ENDPOINT_PUBLIC", "http://localhost:3900"),
		},
	}, nil
}
