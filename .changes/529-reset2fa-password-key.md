## Fixed
- `9routerx reset-2fa` now reads the dashboard password hash from the `password`
  settings key, the key the dashboard actually stores it under. Before this, the
  hash always read as empty and the recovery command refused with "no dashboard
  password hash stored", so a lost authenticator could never be recovered.

## Verification
- `TestDashboardPasswordHash` covers the stored key, a missing key and a
  non-string value.
