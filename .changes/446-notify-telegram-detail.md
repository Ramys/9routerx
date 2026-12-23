## Changed

- Telegram release notifications now list the release's real entries instead of bare category headings: each bullet is folded onto one line and prefixed with its section (`[Fixed]`, `[Added]`, `[Performance]`, …), `Verification`/`Notes` blocks and plain paragraphs are skipped, a fragment's own title heading counts as an entry, each entry is clipped at 240 characters and at most 12 are listed (with `… and N more in the release notes`); a self-test (`scripts/notify-telegram-test.sh`) runs in the Lint CI job.

## Verification

- `bash scripts/notify-telegram-test.sh` (format, truncation, verification-skip, release-boundary, 4096-char and prerelease-banner checks) and `notify-telegram.sh --dry-run` against the published v1.11.0 notes and the v1.12.0 changelog preview.
