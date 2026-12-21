# fix(opencode-zen): quota usage reads /zen/go/v1/usage

The quota tracker called `GET https://opencode.ai/zen/v1/usage`, which answers
404, so every OpenCode Zen connection showed "usage API error (404)" while chat
traffic worked. The Go gateway serves usage on `/zen/go/v1/usage`: the registry
`UsageURL` now points there, and `zenUsageURLFromBase` maps a `/zen/v1`
connection base to `/zen/go/v1` before appending `/usage` (relay base URLs keep
their own route). A unit test covers the mapping and the integration test now
expects the new path.
