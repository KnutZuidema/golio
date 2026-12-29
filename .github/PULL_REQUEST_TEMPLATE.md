## Summary

<!-- Describe what this PR changes and why. Reference the related issue (e.g. Closes #123). -->

## Compatibility

- [ ] Additive / backwards-compatible for `v1.x` (deprecated APIs use `// Deprecated:`)
- [ ] Regional-routed endpoints use `internal.Client.Regional()` or `WithRoute(...)` without mutating shared client state

## Verification

<!-- Paste the relevant output or confirm each check ran locally. -->

- [ ] `go build ./...`
- [ ] `go vet ./...`
- [ ] `go test -race ./...`
- [ ] `golangci-lint run`
- [ ] `gofmt -l .`
- [ ] New/updated endpoint tests use wire JSON and `mock.NewRecordingDoer` to assert request details
