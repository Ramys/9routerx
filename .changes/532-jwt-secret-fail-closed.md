## Fixed
- The gateway now refuses to boot with an empty JWT signing secret instead of
  failing open. An empty key is a known key: HS256 with `""` yields forgeable
  session cookies. `Config.Validate` rejects it, and an empty or
  whitespace-only `jwt-secret` file is regenerated rather than used verbatim.

## Verification
- `TestValidateRejectsEmptyJWTSecret`, `TestLoadJWTSecret_RegeneratesEmptyFile`
