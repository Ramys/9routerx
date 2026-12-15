## Added
- `commandcode-goat` refreshes its model catalogue from the provider feed in the background, with a generator script for the checked-in snapshot.

## Changed
- Command Code version headers follow `COMMAND_CODE_VERSION`, then the npm registry cache, then the `1.96.0` compatibility floor instead of a pinned `1.88.0`.

## Fixed
- Stored `x-command-code-version: 1.88.0` overrides are migrated in memory, while other operator-chosen versions are preserved.
