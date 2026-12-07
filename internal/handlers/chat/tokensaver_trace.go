// 9RouterX — ported & modified by https://github.com/yanstd888/ — https://t.me/aiclub_id
package chat

import (
	"context"
	"sync"
)

// This file carries the per-request token-saver TRACE: an ordered record of
// which token-saver tools actually acted on this request (compressed,
// injected, or — for the caveman bypass and the injection guard — evaluated
// and acted on the content). applyTokenSavers appends as it goes; the usage
// logger reads the finished trace into the request detail payload under
// "tokenSaver". No prompt text is ever recorded. A request that never
// installed a trace (or installed one nothing acted into) records nothing,
// so default-OFF rows stay byte-identical.

type tokenSaverTraceCtxKey struct{}

// tokenSaverTraceEntry is one recorded effect. Level/Detail/Saved* are
// populated only where the tool has something meaningful to report.
type tokenSaverTraceEntry struct {
	Tool         string `json:"tool"`
	Level        string `json:"level,omitempty"`
	Detail       string `json:"detail,omitempty"`
	SavedTokens  int    `json:"savedTokens,omitempty"`
	SavedPercent int    `json:"savedPercent,omitempty"`
}

// tokenSaverTrace accumulates entries for one request. Normally one goroutine
// appends and reads; the mutex covers the fusion panel, where a leg's trace can
// be appended while the collector reads it.
type tokenSaverTrace struct {
	mu      sync.Mutex
	entries []tokenSaverTraceEntry
}

func (tr *tokenSaverTrace) add(e tokenSaverTraceEntry) {
	if tr == nil {
		return
	}
	tr.mu.Lock()
	defer tr.mu.Unlock()
	tr.entries = append(tr.entries, e)
}

func (tr *tokenSaverTrace) Empty() bool {
	if tr == nil {
		return true
	}
	tr.mu.Lock()
	defer tr.mu.Unlock()
	return len(tr.entries) == 0
}

// snapshot returns a copy so a later append cannot mutate a payload already
// handed to the logger.
func (tr *tokenSaverTrace) snapshot() []tokenSaverTraceEntry {
	if tr == nil {
		return nil
	}
	tr.mu.Lock()
	defer tr.mu.Unlock()
	if len(tr.entries) == 0 {
		return nil
	}
	out := make([]tokenSaverTraceEntry, len(tr.entries))
	copy(out, tr.entries)
	return out
}

// withTokenSaverTrace installs a fresh trace on ctx and returns it for the
// caller's convenience (tests).
func withTokenSaverTrace(ctx context.Context) (context.Context, *tokenSaverTrace) {
	tr := &tokenSaverTrace{}
	return context.WithValue(ctx, tokenSaverTraceCtxKey{}, tr), tr
}

// tokenSaverTraceFrom returns the request's trace, or nil when none was
// installed — the common case for code paths built before this tracing.
func tokenSaverTraceFrom(ctx context.Context) *tokenSaverTrace {
	if ctx == nil {
		return nil
	}
	tr, _ := ctx.Value(tokenSaverTraceCtxKey{}).(*tokenSaverTrace)
	return tr
}
