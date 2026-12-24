package spendlimit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// The ledger's growth follows time, not steps; what it cannot read it refuses
// without undercounting or telling anyone to delete it; and only the current
// week counts.

func ledgerPath(l *Ledger, block string) string {
	return filepath.Join(abcdhome.Path(l.Roots.Home, "spend"), block+".jsonl")
}

func writeLedger(t *testing.T, l *Ledger, block, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(ledgerPath(l, block)), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ledgerPath(l, block), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestALedgerStaysBoundedWhateverTheStepCount(t *testing.T) {
	l := fixture(t, block(`,"weekly_limit_usd":100000`), wed)
	for i := 0; i < 600; i++ {
		if err := l.Record("gem", 0.000001); err != nil {
			t.Fatal(err)
		}
	}
	start := wed.Add(-6 * 7 * 24 * time.Hour)
	for h := 0; h < 6*7*24; h += 6 {
		at := start.Add(time.Duration(h) * time.Hour)
		l.Now = func() time.Time { return at }
		for k := 0; k < 3; k++ {
			if err := l.Record("gem", 0.000001); err != nil {
				t.Fatal(err)
			}
		}
	}
	l.Now = func() time.Time { return wed }
	raw, _ := os.ReadFile(ledgerPath(l, "gem"))
	if n := strings.Count(string(raw), "\n"); n > 5*7*24+2 {
		t.Fatalf("the ledger holds %d lines, want growth by time, not steps", n)
	}
	if len(raw) > 200_000 {
		t.Fatalf("the ledger is %d bytes", len(raw))
	}
	if err := l.Check("gem"); err != nil {
		t.Fatalf("a busy ledger refuses: %v", err)
	}
	// Folding keeps every micro-dollar of this week: the 600 steps at wed
	// 10:30 and the steps of the hours of this week before it.
	got, _ := l.Spent("gem")
	var want int64 = 600
	for h := 0; h < 6*7*24; h += 6 {
		at := start.Add(time.Duration(h) * time.Hour)
		if !at.Before(Week.start(wed)) && !at.After(wed) {
			want += 3
		}
	}
	if got != want {
		t.Fatalf("Spent = %d, want %d", got, want)
	}
}

func TestALongLineIsRefusedNotUndercounted(t *testing.T) {
	l := fixture(t, "", wed)
	pad := strings.Repeat(" ", 70_000)
	writeLedger(t, l, "gem", `{"at":"2026-12-16T10:00:00Z","micro_usd":900000`+pad+"}\n")
	if err := l.Check("gem"); err == nil || !strings.Contains(err.Error(), "gem.jsonl") {
		t.Fatalf("Check = %v, want a refusal naming the ledger", err)
	}
	if err := l.Record("gem", 0.1); err == nil {
		t.Fatal("Record went on over a ledger it could not read")
	}
}

func TestAnEntryAheadOfTheClockRefusesAndCountsOnceTheClockPassesIt(t *testing.T) {
	l := fixture(t, "", wed)
	writeLedger(t, l, "gem", `{"at":"2027-02-01T10:00:00Z","micro_usd":9000000}`+"\n"+
		`{"at":"2026-12-16T09:00:00Z","micro_usd":100000}`+"\n")
	// It is not skipped: the clock is wrong, or the line is.
	if got, err := l.Spent("gem"); err == nil || !strings.Contains(err.Error(), "2027-02-01") {
		t.Fatalf("Spent = %d, %v; want a refusal naming the record", got, err)
	}
	l.Now = func() time.Time { return time.Date(2027, 2, 1, 10, 0, 0, 0, time.UTC) }
	if got, err := l.Spent("gem"); err != nil || got != 9_000_000 {
		t.Fatalf("Spent = %d, %v once the clock passed it; want that week's 9000000", got, err)
	}
}

func TestNoRefusalSuggestsDeletingTheLedger(t *testing.T) {
	l := fixture(t, "", wed)
	for name, body := range map[string]string{
		"corrupt line": "not json\n",
		"too big":      strings.Repeat(`{"at":"2026-12-16T10:00:00Z","micro_usd":1}`+"\n", 30_000),
	} {
		writeLedger(t, l, "gem", body)
		err := l.Check("gem")
		if err == nil {
			t.Fatalf("%s: no refusal", name)
		}
		low := strings.ToLower(err.Error())
		for _, bad := range []string{"remove", "delete", "afresh"} {
			if strings.Contains(low, bad) {
				t.Errorf("%s: the refusal says %q: %v", name, bad, err)
			}
		}
		if !strings.Contains(low, "person") {
			t.Errorf("%s: the refusal does not point at the person: %v", name, err)
		}
	}
}

// A hard link to the ledger is a second name for the file: emptying the file
// through it would empty the ledger, and a shell guard reads no `link` or
// `cp -l` as a use of the ledger. So a ledger with another name is refused,
// by Check, Spent, Record and Reserve alike, with the remedy the person's.
func TestALedgerWithAnotherHardLinkIsRefused(t *testing.T) {
	l := fixture(t, "", wed)
	if err := l.Record("gem", 0.1); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(ledgerPath(l, "gem"), filepath.Join(t.TempDir(), "elsewhere")); err != nil {
		t.Skipf("no hard links here: %v", err)
	}
	check := func(what string, err error) {
		t.Helper()
		if err == nil {
			t.Fatalf("%s: a linked ledger was read", what)
		}
		low := strings.ToLower(err.Error())
		if !strings.Contains(low, "link") || !strings.Contains(low, "person") || strings.Contains(low, "delete") || strings.Contains(low, "remove") {
			t.Errorf("%s: the refusal is %q", what, err)
		}
	}
	check("Check", l.Check("gem"))
	_, err := l.Spent("gem")
	check("Spent", err)
	check("Record", l.Record("gem", 0.1))
	_, err = l.Reserve("gem", 0.1)
	check("Reserve", err)
}

func TestRecordRefusesAnAmountAboveTheCeilingAndTheSumSaturates(t *testing.T) {
	l := fixture(t, "", wed)
	if err := l.Record("gem", 100001); err == nil {
		t.Error("an amount above the ceiling was recorded")
	}
	writeLedger(t, l, "gem", `{"at":"2026-12-16T09:00:00Z","micro_usd":9223372036854775000}`+"\n"+
		`{"at":"2026-12-16T09:30:00Z","micro_usd":9223372036854775000}`+"\n")
	if got, err := l.Spent("gem"); err != nil || got <= 0 {
		t.Fatalf("Spent = %d, %v; the sum wrapped", got, err)
	}
	if err := l.Check("gem"); err == nil {
		t.Error("a saturated week passed Check")
	}
}
