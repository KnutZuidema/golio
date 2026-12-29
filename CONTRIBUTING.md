# Contributing

Thanks for contributing to golio! This repo is passively maintained with a focus on keeping `v1.x` backwards-compatible, reliable, and aligned with Riot's current APIs.

## Prerequisites

- **Go 1.22+** (matches `go.mod` and the CI matrix)
- **golangci-lint v2** (CI pins `v2.5`, built with Go 1.25)

## Local Checks

Run these before opening a PR:

```bash
go build ./...
go vet ./...
go test -race -cover ./...
golangci-lint run
```

To auto-format files, run `golangci-lint fmt`. If your system Go is newer than the Go version used to build `golangci-lint`, pin a matching patch toolchain (e.g., `GOTOOLCHAIN=go1.25.0 golangci-lint run`, matching the Go version from `golangci-lint --version`).

## Backwards Compatibility (`v1.x`)

- Prefer **additive** changes: add new methods, types, or fields rather than changing existing signatures or types.
- Do not remove or break exported symbols in `v1.x`. Mark superseded methods/fields with a `// Deprecated: Use X instead.` doc comment.
- Keep existing compatibility shims (for example, `client.Riot.*` aliases and untyped constants in `datadragon/constants.go`) intact until a `v2` major release.

## Adding Riot API Endpoints

1. **Regional vs. platform routing:** Never mutate the shared `c.Region` on `internal.Client`. For regional-routed endpoints (such as `account-v1`, `match-v5`, or `lor-ranked-v1`), derive a shallow copy via `c.Regional()` or `c.WithRoute(route)`.
2. **Models & constants:** Add endpoint paths to the package's `constants.go` and response structs to `model.go`, matching Riot's JSON wire format.
3. **Tests:** Test real wire JSON payloads and wrap the mock doer with `internal/mock.NewRecordingDoer(...)` to assert the outgoing HTTP method, host, path, query parameters, and `X-Riot-Token` header. Cover both success and error responses (e.g., `api.ErrNotFound`).
4. **Docs & examples:** Include package doc comments on new packages. `go test ./...` compiles `example_test.go` (and runs `TestQuickstart`), so keeping `README.md` and `example_test.go` in sync ensures the quickstart stays verified.
