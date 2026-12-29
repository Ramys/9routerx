### Fixed
- Restrict backup artifacts to owner-only permissions: the SQLite snapshot is staged, set to `0600`, then published, matching the JSON export. An existing destination directory is never chmodded, and a snapshot that cannot be secured or published is removed under a non-listed name before the backup fails.

### Verification
- `gofmt -l internal/backup`, `go vet ./internal/backup`, `go test ./internal/backup -count=1`, including `TestCreateBackupRestrictsPermissions` (skipped on Windows).
