## Fixed
- Rebind the light app surface, topology FX, chart series, alias tokens (`--chart-*`, `--background`, `--muted-foreground`, `--sidebar*`, `--9x-field-line`, …) and text color inside `.glyph-light`, so a light island rendered inside `.dark` no longer keeps dark colours or inherited dark text.

## Verification
- `bun test src/lib/glyphLightTokens.test.ts` — fails on the pre-fix CSS (missing aliases and text color), passes after the fix; covers every `.dark` block and compares island values with the light `:root` values.
- `bun test src scripts` — 1049 pass, 0 fail.
- `bun run build`, `bunx oxlint --deny-warnings`, `bun run ratchet:svelte` — all exit 0.
- `go test ./web/...` — pass.
