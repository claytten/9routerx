//go:build integration
// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package integration

import (
	"testing"
)

// TestModelInventoryEndpoint pins the Models page read on the production
// router: a seeded disabledModels row must surface as disabled:true, a toggle
// through the disabled endpoint must flip it on a re-read, and the read must
// not dial the provider — the inventory is a pure view, not a fetch.
func TestModelInventoryEndpoint(t *testing.T) {
	env, upstream := newProviderEnv(t)
	// requireLogin is on by default and the inventory is a dashboard route, so
	// an unauthenticated local read is refused. A model the gateway serves to
	// any local caller is one the local dashboard may read too.
	if err := env.Repo.UpdateSettingsRaw(map[string]any{"requireLogin": false}); err != nil {
		t.Fatalf("disable requireLogin: %v", err)
	}

	// Seed the disabledModels row the provider detail page writes under the
	// storage alias "ds", then read it back through the aggregate endpoint.
	if err := env.Repo.SetKV("disabledModels", "ds", `["deepseek-chat"]`); err != nil {
		t.Fatalf("seed disabledModels: %v", err)
	}

	disabled := func(t *testing.T) bool {
		t.Helper()
		rec := env.Get(t, "/api/models/inventory", WithoutAPIKey())
		if rec.Status != 200 {
			t.Fatalf("GET /api/models/inventory: status %d, body %s", rec.Status, truncate(rec.Body))
		}
		var out struct {
			Providers []struct {
				Provider string `json:"provider"`
				Models   []struct {
					ID       string `json:"id"`
					Disabled bool   `json:"disabled"`
				} `json:"models"`
			} `json:"providers"`
		}
		rec.Decode(t, &out)
		for _, p := range out.Providers {
			if p.Provider != "ds" {
				continue
			}
			for _, m := range p.Models {
				if m.ID == "deepseek-chat" {
					return m.Disabled
				}
			}
			t.Fatalf("seeded model deepseek-chat missing from provider ds: %+v", p.Models)
		}
		t.Fatalf("provider ds missing from inventory: %+v", out.Providers)
		return false
	}

	if !disabled(t) {
		t.Errorf("deepseek-chat must read back disabled after seeding the row")
	}

	// Re-enabling clears the id, so a re-read reports it enabled.
	env.Put(t, "/api/models/disabled/ds", []string{}, WithoutAPIKey())
	if disabled(t) {
		t.Errorf("deepseek-chat must read back enabled after clearing the row")
	}

	// Disabling again flips it back, so a toggle here edits the one list both
	// views read.
	env.Put(t, "/api/models/disabled/ds", []string{"deepseek-chat"}, WithoutAPIKey())
	if !disabled(t) {
		t.Errorf("deepseek-chat must read back disabled after re-seeding the row")
	}

	// The inventory is read-only: it serves from the static catalog / cache and
	// must never fetch. Every dial the fake upstream saw so far came from a
	// real completion request, and this test issued none.
	if n := upstream.Count(); n != 0 {
		t.Errorf("GET /api/models/inventory must not dial the provider, saw %d upstream request(s)", n)
	}
}
