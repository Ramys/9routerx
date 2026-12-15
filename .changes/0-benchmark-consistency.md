## Changed

- `benchmark/RESULTS.md` now separates dated historical measurements from current release facts. Each table states its version, hardware (or that hardware was not recorded) and load generator.
- The 5,920 RPS `hey` result and the 13,216 RPS `runner.go` sample are labelled as different tools with different request budgets, so they are no longer presented as one number.
- Binary footprint is 56 MB for the v1.9.0 linux-amd64 release artifact, used consistently in the README, wiki and benchmark results. The obsolete 16 MB Go proxy figure was removed from the historical comparison.

## Fixed

- Removed the stale `cd go-proxy` instruction and updated the build path to `./proxy/cmd/9routerx/`.
- Fixed the `$GO_PROXY_DI` typo in `benchmark/run_comparison.sh`.
