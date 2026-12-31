### Fixed
- Dashboard connection probes bound to an edge relay no longer fall back to the host IP with the stored provider credential when the relay client cannot be built. An unusable relay or upstream now yields a failing, no-direct-replay client, and an empty upstream relays the probe request URL. A malformed non-relay proxy URL is also refused.

### Verification
- `go test ./internal/handlers/dashboard/ -run 'TestNewProbeRelayClient|TestProbeRelayClient|TestTestConnectionRelayProbe|TestProbeHTTPClientRefusesBoundPool' -count=1`
- `go test ./internal/handlers/dashboard/ -count=1`
- `go vet ./internal/handlers/dashboard/`
- New regression: `TestTestConnectionRelayProbeWithoutBaseURLStaysOnRelay` asserts the relay is reached and neither `defaultProbeClient` nor `directProbeClient` is called for an edge-relay pool with an empty base URL.
