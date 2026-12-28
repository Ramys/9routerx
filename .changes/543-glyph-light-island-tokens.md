## Fixed
- Rebind the light app surface, topology FX and chart tokens inside `.glyph-light`, so a light island rendered inside `.dark` no longer keeps dark text, surfaces, chart series or topology colours.

## Verification
- `bun test src/lib/glyphLightTokens.test.ts` — fails on the old CSS, passes after the fix.
- `bun test src scripts` — 1046 pass, 0 fail.
- `bun run build`, `bunx oxlint --deny-warnings`, `bun run ratchet:svelte` — all exit 0.
- `go test ./web/...` — pass.
