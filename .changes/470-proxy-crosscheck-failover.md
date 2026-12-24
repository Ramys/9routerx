## Fixed

- A single-URL proxy pool binding now records transport failures in the runtime blacklist (the old per-URL client never did), so provider pool rotation skips a dead egress on the next request instead of waiting for the health sweep; the pool client also resolves its proxy URL like an `*http.Transport` (`Proxy()`).
- Pools typed `socks5`/`https` no longer fall back to the plain client (direct egress) — every non-relay pool-backed binding uses the SSRF-guarded proxy transport.
- Provider pool rotation prefers pools with no recently failed member using an in-memory check instead of a `GetProxyPool` query per candidate per request.
- The dashboard NoAuth proxy card and the provider detail Apply-Proxy list count only active pools whose last probe did not fail.

## Verification

- `go test -count=1 ./internal/handlers/chat/ ./internal/handlers/dashboard/ ./internal/db/`
- `golangci-lint run --new-from-rev origin/main ./internal/handlers/chat/...` — 0 issues
- `bun run check:svelte` 0 errors, `bunx oxlint --deny-warnings` 0, `bun run build` ok, `bun test src scripts` 1023 pass
