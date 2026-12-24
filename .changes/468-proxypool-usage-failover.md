## Fixed

- Deleting a proxy pool now names who pins it: the 409 body carries a `usedBy` block (connections with name + provider, provider strategies) and the message says what to unbind, and `GET /api/proxy-pools?includeUsage=true` exposes the same details; the dashboard shows the names instead of a bare count.
- Pool rotation is no longer treated as a pin: a pool that only rotation draws from can be deleted (rotation continues over the remaining pools), so failed pools are no longer blocked with an unexplained "still in use"; the multi-pool `proxyPoolIds` binding is now counted as a pin.
- Rotation skips pools whose last probe failed and member URLs that failed a live request in the last two minutes; pool dispatch and multi-member pool clients fail over to the next member/pool on connection errors (replayable bodies only), and provider rotation prefers pools with a fresh member.

## Verification

- `go test -count=1 ./internal/db/ ./internal/handlers/dashboard/` and the chat pool/failover tests
- `golangci-lint run --new-from-rev origin/main` — 0 issues
- `bun run check:svelte` 0 errors, `bunx oxlint --deny-warnings` 0, `bun run build` ok, `bun test src scripts` 1023 pass
