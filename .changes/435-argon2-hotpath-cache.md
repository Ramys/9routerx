### Performance

- API-key authentication no longer re-runs the argon2id verifier (~80 ms, 64 MiB per call) on auth-cache hits: the DB lookup and verify now run only on a cache miss, while the per-request active/expiry checks and dashboard invalidation stay unchanged.
