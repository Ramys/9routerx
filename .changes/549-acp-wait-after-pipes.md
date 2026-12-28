### Fixed

- The ACP client now waits for its stdout/stderr readers to drain before closing the done channel, so output written immediately before the child exits is delivered instead of dropped.
- Reader goroutines are tracked with a `sync.WaitGroup` over dedicated `os.Pipe` pairs.

### Verification

- `gofmt -l internal/acp`
- `go test ./internal/acp -count=1`
