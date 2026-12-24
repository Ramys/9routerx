## Added

- Streaming chat responses now strip a recognised provider footer per SSE event when `watermarkStripProviders` is on: each complete `data:` frame's `choices[0].delta.content` is decoded, stripped and re-encoded only when it changed, so the stream ends with the 9RouterX footer instead of stacking two watermarks. Empty-after-strip deltas are still sent with `content:""`, tool-call deltas stay byte-identical, no new holdback/pacing change is introduced, and a provider footer split across two deltas is not detected (fail-open, documented backlog).
