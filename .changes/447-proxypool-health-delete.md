## Fixed

- Proxy pool health check (`POST /api/proxy-pools/{id}/test` — the "Test All" / "Health Check" actions) now deactivates a pool whose probe fails and stores `lastError` with `latency: 0`, and never writes `isActive=true` on success: a dead pool left active kept drawing rotation traffic and was counted as in use by the delete guard, so "Delete Failed" answered 409 and could not remove it, while a passing relay probe could re-enable a pool the operator had disabled.
- After a health check the dashboard offers to delete the dead pools it just deactivated (pools still in use are kept and reported), and the 409 / bulk notices say "still in use" instead of presenting rotation or strategy bindings as bound connections.

## Verification

- `go test ./internal/handlers/dashboard/ -run 'TestProxyPoolHealth|TestProxyPoolRelayHealth|TestDeleteFailedPoolSucceedsAfterHealthCheck'` — a failed probe deactivates and stores the error with latency 0, a passing probe leaves the enabled state untouched for HTTP and relay pools, and a failed pool deletes with 200 after the check while a live rotating pool still answers 409.
