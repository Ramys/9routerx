### Fixed

- CLI token generation no longer returns a secret that failed to persist, so a failed write cannot hand out a token that will not match on the next call or restart.
- `ValidCLIToken` now fails closed when deriving the token fails.

### Verification

- `gofmt -l internal/auth`
- `go vet ./internal/auth ./internal/middleware ./internal/daemon ./internal/handlers/dashboard`
- `go test ./internal/auth -count=1`
