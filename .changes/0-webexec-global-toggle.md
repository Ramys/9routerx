## Added
- The Web Executors page can flip the global gate from the dashboard. The switch is stored (`webExecutorsEnabled`) and survives restarts; `ENABLE_WEB_EXECUTORS` still overrides two ways: `true` forces it on and `false` is the operator kill-switch.
- `GET /api/webexec` reports `globalEnabled`, and every web-executor 403 message now names both the dashboard toggle and the env variable.

## Verification
- `go test ./internal/proxy/executor/ ./internal/handlers/dashboard/ ./internal/handlers/chat/`: env/setting matrix, env-gated startup seed, restart restore, global toggle endpoint, status field, the three 403 messages, and the old musat/claude switches unchanged.
- `go build ./...`, `go vet`, and the full package gate stay green; the web build and bun tests pass.
