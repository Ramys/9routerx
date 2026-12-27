## Fixed

- NVIDIA TTS requests now have a deadline. The whole synthesis request (connection rotation and response body read) is bounded by `context.WithTimeout`, defaulting to 120 seconds and configurable with `NVIDIA_TTS_TIMEOUT` in seconds. Deadline expiry returns `504 Gateway Timeout` instead of hanging.

## Verification

- `TestNvidiaTTSTimeoutEnv` — default, valid, zero, negative and invalid env values.
- `TestForwardNvidiaTTS_UpstreamSlowHitsDeadline` — a slow upstream is cancelled and the handler returns `504`/`503` within the deadline.
- `ROUTERX_BLOCK_NET=1 go test -count=1 ./internal/handlers/media`
