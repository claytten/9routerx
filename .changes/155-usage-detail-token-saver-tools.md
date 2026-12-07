## Added
- Usage > Details now records which Token Saver tools acted on a request. `applyTokenSavers` appends to a per-request trace only when a tool really did something: RTK compressed, caveman prompt injected, caveman input compressed, caveman skipped by autoClarity, ponytail/adhd/antislop prompt injected, headroom compressed, system prompt prefix/suffix injected, per-key system prompt injected, or injection guard flagged.
- The trace is stored under `tokenSaver` in the requestDetails payload for both success and failure, and only when non-empty, so existing rows are unchanged. Redaction still runs over the payload; injection guard records only the reason count, never the matched text.
- The dashboard request detail modal shows a Token Saver section with one chip per tool, including level badges and RTK savings. Rows recorded before the trace have no section.

## Verification
- Trace basics, ordering, isolation, snapshot isolation and fusion leg isolation: `internal/handlers/chat/tokensaver_trace_test.go`.
- Recording per tool (caveman-only, RTK savings, autoClarity bypass records `cavemanBypass` not `caveman`, ponytail/adhd/antislop/systemPrompt, enabled-but-noop records nothing), the success and failure usage payload key absent/present, and a byte-identical default payload: same file.
- End to end: `TestPerKeyTokenSaverOverridesGlobal` in `internal/integration/token_saver_test.go` asserts that of the two stored requestDetails rows exactly one carries a `caveman` entry (the override key's) and one stays trace-free (the plain key's).
- Frontend: `web/src/components/analytics/tokenSaverTools.test.ts` (17 tests).
- Gates: `go test ./internal/handlers/chat ./internal/db ./internal/handlers/shared`, `go test -tags=integration ./internal/integration -run TestPerKeyTokenSaver`, `go vet ./internal/handlers/chat`, `cd web && bun run build`, `bun run ratchet:svelte` (63 = baseline), `bunx oxlint --deny-warnings`.
