package app_test

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"eventsnap/api/internal/app"
	"eventsnap/api/internal/config"
	"eventsnap/api/internal/mongostore/mongostoretest"
)

func TestBuildLocalConfigBuildsTheHandler(t *testing.T) {
	t.Setenv("APP_ENV", "local")
	t.Setenv("MONGO_URI", "")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.MongoURI != "" {
		t.Fatalf("MongoURI = %q, want empty (memory)", cfg.MongoURI)
	}
	h, err := app.Build(cfg)
	if err != nil || h == nil {
		t.Fatalf("Build = %v, %v", h, err)
	}
}

func do(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer dev-client")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestBuildWithMongoURIPersistsEvents(t *testing.T) {
	uri := mongostoretest.URI()
	if uri == "" {
		t.Skip("MONGO_TEST_URI not set")
	}
	// A unique database so reruns and other packages do not collide.
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	dbURI := strings.Replace(uri, "/?", "/es_app_"+hex.EncodeToString(b)+"?", 1)
	if dbURI == uri {
		dbURI = strings.TrimRight(uri, "/") + "/es_app_" + hex.EncodeToString(b)
	}

	t.Setenv("APP_ENV", "local")
	t.Setenv("MONGO_URI", dbURI)
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.MongoURI != dbURI {
		t.Fatalf("MongoURI = %q, want %q", cfg.MongoURI, dbURI)
	}
	first, err := app.Build(cfg)
	if err != nil {
		t.Fatalf("Build with Mongo: %v", err)
	}
	rec := do(first, "POST", "/api/events",
		`{"name":"Asha & Ram","type":"wedding","eventDate":"2027-07-15","pin":"4821"}`)
	if rec.Code != 201 {
		t.Fatalf("create event = %d: %s", rec.Code, rec.Body)
	}

	second, err := app.Build(cfg)
	if err != nil {
		t.Fatalf("second Build: %v", err)
	}
	list := do(second, "GET", "/api/events", "")
	var got []struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(list.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode list: %v: %s", err, list.Body)
	}
	if list.Code != 200 || len(got) != 1 || got[0].Name != "Asha & Ram" {
		t.Fatalf("second handler list = %d: %s (event not persisted in Mongo)", list.Code, list.Body)
	}
}
