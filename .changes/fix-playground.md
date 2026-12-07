## Added
- Playground menu, ported from 9router-go: a dashboard-session chat turn that
  runs through the production dispatch path (`POST /api/playground/chat` builds
  a synthetic request and hands it to `HandleChatCompletions`), so a turn from
  the dashboard exercises the same routing, combo fallback, and usage
  accounting as a public-lane call — with no API key required.
  - Optional `keyId` binds the turn to an existing client key: usage is
    attributed to that key and its model allowlist and budget apply. An
    expired, unknown, or inactive key is rejected (400); a key id against a
    missing repo is refused (503) rather than silently running unattributed.
  - The caller's `Authorization` header is dropped before dispatch, bodies are
    capped at 4 MiB, and streaming is forwarded unchanged.
- Dashboard UI: streaming reply with reasoning disclosure, Markdown/Raw view
  toggle, optional key attribution, and a Stop button. Nothing is persisted —
  the conversation lives in page state only.
- `web/src/lib/markdown.ts`: a safe renderer for model output. Raw HTML is
  escaped, link/image URLs go through a scheme allowlist, and the marked
  instance is private to the module.

## Verification
- Backend, red first: `TestHandlePlaygroundChat_RejectsExpiredAPIKey` and
  `TestHandlePlaygroundChat_NilRepoWithKeyIDReturns503` failed before the
  handler existed, pass after.
- Integration (`-tags=integration`): all 5 playground cases pass against the
  real router and a fake upstream — forwarding, usage attribution to the key,
  allowlist denial, and 400s for unknown/expired keys.
- Web: `markdown.test.ts` 16/16, full `bun test src` 949/949, e2e
  `playground.test.ts` + `playgroundMarkdown.test.ts` pass (assertions
  unchanged; the harness gained an opt-in env pass-through so the loopback
  fake upstream clears the SSRF dispatch guard).
- `make vet-svelte`: 0 unresolved identifiers, error count unchanged at the
  63 baseline. Cross-compile: every `CROSS_TARGETS` pair builds with
  `CGO_ENABLED=0`.
- Known pre-existing failure, untouched by this change:
  `TestStatuslineEnabledServesJSONShape` also fails on clean `main`.
