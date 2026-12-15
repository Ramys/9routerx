## Changed

- Every published project number (providers, free models, keyless, OAuth, build targets, MCP tools, combo strategies) is now rendered by `GEN:PROVIDERCOUNT` markers across the README, wiki pages, translated READMEs and diagram SVGs. `site/llms.txt` and the npm package description are rewritten from the same generator output.
- MCP tool, build-target and combo-strategy counts are derived from their code (the MCP server, the Makefile and the dashboard strategy list) instead of being written by hand.

## Added

- `published_counts_test.go` fails when a published page carries an unmarked stale count, or when a marker is embedded inside a larger number such as a GitHub star count.
