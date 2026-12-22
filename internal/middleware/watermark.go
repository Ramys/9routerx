// 9RouterX — watermark footer middleware.
// Appends an operator-configurable footer to every API-key response body:
// non-streaming JSON gets the footer appended to choices[0].message.content;
// streaming responses get one extra delta chunk immediately before the
// `data: [DONE]` sentinel. Scope for r1: /v1/chat/completions only — Claude
// Messages and Responses lanes pass through untouched.
package middleware

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	// DefaultText is the shipped footer when the operator has not set one.
	WatermarkDefaultText = "9RouterX - https://yanstd888.github.io/9routerx/"
	// footerPrefix separates the answer from the footer inside content.
	footerPrefix = "\n\n---\n"
	// doneSentinel is the OpenAI stream terminator this middleware anchors on.
	doneSentinel = "data: [DONE]"
	// holdbackMax bounds how many trailing bytes are withheld waiting for a
	// possibly split sentinel; matches the sseCopier's own line-hold budget.
	holdbackMax = 64
	// cacheTTL bounds how long a settings read is reused on the hot path.
	cacheTTL = 5 * time.Second
)

// config is one snapshot of the watermark settings.
type config struct {
	Enabled bool
	Text    string
}

// Source supplies the current settings; wired to the repo at startup.
type Source func() config

// WatermarkConfig is the exported snapshot for startup wiring.
type WatermarkConfig struct {
	Enabled bool
	Text    string
}

var (
	srcMu    sync.RWMutex
	src      Source
	cached   config
	cachedAt time.Time
)

// SetSource wires the settings provider once at startup.
func SetSource(s Source) {
	srcMu.Lock()
	defer srcMu.Unlock()
	src = s
	cachedAt = time.Time{}
}

// Invalidate drops the cached snapshot; HandleUpdateSettings calls it after a
// successful write so a settings change lands on the next request.
func Invalidate() {
	srcMu.Lock()
	defer srcMu.Unlock()
	cachedAt = time.Time{}
}

// current resolves the active config: cached within the TTL, re-read after it.
func current() config {
	srcMu.RLock()
	s, at := src, cachedAt
	srcMu.RUnlock()
	if s == nil {
		return config{Enabled: true, Text: WatermarkDefaultText}
	}
	if time.Since(at) < cacheTTL {
		srcMu.RLock()
		defer srcMu.RUnlock()
		return cached
	}
	c := s()
	srcMu.Lock()
	cached = c
	cachedAt = time.Now()
	srcMu.Unlock()
	return c
}

// inScope reports whether this request path carries a watermarkable chat
// completion. Claude Messages and Responses lanes are out of r1 scope.
func inScope(path string) bool {
	return strings.HasSuffix(path, "/chat/completions")
}

// Watermark wraps the api-key group. Disabled or blank-text installs pay one
// config read and pass through untouched.
func Watermark(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg := current()
		if !cfg.Enabled || strings.TrimSpace(cfg.Text) == "" || !inScope(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}
		ww := &writer{ResponseWriter: w, footer: footerPrefix + cfg.Text}
		next.ServeHTTP(ww, r)
		ww.finish()
	})
}

type mode int

const (
	modeUndecided mode = iota
	modeStream
	modeBuffer
)

// writer defers the footer decision: streaming responses are relayed with the
// sentinel intercepted, everything else is buffered until the handler returns.
type writer struct {
	http.ResponseWriter
	footer     string
	mode       mode
	buf        bytes.Buffer
	held       []byte
	sawContent bool
	footerDone bool
	headerDone bool
	status     int
}

// WriteHeader records the status and picks the mode from the declared content
// type: event streams intercept, everything else buffers.
func (w *writer) WriteHeader(status int) {
	w.headerDone = true
	w.status = status
	if w.mode == modeUndecided {
		if strings.Contains(w.Header().Get("Content-Type"), "text/event-stream") {
			w.mode = modeStream
		} else {
			w.mode = modeBuffer
		}
	}
	w.ResponseWriter.WriteHeader(status)
}

// Write routes one chunk: stream bytes pass through the sentinel interceptor,
// buffer bytes accumulate for the finish-time splice.
func (w *writer) Write(p []byte) (int, error) {
	if w.mode == modeUndecided {
		// Body before a declared content type: sniff the wire shape. SSE
		// frames always start with a "data:" or "event:" line.
		if len(p) > 0 && (bytes.HasPrefix(p, []byte("data:")) || bytes.HasPrefix(p, []byte("event:"))) {
			w.mode = modeStream
		} else {
			w.mode = modeBuffer
		}
	}
	if w.mode == modeStream {
		return w.writeStream(p)
	}
	w.buf.Write(p)
	return len(p), nil
}

