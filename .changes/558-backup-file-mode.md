### Fixed
- Restrict backup artifacts to owner-only permissions: the SQLite snapshot is staged, set to `0600`, then published, matching the JSON export. An existing destination directory is never chmodded, a failed attempt keeps the last successful backup metadata while recording the error, and any partial or unsecurable snapshot is removed under a non-listed name.

### Verification
- `gofmt -l internal/backup`, `go vet ./internal/backup`, `go test ./internal/backup -count=1`, including `TestCreateBackupRestrictsPermissions` (skipped on Windows).
