// 9RouterX — ported & modified by https://github.com/yanstd888/ — https://t.me/aiclub_id
package shared

import (
	"testing"

	"9routerx/proxy/internal/db"
)

// tokensaver_override_test.go pins the per-key override resolver (TASK-3):
// a key's raw TokenSaver string is a COMPLETE override map for the tools it
// names, leaves absent tools off, and never mutates the global config it
// reads from. The shared-state tools (semanticCache, headroom) are
// enable-only — an override may turn them on for a key but may not move the
// shared capacity or endpoint the operator set globally.

func TestResolveTokenSaverOverride(t *testing.T) {
	global := NewTokenSaverConfig(false, false, false)
	global.SetAntislopLevel("full")
	global.SetInjectionGuard(false)
	global.SetSemanticCache(true)
	global.SetRTK(true)

	t.Run("empty_or_whitespace_returns_global_unchanged", func(t *testing.T) {
		for _, raw := range []string{"", "   ", "\n\t "} {
			eff, err := ResolveTokenSaverOverride(global, raw)
			if err != nil {
				t.Fatalf("ResolveTokenSaverOverride(%q): %v", raw, err)
			}
			if eff != global {
				t.Fatalf("raw %q: want the global config pointer back, got a new one", raw)
			}
			if !eff.RTKEnabled() {
				t.Errorf("RTK want on (global), got off")
			}
			if eff.AntislopLevel() != "full" {
				t.Errorf("antislop want full (global), got %q", eff.AntislopLevel())
			}
		}
	})

	t.Run("configured_tool_replaces_full_parameter_set", func(t *testing.T) {
		raw := `{"caveman":{"enabled":true,"level":"lite","language":"id"}}`
		eff, err := ResolveTokenSaverOverride(global, raw)
		if err != nil {
			t.Fatalf("ResolveTokenSaverOverride: %v", err)
		}
		if !eff.CavemanEnabled() {
			t.Fatalf("caveman want on")
		}
		if got := eff.CavemanLevel(); got != "lite" {
			t.Errorf("caveman level = %q, want lite", got)
		}
		if got := eff.CavemanLanguage(); got != "id" {
			t.Errorf("caveman language = %q, want id", got)
		}
	})

	t.Run("rtk_override_supplies_its_own_full_config", func(t *testing.T) {
		raw := `{"rtk":{"enabled":true,"mode":"aggressive","intensity":"deep","maxLines":50,"deduplicate":false,"categories":{"git":true}}}`
		eff, err := ResolveTokenSaverOverride(global, raw)
		if err != nil {
			t.Fatalf("ResolveTokenSaverOverride: %v", err)
		}
		if !eff.RTKEnabled() {
			t.Fatalf("rtk want on")
		}
		cfg := eff.RTKConfig()
		if cfg.Mode != "aggressive" {
			t.Errorf("rtk mode = %q, want aggressive", cfg.Mode)
		}
		if cfg.Intensity != "deep" {
			t.Errorf("rtk intensity = %q, want deep", cfg.Intensity)
		}
		if cfg.MaxLines != 50 {
			t.Errorf("rtk maxLines = %d, want 50", cfg.MaxLines)
		}
		if cfg.Deduplicate {
			t.Errorf("rtk deduplicate = true, want false")
		}
		if !cfg.Categories["git"] || len(cfg.Categories) != 1 {
			t.Errorf("rtk categories = %v, want only git", cfg.Categories)
		}
	})

	t.Run("explicit_enabled_false_disables_globally_enabled_tool", func(t *testing.T) {
		raw := `{"rtk":{"enabled":false}}`
		eff, err := ResolveTokenSaverOverride(global, raw)
		if err != nil {
			t.Fatalf("ResolveTokenSaverOverride: %v", err)
		}
		if eff.RTKEnabled() {
			t.Fatalf("rtk want off via enabled:false, got on")
		}
	})

	t.Run("resolver_is_pure_global_not_mutated", func(t *testing.T) {
		raw := `{"rtk":{"enabled":true,"mode":"aggressive"},"antislop":{"level":"ultra"}}`
		if _, err := ResolveTokenSaverOverride(global, raw); err != nil {
			t.Fatalf("ResolveTokenSaverOverride: %v", err)
		}
		if global.RTKConfig().Mode != "simple" {
			t.Errorf("global rtk mode mutated to %q, want simple", global.RTKConfig().Mode)
		}
		if global.AntislopLevel() != "full" {
			t.Errorf("global antislop mutated to %q, want full", global.AntislopLevel())
		}
	})

	t.Run("absent_tool_in_nonempty_override_is_off", func(t *testing.T) {
		raw := `{"caveman":{"enabled":true}}`
		eff, err := ResolveTokenSaverOverride(global, raw)
		if err != nil {
			t.Fatalf("ResolveTokenSaverOverride: %v", err)
		}
		if eff.RTKEnabled() {
			t.Errorf("rtk absent from override: want off, got on (global leaked in)")
		}
		if !eff.CavemanEnabled() {
			t.Errorf("caveman want on")
		}
	})

	t.Run("semantic_cache_is_enable_only_keeps_shared_ttl", func(t *testing.T) {
		raw := `{"semanticCache":{"enabled":true}}`
		eff, err := ResolveTokenSaverOverride(global, raw)
		if err != nil {
			t.Fatalf("ResolveTokenSaverOverride: %v", err)
		}
		if !eff.SemanticCacheEnabled() {
			t.Errorf("semanticCache want on")
		}
		if got, want := eff.SemanticCacheTTL(), global.SemanticCacheTTL(); got != want {
			t.Errorf("semanticCache ttl = %d, want shared global %d", got, want)
		}
		if got, want := eff.SemanticCacheMaxEntries(), global.SemanticCacheMaxEntries(); got != want {
			t.Errorf("semanticCache maxEntries = %d, want shared global %d", got, want)
		}
	})

	t.Run("headroom_is_enable_only_keeps_shared_endpoint", func(t *testing.T) {
		global.UpdateFromSettings(&db.SettingsData{HeadroomEnabled: true, HeadroomUrl: "http://127.0.0.1:9999", HeadroomTimeoutMs: 5000})
		url, timeout := global.HeadroomEndpoint()
		raw := `{"headroom":{"enabled":true}}`
		eff, err := ResolveTokenSaverOverride(global, raw)
		if err != nil {
			t.Fatalf("ResolveTokenSaverOverride: %v", err)
		}
		if !eff.HeadroomEnabled() {
			t.Errorf("headroom want on")
		}
		gotURL, gotTimeout := eff.HeadroomEndpoint()
		if gotURL != url || gotTimeout != timeout {
			t.Errorf("headroom endpoint = (%q,%d), want shared global (%q,%d)", gotURL, gotTimeout, url, timeout)
		}
	})

	t.Run("invalid_json_returns_error_and_global", func(t *testing.T) {
		eff, err := ResolveTokenSaverOverride(global, `{not json`)
		if err == nil {
			t.Fatalf("want error for malformed override, got nil")
		}
		if eff != global {
			t.Errorf("want global back on error, got a new config")
		}
	})

	t.Run("unknown_tool_key_is_ignored", func(t *testing.T) {
		raw := `{"caveman":{"enabled":true},"notATool":{"enabled":true}}`
		eff, err := ResolveTokenSaverOverride(global, raw)
		if err != nil {
			t.Fatalf("ResolveTokenSaverOverride: %v", err)
		}
		if !eff.CavemanEnabled() {
			t.Errorf("caveman want on")
		}
	})

	t.Run("injection_guard_toggles_per_key", func(t *testing.T) {
		global.SetInjectionGuard(false)
		eff, err := ResolveTokenSaverOverride(global, `{"injectionGuard":{"enabled":true}}`)
		if err != nil {
			t.Fatalf("ResolveTokenSaverOverride: %v", err)
		}
		if !eff.InjectionGuardEnabled() {
			t.Errorf("injectionGuard want on for key, got off")
		}
	})

	t.Run("system_prompt_override_replaces_global", func(t *testing.T) {
		raw := `{"systemPrompt":{"enabled":true,"prefix":"P-","suffix":"-S"}}`
		eff, err := ResolveTokenSaverOverride(global, raw)
		if err != nil {
			t.Fatalf("ResolveTokenSaverOverride: %v", err)
		}
		if !eff.SystemPromptEnabled() || eff.SystemPromptPrefix() != "P-" || eff.SystemPromptSuffix() != "-S" {
			t.Errorf("systemPrompt = (%v,%q,%q), want (true,P-,-S)", eff.SystemPromptEnabled(), eff.SystemPromptPrefix(), eff.SystemPromptSuffix())
		}
	})

	t.Run("ponytail_adhd_levels_resolve", func(t *testing.T) {
		raw := `{"ponytail":{"enabled":true,"level":"ultra"},"adhd":{"enabled":true,"level":"lite"}}`
		eff, err := ResolveTokenSaverOverride(global, raw)
		if err != nil {
			t.Fatalf("ResolveTokenSaverOverride: %v", err)
		}
		if !eff.PonytailEnabled() || eff.PonytailLevel() != "ultra" {
			t.Errorf("ponytail = (%v,%q), want (true,ultra)", eff.PonytailEnabled(), eff.PonytailLevel())
		}
		if !eff.ADHDEnabled() || eff.ADHDLevel() != "lite" {
			t.Errorf("adhd = (%v,%q), want (true,lite)", eff.ADHDEnabled(), eff.ADHDLevel())
		}
	})
}

