package statusline

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/rules"
)

// lastPayloadHome is a sandboxed home with the fill directory laid as the
// session-start hook lays it.
func lastPayloadHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	if err := rules.ResetFill(home, ""); err != nil {
		t.Fatalf("laying the fill directory: %v", err)
	}
	return home
}

// writeRawFill lays a fill file for session holding body, as an older abcd
// (or another hand) left it.
func writeRawFill(t *testing.T, home, session, body string) {
	t.Helper()
	sum := sha256.Sum256([]byte(session))
	p := abcdhome.Path(home, "fill", hex.EncodeToString(sum[:])+".json")
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

// TestStatuslineReadsAnOlderFillFile: a fill file written before the status
// line kept the last payload holds the context share and the time alone. The
// dashboard's reader reads it, with every new field not recorded yet, and the
// prompt hook's reader still reads its share.
func TestStatuslineReadsAnOlderFillFile(t *testing.T) {
	home := lastPayloadHome(t)
	writeRawFill(t, home, "older", `{"used_percentage":42.5,"at":"2026-10-12T08:00:00Z"}`)

	got, err := readLastPayloads(home)
	if err != nil {
		t.Fatalf("readLastPayloads: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("read %d records, want the one older file: %+v", len(got), got)
	}
	r := got[0]
	if r.UsedPercentage == nil || *r.UsedPercentage != 42.5 || r.At != "2026-10-12T08:00:00Z" {
		t.Errorf("the older file's share and time = %+v", r)
	}
	if r.Model != "" || r.Effort != "" || r.FiveHour != nil || r.SevenDay != nil || r.RootCommit != "" {
		t.Errorf("an older file reads fields it never held: %+v", r)
	}
	if f := rules.ReadFill(home, "older", ""); f.UsedPercentage == nil || *f.UsedPercentage != 42.5 {
		t.Errorf("the prompt hook no longer reads the older file: %+v", f)
	}

	// No fill directory at all is nothing recorded yet, not a failure.
	bare := t.TempDir()
	if got, err := readLastPayloads(bare); err != nil || len(got) != 0 {
		t.Errorf("a home with no fill directory read %+v, %v; want nothing and no error", got, err)
	}

	// A file that holds no share of a window, or is not JSON, is skipped;
	// the good one beside it still reads.
	writeRawFill(t, home, "no-share", `{"model":"Opus","at":"2026-10-12T09:00:00Z"}`)
	writeRawFill(t, home, "not-json", `{"used_percentage":`)
	got, err = readLastPayloads(home)
	if err != nil || len(got) != 1 {
		t.Errorf("with two unreadable files beside it, read %+v, %v; want the one good record", got, err)
	}
}

// TestStatuslineKeepsTheLastPayloadOfEitherResetForm: a window's reset time
// reads from Unix seconds or from an RFC 3339 string, and one that is neither
// drops that reset alone, never the payload; the record the status line keeps
// carries the model, the effort, both windows, the root commit and the time,
// and a root commit that is not a full object name is not kept.
func TestStatuslineKeepsTheLastPayloadOfEitherResetForm(t *testing.T) {
	const root = "0123456789abcdef0123456789abcdef01234567"
	at := time.Date(2026, 12, 4, 21, 15, 0, 0, time.UTC)
	p, err := ParsePayload([]byte(`{"session_id":"s","model":{"id":"m-id","display_name":"Opus"},` +
		`"effort":{"level":"high"},"context_window":{"used_percentage":40},` +
		`"rate_limits":{"five_hour":{"used_percentage":12.5,"resets_at":1796000000},` +
		`"seven_day":{"used_percentage":130,"resets_at":"2026-12-08T10:00:00+01:00"}}}`))
	if err != nil {
		t.Fatalf("ParsePayload: %v", err)
	}
	rec, ok := LastPayloadOf(p, root, at)
	if !ok {
		t.Fatal("a payload with a context share kept nothing")
	}
	if rec.UsedPercentage == nil || *rec.UsedPercentage != 40 || rec.At != "2026-12-04T21:15:00Z" {
		t.Errorf("share and time = %+v", rec)
	}
	if rec.Model != "Opus" || rec.Effort != "high" || rec.RootCommit != root {
		t.Errorf("model, effort, root = %q, %q, %q", rec.Model, rec.Effort, rec.RootCommit)
	}
	wantWindow := func(name string, w *rules.UsageWindow, pct float64, resets string) {
		t.Helper()
		if w == nil || w.UsedPercentage == nil || *w.UsedPercentage != pct || w.ResetsAt != resets {
			t.Errorf("%s window = %+v, want %v resetting %s", name, w, pct, resets)
		}
	}
	wantWindow("five-hour", rec.FiveHour, 12.5, time.Unix(1796000000, 0).UTC().Format(time.RFC3339))
	wantWindow("seven-day", rec.SevenDay, 130, "2026-12-08T09:00:00Z")

	p, err = ParsePayload([]byte(`{"context_window":{"used_percentage":5},` +
		`"rate_limits":{"five_hour":{"used_percentage":1,"resets_at":"soon"},"seven_day":{"resets_at":[1]}}}`))
	if err != nil {
		t.Fatalf("a malformed reset failed the whole payload: %v", err)
	}
	if p.FiveHourPct == nil || *p.FiveHourPct != 1 {
		t.Errorf("a malformed reset dropped the window's share: %+v", p)
	}
	rec, _ = LastPayloadOf(p, "not-a-sha", at)
	if rec.FiveHour == nil || rec.FiveHour.ResetsAt != "" {
		t.Errorf("five-hour window = %+v, want its share with no reset", rec.FiveHour)
	}
	if rec.SevenDay != nil {
		t.Errorf("a window with neither share nor reset was kept: %+v", rec.SevenDay)
	}
	if rec.RootCommit != "" {
		t.Errorf("a root that is not a full object name was kept: %q", rec.RootCommit)
	}

	if _, ok := LastPayloadOf(Payload{Model: "Opus"}, root, at); ok {
		t.Error("a payload with no context share kept a record")
	}
}
