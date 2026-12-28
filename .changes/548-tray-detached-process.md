### Fixed

- The tray companion now starts in its own detached session and writes stdout/stderr to `tray.log` in the daemon run directory instead of inheriting the launching terminal handles.
- If the tray log cannot be opened, output falls back to the null device instead of preventing the tray from starting.

### Verification

- `gofmt -l cmd/9routerx internal/proc`
- `go test ./cmd/9routerx ./internal/proc -count=1`
