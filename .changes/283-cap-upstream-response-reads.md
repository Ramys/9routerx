## Fixed
- Eight `io.ReadAll(resp.Body)` sites buffered an upstream response without a
  ceiling: musat image refs, headroom dashboard HTML, Bing/Google TTS pages and
  audio, the changelog fetch, the OAuth token refresh, and the Freebuff CLI code
  exchange. A misbehaving or hostile upstream could stream until the gateway ran
  out of memory. Each read is now bounded by `constants.MaxUpstreamBodyBytes`
  (10MB), the cap the other upstream reads already use.
- The musat image fetcher is the sharpest case: its ref is client-supplied, so
  the server behind it is chosen by the caller. An oversized body is now refused
  with an error that names the condition instead of being buffered.

## Verification
- `TestMusatResolveImageRefCapsClientSuppliedBody` serves 11MB from an httptest
  server: without the cap the whole body is buffered and an image is returned
  (15,379,116 base64 chars); with the cap the read is refused.
- `go test ./internal/proxy/executor/ ./internal/handlers/media/ ./internal/auth/
  ./internal/handlers/oauth/ ./internal/handlers/chat/` passes; `go build ./...`
  is clean.
