## Added

- A FreeMilk runtime switch on `/providers/freemilk`: the lane can be enabled
  or disabled from the dashboard without restarting, while
  `FREEMILK_ENABLED` still seeds the first start.

## Verification

- `go test ./internal/... -count=1` (race detector unavailable locally: no C compiler)
- `npm run build` and `npm run lint` in `web`
