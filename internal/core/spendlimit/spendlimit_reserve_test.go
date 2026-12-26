package spendlimit

import (
	"errors"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

// A launch reserves its per-run ceiling against what is left of the week
// before it starts, and settles the reservation at the priced cost when it
// ends (adr-2611011231015519, dcn-2612181440273922). A limit of one US
// dollar is used throughout.

func TestReserveFitsAgainstWhatIsLeftOfTheWeek(t *testing.T) {
	l := fixture(t, "", wed)
	a, err := l.Reserve("gem", 0.4)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := l.Reserve("gem", 0.4); err != nil {
		t.Fatalf("0.4 and 0.4 fit in 1.0: %v", err)
	}
	if got, _ := l.Spent("gem"); got != 800_000 {
		t.Fatalf("Spent = %d, want the two open ceilings, 800000", got)
	}
	if err := l.Check("gem"); err != nil {
		t.Fatalf("below the limit with two runs open: %v", err)
	}
	_, err = l.Reserve("gem", 0.4)
	var fit *DoesNotFit
	var reached *LimitReached
	if !errors.As(err, &fit) || errors.As(err, &reached) {
		t.Fatalf("a third 0.4 = %v, want a *DoesNotFit and not a *LimitReached", err)
	}
	if fit.Block != "gem" || fit.CeilingMicro != 400_000 || fit.ChargedMicro != 0 || fit.HeldMicro != 800_000 || fit.LimitMicro != 1_000_000 {
		t.Fatalf("DoesNotFit = %+v", fit)
	}
	for _, want := range []string{"gem", "spending.gem.weekly_limit_usd", "--weekly-limit", "$0.20"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the refusal %q does not say %q", err, want)
		}
	}
	// The first run ends cheaply: what it did not spend is free again.
	if err := a.Settle(0.1, true); err != nil {
		t.Fatal(err)
	}
	if got, _ := l.Spent("gem"); got != 500_000 {
		t.Fatalf("Spent after settling = %d, want 500000", got)
	}
	if _, err := l.Reserve("gem", 0.4); err != nil {
		t.Fatalf("a ceiling that now fits: %v", err)
	}
}

// The limit is reached once what was charged reaches it, and not while a call that
// is still open holds all of it.
func TestAReservationUpToTheLimitFitsAndTheLimitIsReachedOnceItIsCharged(t *testing.T) {
	l := fixture(t, "", wed)
	r, err := l.Reserve("gem", 1.0)
	if err != nil {
		t.Fatalf("a ceiling equal to what is left fits: %v", err)
	}
	var reached *LimitReached
	var held *HeldByOpen
	for name, do := range map[string]func() error{
		"Check":   func() error { return l.Check("gem") },
		"Reserve": func() error { _, err := l.Reserve("gem", 0.01); return err },
	} {
		if err := do(); !errors.As(err, &held) || errors.As(err, &reached) {
			t.Errorf("%s while the call is open = %v, want a *HeldByOpen and not a *LimitReached", name, err)
		}
	}
	if err := r.Settle(1.0, true); err != nil {
		t.Fatal(err)
	}
	if err := l.Check("gem"); !errors.As(err, &reached) {
		t.Errorf("Check once it is charged = %v, want the limit reached", err)
	}
	if _, err := l.Reserve("gem", 0.01); !errors.As(err, &reached) {
		t.Errorf("Reserve once it is charged = %v, want a *LimitReached", err)
	}
}

func TestSettleWithAnUnreadCostChargesTheWholeCeiling(t *testing.T) {
	l := fixture(t, "", wed)
	r, err := l.Reserve("gem", 0.6)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Settle(0, false); err != nil {
		t.Fatal(err)
	}
	if got, _ := l.Spent("gem"); got != 600_000 {
		t.Fatalf("Spent = %d, want the whole ceiling, 600000", got)
	}
}

func TestSettleChargesAnActualCostAboveTheCeiling(t *testing.T) {
	l := fixture(t, "", wed)
	r, _ := l.Reserve("gem", 0.2)
	if err := r.Settle(0.5, true); err != nil {
		t.Fatal(err)
	}
	if got, _ := l.Spent("gem"); got != 500_000 {
		t.Fatalf("Spent = %d, want what the run really cost, 500000", got)
	}
}

func TestSettleTwiceAndABadCostAreRefused(t *testing.T) {
	l := fixture(t, "", wed)
	r, _ := l.Reserve("gem", 0.2)
	for _, bad := range []float64{-1, nan(), inf(), 100001} {
		if err := r.Settle(bad, true); err == nil {
			t.Errorf("Settle(%v) was accepted", bad)
		}
	}
	if err := r.Settle(0.1, true); err != nil {
		t.Fatal(err)
	}
	if err := r.Settle(0.1, true); err == nil {
		t.Fatal("a reservation was settled twice")
	}
	if got, _ := l.Spent("gem"); got != 100_000 {
		t.Fatalf("Spent = %d after a double settle", got)
	}
}

