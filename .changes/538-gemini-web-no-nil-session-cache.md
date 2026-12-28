## Fixed
- A gemini-web session whose TLS client could not be built is no longer cached
  with a nil client: the next turn retries the build, and requests report
  "TLS client unavailable" instead of dereferencing nil.
- Cached gemini-web sessions are scoped by egress as well as credential and
  origin. The direct dashboard quota path can no longer publish a session that
  a proxied chat turn then adopts, sending its traffic out the wrong route.

## Verification
- `TestGeminiWebSessionWithoutStealthReportsError`,
  `TestGeminiWebSessionsAreScopedByEgress`