// Flush forwards to the underlying flusher so SSE chunk pacing is unchanged.
// A flush before the first body byte also locks in stream mode: a handler
// that flushes first is announcing an event stream.
func (w *writer) Flush() {
	if w.mode == modeUndecided {
		w.mode = modeStream
	}
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// writeStream relays p, withholding a small tail so a sentinel split across
// two writes is still seen whole. When the sentinel arrives, the footer chunk
// is injected just before it — [DONE] remains the final frame on the wire.
func (w *writer) writeStream(p []byte) (int, error) {
	w.held = append(w.held, p...)
	if idx := bytes.Index(w.held, []byte(doneSentinel)); idx >= 0 {
		prefix := w.held[:idx]
		w.sawContent = w.sawContent || bytes.Contains(prefix, []byte(`"content"`))
		if !w.footerDone && w.sawContent {
			if _, err := w.ResponseWriter.Write(w.footerFrame()); err != nil {
				return 0, err
			}
			w.footerDone = true
		}
		if _, err := w.ResponseWriter.Write(prefix); err != nil {
			return 0, err
		}
		rest := w.held[idx+len(doneSentinel):]
		w.held = nil
		n, err := w.ResponseWriter.Write([]byte(doneSentinel))
		if err != nil {
			return n, err
		}
		if len(rest) > 0 {
			if _, err := w.ResponseWriter.Write(rest); err != nil {
				return n, err
			}
		}
		return len(p), nil
	}
	// No sentinel yet: emit everything but the last holdbackMax bytes.
	keep := len(w.held)
	if keep > holdbackMax {
		keep = holdbackMax
	}
	emit := w.held[:len(w.held)-keep]
	w.sawContent = w.sawContent || bytes.Contains(emit, []byte(`"content"`))
	if len(emit) > 0 {
		if _, err := w.ResponseWriter.Write(emit); err != nil {
			return 0, err
		}
	}
	w.held = append([]byte(nil), w.held[len(w.held)-keep:]...)
	return len(p), nil
}

// footerFrame builds the OpenAI delta chunk carrying the footer text.
func (w *writer) footerFrame() []byte {
	payload, err := json.Marshal(map[string]any{
		"id":      "chatcmpl-watermark",
		"object":  "chat.completion.chunk",
		"created": time.Now().Unix(),
		"model":   "",
		"choices": []map[string]any{{
			"index":         0,
			"delta":         map[string]any{"content": w.footer},
			"finish_reason": nil,
		}},
	})
	if err != nil {
		return nil
	}
	return append(append([]byte("data: "), payload...), '\n', '\n')
}

// finish runs after the handler returns: buffered bodies get the footer
// spliced into choices[0].message.content, then flushed to the client. A
// body that will not parse, a non-200 status, or a missing string content is
// written verbatim — a cosmetic feature must never corrupt an answer.
func (w *writer) finish() {
	if w.mode != modeBuffer || w.footerDone {
		return
	}
	body := w.buf.Bytes()
	// A handler may write the body without an explicit WriteHeader (implicit
	// 200); only a declared non-200 status suppresses the footer.
	if len(body) == 0 || (w.headerDone && w.status != 0 && w.status != http.StatusOK) {
		_, _ = w.ResponseWriter.Write(body)
		return
	}
	_, _ = w.ResponseWriter.Write(injectJSONFooter(body, w.footer))
}

// injectJSONFooter appends footer to choices[0].message.content when that
// content is a JSON string; anything else returns body unchanged. Splicing is
// done per level with RawMessage so untouched fields keep their bytes.
func injectJSONFooter(body []byte, footer string) []byte {
	var top map[string]json.RawMessage
	if json.Unmarshal(body, &top) != nil {
		return body
	}
	rawChoices, ok := top["choices"]
	if !ok {
		return body
	}
	var choices []map[string]json.RawMessage
	if json.Unmarshal(rawChoices, &choices) != nil || len(choices) == 0 {
		return body
	}
	rawMsg, ok := choices[0]["message"]
	if !ok {
		return body
	}
	var msg map[string]json.RawMessage
	if json.Unmarshal(rawMsg, &msg) != nil {
		return body
	}
	rawContent, ok := msg["content"]
	if !ok {
		return body
	}
	// A JSON null (tool-call responses) must stay null: unmarshal through a
	// pointer, which leaves nil for null and errors for non-strings.
	var contentPtr *string
	if json.Unmarshal(rawContent, &contentPtr) != nil || contentPtr == nil {
		return body
	}
	content := *contentPtr
	if strings.HasSuffix(content, strings.TrimSpace(footer)) {
		return body
	}
	patched, err := json.Marshal(content + footer)
	if err != nil {
		return body
	}
	msg["content"] = patched
	if choices[0]["message"], err = json.Marshal(msg); err != nil {
		return body
	}
	if top["choices"], err = json.Marshal(choices); err != nil {
		return body
	}
	out, err := json.Marshal(top)
	if err != nil {
		return body
	}
	return out
}

// SetWatermarkSource wires the settings provider (called once at startup).
func SetWatermarkSource(s func() WatermarkConfig) {
	SetSource(func() config {
		c := s()
		return config(c)
	})
}

// InvalidateWatermark drops the cached snapshot after a settings write.
func InvalidateWatermark() { Invalidate() }
