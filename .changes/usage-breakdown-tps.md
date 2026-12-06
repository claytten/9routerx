## Added
- Avg Speed (tok/s) in Usage → Overview → Usage Breakdown, model view.
  `HandleUsageStats` merges a per-model speed into `byModel` as `avgTps` +
  `avgSpeed` (same `*float64`, `omitempty`; absent when unmeasured), read by a
  new `GetRequestDetailPerfSince` that filters `status` success/ok and the
  selected period cutoff in SQL, then folded through the existing
  `foldPerf`/`perfAgg.avgSpeed()` rule so the >300 tok/s buffered-flush damping
  matches Node Health by construction. Gated to `views=model`, so the 5s totals
  poll (`views=none`) pays nothing; period `all` reads the whole retained ring.
- Sortable Avg Speed column (`hidden md:table-cell`) showing a `125.0 tok/s`
  style value, or `—` when unmeasured. Provider/account/apiKey/endpoint views
  are out of scope in v1. Parity with 9router-go's `GetModelTPSSince`.
## Verification
- Red-first: `TestGetRequestDetailPerfSince` and
  `TestHandleUsageStats_ModelTokPerSecond` written before the read and merge
  existed; green after. The handler pins `125.0` on both fields for the 24h
  and 7d windows, and field absence for the provider/none views, no ring
  sample, and out-of-window samples.
- E2E `usageDetailsPanels.test.ts` pins the rendered value, the `avgSpeed`-only
  fallback, `—`, and click-sort with unmeasured last. `make test-integration`
  and `make vet-svelte` (63 errors = baseline, 0 unresolved) green.
- `go vet ./...` clean; full `go test ./... -count=1` green.
