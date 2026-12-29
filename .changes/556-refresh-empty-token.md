# Reject refresh responses without an access token

## Fixed

- `RefreshToken` now returns `refresh returned no access_token` when a 200 response omits `access_token` (or leaves it empty), instead of returning an unusable empty bearer token with no error.

## Verification

- `gofmt -l internal/auth`
- `go vet ./internal/auth`
- `go test ./internal/auth -count=1`
