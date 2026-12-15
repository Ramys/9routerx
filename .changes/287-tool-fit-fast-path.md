## Fixed
- `FitToolNames` skimmed the body for tool-related tokens before unmarshaling, but the branch was empty: every request paid the unmarshal/marshal round trip even when nothing needed fitting. The body is now returned unchanged when none of the tokens is present.

## Verification
- `go test ./internal/translator/` passes, including the existing `TestFitToolNames_NoTools` and the fuzz entrypoints; `go build ./...` is clean.
