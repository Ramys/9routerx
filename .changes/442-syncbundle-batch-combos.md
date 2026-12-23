# perf(syncbundle): batch-load combos once instead of per-entry GetComboById

`importCombos` called `repo.GetComboById(c.ID)` for every combo in the bundle,
so importing a bundle with N combos issued N SELECTs. It now calls
`repo.GetCombos()` once and builds an in-memory map, making each lookup O(1)
and the whole import a single query.

## Verification
- `go build ./...`
- `go test ./internal/syncbundle/ -count=1`
