### Added

- Per-account provider admission bounds are now operator settings: `providerMaxConcurrency` (in-flight cap per provider account, default 16 — previously a fixed 3) and `providerMaxQueue` (requests allowed to wait for a slot before the gate answers 503, default 128 — previously 20). Changes reach the live controller on the next request and on settings-history rollback without a restart, so a burst queues instead of failing with `account concurrency limit`.
