### Performance

- Per-key usage counters (`usedCount` / `lastUsedAt`) are now batched: authenticated requests aggregate in memory and one `UPDATE` per key lands per second instead of one SQLite write per request on the auth hot path. The dashboard key list and graceful shutdown drain the pending increments, so the displayed counts stay current and the last second of traffic is not lost.
