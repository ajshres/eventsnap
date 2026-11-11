// Command server runs the API as a plain HTTP server (local development, tests).
package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"eventsnap/api/internal/config"
	"eventsnap/api/internal/httpapi"
	"eventsnap/api/internal/uploads"
)

func main() {
	cfg := config.Load()
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           httpapi.New(cfg, uploads.NewS3Storage(cfg.Uploads)),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("api listening on :%s (env=%s)", port, cfg.AppEnv)
	log.Fatal(srv.ListenAndServe())
}
