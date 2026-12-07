// 9RouterX — ported & modified by https://github.com/yanstd888/ — https://t.me/aiclub_id
package chat

import (
	"context"
	"strings"
	"testing"

	"9routerx/proxy/internal/middleware"
	"9routerx/proxy/internal/models"
)

// tokensaver_effective_test.go pins the handler wiring of the per-key override
// (TASK-3): a key whose TokenSaver document enables a saver the operator left
// off globally gets that saver applied to its own request, while a key with no
// document — and a request with no key at all — reads the operator's global
// config unchanged. The resolver's own semantics are unit tested in the shared
// package; this file proves the handler actually consults the key.

func TestApplyTokenSaversEffectivePerKeyOverride(t *testing.T) {
	const body = `{"messages":[{"role":"user","content":"hello world this is a long tool output"}]}`

	t.Run("key_override_enables_saver_global_left_off", func(t *testing.T) {
		h, cleanup := setupHandlerForForward(t)
		defer cleanup()
		if h.TokenSaver.CavemanEnabled() {
			t.Fatalf("setup: global caveman should be off")
		}
		h.TokenSaver.SetCaveman(false)
		ctx := context.WithValue(context.Background(), middleware.ApiKeyContextKey,
			&models.APIKey{ID: "k-override", TokenSaver: `{"caveman":{"enabled":true,"level":"full"}}`})
		ctx = withEffectiveTokenSaver(ctx, h.resolveTokenSaverFor(ctx))
		got, _, _, _ := h.applyTokenSavers(ctx, []byte(body), false)
		if !strings.Contains(string(got), "terse caveman") {
			t.Fatalf("body = %s, want the key's caveman prompt injected", got)
		}
	})

	t.Run("key_without_override_keeps_global_path", func(t *testing.T) {
		h, cleanup := setupHandlerForForward(t)
		defer cleanup()
		h.TokenSaver.SetCaveman(false)
		ctx := context.WithValue(context.Background(), middleware.ApiKeyContextKey,
			&models.APIKey{ID: "k-plain"})
		ctx = withEffectiveTokenSaver(ctx, h.resolveTokenSaverFor(ctx))
		got, _, _, _ := h.applyTokenSavers(ctx, []byte(body), false)
		if strings.Contains(string(got), "terse caveman") {
			t.Fatalf("body = %s, want untouched: no override, global caveman off", got)
		}
	})

	t.Run("no_key_falls_back_to_global", func(t *testing.T) {
		h, cleanup := setupHandlerForForward(t)
		defer cleanup()
		h.TokenSaver.SetCaveman(true)
		got, _, _, _ := h.applyTokenSavers(context.Background(), []byte(body), false)
		if !strings.Contains(string(got), "terse caveman") {
			t.Fatalf("body = %s, want the global caveman prompt for a keyless request", got)
		}
	})
}
