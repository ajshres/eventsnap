// Package config reads every setting from the environment.
package config

import (
	"os"
	"strconv"

	"eventsnap/api/internal/uploads"
)

// Config holds every setting read from the environment.
type Config struct {
	AppEnv   string
	MongoURI string
	SMTPAddr string
	Uploads  uploads.Config
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// Load reads the configuration from environment variables.
func Load() Config {
	maxBytes, err := strconv.ParseInt(env("MAX_UPLOAD_BYTES", "15728640"), 10, 64)
	if err != nil {
		maxBytes = 15 * 1024 * 1024
	}
	return Config{
		AppEnv:   env("APP_ENV", "local"),
		MongoURI: env("MONGO_URI", "mongodb://mongo:27017/eventsnap"),
		SMTPAddr: env("SMTP_ADDR", "mailpit:1025"),
		Uploads: uploads.Config{
			Bucket:           env("S3_BUCKET", "eventsnap-media"),
			Region:           env("S3_REGION", "garage"),
			AccessKey:        os.Getenv("S3_ACCESS_KEY"),
			SecretKey:        os.Getenv("S3_SECRET_KEY"),
			InternalEndpoint: env("S3_ENDPOINT_INTERNAL", "http://garage:3900"),
			PublicEndpoint:   env("S3_ENDPOINT_PUBLIC", "http://localhost:3900"),
			MaxBytes:         maxBytes,
		},
	}
}
