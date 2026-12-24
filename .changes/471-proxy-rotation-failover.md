## Fixed

- Provider-level pool round-robin now takes precedence over per-connection proxy bindings: with round-robin/random selected for a NoAuth provider every attempt rotates across the active pools, and a leftover per-connection `proxyPoolId` or `proxyPoolIds` list no longer locks the provider to one proxy.
- Dead proxies are replaced automatically in every mode: a pinned pool (or a rotation turn that lands on a dead pool) fails over to other active healthy pools within the same request, records the failed URL in the runtime blacklist, and keeps strict pools on the proxy path; a healthy pinned pool still serves its own members.
- A pool auto-deactivated by a failed probe is re-activated by a later passing probe (manual disables are never re-enabled by a probe).

## Verification

- `go test -count=1 ./internal/handlers/chat/ ./internal/handlers/dashboard/ ./internal/db/` — ok
- `golangci-lint run --new-from-rev origin/main ./internal/handlers/chat/... ./internal/handlers/dashboard/... ./internal/db/...` — 0 issues
- New tests: `TestProviderRotationOverridesConnectionPoolPin`, `TestProviderRotationOverridesConnectionMultiPoolList`, `TestPinnedPoolClientFallsBackToAnotherActivePoolWhenDead`, `TestPinnedHealthyPoolStaysOnItsOwnPool`, `TestProviderRotationDeadTurnFailsOverToHealthyPool`, `TestProbeRecoveryReactivatesAutoDeactivatedPool`
