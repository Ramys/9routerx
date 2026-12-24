## Added

- The svelte-check ratchet now pins a11y warnings as well as type errors: `web/scripts/svelte-check-baseline.json` carries `totalWarnings` (39 pre-existing findings, measured from the machine output), `svelte-check-ratchet.ts` parses ` WARNING ` lines alongside ` ERROR ` lines, fails when either count grows, and prints the deliberate `bun run ratchet:svelte -- --update` tightening path when a fix lowers the counts. A legacy baseline without `totalWarnings` is read as 0, and `--update` writes both counters. Error/fatal gating is unchanged.
