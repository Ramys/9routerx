## Changed

- Hardened mobile self-update: resume downloads with HTTP Range, bound attempts by idle and total timeouts, retry only transient failures, and require a verified SHA256 before install. Digest selection now handles per-platform `sha256s` with a flat/default fallback.
- Backup and restore are now vault-safe: exports carry the three sealed credential column pairs verbatim and re-seal legacy plaintext slots when a vault is active; restore re-seals inside the same transaction and keeps credentials it cannot decrypt, reporting them instead of deleting them.
- Web: one dismissible notice after a restore that left credentials sealed with another machine key or stored as plaintext, with Indonesian and Chinese copy.

## Verification

- `go build ./...`
- `go test ./internal/updater ./internal/db ./internal/handlers/dashboard`
- `go test ./...`
- `go test -race ./internal/db/` and `go test -race ./internal/handlers/dashboard/` (Zig CC wrapper on Windows)
- `bun test src scripts` (1017 pass), `bunx oxlint --deny-warnings`, `bun run ratchet:svelte`
