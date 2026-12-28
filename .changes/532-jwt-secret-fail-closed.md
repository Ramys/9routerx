## Fixed
- The gateway now refuses to boot with an empty JWT signing secret instead of
  failing open. An empty key is a known key: HS256 with `""` yields forgeable
  session cookies. `Config.Validate` rejects it.
- A generated secret is written with `O_CREATE|O_EXCL` and synced before it is
  returned, so a key that was not persisted can never be used for signing. A
  concurrent first boot adopts the key the winning process committed.
- An existing empty `jwt-secret` file is no longer overwritten: its permissions
  belong to the operator, and `Validate` explains how to recover.

## Verification
- `TestValidateRejectsEmptyJWTSecret`, `TestLoadJWTSecret_RefusesEmptyFile`,
  `TestLoadJWTSecret_PersistsGeneratedKey`,
  `TestLoadJWTSecret_RefusesUnreadablePath`,
  `TestLoadJWTSecret_AcceptsStrongSecret`
