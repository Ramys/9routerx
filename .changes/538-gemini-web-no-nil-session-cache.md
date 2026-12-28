## Fixed
- A gemini-web session whose TLS client could not be built is no longer cached
  with a nil client: the next turn retries the build, and requests report
  "TLS client unavailable" instead of dereferencing nil.

## Verification
- `TestGeminiWebSessionWithoutStealthReportsError`
