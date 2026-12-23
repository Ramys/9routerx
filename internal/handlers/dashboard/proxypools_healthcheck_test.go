// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package dashboard

import (
	"bytes"
	json "encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"9routerx/proxy/internal/db"

	"github.com/go-chi/chi/v5"
)

// setupProxyPoolHealthRouter builds a dashboard router over the standard test
// database with the proxyPools table and probe targets that only exist behind
// the pool's own proxy: the probe must go THROUGH the pool, never to a real
// internet endpoint.
func setupProxyPoolHealthRouter(t *testing.T) (*db.Repo, chi.Router, func()) {
	t.Helper()
	repo, cleanup := setupTestDB(t)
	if _, err := repo.RawDB().Exec(`CREATE TABLE IF NOT EXISTS proxyPools (
		id TEXT PRIMARY KEY,
		isActive INTEGER DEFAULT 1,
		testStatus TEXT,
		data TEXT NOT NULL,
		createdAt TEXT NOT NULL,
		updatedAt TEXT NOT NULL
	);`); err != nil {
		cleanup()
		t.Fatalf("create proxyPools: %v", err)
	}
	h := NewDashboardHandler(repo)
	// Plain http targets: the transport hands the absolute URI to the pool's
	// proxy, so a pool pointed at an httptest server that answers 204 reads as
	// alive and a closed port reads as dead.
	h.PrimaryProbeURL = "http://probe.invalid/primary"
	h.SecondaryProbeURL = "http://probe.invalid/secondary"
	router := chi.NewRouter()
	RegisterRoutes(router, h)
	return repo, router, cleanup
}

func createPoolForHealth(t *testing.T, router http.Handler, payload map[string]any) string {
	t.Helper()
	raw, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/api/proxy-pools", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("create pool: %d: %s", rec.Code, rec.Body.String())
	}
	var created map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode created pool: %v", err)
	}
	id, _ := created["id"].(string)
	if id == "" {
		t.Fatalf("created pool has no id: %v", created)
	}
	return id
}

func testPoolViaAPI(t *testing.T, router http.Handler, id string) map[string]any {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/proxy-pools/"+id+"/test", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("test pool %s: %d: %s", id, rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode test response: %v", err)
	}
	return body
}

func poolRowByID(t *testing.T, repo *db.Repo, id string) map[string]any {
	t.Helper()
	rows, err := repo.ListProxyPools()
	if err != nil {
		t.Fatalf("list pools: %v", err)
	}
	for _, row := range rows {
		if row["id"] == id {
			return row
		}
	}
	t.Fatalf("pool %s not in listing", id)
	return nil
}

// A failed probe must take the pool out of rotation and keep the reason: a
// dead pool left active stays in the rotation set and is counted as in use by
// the delete guard, so "Delete Failed" could never clear it.
func TestProxyPoolHealthFailureDeactivatesAndRecordsError(t *testing.T) {
	repo, router, cleanup := setupProxyPoolHealthRouter(t)
	defer cleanup()

	id := createPoolForHealth(t, router, map[string]any{
		"name":     "dead",
		"proxyUrl": "http://127.0.0.1:1",
	})

	body := testPoolViaAPI(t, router, id)
	if body["success"] != false || body["status"] != "failed" {
		t.Fatalf("test response = %v, want success=false status=failed", body)
	}
	if msg, _ := body["error"].(string); msg == "" {
		t.Fatalf("test response carries no error message: %v", body)
	}

	row := poolRowByID(t, repo, id)
	if row["isActive"] != false {
		t.Fatalf("failed pool isActive = %v, want false (dead pool must leave rotation)", row["isActive"])
	}
	if row["testStatus"] != "failed" {
		t.Fatalf("failed pool testStatus = %v, want failed", row["testStatus"])
	}
	if msg, _ := row["lastError"].(string); msg == "" {
		t.Fatalf("failed pool lastError = %v, want the probe error stored for the row", row["lastError"])
	}
	if lat, _ := row["latency"].(float64); lat != 0 {
		t.Fatalf("failed pool latency = %v, want 0", row["latency"])
	}
}

