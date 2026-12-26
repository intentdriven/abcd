package spendlimit

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/layered"
)

// Every figure here is made up. The week is UTC, Monday 00:00 to the next.

func fixture(t *testing.T, config string, now time.Time) *Ledger {
	t.Helper()
	base := t.TempDir()
	roots := layered.Roots{Repo: filepath.Join(base, "repo"), Home: filepath.Join(base, "home")}
	for _, d := range []string{roots.Repo, roots.Home} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if config == "" {
		config = block(`,"weekly_limit_usd":1`)
	}
	p := abcdhome.Path(roots.Home, "config.json")
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	return &Ledger{Roots: roots, Now: func() time.Time { return now }, rates: longAgo}
}

// block is two Vertex accounts, gem with the given extra members and other held
// to one US dollar a week, as gem is where a test gives fixture no config.
func block(limit string) string {
	const addr = `"base_url":"https://aiplatform.googleapis.com/v1/projects/proj-abcdef/locations/global"`
	return `{"oracle":{"api":{"gem":{"api":"vertex",` + addr + `,"key":"gem","models":["m-1"]` + limit + `},` +
		`"other":{"api":"vertex",` + addr + `,"key":"other","models":["m-1"],"weekly_limit_usd":1}}}}`
}

// spending is block with entry as gem's entry of the spending block.
func spending(entry string) string {
	return strings.TrimSuffix(block(""), "}") + `,"spending":{"gem":` + entry + `}}`
}

// 2026-12-16 is a Wednesday.
var wed = time.Date(2026, 12, 16, 10, 30, 0, 0, time.UTC)

// longAgo is a rate table read before every clock of these tests, whose dates are
// their own and not those of the table abcd ships.
var longAgo = &RateTable{Read: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)}

func TestWeekStartIsMondayMidnightUTC(t *testing.T) {
	want := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	for _, in := range []time.Time{
		want,
		wed,
		time.Date(2026, 12, 20, 23, 59, 59, 0, time.UTC),
		// 01:00 Tuesday in Berlin is still Monday in UTC.
		time.Date(2026, 12, 15, 1, 0, 0, 0, time.FixedZone("CET", 3600)),
	} {
		if got := Week.start(in); !got.Equal(want) {
			t.Errorf("Week.start(%v) = %v, want %v", in, got, want)
		}
	}
	if got := Week.start(time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC)); !got.Equal(want.AddDate(0, 0, 7)) {
		t.Errorf("the next Monday starts a new week, got %v", got)
	}
}

func TestLimitReadsTheMachineConfig(t *testing.T) {
	l := fixture(t, block(`,"weekly_limit_usd":2.5`), wed)
	got, set, err := l.Limit("gem")
	if err != nil || !set || got != 2_500_000 {
		t.Fatalf("Limit = %d, %v, %v", got, set, err)
	}
}

func TestCheckPassesBelowTheLimitAndRefusesAtIt(t *testing.T) {
	l := fixture(t, block(`,"weekly_limit_usd":0.5`), wed)
	if err := l.Check("gem"); err != nil {
		t.Fatalf("an empty week: %v", err)
	}
	if err := l.Record("gem", 0.2); err != nil {
		t.Fatal(err)
	}
	if err := l.Check("gem"); err != nil {
		t.Fatalf("below the limit: %v", err)
	}
	if err := l.Record("gem", 0.3); err != nil {
		t.Fatal(err)
	}
	err := l.Check("gem")
	var reached *LimitReached
	if !errors.As(err, &reached) {
		t.Fatalf("at the limit: err = %v, want a *LimitReached", err)
	}
	if reached.Block != "gem" || reached.ChargedMicro != 500_000 || reached.LimitMicro != 500_000 {
		t.Fatalf("reached = %+v", reached)
	}
	for _, want := range []string{"gem", "spending.gem.weekly_limit_usd", "$0.50", "Monday 00:00 UTC"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the refusal %q does not say %q", err, want)
		}
	}
}

func TestSpendOfAnEarlierWeekDoesNotCount(t *testing.T) {
	l := fixture(t, "", wed)
	// Sunday 23:59 UTC of the week before, then this Monday's first second.
	l.Now = func() time.Time { return time.Date(2026, 12, 13, 23, 59, 0, 0, time.UTC) }
	if err := l.Record("gem", 5); err != nil {
		t.Fatal(err)
	}
	l.Now = func() time.Time { return time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC) }
	if err := l.Check("gem"); err != nil {
		t.Fatalf("last week's spend counted: %v", err)
	}
	if got, _ := l.Spent("gem"); got != 0 {
		t.Fatalf("Spent = %d", got)
	}
	if err := l.Record("gem", 0.4); err != nil {
		t.Fatal(err)
	}
	if got, _ := l.Spent("gem"); got != 400_000 {
		t.Fatalf("Spent = %d", got)
	}
	// A run that was still going when the week turned is this week's too.
	o := fixture(t, "", time.Date(2026, 12, 13, 23, 59, 0, 0, time.UTC))
	r, err := o.Reserve("gem", 0.9)
	if err != nil {
		t.Fatal(err)
	}
	r.l = at(o, time.Date(2026, 12, 14, 0, 1, 0, 0, time.UTC))
	if err := r.Settle(0.9, true); err != nil {
		t.Fatal(err)
	}
	if got, err := r.l.Spent("gem"); err != nil || got != 900_000 {
		t.Fatalf("Spent = %d, %v; want the run that crossed into this week", got, err)
	}
}

