### Fixed
- Restrict backup artifacts to owner-only permissions: the SQLite snapshot is staged, set to `0600`, then published, matching the JSON export. A destination directory that is group/world accessible is refused instead of being chmodded, and failed attempts record their status. If the snapshot cannot be secured or published, it is removed and the backup fails.

### Verification
- `gofmt -l internal/backup`, `go vet ./internal/backup`, `go test ./internal/backup -count=1`, including `TestCreateBackupRestrictsPermissions` (skipped on Windows).
