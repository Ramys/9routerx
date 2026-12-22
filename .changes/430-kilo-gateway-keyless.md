## Fixed

- Kilo Gateway registry entry required an API key even though the upstream
  gateway accepts anonymous requests (200 req/hour per IP, no account —
  verified live). Auth is now optional: anonymous requests omit the
  Authorization header, supplied keys are still sent.
- Refreshed the kilo-gateway free-model catalogue to the live snapshot of
  22 Dec 2026: 15 active free ids (11 new, including upstage/solar-mini-4-5-free,
  recursive/flint-v1.1:free, scaledown/toolcall:free), and 8 stale ids moved to
  the discontinued regime (tencent/hy3:free, stepfun/step-3.7-flash:free,
  poolside laguna pair, cohere/north-mini-code:free, nvidia/nemotron-3-super-120b-a12b:free,
  nvidia/nemotron-3.5-content-safety:free, kwaipilot/kat-coder-pro-v2.5:free).
- Synced the static discovery list (ProviderModels kgw/kilo-gateway) with the
  same snapshot; paid auto tiers (frontier, balanced) stay listed for BYO-key
  connections and keep answering 401 PAID_MODEL_AUTH_REQUIRED without one.

## Verification

- go build ./...
- go test -count=1 ./internal/providers/ ./internal/proxy/...
- Live probe without Authorization: POST api.kilo.ai/api/gateway/chat/completions
  returns 200 for kilo-auto/free and nvidia/nemotron-3.5-super-vl:free.
