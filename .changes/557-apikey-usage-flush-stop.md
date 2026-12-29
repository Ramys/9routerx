## Fixed
- Stop the API key usage flush ticker at the beginning of server shutdown, so it cannot keep flushing after `OnStop` or against a closed database.

## Verification
- `gofmt -l internal/app`, `go vet ./internal/app`, and `go test ./internal/app -count=1`, including `TestStartApiKeyUsageFlushStopsOnStop`.
