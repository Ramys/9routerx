## Added
- Connections can bind an ordered list of proxy pools (`providerSpecificData.proxyPoolIds`, max 16). Each request rotates to the next usable pool, and each pool keeps rotating across its own URLs, so rotation is hierarchical instead of picking one pool at apply time.
- A gated periodic sweep re-probes the URLs of active proxy pools and drops the ones that keep failing (opt-in, off by default).

## Fixed
- A proxy answering `407 Proxy Authentication Required` is now reported as an explicit proxy error instead of a raw upstream 502, and the request is never replayed direct while a proxy is assigned.
- Proxy URLs are redacted in debug logs (credentials and path removed).

## Verification
- `go test ./internal/handlers/chat/`: multi-pool dispatch, cache separation, pool dropout, hard error when nothing is usable.
- Existing single-pool rotation, active-pool and relay tests stay green without assertion changes.
