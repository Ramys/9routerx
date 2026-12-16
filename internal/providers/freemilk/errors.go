package freemilk

import (
	"bytes"
	"errors"
	"net/http"
	"sync/atomic"
)

var (
	enabled     atomic.Bool
	enabledFrom atomic.Pointer[func() bool]
	ErrDisabled = errors.New("FreeMilk nonaktif. Aktifkan lewat tombol FreeMilk di dashboard atau FREEMILK_ENABLED=true")
)

// SetEnabled sets the static fallback gate (FREEMILK_ENABLED or a test).
func SetEnabled(v bool) { enabled.Store(v) }

// SetEnabledProvider makes fn the live source of truth (the settings row).
// A nil fn restores the static fallback. The provider runs on every check, so
// it must handle a repository that is not ready yet and fall back to env.
func SetEnabledProvider(fn func() bool) {
	if fn == nil {
		enabledFrom.Store(nil)
		return
	}
	enabledFrom.Store(&fn)
}

// Enabled reports the effective gate. A provider that panics or is absent
// falls back to the static value instead of taking the process down.
func Enabled() (on bool) {
	if fn := enabledFrom.Load(); fn != nil {
		defer func() {
			if recover() != nil {
				on = enabled.Load()
			}
		}()
		return (*fn)()
	}
	return enabled.Load()
}

type UpstreamError struct {
	Status  int
	Message string
}

func (e *UpstreamError) Error() string { return e.Message }

// Classify never returns the raw response, which can contain account data.
func Classify(status int, body []byte) *UpstreamError {
	lower := bytes.ToLower(body)
	for _, word := range []string{"allowance", "out of sips", "insufficient", "quota"} {
		if bytes.Contains(lower, []byte(word)) {
			return &UpstreamError{http.StatusTooManyRequests, "freemilk: kuota harian akun habis"}
		}
	}
	switch status {
	case http.StatusUnauthorized:
		return &UpstreamError{status, "freemilk: sesi ditolak, silakan login kembali"}
	case http.StatusForbidden:
		return &UpstreamError{status, "freemilk: akses klien ditolak. Periksa izin integrasi dan dukungan versi klien"}
	case http.StatusTooManyRequests:
		return &UpstreamError{status, "freemilk: terlalu banyak permintaan"}
	}
	if status < 400 || status > 599 {
		status = http.StatusBadGateway
	}
	return &UpstreamError{status, "freemilk: permintaan ke layanan gagal"}
}
