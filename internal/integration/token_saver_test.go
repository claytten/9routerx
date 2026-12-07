//go:build integration

// 9RouterX — ported & modified by https://github.com/yanstd888/ — https://t.me/aiclub_id
package integration

import (
	"context"
	json "encoding/json/v2"
	"net/http"
	"strings"
	"testing"
)

// TestPerKeyTokenSaverOverridesGlobal proves the per-API-key token saver
// override is applied at request time through the production router: a key
// carrying {"caveman":{"enabled":true,"level":"full"}} gets the caveman
// system prompt injected into the body the fake upstream receives, while a
// key with an empty tokenSaver inherits the global settings (harness default:
// caveman off) and its outbound body carries no marker. Both requests hit the
// same connection/upstream; only the presenting key's override varies.
func TestPerKeyTokenSaverOverridesGlobal(t *testing.T) {
	env, upstream := newProviderEnv(t)

	// Key A: per-key override enables caveman at level full. Created and
	// configured before its first authenticated request, so no auth-cache
	// entry can hold a tokenSaver-less copy of the row.
	const overrideKey = "sk-tokensaver-override"
	if err := env.Repo.CreateApiKey("tokensaver-override-key", overrideKey, "TokenSaver Override", "tokensaver-machine"); err != nil {
		t.Fatalf("create override key: %v", err)
	}
	if err := env.Repo.SetApiKeyTokenSaver("tokensaver-override-key", `{"caveman":{"enabled":true,"level":"full"}}`); err != nil {
		t.Fatalf("set override key tokenSaver: %v", err)
	}

	// Key B: empty tokenSaver — inherits the global config (caveman off).
	const plainKey = "sk-tokensaver-plain"
	if err := env.Repo.CreateApiKey("tokensaver-plain-key", plainKey, "TokenSaver Plain", "tokensaver-machine"); err != nil {
		t.Fatalf("create plain key: %v", err)
	}

	resA := env.Post(t, "/v1/chat/completions", ChatBody("deepseek/deepseek-chat", false), WithAPIKey(overrideKey))
	if resA.Status != http.StatusOK {
		t.Fatalf("override key POST = %d, want 200 (body: %s)", resA.Status, truncate(resA.Body))
	}
	bodyA := upstream.Last(t).Body
	if !strings.Contains(string(bodyA), "terse caveman") {
		t.Fatalf("override key upstream body missing caveman marker:\n%s", truncate(bodyA))
	}

	resB := env.Post(t, "/v1/chat/completions", ChatBody("deepseek/deepseek-chat", false), WithAPIKey(plainKey))
	if resB.Status != http.StatusOK {
		t.Fatalf("plain key POST = %d, want 200 (body: %s)", resB.Status, truncate(resB.Body))
	}
	bodyB := upstream.Last(t).Body
	if strings.Contains(string(bodyB), "terse caveman") {
		t.Fatalf("plain key upstream body carries caveman marker, want global (off) inherited:\n%s", truncate(bodyB))
	}

	if got := upstream.Count(); got != 2 {
		t.Fatalf("upstream received %d requests, want 2 (both keys, same connection)", got)
	}

	// The override request's stored detail carries the token-saver trace that
	// acted on it; the plain key's detail (global savers off) carries none.
	// The two requests share a connection and the stored apiKey is the
	// upstream one, so rows are bound by count: exactly these two rows, and
	// exactly one carries a caveman entry while the other stays trace-free.
	details, total, err := env.Repo.GetRequestDetailsPaged(context.Background(), 10, 0, "")
	if err != nil {
		t.Fatalf("read request details: %v", err)
	}
	if total != 2 || len(details) != 2 {
		t.Fatalf("request details = %d rows (total %d), want exactly the 2 requests", len(details), total)
	}
	cavemanRows, traceFreeRows := 0, 0
	for _, row := range details {
		data, err := env.Repo.GetRequestDetailByID(row.ID)
		if err != nil {
			t.Fatalf("read request detail %s: %v", row.ID, err)
		}
		var payload struct {
			TokenSaver []struct {
				Tool string `json:"tool"`
			} `json:"tokenSaver"`
		}
		if err := json.Unmarshal([]byte(data), &payload); err != nil {
			t.Fatalf("unmarshal request detail %s: %v", row.ID, err)
		}
		if len(payload.TokenSaver) == 0 {
			traceFreeRows++
			continue
		}
		for _, e := range payload.TokenSaver {
			if e.Tool == "caveman" {
				cavemanRows++
			}
		}
	}
	if cavemanRows != 1 {
		t.Errorf("caveman trace entry appears in %d rows, want exactly 1 (the override request)", cavemanRows)
	}
	if traceFreeRows != 1 {
		t.Errorf("trace-free rows = %d, want exactly 1 (the plain request; default-OFF row must stay keyless)", traceFreeRows)
	}
}
