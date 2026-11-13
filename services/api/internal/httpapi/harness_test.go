package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/gorillamux"

	"eventsnap/api/internal/accounts"
	"eventsnap/api/internal/auth"
	"eventsnap/api/internal/config"
	"eventsnap/api/internal/events"
	"eventsnap/api/internal/guests"
	"eventsnap/api/internal/httpapi"
	"eventsnap/api/internal/uploads"
	"eventsnap/api/internal/zips"
)

var fixedNow = time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)

const publicURL = "https://app.example.test"

// lateCounter breaks the accounts <-> events construction cycle.
type lateCounter struct{ ev **events.Service }

func (l lateCounter) CountActive(ctx context.Context, tenantID string) (int, error) {
	return (*l.ev).CountActive(ctx, tenantID)
}

type api struct {
	t      *testing.T
	srv    *httptest.Server
	router routers.Router
	store  *uploads.FakeStorage
}

func newAPI(t *testing.T) *api { t.Helper(); return newAPIWith(t, false) }

func newAPIWith(t *testing.T, trustProxy bool) *api {
	t.Helper()
	return newAPIGated(t, trustProxy, nil)
}

// newGatedAPI holds every ZIP build until the returned release func is called
// (it is also called on cleanup, so no build goroutine leaks).
func newGatedAPI(t *testing.T) (*api, func()) {
	t.Helper()
	gate := make(chan struct{})
	var once sync.Once
	release := func() { once.Do(func() { close(gate) }) }
	t.Cleanup(release)
	return newAPIGated(t, false, gate), release
}

func newAPIGated(t *testing.T, trustProxy bool, gate <-chan struct{}) *api {
	t.Helper()
	return newAPIRepo(t, trustProxy, gate, nil)
}

// newAPIRepo is newAPIGated with the events repo optionally wrapped (wrap may be nil).
func newAPIRepo(t *testing.T, trustProxy bool, gate <-chan struct{}, wrap func(events.Repo) events.Repo) *api {
	t.Helper()
	doc, err := openapi3.NewLoader().LoadFromFile(filepath.Join("..", "..", "openapi.yaml"))
	if err != nil {
		t.Fatalf("load spec: %v", err)
	}
	router, err := gorillamux.NewRouter(doc)
	if err != nil {
		t.Fatalf("spec router: %v", err)
	}
	now := func() time.Time { return fixedNow }

	var evs *events.Service
	acc := accounts.New(accounts.NewMemoryRepo(), lateCounter{&evs}, now)
	var erepo events.Repo = events.NewMemoryRepo()
	if wrap != nil {
		erepo = wrap(erepo)
	}
	evs = events.New(erepo, acc, now, nil)
	gst := guests.New(guests.NewMemoryRepo(), evs, acc, now)
	n := 0
	store := uploads.NewFakeStorage()
	upl := uploads.New(store, uploads.NewMemoryRepo(), evs, gst, acc,
		uploads.GuestCounter{Guests: gst}, evs, now,
		func() string { n++; return "up" + string(rune('a'+n)) })

	zn := 0
	var zp *zips.Service
	zp = zips.New(store, zips.NewMemoryRepo(), evs, upl,
		zips.NewInProcessRunner(func(ctx context.Context, id string) error {
			if gate != nil {
				<-gate
			}
			return zp.Build(ctx, id)
		}),
		now, func() string { zn++; return "zip" + string(rune('a'+zn)) })

	h := httpapi.New(httpapi.Deps{
		Config:   config.Config{AppEnv: "local", PublicURL: publicURL, TrustProxy: trustProxy},
		Auth:     auth.NewDev([]string{"admin@eventsnap.local"}),
		Accounts: acc,
		Events:   evs,
		Guests:   gst,
		Uploads:  upl,
		Zips:     zp,
	})
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return &api{t: t, srv: srv, router: router, store: store}
}

type resp struct {
	status int
	body   []byte
}

func (r resp) json(t *testing.T) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(r.body, &m); err != nil {
		t.Fatalf("body is not a JSON object: %v\n%s", err, r.body)
	}
	return m
}

// do sends the request and validates the response against openapi.yaml.
// token "" sends no Authorization header.
func (a *api) do(token, method, path, rawBody string) resp {
	a.t.Helper()
	h := map[string]string{}
	if token != "" {
		h["Authorization"] = "Bearer " + token
	}
	return a.doHeaders(h, method, path, rawBody)
}

// doHeaders is do with arbitrary request headers.
func (a *api) doHeaders(headers map[string]string, method, path, rawBody string) resp {
	a.t.Helper()
	var body io.Reader
	if rawBody != "" {
		body = bytes.NewBufferString(rawBody)
	}
	req, err := http.NewRequest(method, a.srv.URL+path, body)
	if err != nil {
		a.t.Fatal(err)
	}
	if rawBody != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		a.t.Fatal(err)
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(res.Body)

	route, pathParams, err := a.router.FindRoute(req)
	if err != nil {
		a.t.Fatalf("%s %s is not in the spec: %v", method, path, err)
	}
	in := &openapi3filter.ResponseValidationInput{
		RequestValidationInput: &openapi3filter.RequestValidationInput{
			Request: req, PathParams: pathParams, Route: route,
			Options: &openapi3filter.Options{AuthenticationFunc: openapi3filter.NoopAuthenticationFunc},
		},
		Status:  res.StatusCode,
		Header:  res.Header,
		Options: &openapi3filter.Options{IncludeResponseStatus: true},
	}
	in.SetBodyBytes(data)
	if err := openapi3filter.ValidateResponse(context.Background(), in); err != nil {
		a.t.Errorf("%s %s -> %d does not match the spec: %v\n%s", method, path, res.StatusCode, err, data)
	}
	return resp{status: res.StatusCode, body: data}
}

func (a *api) mustStatus(r resp, want int) resp {
	a.t.Helper()
	if r.status != want {
		a.t.Fatalf("status = %d, want %d\n%s", r.status, want, r.body)
	}
	return r
}

func (a *api) wantError(r resp, status int, code string) {
	a.t.Helper()
	a.mustStatus(r, status)
	if got := r.json(a.t)["code"]; got != code {
		a.t.Fatalf("error code = %v, want %s\n%s", got, code, r.body)
	}
}

const validEvent = `{"name":"Asha & Ram","type":"wedding","eventDate":"2026-07-15"}`

func (a *api) createEvent(token, body string) map[string]any {
	a.t.Helper()
	return a.mustStatus(a.do(token, "POST", "/api/events", body), 201).json(a.t)
}
