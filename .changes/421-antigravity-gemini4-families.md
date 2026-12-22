## Added
- Antigravity catalog now lists the Gemini 4 Hydrogen, Carbon and Neon families plus Gemini Helium, so they can be selected in a combo. The bare family id maps to the high tier and `gemini-4-helium` resolves to `gemini-helium-high` (#417).

## Verification
- `go test -count=1 ./...` (including `TestAntigravityCatalogIncludesGemini4Families` and the Antigravity wire-id invariants), `golangci-lint run --new-from-rev origin/main`, and `cd web && npm run build`.
