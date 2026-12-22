## Changed
- Cleared the production lint debt: `golangci-lint run ./...` reports 0 issues (997 uncapped before) across errorlint, ineffassign, gofmt, unused, rowserrcheck, sqlclosecheck, errcheck, noctx and staticcheck. The three bodyclose false positives on the `bodyCloser` indirection carry a `//nolint:bodyclose` with reason.
- ST1005 lowercase sweep of error strings (two test expectations updated), `internal/proxy/aws` `RefreshLeadMS` renamed `RefreshLead`, and the seven leftover per-package `attribution.go` fragments (unused since the deadcode sweep) removed.

## Verification
- `golangci-lint run ./...` → 0 issues; `golangci-lint run --new-from-rev=origin/main ./...` → 0 issues.
- `go test -count=1 ./...` exit 0; `go vet ./...`, `go vet -tags=integration ./...`, and linux/darwin cross-builds exit 0.
