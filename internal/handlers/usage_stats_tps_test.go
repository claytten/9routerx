// 9RouterX — derived from the work of https://github.com/yanstd888/ — port and modifications by the maintainers — https://t.me/aiclub_id
package handlers

import (
	json "encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"9routerx/proxy/internal/db"
)

// The model breakdown carries a mean tokens-per-second over the selected
// period, read from the requestDetails ring through the same fold the
// dashboard uses. It is present only in the model view and only when the ring
// holds a measurement inside the window: an absent field means unmeasured,
// never zero.
//
// The seed is the honest number the fold produces: 100 tokens over a 0.8s
// stream (total 1000ms, ttft 200ms) = 125.0 tok/s.
func TestHandleUsageStats_ModelTokPerSecond(t *testing.T) {
	const payload = `{"latency":{"ttft":200,"total":1000},"tokens":{"completion_tokens":100}}`

	seed := func(t *testing.T, perfTimestamp string, withPerf bool) *db.Repo {
		t.Helper()
		database, cleanup := setupTestDB(t)
		t.Cleanup(cleanup)
		repo := db.NewRepo(database)
		resetUsageWindowCache()
		t.Cleanup(resetUsageWindowCache)
		if _, err := database.Exec(
			`INSERT INTO usageHistory (timestamp, provider, model, connectionId, apiKey, endpoint, promptTokens, completionTokens, cost, status, tokens)
			 VALUES (?, 'openai', 'gpt-4o', 'conn-1', 'sk-test', '/v1/chat/completions', 100, 50, 0.002, 'success', '{}')`,
			time.Now().UTC().Add(-2*time.Hour).Format(time.RFC3339)); err != nil {
			t.Fatalf("seed usageHistory: %v", err)
		}
		if withPerf {
			if _, err := database.Exec(
				`INSERT INTO requestDetails (id, timestamp, provider, model, connectionId, status, data)
				 VALUES ('perf-1', ?, 'openai', 'gpt-4o', 'conn-1', 'success', ?)`,
				perfTimestamp, payload); err != nil {
				t.Fatalf("seed requestDetails: %v", err)
			}
		}
		return repo
	}

	read := func(t *testing.T, repo *db.Repo, query string) (UsageStatsResponse, string) {
		t.Helper()
		rec := httptest.NewRecorder()
		HandleUsageStats(repo)(rec, httptest.NewRequest(http.MethodGet, "/api/usage/stats?"+query, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
		}
		return readUsageStatsBody(t, rec), rec.Body.String()
	}

	t.Run("model view carries avgTps and avgSpeed", func(t *testing.T) {
		repo := seed(t, time.Now().UTC().Add(-time.Hour).Format(time.RFC3339), true)
		resp, _ := read(t, repo, "period=24h&views=model")
		if len(resp.ByModel) != 1 {
			t.Fatalf("byModel = %d rows, want 1", len(resp.ByModel))
		}
		for key, item := range resp.ByModel {
			if item.AvgTps == nil || item.AvgSpeed == nil {
				t.Fatalf("byModel[%s] has no tok/s: avgTps=%v avgSpeed=%v", key, item.AvgTps, item.AvgSpeed)
			}
			if *item.AvgTps != 125.0 || *item.AvgSpeed != 125.0 {
				t.Errorf("byModel[%s] tok/s = %v/%v, want 125.0/125.0", key, *item.AvgTps, *item.AvgSpeed)
			}
		}
	})

	t.Run("provider view leaves the tok/s out", func(t *testing.T) {
		repo := seed(t, time.Now().UTC().Add(-time.Hour).Format(time.RFC3339), true)
		_, body := read(t, repo, "period=24h&views=provider")
		if containsJSONKey(body, "avgTps") || containsJSONKey(body, "avgSpeed") {
			t.Error("views=provider emitted a tok/s field")
		}
	})

	t.Run("hot poll (views=none) leaves the tok/s out", func(t *testing.T) {
		repo := seed(t, time.Now().UTC().Add(-time.Hour).Format(time.RFC3339), true)
		_, body := read(t, repo, "period=24h&views=none")
		if containsJSONKey(body, "avgTps") || containsJSONKey(body, "avgSpeed") {
			t.Error("views=none emitted a tok/s field")
		}
	})

	t.Run("no requestDetails row means unmeasured, not zero", func(t *testing.T) {
		repo := seed(t, "", false)
		resp, _ := read(t, repo, "period=24h&views=model")
		if len(resp.ByModel) == 0 {
			t.Fatal("byModel is empty; the ledger row should still appear")
		}
		for key, item := range resp.ByModel {
			if item.AvgTps != nil || item.AvgSpeed != nil {
				t.Errorf("byModel[%s] reported tok/s %v with no ring sample", key, item.AvgTps)
			}
		}
	})

	t.Run("a ring sample older than the window is unmeasured", func(t *testing.T) {
		repo := seed(t, time.Now().UTC().Add(-72*time.Hour).Format(time.RFC3339), true)
		resp, _ := read(t, repo, "period=24h&views=model")
		for key, item := range resp.ByModel {
			if item.AvgTps != nil || item.AvgSpeed != nil {
				t.Errorf("byModel[%s] reported tok/s %v from a row outside the window", key, item.AvgTps)
			}
		}
	})

	// Daily windows carry no usageHistory cutoff, so the tok/s cutoff is
	// derived from the day count instead: a ring sample three days old is
	// inside a 7d window even though it is outside 24h.
	t.Run("daily 7d window includes a three-day-old ring sample", func(t *testing.T) {
		repo := seed(t, time.Now().UTC().Add(-72*time.Hour).Format(time.RFC3339), true)
		resp, _ := read(t, repo, "period=7d&views=model")
		if len(resp.ByModel) == 0 {
			t.Fatal("byModel is empty; the ledger row should still appear")
		}
		for key, item := range resp.ByModel {
			if item.AvgTps == nil || item.AvgSpeed == nil {
				t.Fatalf("byModel[%s] has no tok/s inside the 7d window: avgTps=%v avgSpeed=%v", key, item.AvgTps, item.AvgSpeed)
			}
			if *item.AvgTps != 125.0 || *item.AvgSpeed != 125.0 {
				t.Errorf("byModel[%s] tok/s = %v/%v, want 125.0/125.0", key, *item.AvgTps, *item.AvgSpeed)
			}
		}
	})

	// The breakdown item's provider is a display name that can differ from the
	// raw provider id the ring rows carry. The merge must recover the raw id
	// from the "model (provider)" key suffix rather than trusting the display
	// name — otherwise a renamed node loses its speed.
	t.Run("raw provider id is recovered when the display name differs", func(t *testing.T) {
		database, cleanup := setupTestDB(t)
		t.Cleanup(cleanup)
		repo := db.NewRepo(database)
		resetUsageWindowCache()
		t.Cleanup(resetUsageWindowCache)
		if _, err := database.Exec(
			`INSERT INTO usageHistory (timestamp, provider, model, connectionId, apiKey, endpoint, promptTokens, completionTokens, cost, status, tokens)
			 VALUES (?, 'rawprov', 'gpt-4o', 'conn-1', 'sk-test', '/v1/chat/completions', 100, 50, 0.002, 'success', '{}')`,
			time.Now().UTC().Add(-2*time.Hour).Format(time.RFC3339)); err != nil {
			t.Fatalf("seed usageHistory: %v", err)
		}
		if _, err := database.Exec(
			`INSERT INTO providerNodes (id, type, name, data, createdAt, updatedAt) VALUES ('rawprov', 'openai', 'Friendly Name', '{}', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`); err != nil {
			t.Fatalf("seed providerNode: %v", err)
		}
		if _, err := database.Exec(
			`INSERT INTO requestDetails (id, timestamp, provider, model, connectionId, status, data)
			 VALUES ('perf-rn', ?, 'rawprov', 'gpt-4o', 'conn-1', 'success', ?)`,
			time.Now().UTC().Add(-time.Hour).Format(time.RFC3339), payload); err != nil {
			t.Fatalf("seed requestDetails: %v", err)
		}

		rec := httptest.NewRecorder()
		HandleUsageStats(repo)(rec, httptest.NewRequest(http.MethodGet, "/api/usage/stats?period=24h&views=model", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
		}
		resp := readUsageStatsBody(t, rec)
		found := false
		for key, item := range resp.ByModel {
			if item.AvgTps == nil {
				continue
			}
			found = true
			if *item.AvgTps != 125.0 {
				t.Errorf("byModel[%s] tok/s = %v, want 125.0 via raw-id lookup", key, *item.AvgTps)
			}
		}
		if !found {
			t.Error("the raw-vs-display merge missed: no byModel row carries a tok/s")
		}
	})
}

// readUsageStatsBody unmarshals a stats payload into the response shape.
func readUsageStatsBody(t *testing.T, rec *httptest.ResponseRecorder) UsageStatsResponse {
	t.Helper()
	var resp UsageStatsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return resp
}

// containsJSONKey reports whether a JSON body carries a field, enough to tell
// "field absent" from "field present" without walking the nested maps.
func containsJSONKey(body, key string) bool {
	return strings.Contains(body, `"`+key+`"`)
}
