### Fixed

- The ACP client now waits for its stdout/stderr readers to drain before closing the done channel, so output written immediately before the child exits is delivered instead of dropped.
- Reader goroutines are tracked with a `sync.WaitGroup` over dedicated `os.Pipe` pairs.
- The post-exit drain is bounded: if a descendant keeps the pipe write ends open, the client closes its read ends after the timeout instead of keeping `Done` open forever.
- Clean stdout EOF now releases callers even when the child process keeps running, and the read ends are closed once the readers finish.

### Verification

- `gofmt -l internal/acp`
- `go test ./internal/acp -count=1`
