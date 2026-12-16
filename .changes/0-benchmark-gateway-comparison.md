### Benchmark

- Added `benchmark/run_gateway_comparison.sh`: one command runs 9RouterX,
  OmniRoute and 9Router against a local mock upstream with pinned gateway
  versions, warmup, unique payloads, a mock hit counter, and median-of-runs
  summaries in `benchmark/results/<date>/`.
- `benchmark/runner.go` gained `-json`, `-unique` and `-warmup`; the mock
  upstream exposes `/__stats` and `/__reset` so a run is rejected when the
  mock saw fewer requests than the runner counted as successful (a cache or a
  deduplicating layer). Extra mock hits from retries or abandoned requests are
  reported instead of voiding the run.
