// 9RouterX — ported & modified by https://github.com/yanstd888/ — https://t.me/aiclub_id
package chat

import (
	"context"

	"9routerx/proxy/internal/handlers/shared"
	"9routerx/proxy/internal/log"
	"9routerx/proxy/internal/models"
)

// This file carries the per-request EFFECTIVE token-saver settings: the
// settings resolved from the authenticated key's override document, resolved
// once per request and stashed on the context so every consumer downstream
// (applyTokenSavers, the semantic-cache gates) reads the same value without
// each one re-deriving it. The global config stays the fallback for a request
// with no override, which is the default-OFF byte-identical path.

type tokenSaverCtxKey struct{}

// withEffectiveTokenSaver stashes the resolved config for this request. It
// also installs the per-request token-saver trace (once) at the same sites,
// so every entry point that resolves effective settings starts tracing and
// both the success and failure usage loggers can read the finished trace.
func withEffectiveTokenSaver(ctx context.Context, cfg *shared.TokenSaverConfig) context.Context {
	if tokenSaverTraceFrom(ctx) == nil {
		ctx, _ = withTokenSaverTrace(ctx)
	}
	return context.WithValue(ctx, tokenSaverCtxKey{}, cfg)
}

// effectiveTokenSaver returns the per-request settings. A request that never
// stashed one (no authenticated key, or a key with no override) falls back to
// the handler's global config; nil when the handler has no config at all, so
// the early-out in applyTokenSavers keeps its original meaning.
func (h *ChatHandler) effectiveTokenSaver(ctx context.Context) *shared.TokenSaverConfig {
	if cfg, ok := ctx.Value(tokenSaverCtxKey{}).(*shared.TokenSaverConfig); ok && cfg != nil {
		return cfg
	}
	return h.TokenSaver
}

// semanticCacheRequestActive reports whether the semantic cache may serve or
// store this request: the cache object's own switch (the global one) OR a key
// override that turns it on. The effective-config value is nil-safe, so an
// older handler constructed without a token-saver config keeps working.
func (h *ChatHandler) semanticCacheRequestActive(ctx context.Context) bool {
	if h.SemanticCache == nil {
		return false
	}
	if h.SemanticCache.Enabled() {
		return true
	}
	ts := h.effectiveTokenSaver(ctx)
	return ts != nil && ts.SemanticCacheEnabled()
}

// resolveTokenSaverFor returns the effective config for the key authenticated
// on this request: the key's override document resolved against the global,
// or the global unchanged when there is no key or the key carries none.
// It never touches the database — the override rides on the key object the
// auth middleware already loaded.
func (h *ChatHandler) resolveTokenSaverFor(ctx context.Context) *shared.TokenSaverConfig {
	global := h.TokenSaver
	if global == nil {
		return nil
	}
	key := requestKeyFromContext(ctx)
	if key == nil {
		return global
	}
	eff, err := shared.ResolveTokenSaverOverride(global, keyTokenSaverOverride(key))
	if err != nil {
		log.Warn("token_saver", "invalid per-key override, using global", "err", err.Error())
		return global
	}
	return eff
}

// keyTokenSaverOverride returns the raw override document carried by an
// authenticated key (models.APIKey.TokenSaver, written by TASK-1's dashboard
// path). "" means "inherit the global config". This function is the only place
// the resolver touches the key object, so the field read stays one line.
func keyTokenSaverOverride(key *models.APIKey) string {
	if key == nil {
		return ""
	}
	return key.TokenSaver
}
