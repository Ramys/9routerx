# perf(chat): no re-select for model locks and backoff level

The combo fallback loop read each candidate's model lock with
`IsConnectionModelLocked`, which re-selected `providerConnections` by id (once
or twice per connection attempt) and re-parsed the `data` blob every time. The
row is already loaded as `picked.Data`, so the lock is now read from it with
the same `ConnectionModelLocked` helper. The account fallback path did the
same for `backoffLevel` through `GetConnectionBackoffLevel`; the parse is now
`ConnectionBackoffLevel(data)` and the by-id method is a thin wrapper over it.
Zero extra SELECTs per connection attempt in the fallback hot path.
