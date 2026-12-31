### Fixed
- Usage-retention `before` cutoffs now round the day window up instead of down, so pruning can no longer delete ledger rows between the requested instant and `now - days*24h` (a date-only cutoff lost most of a day).

### Verification
- `go test ./internal/handlers/dashboard -count=1`
- `go vet ./internal/handlers/dashboard/`
- `golangci-lint run --new-from-rev origin/main ./internal/handlers/dashboard/...`
