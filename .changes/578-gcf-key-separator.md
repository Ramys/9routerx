### Fixed

- GCF encoding now rejects object keys containing the `>` path separator instead of decoding them as extra nesting or collapsing two source shapes onto one column.

### Verification

- `GOEXPERIMENT=jsonv2 go test ./internal/compression/gcf -count=1` (Windows)
- CI on Linux
