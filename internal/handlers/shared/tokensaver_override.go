// 9RouterX — ported & modified by https://github.com/yanstd888/ — https://t.me/aiclub_id
package shared

import (
	"fmt"
	"strings"

	fastjson "9routerx/proxy/internal/fastjson"
)

// This file resolves the per-key token-saver override: a key may carry a JSON
// document naming the savers it wants, and each named tool's FULL parameter
// set comes from that document rather than the operator's global defaults.
// A tool the document does not name is simply off for that key — the global
// default does not leak in, because a per-key override is a statement about
// what this key runs, not a diff against the operator's setup.
//
// Two tools are shared state, not per-request: the semantic cache (one store,
// one capacity shared by every key) and headroom (one endpoint every key
// compresses through). An override may turn them on for a key but may not
// move their capacity or endpoint — those stay whatever the operator set.

// tokenSaverOverride is the wire shape of a key's TokenSaver document. Every
// field is a pointer so "absent" and "present" stay distinguishable — the
// whole point of this format is that only the tools a key names are resolved.
type tokenSaverOverride struct {
	RTK            *rtkOverride            `json:"rtk,omitempty"`
	Caveman        *cavemanOverride        `json:"caveman,omitempty"`
	Ponytail       *ponytailOverride       `json:"ponytail,omitempty"`
	ADHD           *adhdOverride           `json:"adhd,omitempty"`
	Antislop       *antislopOverride       `json:"antislop,omitempty"`
	SystemPrompt   *systemPromptOverride   `json:"systemPrompt,omitempty"`
	REAAllow       *reaAllowOverride       `json:"reaAllow,omitempty"`
	InjectionGuard *injectionGuardOverride `json:"injectionGuard,omitempty"`
	SemanticCache  *enableOnlyOverride     `json:"semanticCache,omitempty"`
	Headroom       *enableOnlyOverride     `json:"headroom,omitempty"`
}

// enableOnly marks a tool whose override may only flip the switch. Capacity
// and endpoint fields are deliberately absent: they are shared across keys.
type enableOnlyOverride struct {
	Enabled bool `json:"enabled"`
}

type rtkOverride struct {
	Enabled      bool            `json:"enabled"`
	Mode         string          `json:"mode,omitempty"`
	Intensity    string          `json:"intensity,omitempty"`
	MaxLines     int             `json:"maxLines,omitempty"`
	MaxChars     int             `json:"maxChars,omitempty"`
	Deduplicate  bool            `json:"deduplicate"`
	Categories   map[string]bool `json:"categories,omitempty"`
	Filters      map[string]bool `json:"filters,omitempty"`
	RawRetention string          `json:"rawRetention,omitempty"`
}

type cavemanOverride struct {
	Enabled          bool   `json:"enabled"`
	Level            string `json:"level,omitempty"`
	AutoClarity      bool   `json:"autoClarity"`
	Language         string `json:"language,omitempty"`
	InputMode        bool   `json:"inputMode"`
	PreserveKeywords string `json:"preserveKeywords,omitempty"`
}

type ponytailOverride struct {
	Enabled bool   `json:"enabled"`
	Level   string `json:"level,omitempty"`
}

type adhdOverride struct {
	Enabled bool   `json:"enabled"`
	Level   string `json:"level,omitempty"`
}

type antislopOverride struct {
	// Level is the whole setting for antislop: off | lite | full | ultra.
	Level string `json:"level"`
}

type systemPromptOverride struct {
	Enabled bool   `json:"enabled"`
	Prefix  string `json:"prefix,omitempty"`
	Suffix  string `json:"suffix,omitempty"`
}

type reaAllowOverride struct {
	// The REA allow-list itself: this key may reach only these engineering
	// problem-solving scopes. An empty list is "nothing allowed"; validation
	// lives in the dashboard writer, so this struct only needs to carry it.
	Allow []string `json:"allow"`
}

type injectionGuardOverride struct {
	Enabled bool `json:"enabled"`
}

