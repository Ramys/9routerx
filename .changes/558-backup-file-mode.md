## Fixed
- Restrict backup artifacts to owner-only permissions: set the backup directory to `0700` and the SQLite snapshot to `0600` after `VACUUM INTO`, matching the JSON export. If the snapshot cannot be restricted, remove it and fail the backup.

## Verification
- `gofmt -l internal/backup`, `go vet ./internal/backup`, `go test ./internal/backup -count=1`, including `TestCreateBackupRestrictsPermissions` (skipped on Windows).
