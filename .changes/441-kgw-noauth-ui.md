## Fixed

- `kilo-gateway` now carries the `NoAuth` registry flag, so the dashboard renders it as a keyless provider card with the proxy-pool selector (the opencode experience) instead of a Free Tier card with an API-key field; the runtime `KnownProviders` flags stay `AuthOptional` + `NoAuth: false`, so a user-supplied key is still sent for the paid tiers.

## Verification

- `go test ./internal/providers/ -run TestKiloGateway -count=1` (`TestKiloGatewayAuthOptional`, `TestKiloGatewayFreeCatalogSnapshot`)
