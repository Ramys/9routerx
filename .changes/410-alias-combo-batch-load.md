# perf(chat): batch-load combos and aliases once per flatten expansion

`expandComboModels` and `flattenComboModels` called `GetComboByName` and
`GetModelAlias` per name per level, so a combo with N members and a nested
depth D cost N×D+1 SELECTs. They now load every combo and every model alias
into in-memory maps once, so the same expansion costs 2 SELECTs instead of
O(N×D). The old per-name reads remain as a fallback when the batch load fails,
so behaviour is identical to the old code.