func TestEachBlockHasItsOwnLedger(t *testing.T) {
	l := fixture(t, "", wed)
	if err := l.Record("gem", 2); err != nil {
		t.Fatal(err)
	}
	if err := l.Check("other"); err != nil {
		t.Fatalf("another block's spend counted: %v", err)
	}
	// So has each key: one account at its limit leaves the other's calls going.
	if _, err := l.ReserveCall(keyed("gem", keyA, 0.1)); err == nil {
		t.Error("a key's call passed its block's spent week")
	}
	if _, err := l.ReserveCall(keyed("other", keyB, 0.5)); err != nil {
		t.Errorf("the other account: %v", err)
	}
	if es := lines(t, l, "gem.jsonl"); len(es) != 1 {
		t.Errorf("the first account's file holds %+v", es)
	}
}

func TestLedgerFilesAreOwnerOnlyUnderTheMachineHome(t *testing.T) {
	l := fixture(t, "", wed)
	if err := l.Record("gem", 0.1); err != nil {
		t.Fatal(err)
	}
	dir := abcdhome.Path(l.Roots.Home, "spend")
	st, err := os.Stat(dir)
	if err != nil || st.Mode().Perm() != 0o700 {
		t.Fatalf("dir: %v, %v", st, err)
	}
	entries, _ := os.ReadDir(dir)
	var found bool
	for _, e := range entries {
		info, _ := e.Info()
		if info.Mode().Perm()&0o077 != 0 {
			t.Errorf("%s is %v, want owner only", e.Name(), info.Mode().Perm())
		}
		found = found || e.Name() == "gem.jsonl"
	}
	if !found {
		t.Fatalf("no gem.jsonl in %v", entries)
	}
	if _, err := os.Stat(filepath.Join(l.Roots.Repo, ".abcd")); err == nil {
		t.Fatal("something was written into the repository")
	}
}

func TestRecordRefusesWhatIsNotAnAmountAndAnUnsafeName(t *testing.T) {
	l := fixture(t, "", wed)
	for _, usd := range []float64{-1, nan(), inf()} {
		if err := l.Record("gem", usd); err == nil {
			t.Errorf("Record(%v) was accepted", usd)
		}
	}
	for _, name := range []string{"", "../x", "a/b", ".hidden", "UP"} {
		if err := l.Record(name, 1); err == nil {
			t.Errorf("Record(%q) was accepted", name)
		}
		if err := l.Check(name); err == nil {
			t.Errorf("Check(%q) was accepted", name)
		}
	}
	if err := l.Record("gem", 0); err != nil {
		t.Errorf("a zero spend is nothing to record: %v", err)
	}
}

func TestOldEntriesAreDroppedOnRecord(t *testing.T) {
	l := fixture(t, "", wed)
	l.Now = func() time.Time { return time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC) }
	if err := l.Record("gem", 3); err != nil {
		t.Fatal(err)
	}
	l.Now = func() time.Time { return wed }
	if err := l.Record("gem", 0.1); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(filepath.Join(abcdhome.Path(l.Roots.Home, "spend"), "gem.jsonl"))
	if n := strings.Count(string(raw), "\n"); n != 1 {
		t.Fatalf("ledger holds %d entries, want only this week's:\n%s", n, raw)
	}
	// An open one is never dropped, however old: its call can still settle.
	l.Now = func() time.Time { return time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC) }
	if _, err := l.ReserveCall(keyed("other", keyB, 0.3)); err != nil {
		t.Fatal(err)
	}
	l.Now = func() time.Time { return wed }
	if _, err := l.ReserveCall(keyed("other", keyB, 0.3)); err != nil {
		t.Fatal(err)
	}
	if es := lines(t, l, firstKeyFile(t, l)); len(es) != 2 {
		t.Fatalf("the key's ledger holds %+v, want both open entries", es)
	}
}

func TestACorruptLedgerFailsClosed(t *testing.T) {
	l := fixture(t, "", wed)
	if err := l.Record("gem", 0.1); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(abcdhome.Path(l.Roots.Home, "spend"), "gem.jsonl")
	if err := os.WriteFile(p, []byte("not json\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := l.Check("gem"); err == nil || !strings.Contains(err.Error(), "gem.jsonl") {
		t.Fatalf("err = %v, want a refusal naming the ledger", err)
	}
}

func TestAConfigItCannotReadFailsClosed(t *testing.T) {
	l := fixture(t, `{"oracle":{"api":{"gem":{"weekly_limit_usd":-3}}}}`, wed)
	if err := l.Check("gem"); err == nil {
		t.Fatal("an unreadable configuration let a launch through")
	}
}
