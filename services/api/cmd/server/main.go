// Command server runs the API as a plain HTTP server (local development, tests).
package main

import (
	"log"
	"net/http"
	"time"

	"eventsnap/api/internal/app"
	"eventsnap/api/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	handler, err := app.Build(cfg)
	if err != nil {
		log.Fatal(err)
	}
	port := cfg.Port
	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("api listening on :%s (env=%s)", port, cfg.AppEnv)
	log.Fatal(srv.ListenAndServe())
}
