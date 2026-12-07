## Added
- Per-API-key Token Saver overrides. Each key can carry its own `tokenSaver` JSON that overrides the global Token Saver settings for that key's requests; an empty value inherits the global settings.
- The API-key policy modal now edits all ten Token Saver tools (RTK, Caveman, Ponytail, ADHD, Antislop, System Prompt, Rea Allow, Injection Guard, Semantic Cache, Headroom) per key, with a clear action to fall back to global.
- The Token Saver dashboard gains bulk key targeting (apply a tool's setting to all active keys, or to selected keys with explicit off for the rest) and a per-tool eye control listing the keys that have that tool enabled.

## Changed
- Semantic Cache and Headroom are per-key enable-only because their store and process are shared; other tools support their full parameter set per key.
- Per-key settings are resolved from the already-authenticated key with no extra database reads on the request path.

## Verification
- DB round-trip and legacy-schema reads: `TestApiKeyTokenSaverRoundTrip`, `TestApiKeyTokenSaverLegacySchemaRead`.
- Handler validation (unknown tool, bad enum, oversized JSON, shared-tool extra field, negative number, omission): `TestHandleUpdateApiKeyTokenSaver{Valid,Invalid,Omitted}`.
- Runtime resolution without extra reads: `internal/handlers/shared/tokensaver_override_test.go`, `internal/handlers/chat/tokensaver_effective_test.go`.
- End to end: `TestPerKeyTokenSaverOverridesGlobal` (integration) — a key with a Caveman override reaches upstream with the Caveman marker, a key inheriting global does not.
- Frontend logic: `tokenSaverConfig.test.ts`, `tokenSaverTargeting.test.ts` (25 tests).
- Gates: `go test ./...`, `make test-integration`, `go vet ./...`, `bun run build`, `bun run ratchet:svelte` (63 = baseline), `bunx oxlint --deny-warnings`.
