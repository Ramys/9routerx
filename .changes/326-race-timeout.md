## Changed
- Raised the race detector job timeout from 25 to 40 minutes and the `go test -race` timeout from 20m to 35m, so a contended runner no longer cancels the suite mid-run and reports it as a failure.

## Verification
- The previous timeout canceled the job while `internal/handlers/chat` was still running, after `internal/db` had already taken ~640s.
