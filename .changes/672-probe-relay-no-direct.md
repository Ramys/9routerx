### Fixed
- Dashboard connection probes bound to an edge relay no longer fall back to the host IP with the stored provider credential when the relay client cannot be built. An unusable relay or upstream now yields a failing, no-direct-replay client, and an empty upstream relays the probe request URL. A malformed non-relay proxy URL is also refused.
- A relay secret is refused over a non-https relay, matching the production relay transport, and the probe keeps the relay's own Path/RawPath/RawQuery (Netlify's `/.netlify/functions/relay`) instead of rewriting the dial URL to `/`.
- The Nous model catalogue aborts with 502 when the bound proxy pool has no usable URL, before refreshing the stored token through a default-transport client from the host's own egress.

### Verification
- `go test ./internal/handlers/dashboard/ -run 'TestProbeRelayClient|TestNewProbeRelayClient|TestSplitRelayTarget|TestNousModelsRefusesUnusablePoolBeforeRefresh|TestNousCatalog|TestTestConnectionRelayProbe' -count=1`
- `go test ./internal/handlers/dashboard/ -count=1`
- `go vet ./internal/handlers/dashboard/`
- New regressions: `TestTestConnectionRelayProbeWithoutBaseURLStaysOnRelay` asserts the relay is reached and neither `defaultProbeClient` nor `directProbeClient` is called for an edge-relay pool with an empty base URL; `TestProbeRelayClient_RefusesSecretOverPlainHTTP` asserts the relay is never dialed with a secret over plaintext; `TestProbeRelayClient_KeepsRelayPathWhenUpstreamUnknown` asserts a non-root relay path and query survive with an empty upstream; `TestNousModelsRefusesUnusablePoolBeforeRefresh` asserts 502 with no token refresh for an unusable bound pool.
