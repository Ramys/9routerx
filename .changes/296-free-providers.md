## Added
- A **Free providers** browser in Providers, sourced from the awesome-free-ai catalog (`dist/providers.json`) with a 24-hour cache and a bundled fallback. Rows show verification status, limits, signup links, and either open the built-in provider's key form or hand an OpenAI-compatible link to the existing import review modal.

## Verification
- `bun test src/lib/freeProviders.test.ts` covers the 24h cache, stale-cache and bundled fallbacks, malformed payloads, and both action paths.
- Catalog payload is validated as untrusted input; an invalid payload is never cached.
