## Fixed

- Bump the web dev dependency `vite` from 8.3.5 to 8.3.7, clearing
  GHSA-p4f5-76q4-ffq7 (remote code execution when the Vite dev server is
  exposed to the network).

## Verification

- `bun install --frozen-lockfile`, `bun run build`, `bun test src scripts`,
  `bunx oxlint --deny-warnings`, `bun run ratchet:svelte`
- `go vet ./...` and `go test ./... -count=1`
