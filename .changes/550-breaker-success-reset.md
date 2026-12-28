### Fixed

- The provider circuit breaker now resets its failure streak when a request succeeds in `CLOSED` or `DEGRADED`, so a success followed by a failure no longer opens the breaker for every API key on that provider.
- Client cancellations no longer charge the provider breaker as transport failures (status 0), preventing a closed tab from opening the breaker for other accounts.

### Verification

- `gofmt -l internal/resilience internal/handlers/chat`
- `go vet ./internal/resilience ./internal/handlers/chat`
- `go test ./internal/resilience ./internal/handlers/chat -count=1`
