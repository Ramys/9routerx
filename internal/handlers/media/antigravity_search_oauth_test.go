// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package media

import (
	"context"
	json "encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yanstd888/9routerx/internal/db"
	"github.com/yanstd888/9routerx/internal/providers"
	"github.com/yanstd888/9routerx/internal/proxy/oauth"
)

// The search path must refresh an expired Antigravity OAuth token exactly like
// the image and STT paths do, and send the refreshed token upstream.
func TestHandleSearch_AntigravityRefreshesExpiredOAuthToken(t *testing.T) {
	var gotAuth atomic.Value
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth.Store(r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{
			"response": {
				"candidates": [{
					"content": {"parts": [{"text": "AI models are evolving rapidly in 2026."}]},
					"groundingMetadata": {
						"groundingChunks": [{"web": {"uri": "https://example.com/ai-news", "title": "AI News 2026"}}],
						"groundingSupports": [{
							"segment": {"text": "AI models are evolving rapidly in 2026.", "startIndex": 0, "endIndex": 39},
							"groundingChunkIndices": [0]
						}]
					}
				}]
			}
		}`))
	}))
	defer upstream.Close()

	ag := providers.KnownProviders["antigravity"]
	origBase := ag.BaseURL
	ag.BaseURL = upstream.URL
	providers.KnownProviders["antigravity"] = ag
	t.Cleanup(func() {
		ag.BaseURL = origBase
		providers.KnownProviders["antigravity"] = ag
	})

	oauth.ResetRefreshCache()
	previous := oauth.Get("antigravity")
	var refreshes atomic.Int32
	oauth.Register("antigravity", func(context.Context, *oauth.Params) (*oauth.TokenResult, error) {
		refreshes.Add(1)
		return &oauth.TokenResult{AccessToken: "ag-fresh-token", RefreshToken: "ag-fresh-refresh", ExpiresIn: 3600}, nil
	})
	t.Cleanup(func() {
		if previous == nil {
			oauth.Unregister("antigravity")
			return
		}
		oauth.Register("antigravity", previous)
	})

	database, cleanup := setupMultimodalTestDB(t)
	defer cleanup()

	connData, _ := json.Marshal(map[string]any{
		"apiKey":       "ag-stale-token",
		"accessToken":  "ag-stale-token",
		"refreshToken": "ag-refresh-token",
		"expiresAt":    time.Now().Add(-time.Hour).UTC().Format(time.RFC3339),
		"projectId":    "test-project-id",
	})
	if _, err := database.Exec(`INSERT INTO providerConnections (id, provider, authType, name, priority, isActive, data, createdAt, updatedAt) VALUES
		('conn-ag-oauth', 'antigravity', 'oauth', 'Antigravity OAuth Test', 1, 1, ?, '2026-07-18T00:00:00Z', '2026-07-18T00:00:00Z')`, string(connData)); err != nil {
		t.Fatalf("seed connection: %v", err)
	}

	handler := newTestMediaHandler(db.NewRepo(database))
	body := `{"model":"antigravity/search","query":"latest AI news"}`
	req := httptest.NewRequest("POST", "/v1/search", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	handler.HandleSearch(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	auth := ""
	if v := gotAuth.Load(); v != nil {
		auth, _ = v.(string)
	}
	if auth != "Bearer ag-fresh-token" {
		t.Errorf("upstream got Authorization %q, want Bearer ag-fresh-token", auth)
	}
	if got := refreshes.Load(); got != 1 {
		t.Errorf("token refresher called %d times, want 1", got)
	}
}