// ResolveTokenSaverOverride returns the effective config for one request: the
// operator's global config when the key carries no override document, and a
// fresh config carrying only the tools the document names otherwise.
//
// The global config is never mutated — a request for key A must not change
// what key B sees, so every override resolves into its own copy. On a
// malformed document the global is returned with the parse error; the caller
// fails closed to global behavior rather than guessing at a half-document.
func ResolveTokenSaverOverride(global *TokenSaverConfig, raw string) (*TokenSaverConfig, error) {
	if strings.TrimSpace(raw) == "" {
		return global, nil
	}
	var ov tokenSaverOverride
	if err := fastjson.Unmarshal([]byte(raw), &ov); err != nil {
		return global, fmt.Errorf("parse token saver override: %w", err)
	}
	// A fresh config starts every saver off, which is exactly the "absent
	// tool is off" default; each named tool then applies its own full set.
	eff := NewTokenSaverConfig(false, false, false)
	eff.mu.Lock()
	// Shared-state tools seed their shared capacity and endpoint from the
	// global, so an override can never resize or re-point a store every key
	// shares. Their on/off is enable-only: OR'd onto the global value by
	// applyOverride. headroom's switch is gated purely on the config flag and
	// must therefore carry the global value; semanticCache's on/off is also
	// decided at the call site (cache object OR key override).
	eff.semanticCacheEnabled = global.SemanticCacheEnabled()
	eff.semanticCacheTTL = global.SemanticCacheTTL()
	eff.semanticCacheMaxEntries = global.SemanticCacheMaxEntries()
	eff.headroomEnabled = global.HeadroomEnabled()
	eff.headroomURL, eff.headroomTimeoutMs = global.HeadroomEndpoint()
	eff.mu.Unlock()
	eff.applyOverride(&ov)
	return eff, nil
}

// applyOverride copies each named tool's parameters onto eff. Only the tools
// present in ov are touched, so anything absent stays off.
func (c *TokenSaverConfig) applyOverride(ov *tokenSaverOverride) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if ov.RTK != nil {
		c.rtkEnabled = ov.RTK.Enabled
		c.rtkMode = ov.RTK.Mode
		c.rtkIntensity = ov.RTK.Intensity
		c.rtkMaxLines = ov.RTK.MaxLines
		c.rtkMaxChars = ov.RTK.MaxChars
		c.rtkDeduplicate = ov.RTK.Deduplicate
		c.rtkCategories = ov.RTK.Categories
		c.rtkFilters = ov.RTK.Filters
		c.rtkRawRetention = ov.RTK.RawRetention
	}
	if ov.Caveman != nil {
		c.cavemanEnabled = ov.Caveman.Enabled
		c.cavemanLevel = ov.Caveman.Level
		c.cavemanAutoClarity = ov.Caveman.AutoClarity
		c.cavemanLanguage = ov.Caveman.Language
		c.cavemanInputMode = ov.Caveman.InputMode
		c.cavemanPreserveKeywords = ov.Caveman.PreserveKeywords
	}
	if ov.Ponytail != nil {
		c.ponytailEnabled = ov.Ponytail.Enabled
		c.ponytailLevel = ov.Ponytail.Level
	}
	if ov.ADHD != nil {
		c.adhdEnabled = ov.ADHD.Enabled
		c.adhdLevel = ov.ADHD.Level
	}
	if ov.Antislop != nil {
		c.antislopLevel = ov.Antislop.Level
	}
	if ov.SystemPrompt != nil {
		c.systemPromptEnabled = ov.SystemPrompt.Enabled
		c.systemPromptPrefix = ov.SystemPrompt.Prefix
		c.systemPromptSuffix = ov.SystemPrompt.Suffix
	}
	if ov.REAAllow != nil {
		c.reaAllowScopes = append([]string(nil), ov.REAAllow.Allow...)
	}
	if ov.InjectionGuard != nil {
		c.injectionGuardEnabled = ov.InjectionGuard.Enabled
	}
	// Shared-state tools: enable-only. The capacity fields (semanticCacheTTL,
	// semanticCacheMaxEntries) and the endpoint fields (headroomURL,
	// headroomTimeoutMs) keep the values ResolveTokenSaverOverride seeded from
	// the global — an override never resizes a store every key shares.
	if ov.SemanticCache != nil {
		// Enable-only: a key may turn the shared cache ON for itself, never
		// off, and never resize it.
		c.semanticCacheEnabled = c.semanticCacheEnabled || ov.SemanticCache.Enabled
	}
	if ov.Headroom != nil {
		c.headroomEnabled = c.headroomEnabled || ov.Headroom.Enabled
	}
}
