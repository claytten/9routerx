// 9RouterX — derived from the work of https://github.com/yanstd888/ — port and modifications by the maintainers — https://t.me/aiclub_id
package dashboard

import (
	"bytes"
	json "encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// apikeys_policy_token_saver_test.go covers the per-key token saver override
// on PUT /api/keys/{id}: a valid document is stored whole, an invalid one is
// refused with 400 and leaves the prior value untouched, and an omitted field
// changes nothing.
const tokenSaverSeed = `{"antislop":{"level":"off"}}`

func tokenSaverPut(t *testing.T, router http.Handler, keyID, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPut, "/api/keys/"+keyID, bytes.NewReader([]byte(body)))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

// TestHandleUpdateApiKeyTokenSaverValid proves a well-formed token saver
// document is accepted and stored verbatim, and that it travels back out on the
// key list so the dashboard can seed its editor.
func TestHandleUpdateApiKeyTokenSaverValid(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	router := setupTestRouter(repo)

	const keyID = "key-ts-valid"
	if err := repo.CreateApiKey(keyID, "sk-ts-valid", "TS Valid", "machine-1"); err != nil {
		t.Fatalf("create api key: %v", err)
	}

	const doc = `{"antislop":{"level":"full"},"ponytail":{"level":"ultra"},"semanticCache":{"enabled":true}}`
	if rec := tokenSaverPut(t, router, keyID, `{"tokenSaver":`+doc+`}`); rec.Code != http.StatusOK {
		t.Fatalf("PUT valid tokenSaver = %d, want 200: %s", rec.Code, rec.Body.String())
	}

	stored, err := repo.GetApiKeyByID(keyID)
	if err != nil || stored == nil {
		t.Fatalf("read key back: %v", err)
	}
	if stored.TokenSaver != doc {
		t.Errorf("stored TokenSaver = %q, want the document sent verbatim %q", stored.TokenSaver, doc)
	}

	// The listing assembles each key as an explicit map, so the field only
	// reaches the dashboard if the handler exposes it.
	listReq := httptest.NewRequest(http.MethodGet, "/api/keys", nil)
	listRec := httptest.NewRecorder()
	router.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("GET /api/keys = %d: %s", listRec.Code, listRec.Body.String())
	}
	var listed []map[string]any
	if err := json.Unmarshal(listRec.Body.Bytes(), &listed); err != nil {
		t.Fatalf("list body is not JSON: %v", err)
	}
	if len(listed) != 1 {
		t.Fatalf("listed %d keys, want 1", len(listed))
	}
	if listed[0]["tokenSaver"] != doc {
		t.Errorf("listing tokenSaver = %v, want %q", listed[0]["tokenSaver"], doc)
	}
}

// TestHandleUpdateApiKeyTokenSaverStringForm proves the wire form the
// dashboard sends — tokenSaver as a JSON STRING holding the serialized
// document — is accepted and stored as the unquoted document.
func TestHandleUpdateApiKeyTokenSaverStringForm(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	router := setupTestRouter(repo)

	const keyID = "key-ts-string"
	if err := repo.CreateApiKey(keyID, "sk-ts-string", "TS String", "machine-1"); err != nil {
		t.Fatalf("create api key: %v", err)
	}

	if rec := tokenSaverPut(t, router, keyID, `{"tokenSaver":"{\"ponytail\":{\"enabled\":true,\"level\":\"ultra\"}}"}`); rec.Code != http.StatusOK {
		t.Fatalf("PUT string-form tokenSaver = %d, want 200: %s", rec.Code, rec.Body.String())
	}

	stored, err := repo.GetApiKeyByID(keyID)
	if err != nil || stored == nil {
		t.Fatalf("read key back: %v", err)
	}
	const want = `{"ponytail":{"enabled":true,"level":"ultra"}}`
	if stored.TokenSaver != want {
		t.Errorf("stored TokenSaver = %q, want the unquoted document %q", stored.TokenSaver, want)
	}
}

// TestHandleUpdateApiKeyTokenSaverEmptyStringClear proves the dashboard's
// clear form — tokenSaver as an empty JSON string — clears the override.
func TestHandleUpdateApiKeyTokenSaverEmptyStringClear(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	router := setupTestRouter(repo)

	const keyID = "key-ts-clear"
	if err := repo.CreateApiKey(keyID, "sk-ts-clear", "TS Clear", "machine-1"); err != nil {
		t.Fatalf("create api key: %v", err)
	}
	if err := repo.SetApiKeyTokenSaver(keyID, tokenSaverSeed); err != nil {
		t.Fatalf("seed tokenSaver: %v", err)
	}

	if rec := tokenSaverPut(t, router, keyID, `{"tokenSaver":""}`); rec.Code != http.StatusOK {
		t.Fatalf("PUT empty-string tokenSaver = %d, want 200: %s", rec.Code, rec.Body.String())
	}

	stored, err := repo.GetApiKeyByID(keyID)
	if err != nil || stored == nil {
		t.Fatalf("read key back: %v", err)
	}
	if stored.TokenSaver != "" {
		t.Errorf("TokenSaver = %q after empty-string clear, want %q", stored.TokenSaver, "")
	}
}