// A passing probe reports what it measured and never touches the pool's
// enabled state: an active pool stays active and a pool the operator disabled
// stays disabled.
func TestProxyPoolHealthPassKeepsEnabledState(t *testing.T) {
	repo, router, cleanup := setupProxyPoolHealthRouter(t)
	defer cleanup()

	aliveProxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer aliveProxy.Close()

	activeID := createPoolForHealth(t, router, map[string]any{
		"name":     "active-pass",
		"proxyUrl": aliveProxy.URL,
	})
	disabledID := createPoolForHealth(t, router, map[string]any{
		"name":     "disabled-pass",
		"proxyUrl": aliveProxy.URL,
		"isActive": false,
	})

	for _, id := range []string{activeID, disabledID} {
		body := testPoolViaAPI(t, router, id)
		if body["success"] != true || body["status"] != "passed" {
			t.Fatalf("test %s = %v, want success=true status=passed", id, body)
		}
	}

	if row := poolRowByID(t, repo, activeID); row["isActive"] != true || row["testStatus"] != "passed" {
		t.Fatalf("active pool after pass: isActive=%v testStatus=%v, want true/passed", row["isActive"], row["testStatus"])
	}
	if row := poolRowByID(t, repo, disabledID); row["isActive"] != false || row["testStatus"] != "passed" {
		t.Fatalf("disabled pool after pass: isActive=%v testStatus=%v, want false/passed (a check never enables a pool)",
			row["isActive"], row["testStatus"])
	}
}

// The relay probe shares the same contract: success never writes isActive,
// failure deactivates and stores the reason.
func TestProxyPoolRelayHealthNeverEnablesAndDeactivatesOnFailure(t *testing.T) {
	repo, router, cleanup := setupProxyPoolHealthRouter(t)
	defer cleanup()

	okRelay := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer okRelay.Close()
	badRelay := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer badRelay.Close()

	disabledRelayID := createPoolForHealth(t, router, map[string]any{
		"name":     "relay-off",
		"proxyUrl": okRelay.URL,
		"type":     "vercel",
		"isActive": false,
	})
	if body := testPoolViaAPI(t, router, disabledRelayID); body["success"] != true {
		t.Fatalf("passing relay test = %v, want success=true", body)
	}
	if row := poolRowByID(t, repo, disabledRelayID); row["isActive"] != false {
		t.Fatalf("disabled relay pool isActive = %v, want false after a passing check", row["isActive"])
	}

	failingRelayID := createPoolForHealth(t, router, map[string]any{
		"name":     "relay-dead",
		"proxyUrl": badRelay.URL,
		"type":     "cloudflare",
	})
	if body := testPoolViaAPI(t, router, failingRelayID); body["success"] != false {
		t.Fatalf("failing relay test = %v, want success=false", body)
	}
	row := poolRowByID(t, repo, failingRelayID)
	if row["isActive"] != false || row["testStatus"] != "failed" {
		t.Fatalf("failed relay pool: isActive=%v testStatus=%v, want false/failed", row["isActive"], row["testStatus"])
	}
	if msg, _ := row["lastError"].(string); !strings.Contains(msg, "502") {
		t.Fatalf("failed relay pool lastError = %q, want the relay status in it", msg)
	}
}

// The reported flow: with pool rotation enabled (every active pool counts as
// in use), the health check marks the dead pool failed, and "Delete Failed"
// must be able to delete it while the live pool stays protected.
func TestDeleteFailedPoolSucceedsAfterHealthCheck(t *testing.T) {
	repo, router, cleanup := setupProxyPoolHealthRouter(t)
	defer cleanup()

	aliveProxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer aliveProxy.Close()

	deadID := createPoolForHealth(t, router, map[string]any{
		"name":     "dead",
		"proxyUrl": "http://127.0.0.1:1",
	})
	aliveID := createPoolForHealth(t, router, map[string]any{
		"name":     "alive",
		"proxyUrl": aliveProxy.URL,
	})

	// Rotation on a keyless provider: the active pools are the rotation set and
	// the delete guard counts them as in use.
	if err := repo.UpdateSettingsRaw(map[string]any{
		"providerStrategies": map[string]any{
			"opencode": map[string]any{"rotateStrategy": "round-robin"},
		},
	}); err != nil {
		t.Fatalf("seed provider strategy: %v", err)
	}

	if body := testPoolViaAPI(t, router, deadID); body["success"] != false {
		t.Fatalf("dead pool test = %v, want success=false", body)
	}
	if body := testPoolViaAPI(t, router, aliveID); body["success"] != true {
		t.Fatalf("alive pool test = %v, want success=true", body)
	}

	del := doJSON(t, router, http.MethodDelete, "/api/proxy-pools/"+deadID, nil)
	if del.Code != http.StatusOK {
		t.Fatalf("delete failed pool after health check = %d, want 200: %s", del.Code, del.Body.String())
	}

	del = doJSON(t, router, http.MethodDelete, "/api/proxy-pools/"+aliveID, nil)
	if del.Code != http.StatusConflict {
		t.Fatalf("delete live rotating pool = %d, want 409 (still in use): %s", del.Code, del.Body.String())
	}
}
