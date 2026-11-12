# Go API

You are working in `services/api` (`[api]` tasks). What this project owns is in the Projects table in the root `CLAUDE.md`; why it is shaped this way is in ADR 0002 and ADR 0009.

- **Contract first:** a new or changed endpoint starts in `openapi.yaml` (T-010 creates it). Code follows the spec; the apps reach the API only through `@eventsnap/api-client`.
- **Deep modules:** each domain area is one package in `internal/` with a small interface (e.g. `uploads.Service`: `Begin` / `Complete` / `Ping`). Rules, storage keys, limits and error kinds live inside the module; callers see only its interface and `apperr` codes. Each module owns a repository port with memory and MongoDB adapters (ADR 0013).
- **Adapters:** `internal/httpapi` decodes requests and maps module errors to status codes. `internal/app` is the composition root (`app.Build`), called by `cmd/server` and `cmd/lambda`, which only load config and serve.
- **Config:** read the environment in `internal/config`, nowhere else.
- **Tests:** go through the module's interface. Storage tests run when `UPLOADS_TEST_S3_ENDPOINT` is set.
- **Before finishing:** `go vet ./... && go test ./...`, and `make smoke` when the upload flow changed.
