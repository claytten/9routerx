package dashboard

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"9routerx/proxy/internal/handlers/chat"
	"9routerx/proxy/internal/middleware"
)

func TestHandlePlaygroundChat_RejectsExpiredAPIKey(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()

	if err := repo.CreateApiKey("key-exp", "sk-exp-1", "expired-key", ""); err != nil {
		t.Fatalf("CreateApiKey: %v", err)
	}
	expiredAt := time.Now().UTC().Add(-time.Hour).Format(time.RFC3339)
	if _, err := repo.RawDB().Exec("UPDATE apiKeys SET expiresAt = ? WHERE id = ?", expiredAt, "key-exp"); err != nil {
		t.Fatalf("set expiresAt: %v", err)
	}

	h := &DashboardHandler{Repo: repo, ChatH: &chat.ChatHandler{}}
	body := `{"model":"gpt-4o","messages":[{"role":"user","content":"hi"}],"keyId":"key-exp"}`
	req := httptest.NewRequest(http.MethodPost, "/api/playground/chat", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("reached ChatH and panicked instead of rejecting expired API key: %v", r)
			}
		}()
		h.HandlePlaygroundChat(rec, req)
	}()

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 (body: %s)", rec.Code, rec.Body.String())
	}
	if !strings.Contains(strings.ToLower(rec.Body.String()), "expired") {
		t.Fatalf("body = %q, want mention of expired key", rec.Body.String())
	}
}

func TestHandlePlaygroundChat_NilRepoWithKeyIDReturns503(t *testing.T) {
	h := &DashboardHandler{Repo: nil, ChatH: &chat.ChatHandler{}}
	body := `{"model":"gpt-4o","messages":[{"role":"user","content":"hi"}],"keyId":"key-1"}`
	req := httptest.NewRequest(http.MethodPost, "/api/playground/chat", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("HandlePlaygroundChat panicked on nil Repo: %v", r)
			}
		}()
		h.HandlePlaygroundChat(rec, req)
	}()

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503 (body: %s)", rec.Code, rec.Body.String())
	}
}

// A key at its per-interval request cap must be refused before dispatch,
// exactly as on the public lane: the ceiling is enforced, not only measured.
func TestHandlePlaygroundChat_EnforcesKeyRequestCap(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()

	if err := repo.CreateApiKey("key-cap", "sk-cap-1", "capped-key", ""); err != nil {
		t.Fatalf("CreateApiKey: %v", err)
	}
	if _, err := repo.RawDB().Exec(
		"UPDATE apiKeys SET requestLimit = 1, requestResetInterval = 60 WHERE id = ?", "key-cap",
	); err != nil {
		t.Fatalf("set request cap: %v", err)
	}

	h := &DashboardHandler{
		Repo:      repo,
		ChatH:     &chat.ChatHandler{},
		Limiter:   middleware.NewRateLimiter(time.Minute),
		KeyPolicy: middleware.NewKeyPolicy(repo),
	}
	// Dispatch proof: the zero ChatHandler fails closed with 503
	// policy_unavailable (nil repo) — a response only the engine writes, so
	// seeing it proves the turn passed every gate this handler owns.
	call := func() (int, bool) {
		body := `{"model":"gpt-4o","messages":[{"role":"user","content":"hi"}],"keyId":"key-cap"}`
		req := httptest.NewRequest(http.MethodPost, "/api/playground/chat", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.HandlePlaygroundChat(rec, req)
		reached := rec.Code == http.StatusServiceUnavailable && strings.Contains(rec.Body.String(), "policy_unavailable")
		return rec.Code, reached
	}

	if code, reached := call(); !reached {
		t.Fatalf("first turn: want dispatch to ChatH (503 policy_unavailable), got status %d", code)
	}
	if code, reached := call(); reached || code != http.StatusTooManyRequests {
		t.Fatalf("second turn at cap: status = %d, reached ChatH = %v; want 429 without dispatch", code, reached)
	}
}

// A malformed expiry stamp never expires, matching the engine contract in
// middleware.apiKeyExpired: only a restore or hand edit can produce one, and
// failing closed would lock out a key that was sold as valid.
func TestHandlePlaygroundChat_MalformedExpiryNeverExpires(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()

	if err := repo.CreateApiKey("key-malformed", "sk-mal-1", "malformed-key", ""); err != nil {
		t.Fatalf("CreateApiKey: %v", err)
	}
	if _, err := repo.RawDB().Exec("UPDATE apiKeys SET expiresAt = 'not-a-date' WHERE id = ?", "key-malformed"); err != nil {
		t.Fatalf("set expiresAt: %v", err)
	}

	h := &DashboardHandler{Repo: repo, ChatH: &chat.ChatHandler{}}
	body := `{"model":"gpt-4o","messages":[{"role":"user","content":"hi"}],"keyId":"key-malformed"}`
	req := httptest.NewRequest(http.MethodPost, "/api/playground/chat", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.HandlePlaygroundChat(rec, req)
	// Dispatch proof: the zero ChatHandler's fail-closed 503 (see cap test).
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "policy_unavailable") {
		t.Fatalf("malformed expiry: want dispatch to ChatH, got status %d body %s", rec.Code, rec.Body.String())
	}
}
