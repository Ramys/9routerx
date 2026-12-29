### Fixed
- `secret-tool lookup` output is trimmed before use as the Linux keyring cookie password, matching the macOS keychain path.

### Verification
- `gofmt`, `GOOS=linux go vet ./internal/browsercookies`, `GOOS=linux go test -c ./internal/browsercookies`; the new `TestSecretToolLookupTrimsTrailingNewline` runs on Linux in CI.
