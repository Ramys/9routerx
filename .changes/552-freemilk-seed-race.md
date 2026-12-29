### Fixed

- The FreeMilk env seed now checks and writes `freemilkEnabled` inside the locked settings transaction, so a concurrent dashboard toggle or restored backup is no longer overwritten from a stale read.

### Verification

- `gofmt -l internal/app`
- `go vet ./internal/app`
- `go test ./internal/app -count=1`
