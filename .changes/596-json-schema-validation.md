### Fixed

- `ValidateJSONSchema` now rejects schemas with a missing or unsupported `type` at any level, and rejects `null` documents, instead of accepting them and letting the detector match every value. Supported types are `object`, `array`, `string`, `number`, `boolean` and `null`.

### Verification

- `GOEXPERIMENT=jsonv2 go test ./internal/guardrails -count=1`
- `GOEXPERIMENT=jsonv2 go vet ./internal/guardrails`
