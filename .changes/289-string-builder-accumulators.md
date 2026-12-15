## Changed
- Loop-built strings in the notrack stream/completion assembly, Gemini response translation, `tool_result` content detection and antigravity search answers accumulate with `strings.Builder` instead of `s += chunk` (quadratic). Measured ~626x on 5000 chunks of 100B; output bytes unchanged.
- Dropped a dead accumulator in `notrackFrames` and the pointless non-empty branch around the Gemini content append.

## Verification
- `go build ./...` clean; `go test ./internal/proxy/executor/ ./internal/translator/ ./internal/detection/ ./internal/handlers/media/` passes.
