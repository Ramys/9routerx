### Fixed

- `HandleComboSmartLoad` planned the smart-combo update from the pre-transaction combo read, then its `ReconcileCombo` callback discarded the transaction-current models and stored rules. It now recomputes the plan with `smart.Reconcile` inside the transaction, returns the refreshed rule snapshots and applied delta, and no longer overwrites a concurrent operator edit.

### Verification

- `go test ./internal/handlers/dashboard -run TestSmartLoadMergesConcurrentComboEdit -count=1 -v` (new regression test; fails on origin/main with `models = [kenari/deepseek-v4], want the concurrent edit preserved`)
- `go test ./internal/handlers/dashboard -count=1`
- `go test ./internal/combos/smart ./internal/db -count=1`
