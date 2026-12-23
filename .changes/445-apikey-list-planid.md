## Fixed

- `GET /api/keys` now returns each key's `planId` (#443), so the Edit key & policy modal shows the assigned plan instead of "default" and a Save no longer posts `planId: ""` and silently detaches the key from its plan and budget.

## Verification

- `go test ./internal/handlers/dashboard/ -run TestApiKeyListingCarriesPlanID` — assigns a plan, asserts the listing carries `planId` (and `""` for an unplanned key), then replays the modal's Save payload and asserts the assignment survives.
