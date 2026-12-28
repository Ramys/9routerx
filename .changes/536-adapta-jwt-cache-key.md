## Fixed
- The Adapta web session cache is keyed by the whole client JWT instead of its
  first 32 bytes. Two tokens sharing a 32-byte prefix collided and reused each
  other's cached session token.

## Verification
- `TestAdaptaSessionJWTCacheKeysWholeToken` (fails on the truncated key).
