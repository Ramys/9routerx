## Changed
- Removed unreferenced unexported declarations (helper functions, constants, struct fields) and the imports they kept alive, as flagged by `staticcheck` `U1000`. No behaviour changes.

## Verification
- `go build ./...` and `go vet ./...` are clean; every touched package passes `go test`; a `staticcheck -checks U1000` re-run reports no remaining non-test findings.