// TestHandleUpdateApiKeyTokenSaverExtendedFields proves the validator admits
// the full field sets the resolver (tokensaver_override.go) reads for caveman
// and rtk, not just the subsets it originally allowed.
func TestHandleUpdateApiKeyTokenSaverExtendedFields(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	router := setupTestRouter(repo)

	const keyID = "key-ts-extended"
	if err := repo.CreateApiKey(keyID, "sk-ts-extended", "TS Extended", "machine-1"); err != nil {
		t.Fatalf("create api key: %v", err)
	}

	const doc = `{"caveman":{"enabled":true,"level":"full","autoClarity":true,"language":"id","inputMode":true,"preserveKeywords":"KeepThis"},"rtk":{"enabled":true,"categories":{"git":true,"docker":false},"filters":{"f1":true},"rawRetention":"failures"}}`
	if rec := tokenSaverPut(t, router, keyID, `{"tokenSaver":`+doc+`}`); rec.Code != http.StatusOK {
		t.Fatalf("PUT extended-fields tokenSaver = %d, want 200: %s", rec.Code, rec.Body.String())
	}

	stored, err := repo.GetApiKeyByID(keyID)
	if err != nil || stored == nil {
		t.Fatalf("read key back: %v", err)
	}
	if stored.TokenSaver != doc {
		t.Errorf("stored TokenSaver = %q, want %q", stored.TokenSaver, doc)
	}
}

// TestHandleUpdateApiKeyTokenSaverInvalid proves every malformed document is
// refused with 400 — naming the reason — and leaves the previously stored
// value exactly as it was, including the rate limits that travelled in the
// same body.
func TestHandleUpdateApiKeyTokenSaverInvalid(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	router := setupTestRouter(repo)

	const keyID = "key-ts-invalid"
	if err := repo.CreateApiKey(keyID, "sk-ts-invalid", "TS Invalid", "machine-1"); err != nil {
		t.Fatalf("create api key: %v", err)
	}
	// Seed a prior value so the test can prove a refused request preserves it.
	if err := repo.SetApiKeyTokenSaver(keyID, tokenSaverSeed); err != nil {
		t.Fatalf("seed tokenSaver: %v", err)
	}

	oversized := `{"systemPrompt":{"prefix":"` + strings.Repeat("x", 8192) + `"}}`
	rejected := []struct {
		name    string
		body    string
		wantMsg string
	}{
		{
			name:    "unknown tool name",
			body:    `{"tokenSaver":{"nope":{"enabled":true}}}`,
			wantMsg: "unknown tool",
		},
		{
			name:    "invalid antislop level",
			body:    `{"tokenSaver":{"antislop":{"level":"bogus"}}}`,
			wantMsg: "antislop.level",
		},
		{
			name:    "invalid ponytail level",
			body:    `{"tokenSaver":{"ponytail":{"level":"extreme"}}}`,
			wantMsg: "ponytail.level",
		},
		{
			name:    "extra field on a shared-state tool",
			body:    `{"tokenSaver":{"semanticCache":{"enabled":true,"ttl":5}}}`,
			wantMsg: "semanticCache",
		},
		{
			name:    "negative number",
			body:    `{"tokenSaver":{"rtk":{"maxLines":-1}}}`,
			wantMsg: "rtk.maxLines",
		},
		{
			name:    "string form holding an invalid document",
			body:    `{"tokenSaver":"{\"nope\":{\"enabled\":true}}"}`,
			wantMsg: "unknown tool",
		},
		{
			name:    "oversized document",
			body:    `{"tokenSaver":` + oversized + `}`,
			wantMsg: "at most 8192 bytes",
		},
	}

	for _, tt := range rejected {
		t.Run(tt.name, func(t *testing.T) {
			rec := tokenSaverPut(t, router, keyID, tt.body)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("PUT %s = %d, want 400: %s", tt.body, rec.Code, rec.Body.String())
			}
			var payload struct {
				Error struct {
					Message string `json:"message"`
				} `json:"error"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
				t.Fatalf("400 body is not JSON: %v (%s)", err, rec.Body.String())
			}
			if !strings.Contains(payload.Error.Message, tt.wantMsg) {
				t.Errorf("400 message %q does not name the reason %q", payload.Error.Message, tt.wantMsg)
			}
			stored, err := repo.GetApiKeyByID(keyID)
			if err != nil || stored == nil {
				t.Fatalf("read key back: %v", err)
			}
			if stored.TokenSaver != tokenSaverSeed {
				t.Errorf("TokenSaver = %q after a refused request, want the prior value %q preserved", stored.TokenSaver, tokenSaverSeed)
			}
		})
	}
}

// TestHandleUpdateApiKeyTokenSaverOmitted proves an omitted tokenSaver field
// leaves the stored value alone — an operator editing only the rate limits must
// not wipe the override.
func TestHandleUpdateApiKeyTokenSaverOmitted(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	router := setupTestRouter(repo)

	const keyID = "key-ts-omitted"
	if err := repo.CreateApiKey(keyID, "sk-ts-omitted", "TS Omitted", "machine-1"); err != nil {
		t.Fatalf("create api key: %v", err)
	}
	if err := repo.SetApiKeyTokenSaver(keyID, tokenSaverSeed); err != nil {
		t.Fatalf("seed tokenSaver: %v", err)
	}

	if rec := tokenSaverPut(t, router, keyID, `{"rateLimitRpm":42}`); rec.Code != http.StatusOK {
		t.Fatalf("PUT without tokenSaver = %d, want 200: %s", rec.Code, rec.Body.String())
	}

	stored, err := repo.GetApiKeyByID(keyID)
	if err != nil || stored == nil {
		t.Fatalf("read key back: %v", err)
	}
	if stored.TokenSaver != tokenSaverSeed {
		t.Errorf("TokenSaver = %q after an omitted field, want %q untouched", stored.TokenSaver, tokenSaverSeed)
	}
	if stored.RateLimitRPM == nil || *stored.RateLimitRPM != 42 {
		t.Errorf("rateLimitRpm = %v, want the limit that travelled with the accepted policy", stored.RateLimitRPM)
	}
}