func TestAnOpenReservationOfACrashedRunStillCountsAtItsCeiling(t *testing.T) {
	l := fixture(t, "", wed)
	if _, err := l.Reserve("gem", 0.7); err != nil {
		t.Fatal(err)
	}
	// Thirty hours later, from a new process, the run's own gone: the whole
	// ceiling is charged, so the cap refuses and no open call is blamed.
	later := as(at(l, wed.Add(30*time.Hour)), isOwner(4002))
	if got, _ := later.Spent("gem"); got != 700_000 {
		t.Fatalf("Spent = %d, want the ceiling, 700000", got)
	}
	var fit *DoesNotFit
	var held *HeldByOpen
	if _, err := later.Reserve("gem", 0.4); !errors.As(err, &fit) || errors.As(err, &held) {
		t.Fatalf("Reserve = %v, want a *DoesNotFit and not a *HeldByOpen", err)
	}
	// The week it was charged in is the one it was found in, and no later one.
	if got, err := at(later, wed.AddDate(0, 0, 7)).Spent("gem"); err != nil || got != 0 {
		t.Fatalf("Spent = %d, %v a week later", got, err)
	}
}

func TestAReservationFoldsWithTheWeekOnceSettledAndStaysBounded(t *testing.T) {
	l := fixture(t, block(`,"weekly_limit_usd":100000`), wed)
	for i := 0; i < 50; i++ {
		r, err := l.Reserve("gem", 0.000001)
		if err != nil {
			t.Fatal(err)
		}
		if err := r.Settle(0.000001, true); err != nil {
			t.Fatal(err)
		}
	}
	raw, _ := os.ReadFile(ledgerPath(l, "gem"))
	if n := strings.Count(string(raw), "\n"); n != 1 {
		t.Fatalf("the ledger holds %d lines for 50 settled runs in one hour, want 1:\n%s", n, raw)
	}
	if got, _ := l.Spent("gem"); got != 50 {
		t.Fatalf("Spent = %d", got)
	}
	// Folding keeps the hours it was opened and settled in, and leaves an open
	// one alone.
	if _, err := l.Reserve("gem", 0.000002); err != nil {
		t.Fatal(err)
	}
	r, err := l.Reserve("gem", 0.000003)
	if err != nil {
		t.Fatal(err)
	}
	r.l = at(l, wed.Add(time.Hour))
	if err := r.Settle(0.000003, true); err != nil {
		t.Fatal(err)
	}
	es := lines(t, l, "gem.jsonl")
	h := wed.Truncate(time.Hour)
	if len(es) != 3 || !es[0].Settled.Equal(h) || !es[1].At.Equal(h) || !es[1].Settled.Equal(h.Add(time.Hour)) || !es[2].Open {
		t.Fatalf("entries = %+v, want the hour's fold, the one settled an hour later, and the open one", es)
	}
}

func TestReserveRefusesWhatCheckRefusesAndABadCeiling(t *testing.T) {
	o := fixture(t, perToken(``), wed)
	var none *NoLimit
	if _, err := o.Reserve("router", 0.1); !errors.As(err, &none) {
		t.Fatalf("a per-token block with no limit: %v, want a *NoLimit", err)
	}
	l := fixture(t, "", wed)
	for _, bad := range []float64{0, -1, nan(), inf(), 100001} {
		if _, err := l.Reserve("gem", bad); err == nil {
			t.Errorf("Reserve(%v) was accepted", bad)
		}
	}
	if _, err := l.Reserve("../x", 0.1); err == nil {
		t.Error("an unsafe block name was accepted")
	}
}

func TestConcurrentReservesNeverOverbookTheWeek(t *testing.T) {
	l := fixture(t, "", wed)
	var wg sync.WaitGroup
	var mu sync.Mutex
	ok, fits := 0, 0
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := l.Reserve("gem", 0.1)
			var fit *DoesNotFit
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				ok++
			case errors.As(err, &fit):
				fits++
			default:
				var reached *LimitReached
				if errors.As(err, &reached) {
					fits++
				} else {
					t.Errorf("Reserve: %v", err)
				}
			}
		}()
	}
	wg.Wait()
	if ok != 10 || fits != 6 {
		t.Fatalf("%d reserved and %d refused, want exactly 10 and 6", ok, fits)
	}
	if got, _ := l.Spent("gem"); got != 1_000_000 {
		t.Fatalf("Spent = %d", got)
	}
}
