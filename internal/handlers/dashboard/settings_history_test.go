// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package dashboard

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/yanstd888/9routerx/internal/handlers/shared"
)

// TestHandleRollbackSettingsKey_RefreshesTokenSaver pins that a history
// rollback republishes the restored token-saver policy, not just the DB value:
// a rollback from extreme back to standard must leave the live config at
// standard so chat stops dispatching under extreme.
func TestHandleRollbackSettingsKey_RefreshesTokenSaver(t *testing.T) {
	repo, cleanup := setupSettingsTestDB(t)
	defer cleanup()
	ts := shared.NewTokenSaverConfig(true, false, false)
	h := NewDashboardHandler(repo, ts)
	router := setupTestRouterWith(repo, h)

	set := func(v string) {
		t.Helper()
		if err := repo.UpdateSettingsRaw(map[string]any{"rtkIntensity": v}); err != nil {
			t.Fatalf("set rtkIntensity=%s: %v", v, err)
		}
		h.refreshTokenSaver()
		if got := ts.RTKIntensity(); got != v {
			t.Fatalf("live intensity after setting %s = %q", v, got)
		}
	}
	set("standard")
	set("extreme")

	entries, err := repo.GetSettingsHistory("rtkIntensity", 10)
	if err != nil {
		t.Fatalf("history: %v", err)
	}
	if len(entries) == 0 {
		t.Fatal("no history entries for rtkIntensity")
	}
	// The newest entry recorded the write to extreme; rolling it back restores
	// standard.
	entryID := entries[0].ID

	req := httptest.NewRequest(http.MethodPost, "/api/settings/history/"+strconv.FormatInt(entryID, 10)+"/rollback", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("rollback status = %d: %s", rec.Code, rec.Body.String())
	}
	if got := ts.RTKIntensity(); got != "standard" {
		t.Fatalf("live intensity after rollback = %q, want standard", got)
	}
}
