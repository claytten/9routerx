// 9RouterX — ported & modified by https://github.com/yanstd888/ — https://t.me/aiclub_id
package db

import (
	"database/sql"
	"path/filepath"
	"testing"
)

// seedPerfRow writes one requestDetails row carrying a latency payload.
func seedPerfRow(t *testing.T, database *sql.DB, id, provider, model, payload string) {
	t.Helper()
	if _, err := database.Exec(
		`INSERT INTO requestDetails (id, timestamp, provider, model, connectionId, status, data)
		 VALUES (?, '2026-10-06T01:00:00Z', ?, ?, 'conn-1', 'success', ?)`,
		id, provider, model, payload,
	); err != nil {
		t.Fatalf("seed %s: %v", id, err)
	}
}

// GetModelLatency aggregates the requestDetails ring into one mean row per
// provider/model pair. The cases that matter are the ones a sort depends on:
// a mean over several observations, a model whose responses never reported a
// TTFT, a row with no latency at all, and a payload that is not JSON.
func TestGetModelLatency(t *testing.T) {
	database, err := OpenDatabase(filepath.Join(t.TempDir(), "latency.sqlite"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer func() { _ = database.Close() }()
	if err := EnsureCoreSchema(database); err != nil {
		t.Fatalf("schema: %v", err)
	}
	// Two observations of the same model: the mean is what a sort reads, so a
	// sum would rank a chatty model as a slow one.
	seedPerfRow(t, database, "r1", "ds", "deepseek-chat",
		`{"latency":{"ttft":300,"total":1000}}`)
	seedPerfRow(t, database, "r2", "ds", "deepseek-chat",
		`{"latency":{"ttft":500,"total":2000}}`)
	// A model that never reported a first-token time: the total is honest, the
	// TTFT is absent, and the two must not be conflated.
	seedPerfRow(t, database, "r3", "oc", "gpt-4o",
		`{"latency":{"total":4000}}`)
	// A row with no latency block contributes nothing rather than a zero.
	seedPerfRow(t, database, "r4", "oc", "no-latency", `{"tokens":{"output_tokens":10}}`)
	// A payload that is not JSON reads as "no observation" rather than taking
	// the whole read down.
	seedPerfRow(t, database, "r5", "oc", "broken", `not json at all`)

	repo := NewRepo(database)
	rows, err := repo.GetModelLatency()
	if err != nil {
		t.Fatalf("GetModelLatency: %v", err)
	}
	byKey := make(map[string]ModelLatencyAgg, len(rows))
	for _, r := range rows {
		byKey[r.Provider+"|"+r.Model] = r
	}

	ds, ok := byKey["ds|deepseek-chat"]
	if !ok {
		t.Fatalf("ds|deepseek-chat missing from %v", byKey)
	}
	if ds.Samples != 2 {
		t.Errorf("samples = %d, want 2", ds.Samples)
	}
	if ds.TTFTMs != 400 {
		t.Errorf("ttft = %d, want the mean 400", ds.TTFTMs)
	}
	if ds.TotalMs != 1500 {
		t.Errorf("total = %d, want the mean 1500", ds.TotalMs)
	}

	oc, ok := byKey["oc|gpt-4o"]
	if !ok {
		t.Fatalf("oc|gpt-4o missing from %v", byKey)
	}
	if oc.Samples != 1 || oc.TotalMs != 4000 {
		t.Errorf("oc|gpt-4o = %+v, want 1 sample and total 4000", oc)
	}
	if oc.TTFTMs != 0 {
		t.Errorf("ttft = %d, want 0 when never observed", oc.TTFTMs)
	}

	// The two rows without a usable latency must not appear at all: a sort
	// treats "absent" as unproven, and a zero-total row would read as the
	// fastest model in the catalogue.
	if _, exists := byKey["oc|no-latency"]; exists {
		t.Error("a row with no latency block must not produce an aggregate")
	}
	if _, exists := byKey["oc|broken"]; exists {
		t.Error("a row whose payload is not JSON must not produce an aggregate")
	}
}

// seedPerfRowAt writes one requestDetails row with an explicit timestamp and
// status, for the cases the success/timestamp-hardcoded seedPerfRow cannot
// cover: an error-status row and a row outside the period cutoff.
func seedPerfRowAt(t *testing.T, database *sql.DB, id, timestamp, status, payload string) {
	t.Helper()
	if _, err := database.Exec(
		`INSERT INTO requestDetails (id, timestamp, provider, model, connectionId, status, data)
		 VALUES (?, ?, 'ds', 'deepseek-chat', 'conn-1', ?, ?)`,
		id, timestamp, status, payload,
	); err != nil {
		t.Fatalf("seed %s: %v", id, err)
	}
}

// GetRequestDetailPerfSince filters the ring the tok/s breakdown reads. A sort
// over that column treats every row as a measured speed, so the cases that
// matter are the ones that would put an unmeasured number in it: a failed
// request, a request outside the period, and a payload that is not JSON.
func TestGetRequestDetailPerfSince(t *testing.T) {
	database, err := OpenDatabase(filepath.Join(t.TempDir(), "perf-since.sqlite"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer func() { _ = database.Close() }()
	if err := EnsureCoreSchema(database); err != nil {
		t.Fatalf("schema: %v", err)
	}
	// 100 tokens over a 0.8s stream: the honest ~125 tok/s the handler folds.
	seedPerfRowAt(t, database, "in", "2026-10-06T02:00:00Z", "success",
		`{"latency":{"ttft":200,"total":1000},"tokens":{"completion_tokens":100}}`)
	// A failed request with tokens: it produced no measured speed.
	seedPerfRowAt(t, database, "err", "2026-10-06T02:00:00Z", "error",
		`{"latency":{"ttft":200,"total":1000},"tokens":{"completion_tokens":100}}`)
	// A successful request outside the period.
	seedPerfRowAt(t, database, "old", "2026-10-01T02:00:00Z", "success",
		`{"latency":{"ttft":200,"total":1000},"tokens":{"completion_tokens":100}}`)
	// completion_tokens absent: output_tokens is the fallback.
	seedPerfRowAt(t, database, "fallback", "2026-10-06T02:00:00Z", "ok",
		`{"latency":{"ttft":200,"total":1000},"tokens":{"output_tokens":100}}`)
	// A payload that is not JSON reads as no observation.
	seedPerfRowAt(t, database, "broken", "2026-10-06T02:00:00Z", "success", `not json`)

	repo := NewRepo(database)
	perf := func(since string) []RequestDetailPerfRow {
		t.Helper()
		rows, err := repo.GetRequestDetailPerfSince(since)
		if err != nil {
			t.Fatalf("GetRequestDetailPerfSince(%q): %v", since, err)
		}
		return rows
	}

	// Whole ring (no cutoff): every successful/ok request is returned — the
	// error-status row is the only one excluded. The broken-JSON row is a
	// success, so it is returned but reads as no observation (all fields zero).
	all := perf("")
	if len(all) != 4 {
		t.Fatalf("whole ring = %d rows, want 4 (only the error-status row excluded): %+v", len(all), all)
	}
	measured := 0
	for _, r := range all {
		if r.CompletionTokens == 100 || r.OutputTokens == 100 {
			measured++
		}
	}
	if measured != 3 {
		t.Errorf("rows carrying tokens = %d, want 3 (the broken-JSON row carries none)", measured)
	}

	// The period cutoff excludes the older row and keeps the newer ones.
	since := perf("2026-10-06T00:00:00Z")
	if len(since) != 3 {
		t.Errorf("since cutoff = %d rows, want 3 (older row excluded): %+v", len(since), since)
	}
	// A cutoff before every row includes the older one too.
	if earlier := perf("2026-09-30T00:00:00Z"); len(earlier) != 4 {
		t.Errorf("earlier cutoff = %d rows, want 4 (older row now included): %+v", len(earlier), earlier)
	}
}

// A broken-JSON payload reads as no observation rather than taking the whole
// read down: the row is a successful request, so it is returned with every
// number zero and the tok/s fold skips it.
func TestGetRequestDetailPerfSinceBrokenJSONOnly(t *testing.T) {
	database, err := OpenDatabase(filepath.Join(t.TempDir(), "perf-broken.sqlite"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer func() { _ = database.Close() }()
	if err := EnsureCoreSchema(database); err != nil {
		t.Fatalf("schema: %v", err)
	}
	seedPerfRow(t, database, "broken", "oc", "broken", `not json at all`)

	rows, err := NewRepo(database).GetRequestDetailPerfSince("")
	if err != nil {
		t.Fatalf("GetRequestDetailPerfSince: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("rows = %d, want 1 (a successful request is returned)", len(rows))
	}
	if rows[0].TotalMs != 0 || rows[0].TTFTMs != 0 || rows[0].CompletionTokens != 0 {
		t.Errorf("broken payload read as an observation: %+v, want all zeros", rows[0])
	}
}

// An empty ring aggregates to nothing rather than to an error, so a fresh
// install's sort dropdown degrades to "no measurements".
func TestGetModelLatencyEmptyRing(t *testing.T) {
	database, err := OpenDatabase(filepath.Join(t.TempDir(), "latency-empty.sqlite"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer func() { _ = database.Close() }()
	if err := EnsureCoreSchema(database); err != nil {
		t.Fatalf("schema: %v", err)
	}
	rows, err := NewRepo(database).GetModelLatency()
	if err != nil {
		t.Fatalf("GetModelLatency: %v", err)
	}
	if len(rows) != 0 {
		t.Errorf("rows = %v, want none", rows)
	}
}
