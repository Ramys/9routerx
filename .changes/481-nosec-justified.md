## Fixed

- The two gosec INFO findings that were reviewed as safe now carry justified `//#nosec` annotations with no behaviour change: G115 on the per-request pool rotation counter in `internal/handlers/chat/pool_dispatch.go` (monotonic counter far below MaxInt64, consumed only modulo the pool count) and G201 on the pre-migration `VACUUM INTO` snapshot path in `internal/db/schema.go` (server-generated path, single quotes escaped, no user input). `gosec` no longer reports either finding.
