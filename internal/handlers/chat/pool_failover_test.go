package chat

import (
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type stubRoundTripper struct {
	ok      bool
	calls   *int
	lastURL *string
	resp    *http.Response
}

func (s *stubRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	if s.calls != nil {
		*s.calls++
	}
	if s.lastURL != nil {
		*s.lastURL = req.URL.String()
	}
	if !s.ok {
		return nil, io.ErrUnexpectedEOF
	}
	resp := s.resp
	if resp == nil {
		resp = &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("ok")), Header: make(http.Header)}
	}
	return resp, nil
}

func newProbeRequest(t *testing.T) *http.Request {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, "http://upstream.invalid/probe", nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	return req
}

// A pool member that refuses the connection must fail over to the next member
// instead of failing the request; the dead URL is remembered so the next
// request starts on a live member.
func TestRoundTripWithPoolFailoverUsesNextMember(t *testing.T) {
	resetPoolURLFailures()
	t.Cleanup(resetPoolURLFailures)
	dead := "http://127.0.0.1:1"
	alive := "http://127.0.0.1:2"
	calls := 0
	resp, err := roundTripWithPoolFailover(newProbeRequest(t), "pool-1", []string{dead, alive}, func(u string) http.RoundTripper {
		if u == dead {
			return &stubRoundTripper{ok: false, calls: &calls}
		}
		return &stubRoundTripper{ok: true, calls: &calls}
	})
	if err != nil {
		t.Fatalf("failover round trip: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if calls != 2 {
		t.Fatalf("attempts = %d, want 2 (dead + alive)", calls)
	}
	if !poolURLRecentlyFailed("pool-1", dead) {
		t.Fatal("dead member was not remembered as failed")
	}
	// The next request puts the live member first.
	ordered := orderPoolCandidates("pool-1", dead, []string{dead, alive})
	if len(ordered) == 0 || ordered[0] != alive {
		t.Fatalf("candidates = %v, want %s first (dead member skipped)", ordered, alive)
	}
}

// A body that cannot be replayed (no GetBody) is tried once: failover must not
// send a half-consumed stream to another member.
func TestRoundTripWithPoolFailoverDoesNotReplayNonReplayableBody(t *testing.T) {
	resetPoolURLFailures()
	t.Cleanup(resetPoolURLFailures)
	calls := 0
	req, err := http.NewRequest(http.MethodPost, "http://upstream.invalid/v1/chat", io.NopCloser(strings.NewReader("payload")))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	if req.GetBody != nil {
		t.Fatal("fixture unexpectedly has GetBody")
	}
	if _, err := roundTripWithPoolFailover(req, "pool-2", []string{"http://a", "http://b"}, func(string) http.RoundTripper {
		return &stubRoundTripper{ok: false, calls: &calls}
	}); err == nil {
		t.Fatal("round trip succeeded, want the transport error")
	}
	if calls != 1 {
		t.Fatalf("attempts = %d, want 1 (non-replayable body)", calls)
	}
}

// A replayable body (GetBody set) fails over with a fresh body.
func TestRoundTripWithPoolFailoverReplaysReplayableBody(t *testing.T) {
	resetPoolURLFailures()
	t.Cleanup(resetPoolURLFailures)
	calls := 0
	req, err := http.NewRequest(http.MethodPost, "http://upstream.invalid/v1/chat", strings.NewReader("payload"))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	if req.GetBody == nil {
		t.Fatal("strings.Reader request should carry GetBody")
	}
	resp, err := roundTripWithPoolFailover(req, "pool-3", []string{"http://a", "http://b"}, func(u string) http.RoundTripper {
		return &stubRoundTripper{ok: u == "http://b", calls: &calls}
	})
	if err != nil {
		t.Fatalf("failover round trip: %v", err)
	}
	_ = resp.Body.Close()
	if calls != 2 {
		t.Fatalf("attempts = %d, want 2", calls)
	}
}

func TestOrderPoolCandidatesKeepsFirstAndMovesFailedLast(t *testing.T) {
	resetPoolURLFailures()
	t.Cleanup(resetPoolURLFailures)
	usable := []string{"http://a", "http://b", "http://c"}
	markPoolURLFailed("pool-4", "http://b")
	ordered := orderPoolCandidates("pool-4", "http://a", usable)
	want := []string{"http://a", "http://c", "http://b"}
	if len(ordered) != len(want) {
		t.Fatalf("ordered = %v, want %v", ordered, want)
	}
	for i := range want {
		if ordered[i] != want[i] {
			t.Fatalf("ordered = %v, want %v", ordered, want)
		}
	}
	// When every member is marked dead, they are still returned (no permanent
	// blackout).
	markPoolURLFailed("pool-4", "http://a")
	markPoolURLFailed("pool-4", "http://c")
	if got := orderPoolCandidates("pool-4", "http://a", usable); len(got) != 3 {
		t.Fatalf("all-dead candidates = %v, want all 3 still tried", got)
	}
}

// Round-robin over pools must fail over to the next pool when the chosen
// pool's proxy refuses the connection; later requests keep working on the
// healthy member because the dead URL is remembered.
func TestPoolDispatchTransportFailsOverToNextPool(t *testing.T) {
	resetPoolURLFailures()
	t.Cleanup(resetPoolURLFailures)
	alive := newCountingProxy(t)
	deadURL := "http://127.0.0.1:1"
	source := fakePoolSource{
		"pool-dead":  {ID: "pool-dead", IsActive: true, Type: "http", URLs: []string{deadURL}},
		"pool-alive": {ID: "pool-alive", IsActive: true, Type: "http", URLs: []string{alive.server.URL}},
	}
	tr := &poolDispatchTransport{
		ids:        []string{"pool-dead", "pool-alive"},
		source:     source,
		counter:    new(atomic.Uint64),
		base:       http.DefaultTransport,
		transports: map[string]http.RoundTripper{},
	}
	client := &http.Client{Transport: tr, Timeout: 5 * time.Second}
	for i := 0; i < 3; i++ {
		resp, err := client.Get("http://upstream.test/v1/models")
		if err != nil {
			t.Fatalf("request %d: %v", i, err)
		}
		_ = resp.Body.Close()
	}
	if got := alive.hits.Load(); got != 3 {
		t.Fatalf("alive proxy hits = %d, want 3 (failover from the dead pool)", got)
	}
	if !poolURLRecentlyFailed("pool-dead", deadURL) {
		t.Fatal("dead pool member was not remembered")
	}
}

// A pool whose last probe failed is skipped by rotation: the healthy pool
// serves every request instead of round-robin feeding the dead one.
func TestPoolDispatchTransportSkipsFailedPool(t *testing.T) {
	resetPoolURLFailures()
	t.Cleanup(resetPoolURLFailures)
	alive := newCountingProxy(t)
	failed := newCountingProxy(t)
	source := fakePoolSource{
		"pool-failed": {ID: "pool-failed", IsActive: true, Type: "http", TestStatus: "failed", URLs: []string{failed.server.URL}},
		"pool-ok":     {ID: "pool-ok", IsActive: true, Type: "http", URLs: []string{alive.server.URL}},
	}
	tr := &poolDispatchTransport{
		ids:        []string{"pool-failed", "pool-ok"},
		source:     source,
		counter:    new(atomic.Uint64),
		base:       http.DefaultTransport,
		transports: map[string]http.RoundTripper{},
	}
	client := &http.Client{Transport: tr, Timeout: 5 * time.Second}
	for i := 0; i < 2; i++ {
		resp, err := client.Get("http://upstream.test/v1/models")
		if err != nil {
			t.Fatalf("request %d: %v", i, err)
		}
		_ = resp.Body.Close()
	}
	if got := failed.hits.Load(); got != 0 {
		t.Fatalf("failed pool served %d requests, want 0", got)
	}
	if got := alive.hits.Load(); got != 2 {
		t.Fatalf("healthy pool hits = %d, want 2", got)
	}
}
