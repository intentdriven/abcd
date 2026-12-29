package spendlimit

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/sessionname"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// One ledger file for each key, counted over the UTC day, week and month
// (itd-2612232132490271). Every key here is invented and plainly not one.

const (
	keyA = "not-a-real-key-A"
	keyB = "not-a-real-key-B"
)

func digestOf(key string) string {
	d := sha256.Sum256([]byte(key))
	return hex.EncodeToString(d[:])
}

func spendDir(l *Ledger) string { return abcdhome.Path(l.Roots.Home, "spend") }

// keyed is a call on block with key, at most usd, that ends at once.
func keyed(block, key string, usd float64) Call {
	return Call{Block: block, Key: machineload.NewSecret(key), CeilingMicro: microUp(usd)}
}

// keyFiles are the names of the ledgers kept by key.
func keyFiles(t *testing.T, l *Ledger) []string {
	t.Helper()
	des, err := os.ReadDir(spendDir(l))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, de := range des {
		if strings.HasPrefix(de.Name(), "key-") && strings.HasSuffix(de.Name(), ".jsonl") {
			out = append(out, de.Name())
		}
	}
	return out
}

func firstKeyFile(t *testing.T, l *Ledger) string {
	t.Helper()
	names := keyFiles(t, l)
	if len(names) == 0 {
		t.Fatal("no ledger is kept by key")
	}
	return names[0]
}

// lines are the entries of the ledger file name, as they are on disk.
func lines(t *testing.T, l *Ledger, name string) []entry {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(spendDir(l), name))
	if err != nil {
		t.Fatal(err)
	}
	var out []entry
	for _, s := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		if s == "" {
			continue
		}
		var e entry
		if err := json.Unmarshal([]byte(s), &e); err != nil {
			t.Fatalf("%s: %q: %v", name, s, err)
		}
		out = append(out, e)
	}
	return out
}

// procs is a process table that holds the given processes.
func procs(at time.Time, hosts ...owner) func() (sessionname.Table, error) {
	return func() (sessionname.Table, error) {
		tab := sessionname.Table{ReadAt: at}
		for _, h := range hosts {
			tab.Procs = append(tab.Procs, machineload.Proc{PID: h.PID, Age: at.Sub(time.Unix(h.StartUnix, 0)), Name: "abcd"})
		}
		return tab, nil
	}
}

func isOwner(pid int) owner { return owner{PID: pid, StartUnix: wed.Add(-time.Hour).Unix()} }

// as is l as the process o sees it, with the table's processes running.
func as(l *Ledger, o owner, running ...owner) *Ledger {
	c := *l
	c.self = &o
	c.table = procs(l.Now(), append(running, o)...)
	return &c
}

func at(l *Ledger, when time.Time) *Ledger {
	c := *l
	c.Now = func() time.Time { return when }
	return &c
}

func TestTheClockIsReadOnceUnderTheLock(t *testing.T) {
	l := fixture(t, "", wed)
	if err := l.Record("gem", 0.01); err != nil {
		t.Fatal(err)
	}
	reads, unlocked := 0, 0
	l.Now = func() time.Time {
		reads++
		root, err := os.OpenRoot(spendDir(l))
		if err != nil {
			t.Error(err)
			return wed
		}
		defer root.Close()
		if fsutil.WithFileLockIn(root, lockName, time.Millisecond, func() error { return nil }) == nil {
			unlocked++
		}
		return wed
	}
	var r *Reservation
	for _, step := range []struct {
		name string
		do   func() error
	}{
		{"Record", func() error { return l.Record("gem", 0.01) }},
		{"ReserveCall", func() (err error) { r, err = l.ReserveCall(keyed("gem", keyA, 0.1)); return err }},
		{"MarkReleased", func() error { return r.MarkReleased() }},
		{"Settle", func() error { return r.Settle(0.1, true) }},
	} {
		reads, unlocked = 0, 0
		if err := step.do(); err != nil {
			t.Fatalf("%s: %v", step.name, err)
		}
		if reads != 1 || unlocked != 0 {
			t.Errorf("%s read the clock %d times, %d of them without the lock; want once, under it", step.name, reads, unlocked)
		}
	}
}

func TestAKeysLedgerIsAFileOfItsOwnAndItsEntriesSayWhatTheyAre(t *testing.T) {
	l := fixture(t, "", wed)
	c := keyed("gem", keyA, 0.25)
	c.Longest = 90 * time.Second
	r, err := l.ReserveCall(c)
	if err != nil {
		t.Fatal(err)
	}
	files := keyFiles(t, l)
	if len(files) != 1 || len(files[0]) != len("key-")+64+len(".jsonl") {
		t.Fatalf("key ledgers = %v, want one named by 64 hex digits", files)
	}
	if _, err := os.Stat(ledgerPath(l, "gem")); err == nil {
		t.Fatal("a call on a key was also written under its block's name")
	}
	es := lines(t, l, files[0])
	if len(es) != 1 {
		t.Fatalf("entries = %+v", es)
	}
	e := es[0]
	if e.Key != digestOf(keyA) || e.Block != "gem" || !e.At.Equal(wed) || !e.Open || e.Released || e.MicroUSD != 250_000 ||
		e.LongestMS != 90_000 || e.Owner == nil || e.Owner.PID != os.Getpid() || e.Charge != "" || !e.Settled.IsZero() {
		t.Fatalf("the open entry is %+v", e)
	}
	if err := r.MarkReleased(); err != nil {
		t.Fatal(err)
	}
	if es = lines(t, l, files[0]); !es[0].Released || !es[0].Open {
		t.Fatalf("after the key was handed over: %+v", es)
	}
	l.Now = func() time.Time { return wed.Add(time.Minute) }
	r.l.Now = l.Now
	if err := r.Settle(0.1, true); err != nil {
		t.Fatal(err)
	}
	if es = lines(t, l, files[0]); len(es) != 1 || es[0].Open || es[0].Charge != chargePriced || es[0].MicroUSD != 100_000 || es[0].Settled.IsZero() {
		t.Fatalf("after settling at a priced cost: %+v", es)
	}
}

func TestAnOpenEntryCountsUntilItSettlesAndThenInEveryPeriodItWasOpenIn(t *testing.T) {
	sunday := time.Date(2026, 12, 13, 23, 50, 0, 0, time.UTC)
	l := fixture(t, "", sunday)
	r, err := l.ReserveCall(keyed("gem", keyA, 0.7))
	if err != nil {
		t.Fatal(err)
	}
	month := time.Date(2027, 1, 30, 9, 0, 0, 0, time.UTC)
	for _, when := range []time.Time{sunday, wed, month} {
		if got, err := at(l, when).Spent("gem"); err != nil || got != 700_000 {
			t.Fatalf("open, at %v: Spent = %d, %v; want its ceiling", when, got, err)
		}
	}
	// Its ledger written again meanwhile neither folds nor drops it.
	free, err := at(l, month).ReserveCall(keyed("gem", keyA, 0.1))
	if err != nil {
		t.Fatal(err)
	}
	if err := free.Settle(0, true); err != nil {
		t.Fatal(err)
	}
	r.l = at(l, wed)
	if err := r.Settle(0.6, true); err != nil {
		t.Fatal(err)
	}
	es := lines(t, l, firstKeyFile(t, l))
	for _, c := range []struct {
		period Period
		when   time.Time
		want   int64
	}{
		{Week, sunday, 600_000}, {Week, wed, 600_000}, {Week, wed.AddDate(0, 0, 7), 0},
		{Day, sunday, 600_000}, {Day, sunday.AddDate(0, 0, 1), 600_000}, {Day, wed, 600_000}, {Day, wed.AddDate(0, 0, 1), 0},
		{Month, sunday, 600_000}, {Month, wed.AddDate(0, 1, 0), 0},
	} {
		from := c.period.start(c.when)
		if got, held := sumPeriod(es, from, c.period.next(from)); got != c.want || held != 0 {
			t.Errorf("settled, in the %s of %v: %d charged and %d held, want %d and none", c.period, c.when, got, held, c.want)
		}
	}
}

func TestAReservationIsCheckedAgainstEveryPeriodItCanReach(t *testing.T) {
	// Two minutes to midnight, and a settled charge dated just after it: the
	// clock was set back a little, which is within what a record may be ahead.
	late := time.Date(2026, 12, 16, 23, 58, 0, 0, time.UTC)
	entries := []entry{{At: late.Add(3 * time.Minute), Settled: late.Add(3 * time.Minute), MicroUSD: 900_000, Charge: chargePriced}}
	day := []limitFigure{{Period: Day, Micro: 1_000_000, Setting: "spending.gem.daily_limit_usd"}}
	if err := judge("gem", day, entries, late, time.Minute, 200_000); err != nil {
		t.Fatalf("a call that ends today is held to tomorrow's cap: %v", err)
	}
	err := judge("gem", day, entries, late, 10*time.Minute, 200_000)
	var fit *DoesNotFit
	if !errors.As(err, &fit) || !fit.From.Equal(time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("a call that can reach tomorrow = %v, want tomorrow's cap to refuse it", err)
	}
	if !strings.Contains(err.Error(), "2026-12-17") {
		t.Errorf("the refusal %q does not name the day", err)
	}
}

// The longest a caller says its call can last decides which periods it is held to.
func TestALongCallIsHeldToThePeriodItCanLastInto(t *testing.T) {
	late := time.Date(2026, 12, 16, 23, 58, 0, 0, time.UTC)
	l := fixture(t, spending(`{"daily_limit_usd":1,"weekly_limit_usd":5}`), late)
	if err := at(l, late.Add(3*time.Minute)).Record("gem", 0.9); err != nil {
		t.Fatal(err)
	}
	c := keyed("gem", keyA, 0.2)
	c.Longest = time.Minute
	if _, err := l.ReserveCall(c); err != nil {
		t.Fatalf("a call that ends today is held to tomorrow's cap: %v", err)
	}
	c.Longest = 10 * time.Minute
	var fit *DoesNotFit
	if _, err := l.ReserveCall(c); !errors.As(err, &fit) || !fit.From.Equal(time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("a call that can reach tomorrow = %v, want tomorrow's cap to refuse it", err)
	}
}

func TestADayAndAMonthCapAreHeldAndNamedAndAnUnsetOneImposesNothing(t *testing.T) {
	spent := []entry{
		{At: wed.Add(-time.Hour), Settled: wed.Add(-time.Hour), MicroUSD: 300_000, Charge: chargePriced},
		{At: wed.AddDate(0, 0, -1), Settled: wed.AddDate(0, 0, -1), MicroUSD: 400_000, Charge: chargePriced},
		{At: wed.AddDate(0, 0, -10), Settled: wed.AddDate(0, 0, -10), MicroUSD: 500_000, Charge: chargePriced},
	}
	if err := judge("gem", nil, spent, wed, 0, 100_000_000); err != nil {
		t.Fatalf("no cap is set: %v", err)
	}
	for _, c := range []struct {
		period        Period
		cap, need     int64
		setting, flag string
		refused       bool
	}{
		{Day, 400_000, 100_000, "spending.gem.daily_limit_usd", "--daily-limit", false},
		{Day, 400_000, 100_001, "spending.gem.daily_limit_usd", "--daily-limit", true},
		{Week, 800_000, 100_000, "spending.gem.weekly_limit_usd", "--weekly-limit", false},
		{Week, 800_000, 100_001, "spending.gem.weekly_limit_usd", "--weekly-limit", true},
		{Month, 1_300_000, 100_000, "spending.gem.monthly_limit_usd", "--monthly-limit", false},
		{Month, 1_300_000, 100_001, "spending.gem.monthly_limit_usd", "--monthly-limit", true},
	} {
		err := judge("gem", []limitFigure{{Period: c.period, Micro: c.cap, Setting: c.setting}}, spent, wed, 0, c.need)
		if !c.refused {
			if err != nil {
				t.Errorf("%s: %d fits in %d: %v", c.period, c.need, c.cap, err)
			}
			continue
		}
		var fit *DoesNotFit
		if !errors.As(err, &fit) || fit.Period != c.period || fit.CeilingMicro != c.need {
			t.Errorf("%s: %v, want a *DoesNotFit of that period", c.period, err)
			continue
		}
		for _, want := range []string{c.setting, c.flag, "gem"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("%s: the refusal %q does not say %q", c.period, err, want)
			}
		}
	}
}

func TestARecordAheadOfTheClockRefusesAndIsNamed(t *testing.T) {
	l := fixture(t, "", wed)
	line := func(ahead time.Duration) string {
		return `{"at":"` + wed.Add(ahead).Format(time.RFC3339) + `","micro_usd":1000}` + "\n"
	}
	writeLedger(t, l, "gem", line(5*time.Minute))
	if _, err := l.Reserve("gem", 0.1); err != nil {
		t.Fatalf("five minutes ahead is allowed: %v", err)
	}
	writeLedger(t, l, "gem", line(-time.Hour)+line(5*time.Minute+time.Second))
	for name, do := range map[string]func() error{
		"Reserve":     func() error { _, err := l.Reserve("gem", 0.1); return err },
		"ReserveCall": func() error { _, err := l.ReserveCall(keyed("gem", keyA, 0.1)); return err },
		"Check":       func() error { return l.Check("gem") },
	} {
		err := do()
		if err == nil {
			t.Errorf("%s: a record ahead of the clock was passed over", name)
			continue
		}
		for _, want := range []string{"gem.jsonl", "line 2", "2026-12-16T10:35:01Z", "person"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("%s: the refusal %q does not say %q", name, err, want)
			}
		}
	}
	// Money already spent is still written down.
	if err := l.Record("gem", 0.1); err != nil {
		t.Errorf("Record: %v", err)
	}
}

func TestAmountsRoundUpAndACapRoundsDown(t *testing.T) {
	for usd, want := range map[float64]int64{0.0000001: 1, 0.0000011: 2, 0.07: 70_000, 0.1: 100_000, 1.1: 1_100_000, 0.000001: 1, 0.29: 290_000} {
		if got := microUp(usd); got != want {
			t.Errorf("microUp(%v) = %d, want %d", usd, got, want)
		}
	}
	l := fixture(t, block(`,"weekly_limit_usd":0.5000009`), wed)
	if err := l.Record("gem", 0.0000001); err != nil {
		t.Fatal(err)
	}
	if got, _ := l.Spent("gem"); got != 1 {
		t.Errorf("Spent = %d, want a part of a micro-dollar charged as one", got)
	}
	if got, _, _ := l.Limit("gem"); got != 500_000 {
		t.Errorf("Limit = %d, want the cap never above the figure given", got)
	}
}

func TestACallThatOnlyOpenOnesKeepOutIsToldSo(t *testing.T) {
	l := fixture(t, "", wed)
	if _, err := l.ReserveCall(keyed("gem", keyA, 0.8)); err != nil {
		t.Fatal(err)
	}
	_, err := l.ReserveCall(keyed("gem", keyA, 0.4))
	var held *HeldByOpen
	if !errors.As(err, &held) || held.HeldMicro != 800_000 {
		t.Fatalf("err = %v, want a *HeldByOpen holding 800000", err)
	}
	if !strings.Contains(err.Error(), "still open") {
		t.Errorf("the message %q does not say that open calls hold it", err)
	}
	// Spent, and not held: the cap itself refuses.
	if err := l.Record("gem", 0.7); err != nil {
		t.Fatal(err)
	}
	if _, err = l.ReserveCall(keyed("gem", keyA, 0.4)); err == nil || errors.As(err, &held) || strings.Contains(err.Error(), "still open") {
		t.Fatalf("err = %v, want the cap's own refusal and not the open calls'", err)
	}
}

// Which refusal a call gets rests on what was charged first: the cap is reached
// where the charge alone reaches it, the call does not fit where the charge and its
// ceiling pass it, whatever is open, and only else is it held by the open ones. The
// words keep what was charged apart from what is set aside.
func TestWhatWasChargedDecidesTheRefusalBeforeWhatIsOpen(t *testing.T) {
	const reaches, noFit, isHeld = "reached", "does not fit", "held"
	for _, c := range []struct {
		charged, open, ceiling float64
		want                   string
		says                   []string
	}{
		{0.5, 0.5, 0.6, noFit, []string{"$0.50 charged", "$0.50 set aside", "$0.00 left"}},
		{0.5, 0.3, 0.6, noFit, []string{"$0.50 charged", "$0.30 set aside", "$0.20 left"}},
		{0.5, 0, 0.6, noFit, []string{"$0.50 charged", "$0.50 left"}},
		{0.5, 0.5, 0.4, isHeld, []string{"hold $0.50", "$0.50 charged"}},
		{0, 1, 0.1, isHeld, []string{"hold $1.00", "$0.00 charged"}},
		{0, 1, 0, isHeld, []string{"hold $1.00"}},
		{1, 0, 0.1, reaches, []string{"has spent $1.00"}},
		{1, 0, 0, reaches, []string{"has spent $1.00"}},
	} {
		name := fmt.Sprintf("%v charged, %v open, a ceiling of %v", c.charged, c.open, c.ceiling)
		l := fixture(t, "", wed)
		// The open one is made first, so the charge cannot shut it out.
		if c.open > 0 {
			if _, err := l.Reserve("gem", c.open); err != nil {
				t.Fatalf("%s: %v", name, err)
			}
		}
		if c.charged > 0 {
			if err := l.Record("gem", c.charged); err != nil {
				t.Fatalf("%s: %v", name, err)
			}
		}
		err := l.Check("gem")
		if c.ceiling > 0 {
			_, err = l.Reserve("gem", c.ceiling)
		}
		var reached *LimitReached
		var fit *DoesNotFit
		var held *HeldByOpen
		got := map[string]bool{reaches: errors.As(err, &reached), isHeld: errors.As(err, &held)}
		// A call the open ones hold also wraps the cap's own refusal, which is
		// that it does not fit.
		got[noFit] = errors.As(err, &fit) && !got[isHeld]
		for kind, is := range got {
			if is != (kind == c.want) {
				t.Errorf("%s: %v, want the refusal %q alone", name, err, c.want)
				break
			}
		}
		if got[isHeld] && (held.ChargedMicro != microUp(c.charged) || held.HeldMicro != microUp(c.open)) ||
			got[noFit] && (fit.ChargedMicro != microUp(c.charged) || fit.HeldMicro != microUp(c.open)) {
			t.Errorf("%s: %+v does not keep the two amounts apart", name, err)
		}
		for _, want := range c.says {
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("%s: the refusal %q does not say %q", name, err, want)
			}
		}
	}
}

func TestAnAbandonedReservationIsChargedWholeOrNothing(t *testing.T) {
	gone, me := isOwner(4001), isOwner(4002)
	for _, c := range []struct {
		name string
		do   func(l *Ledger) error
		want int64
	}{
		{"its key never handed over", func(l *Ledger) error { _, err := l.ReserveCall(keyed("gem", keyA, 0.4)); return err }, 0},
		{"its key handed over", func(l *Ledger) error {
			r, err := l.ReserveCall(keyed("gem", keyA, 0.4))
			if err != nil {
				return err
			}
			return r.MarkReleased()
		}, 400_000},
		{"made by block alone", func(l *Ledger) error { _, err := l.Reserve("gem", 0.4); return err }, 400_000},
	} {
		t.Run(c.name, func(t *testing.T) {
			l := fixture(t, "", wed)
			if err := c.do(as(l, gone)); err != nil {
				t.Fatal(err)
			}
			// While its process runs, or cannot be judged, it stays open.
			for how, table := range map[string]func() (sessionname.Table, error){
				"running":      procs(wed, gone, me),
				"cannot judge": func() (sessionname.Table, error) { return sessionname.Table{}, errors.New("no table") },
				"not a table":  procs(wed),
			} {
				live := as(l, me)
				live.table = table
				if err := live.Record("other", 0.000001); err != nil {
					t.Fatal(err)
				}
				if got, err := live.Spent("gem"); err != nil || got != 400_000 {
					t.Fatalf("%s: Spent = %d, %v; want the open ceiling", how, got, err)
				}
			}
			// The next command on any account that takes the lock settles it.
			later := as(at(l, wed.Add(time.Hour)), me)
			if err := later.Record("other", 0.000001); err != nil {
				t.Fatal(err)
			}
			if got, err := later.Spent("gem"); err != nil || got != c.want {
				t.Fatalf("Spent = %d, %v; want %d", got, err, c.want)
			}
			des, _ := os.ReadDir(spendDir(l))
			for _, de := range des {
				if !strings.HasSuffix(de.Name(), ".jsonl") || de.Name() == "other.jsonl" {
					continue
				}
				for _, e := range lines(t, l, de.Name()) {
					if e.Open || e.Charge != chargeWhole {
						t.Errorf("%s still holds %+v", de.Name(), e)
					}
				}
			}
		})
	}
	// A process given the same id later is not the owner.
	l := fixture(t, "", wed)
	if _, err := as(l, gone).ReserveCall(keyed("gem", keyA, 0.4)); err != nil {
		t.Fatal(err)
	}
	reused := owner{PID: gone.PID, StartUnix: wed.Add(-time.Minute).Unix()}
	if got, err := as(l, me, reused).Spent("gem"); err != nil || got != 0 {
		t.Fatalf("Spent = %d, %v; want the owner known by its start as well as its id", got, err)
	}
}

func TestAnOpenEntryWithNoOwnerCountsOnlyWhereItWasMade(t *testing.T) {
	l := fixture(t, "", wed)
	writeLedger(t, l, "gem", `{"at":"2026-12-16T10:00:00Z","micro_usd":300000,"open":true,"id":"00ff00ff00ff00ff"}`+"\n")
	if got, err := l.Spent("gem"); err != nil || got != 300_000 {
		t.Fatalf("Spent = %d, %v; want its ceiling in its own week", got, err)
	}
	next := at(l, wed.AddDate(0, 0, 7))
	if got, err := next.Spent("gem"); err != nil || got != 0 {
		t.Fatalf("Spent = %d, %v a week later; want nothing", got, err)
	}
	far := at(l, wed.AddDate(0, 3, 0))
	if err := far.Record("gem", 0.01); err != nil {
		t.Fatal(err)
	}
	if es := lines(t, l, "gem.jsonl"); len(es) != 2 || !slices.ContainsFunc(es, func(e entry) bool { return e.Open && e.MicroUSD == 300_000 }) {
		t.Fatalf("an open entry was dropped or folded: %+v", es)
	}
}

func TestAnEntryCountsByItsKeyOrByItsBlock(t *testing.T) {
	l := fixture(t, "", wed)
	spend := func(c Call) {
		t.Helper()
		r, err := l.ReserveCall(c)
		if err != nil {
			t.Fatal(err)
		}
		if err := r.Settle(float64(c.CeilingMicro)/microPerUSD, true); err != nil {
			t.Fatal(err)
		}
	}
	refused := func(why string, c Call, want bool) {
		t.Helper()
		_, err := l.ReserveCall(c)
		if (err != nil) != want {
			t.Errorf("%s: err = %v, want refused %v", why, err, want)
		}
	}
	spend(keyed("gem", keyA, 0.9))
	refused("the block was renamed, its key kept", keyed("other", keyA, 0.2), true)
	refused("the key was replaced, its block kept", keyed("gem", keyB, 0.2), true)
	refused("another key on another block", keyed("other", keyB, 0.2), false)
	// What the block's own older file holds counts too.
	l = fixture(t, "", wed)
	if err := l.Record("gem", 0.9); err != nil {
		t.Fatal(err)
	}
	refused("spend recorded by block alone", keyed("gem", keyA, 0.2), true)
	refused("the other account", keyed("other", keyB, 0.2), false)
}

func TestATornLineRefusesItsOwnAccountAlone(t *testing.T) {
	l := fixture(t, "", wed)
	var said []string
	l.Warn = func(s string) { said = append(said, s) }
	if _, err := l.ReserveCall(keyed("gem", keyA, 0.3)); err != nil {
		t.Fatal(err)
	}
	name := firstKeyFile(t, l)
	p := filepath.Join(spendDir(l), name)
	raw, _ := os.ReadFile(p)
	if err := os.WriteFile(p, append(raw, []byte("{\"at\":\"2026-12-1\n")...), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := l.ReserveCall(keyed("gem", keyA, 0.1)); err == nil || !strings.Contains(err.Error(), name+" line 2") {
		t.Errorf("the key's own ledger: %v, want a refusal naming the line", err)
	}
	if _, err := l.ReserveCall(keyed("other", keyB, 0.1)); err != nil || len(said) != 0 {
		t.Errorf("another account: %v, warned %q; a torn line there changes nothing here", err, said)
	}
	// The block's key was replaced: what can be read of the old one counts.
	_, err := l.ReserveCall(keyed("gem", keyB, 0.8))
	if err == nil {
		t.Error("the readable entries of the block's earlier key were not counted")
	}
	if len(said) != 1 || !strings.Contains(said[0], name) || !strings.Contains(said[0], "line 2") {
		t.Errorf("warned %q, want one warning naming the line", said)
	}
	if again, _ := os.ReadFile(p); !strings.Contains(string(again), "2026-12-1\n") {
		t.Error("a ledger with a torn line was rewritten without it")
	}
	// A block's own file binds that block, by key or not, and no other, whatever
	// a line of it says.
	l = fixture(t, "", wed)
	writeLedger(t, l, "gem", "not json\n"+`{"block":"other","key_sha256":"`+digestOf(keyB)+`"}`+"\n")
	for who, c := range map[string]Call{"by key": keyed("gem", keyA, 0.1), "by block": {Block: "gem", CeilingMicro: 1}} {
		if _, err := l.ReserveCall(c); err == nil || !strings.Contains(err.Error(), "gem.jsonl line 1") {
			t.Errorf("%s: %v, want a refusal naming the block's file", who, err)
		}
	}
	if _, err := l.ReserveCall(keyed("other", keyB, 0.1)); err != nil {
		t.Errorf("another block: %v", err)
	}
}

func TestAnUnreadableKeyLedgerRefusesItsOwnKeyAndWarnsOnAnothers(t *testing.T) {
	l := fixture(t, "", wed)
	var said []string
	l.Warn = func(s string) { said = append(said, s) }
	if _, err := l.ReserveCall(keyed("gem", keyA, 0.1)); err != nil {
		t.Fatal(err)
	}
	name := firstKeyFile(t, l)
	p := filepath.Join(spendDir(l), name)
	// A link in the file's place cannot be read as a ledger, whoever runs this.
	kept := filepath.Join(t.TempDir(), "kept")
	if err := os.Rename(p, kept); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(kept, p); err != nil {
		t.Fatal(err)
	}
	random := filepath.Join(spendDir(l), randomName)
	older := time.Now().Add(-time.Hour)
	if err := os.Chtimes(random, older, older); err != nil {
		t.Fatal(err)
	}
	if _, err := l.ReserveCall(keyed("gem", keyA, 0.1)); err == nil || !strings.Contains(err.Error(), name) {
		t.Errorf("its own key: %v, want a refusal naming the file", err)
	}
	said = nil
	if _, err := l.ReserveCall(keyed("other", keyB, 0.1)); err != nil {
		t.Errorf("another key: %v", err)
	}
	if len(said) != 1 || !strings.Contains(said[0], name) {
		t.Errorf("another key: warned %q, want one warning naming the file", said)
	}
	// Made again since that file was written, the random value no longer says
	// whose file it is, so it could be anyone's.
	newer := time.Now().Add(time.Hour)
	if err := os.Chtimes(random, newer, newer); err != nil {
		t.Fatal(err)
	}
	for _, c := range []Call{keyed("gem", keyA, 0.1), keyed("other", keyB, 0.1)} {
		if _, err := l.ReserveCall(c); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s with a newer random value: %v, want a refusal naming the file", c.Block, err)
		}
	}
}

func TestTheRandomValueIsMadeOnceAndAnOldLedgerIsKnownWithoutIt(t *testing.T) {
	l := fixture(t, "", wed)
	r, err := l.ReserveCall(keyed("gem", keyA, 0.6))
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Settle(0.6, true); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(spendDir(l), randomName)
	first, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if v, err := hex.DecodeString(strings.TrimSpace(string(first))); err != nil || len(v) < 32 {
		t.Fatalf("the random value holds %d bytes, %v; want at least 32", len(v), err)
	}
	if strings.HasSuffix(randomName, ".jsonl") {
		t.Error("the random value is named as a ledger is")
	}
	if fi, _ := os.Stat(p); fi.Mode().Perm() != 0o600 {
		t.Errorf("the random value's file is %v", fi.Mode().Perm())
	}
	if _, err := l.ReserveCall(keyed("gem", keyA, 0.1)); err != nil {
		t.Fatal(err)
	}
	if again, _ := os.ReadFile(p); string(again) != string(first) || len(keyFiles(t, l)) != 1 {
		t.Fatal("the random value was made twice")
	}
	if err := os.Remove(p); err != nil {
		t.Fatal(err)
	}
	if _, err := l.ReserveCall(keyed("other", keyA, 0.5)); err == nil {
		t.Error("the ledger named under the old random value stopped counting")
	}
	if _, err := l.ReserveCall(keyed("other", keyA, 0.2)); err != nil {
		t.Errorf("what is left still fits: %v", err)
	}
	if n := len(keyFiles(t, l)); n != 2 {
		t.Errorf("%d key ledgers, want the old one and the new", n)
	}
	for name, body := range map[string]string{"too short": "00ff\n", "not hex": strings.Repeat("zz", 40) + "\n"} {
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := l.ReserveCall(keyed("gem", keyB, 0.1)); err == nil || !strings.Contains(err.Error(), randomName) {
			t.Errorf("%s: %v, want a refusal naming the file", name, err)
		}
	}
	// By block alone there is no name to make, so nothing is read or refused.
	if err := l.Check("gem"); err != nil {
		t.Errorf("by block alone: %v", err)
	}
}

func TestNothingShownHoldsAKeyItsDigestOrTheRandomValue(t *testing.T) {
	l := fixture(t, "", wed)
	var shown []string
	l.Warn = func(s string) { shown = append(shown, s) }
	say := func(err error) {
		if err != nil {
			shown = append(shown, err.Error(), fmt.Sprintf("%+v", err), fmt.Sprintf("%#v", err))
		}
	}
	c := keyed("gem", keyA, 0.8)
	r, err := l.ReserveCall(c)
	if err != nil {
		t.Fatal(err)
	}
	shown = append(shown, fmt.Sprintf("%v %+v", c, c), fmt.Sprintf("%+v", *r))
	_, err = l.ReserveCall(keyed("gem", keyA, 0.8))
	say(err)
	say(r.Settle(nan(), true))
	say(r.Settle(0.8, true))
	say(r.Settle(0.8, true))
	say(r.MarkReleased())
	_, err = l.ReserveCall(keyed("gem", keyA, 0.8))
	say(err)
	random, err := os.ReadFile(filepath.Join(spendDir(l), randomName))
	if err != nil {
		t.Fatal(err)
	}
	name := firstKeyFile(t, l)
	if err := os.WriteFile(filepath.Join(spendDir(l), name), []byte("torn "+digestOf(keyA)+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err = l.ReserveCall(keyed("gem", keyA, 0.1))
	say(err)
	_, err = l.ReserveCall(keyed("gem", keyB, 0.1))
	say(err)
	if err := os.WriteFile(filepath.Join(spendDir(l), randomName), []byte(strings.TrimSpace(string(random))[:40]), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err = l.ReserveCall(keyed("gem", keyA, 0.1))
	say(err)
	des, _ := os.ReadDir(spendDir(l))
	for _, de := range des {
		shown = append(shown, de.Name())
	}
	if len(shown) < 12 {
		t.Fatalf("only %d things were shown, so the test proves nothing: %q", len(shown), shown)
	}
	for _, s := range shown {
		for what, bad := range map[string]string{"key": keyA, "digest": digestOf(keyA), "random value": strings.TrimSpace(string(random))[:40]} {
			if strings.Contains(s, bad) {
				t.Errorf("the %s is in %q", what, s)
			}
		}
	}
}

func TestSettledEntriesFoldByHoursKeyBlockAndCharge(t *testing.T) {
	l := fixture(t, block(`,"weekly_limit_usd":100`), wed)
	h := wed.Truncate(time.Hour)
	var opened []*Reservation
	open := func(block string, after time.Duration) {
		t.Helper()
		r, err := at(l, h.Add(after)).ReserveCall(keyed(block, keyA, 0.01))
		if err != nil {
			t.Fatal(err)
		}
		opened = append(opened, r)
	}
	settle := func(r *Reservation, after time.Duration, known bool) {
		t.Helper()
		r.l = at(l, h.Add(after))
		if err := r.Settle(0.01, known); err != nil {
			t.Fatal(err)
		}
	}
	for i := range 12 {
		open("gem", time.Duration(i)*time.Minute)
	}
	open("other", 12*time.Minute)
	for i := range 4 {
		settle(opened[i], 20*time.Minute, true)
		settle(opened[4+i], 21*time.Minute, false)
	}
	settle(opened[12], 22*time.Minute, true)
	for i := range 4 {
		settle(opened[8+i], time.Hour+time.Duration(i)*time.Minute, true)
	}
	l = at(l, h.Add(2*time.Hour))
	es := lines(t, l, firstKeyFile(t, l))
	if len(es) != 4 {
		t.Fatalf("%d lines, want one for each of the four kinds of entry: %+v", len(es), es)
	}
	for _, e := range es {
		want := int64(40_000)
		if e.Block == "other" {
			want = 10_000
		}
		if e.MicroUSD != want || !e.At.Equal(h) {
			t.Errorf("folded entry %+v, want %d at %v", e, want, h)
		}
	}
	if got, _ := l.Spent("gem"); got != 120_000 {
		t.Errorf("Spent = %d, want every micro-dollar kept", got)
	}
}

func TestASettleWithTheClockSetBackStaysAnEntry(t *testing.T) {
	l := fixture(t, "", wed)
	r, err := l.ReserveCall(keyed("gem", keyA, 0.2))
	if err != nil {
		t.Fatal(err)
	}
	r.l = at(l, wed.Add(-2*time.Hour))
	if err := r.Settle(0.2, true); err != nil {
		t.Fatal(err)
	}
	if got, err := l.Spent("gem"); err != nil || got != 200_000 {
		t.Fatalf("Spent = %d, %v; the entry could not be read back", got, err)
	}
}

func TestACallThatCostNothingLeavesNoEntry(t *testing.T) {
	l := fixture(t, "", wed)
	r, err := l.ReserveCall(keyed("gem", keyA, 0.2))
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Settle(0, true); err != nil {
		t.Fatal(err)
	}
	if es := lines(t, l, firstKeyFile(t, l)); len(es) != 0 {
		t.Fatalf("entries = %+v, want none", es)
	}
	if err := r.MarkReleased(); err == nil {
		t.Error("a reservation the ledger no longer holds was marked")
	}
}

func TestACallThatCannotSayHowLongItLastsIsRefused(t *testing.T) {
	l := fixture(t, "", wed)
	for _, d := range []time.Duration{-time.Second, maxLongest + time.Second} {
		c := keyed("gem", keyA, 0.1)
		c.Longest = d
		if _, err := l.ReserveCall(c); err == nil {
			t.Errorf("a call that lasts %v was reserved", d)
		}
	}
	if _, err := l.ReserveCall(Call{Block: "gem", Key: machineload.NewSecret(keyA)}); err == nil {
		t.Error("a call that needs nothing was reserved")
	}
}

func TestABlockOfAnotherKindKeepsItsOwnFile(t *testing.T) {
	o := fixture(t, perToken(`,"weekly_limit_usd":0.5`), wed)
	r, err := o.Reserve("router", 0.2)
	if err != nil {
		t.Fatal(err)
	}
	es := lines(t, o, "router.jsonl")
	if len(es) != 1 || es[0].Key != "" || es[0].Block != "router" || es[0].Owner == nil || es[0].Owner.PID != os.Getpid() {
		t.Fatalf("entries = %+v, want one that names its block and its owner and no key", es)
	}
	if err := r.Settle(0.2, true); err != nil {
		t.Fatal(err)
	}
	if n := len(keyFiles(t, o)); n != 0 {
		t.Fatalf("%d key ledgers for a call made by block alone", n)
	}
	if _, err := os.Stat(filepath.Join(spendDir(o), randomName)); err == nil {
		t.Error("a random value was made for a call that names no key")
	}
}

// Two reservations at one moment, from two processes, never pass what is left.
// Each child reserves and then waits, so none of them counts as gone.
func TestReservationsFromManyProcessesNeverPassWhatIsLeft(t *testing.T) {
	l := fixture(t, "", time.Now())
	const children = 6
	var stdins []io.WriteCloser
	var outs []*bufio.Reader
	var cmds []*exec.Cmd
	for range children {
		cmd := exec.Command(os.Args[0], "-test.run=^TestReserveInAnotherProcess$", "-test.count=1")
		cmd.Env = append(os.Environ(), "ABCD_TEST_SPEND_HOME="+l.Roots.Home, "ABCD_TEST_SPEND_REPO="+l.Roots.Repo)
		in, err := cmd.StdinPipe()
		if err != nil {
			t.Fatal(err)
		}
		out, err := cmd.StdoutPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		stdins, outs, cmds = append(stdins, in), append(outs, bufio.NewReader(out)), append(cmds, cmd)
	}
	got := map[string]int{}
	for _, out := range outs {
		for {
			line, err := out.ReadString('\n')
			if word, ok := strings.CutPrefix(line, "reserve: "); ok {
				got[strings.TrimSpace(word)]++
				break
			}
			if err != nil {
				got["no answer"]++
				break
			}
		}
	}
	for i := range cmds {
		stdins[i].Close()
		_, _ = io.Copy(io.Discard, outs[i])
		_ = cmds[i].Wait()
	}
	if got["fits"] != 3 || got["held"] != children-3 {
		t.Fatalf("answers = %v, want three of 0.3 in one dollar and the rest held", got)
	}
}

func TestReserveInAnotherProcess(t *testing.T) {
	home := os.Getenv("ABCD_TEST_SPEND_HOME")
	if home == "" {
		t.Skip("the child half of TestReservationsFromManyProcessesNeverPassWhatIsLeft")
	}
	l := &Ledger{Roots: layered.Roots{Repo: os.Getenv("ABCD_TEST_SPEND_REPO"), Home: home}}
	_, err := l.ReserveCall(keyed("gem", keyA, 0.3))
	var held *HeldByOpen
	switch {
	case err == nil:
		fmt.Println("reserve: fits")
	case errors.As(err, &held):
		fmt.Println("reserve: held")
	default:
		fmt.Printf("reserve: %v\n", err)
	}
	_, _ = io.Copy(io.Discard, os.Stdin)
}

// The day's, the week's and the month's figures of the person's settings each
// hold a call, and a refusal names the one that did and where it is kept.
func TestEachFigureOfTheSettingsHoldsACall(t *testing.T) {
	for _, c := range []struct {
		entry, setting, flag string
		period               Period
	}{
		{`{"daily_limit_usd":0.5,"weekly_limit_usd":5,"monthly_limit_usd":9}`, "spending.gem.daily_limit_usd", "--daily-limit", Day},
		{`{"daily_limit_usd":5,"weekly_limit_usd":0.5,"monthly_limit_usd":9}`, "spending.gem.weekly_limit_usd", "--weekly-limit", Week},
		{`{"weekly_limit_usd":5,"monthly_limit_usd":0.5}`, "spending.gem.monthly_limit_usd", "--monthly-limit", Month},
	} {
		l := fixture(t, spending(c.entry), wed)
		_, err := l.Reserve("gem", 0.51)
		var fit *DoesNotFit
		if !errors.As(err, &fit) || fit.Period != c.period || !strings.Contains(err.Error(), c.setting) || !strings.Contains(err.Error(), c.flag) {
			t.Errorf("%s: %v, want a *DoesNotFit naming %s", c.entry, err, c.setting)
		}
		if _, err := l.Reserve("gem", 0.5); err != nil {
			t.Errorf("%s: a call that fits every figure was refused: %v", c.entry, err)
		}
		if _, err := l.Reserve("other", 0.9); err != nil {
			t.Errorf("%s: another account was held to gem's figures: %v", c.entry, err)
		}
	}
	// A run's figure caps no period, usable or not.
	for _, entry := range []string{`{"weekly_limit_usd":1,"run_limit_usd":0.01}`, `{"weekly_limit_usd":1,"run_limit_usd":"x"}`} {
		if _, err := fixture(t, spending(entry), wed).Reserve("gem", 0.9); err != nil {
			t.Errorf("%s: %v", entry, err)
		}
	}
}

// A figure that cannot be used refuses the calls of its own account, naming its
// setting, and no others.
func TestAFigureThatCannotBeUsedRefusesItsOwnAccountAlone(t *testing.T) {
	const command, hand = "abcd ahoy connect gem --", "by hand"
	for entry, c := range map[string]struct{ setting, says, never string }{
		`{"daily_limit_usd":"1"}`:                         {"spending.gem.daily_limit_usd", command, hand},
		`{"weekly_limit_usd":0}`:                          {"spending.gem.weekly_limit_usd", command, hand},
		`{"weekly_limit_usd":5,"monthly_limit_usd":null}`: {"spending.gem.monthly_limit_usd", command, hand},
		// No command clears a member abcd does not know, or an entry that is no
		// object, so none is offered.
		`{"week":5}`: {"spending.gem.week", hand, command},
		`5`:          {"spending.gem", hand, command},
	} {
		setting := c.setting
		l := fixture(t, spending(entry), wed)
		var bad *oracle.UnusableLimit
		if _, err := l.Reserve("gem", 0.01); !errors.As(err, &bad) || !strings.Contains(err.Error(), setting) || !strings.Contains(err.Error(), c.says) || strings.Contains(err.Error(), c.never) {
			t.Errorf("%s: Reserve = %v, want a refusal naming %s and saying %q", entry, err, setting, c.says)
		}
		if err := l.Check("gem"); !errors.As(err, &bad) {
			t.Errorf("%s: Check = %v, want the same refusal", entry, err)
		}
		if _, err := l.Reserve("other", 0.5); err != nil {
			t.Errorf("%s: another account was refused: %v", entry, err)
		}
	}
}

// A line with a member this abcd does not know was written by a newer one. It is
// refused and left as it is: read without the member, it would be written back
// without it.
func TestALineANewerAbcdWroteIsRefusedAndKept(t *testing.T) {
	const line = `{"at":"2026-12-16T10:00:00Z","micro_usd":300000,"later":"kept"}` + "\n"
	l := fixture(t, "", wed)
	writeLedger(t, l, "gem", line)
	_, err := l.ReserveCall(Call{Block: "gem", CeilingMicro: 1, Longest: time.Minute})
	if err == nil || !strings.Contains(err.Error(), "gem.jsonl line 1") || !strings.Contains(err.Error(), "update abcd") {
		t.Errorf("%v, want a refusal naming the line and the update", err)
	}
	if err := l.Record("gem", 0.1); err == nil {
		t.Error("a spend was recorded over a line that cannot be read")
	}
	if raw, _ := os.ReadFile(filepath.Join(spendDir(l), "gem.jsonl")); string(raw) != line {
		t.Errorf("the ledger was rewritten:\n%s", raw)
	}
}

// A line that is no entry and says whose it is refuses the calls of that account,
// named by its block or by its key, and those of no other.
func TestALineThatSaysWhoseItIsRefusesThatAccountInAKeysFile(t *testing.T) {
	for what, member := range map[string]string{
		"a member this abcd does not know": `"later":"x"`,
		"a charge it does not know":        `"charge":"later"`,
	} {
		l := fixture(t, "", wed)
		if _, err := l.ReserveCall(keyed("gem", keyA, 0.1)); err != nil {
			t.Fatal(err)
		}
		name := firstKeyFile(t, l)
		p := filepath.Join(spendDir(l), name)
		line := `{"at":"2026-12-16T10:00:00Z","settled":"2026-12-16T10:00:00Z","micro_usd":1000,"block":"gem","key_sha256":"` + digestOf(keyA) + `",` + member + "}\n"
		if err := os.WriteFile(p, []byte(line), 0o600); err != nil {
			t.Fatal(err)
		}
		older := time.Now().Add(-time.Hour)
		if err := os.Chtimes(filepath.Join(spendDir(l), randomName), older, older); err != nil {
			t.Fatal(err)
		}
		_, byBlock := l.Reserve("gem", 0.01)
		_, itsKey := l.ReserveCall(keyed("gem", keyA, 0.01))
		_, newKey := l.ReserveCall(keyed("gem", keyB, 0.01))
		_, sameKey := l.ReserveCall(keyed("other", keyA, 0.01))
		for who, err := range map[string]error{"Check": l.Check("gem"), "Reserve": byBlock, "its key": itsKey, "a new key of its block": newKey, "its key under another block": sameKey} {
			if err == nil || !strings.Contains(err.Error(), name+" line 1") || !strings.Contains(err.Error(), "update abcd") {
				t.Errorf("%s: %s = %v, want a refusal naming the line and the update", what, who, err)
			}
		}
		if _, err := l.ReserveCall(keyed("other", keyB, 0.01)); err != nil {
			t.Errorf("%s: another account was refused: %v", what, err)
		}
		if raw, _ := os.ReadFile(p); string(raw) != line {
			t.Errorf("%s: the ledger was rewritten:\n%s", what, raw)
		}
	}
}

// The key's digest alone says whose a line is, whatever block it names and
// whatever the file is called.
func TestALineThatNamesOnlyTheKeyRefusesTheCallsOfThatKey(t *testing.T) {
	l := fixture(t, "", wed)
	if _, err := l.ReserveCall(keyed("gem", keyA, 0.1)); err != nil {
		t.Fatal(err)
	}
	older := time.Now().Add(-time.Hour)
	if err := os.Chtimes(filepath.Join(spendDir(l), randomName), older, older); err != nil {
		t.Fatal(err)
	}
	name := "key-" + strings.Repeat("0", 64) + ".jsonl"
	line := `{"at":"2026-12-16T10:00:00Z","settled":"2026-12-16T10:00:00Z","micro_usd":1000,"block":"gone","key_sha256":"` + digestOf(keyA) + `","later":"x"}` + "\n"
	if err := os.WriteFile(filepath.Join(spendDir(l), name), []byte(line), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := l.ReserveCall(keyed("gem", keyA, 0.01)); err == nil || !strings.Contains(err.Error(), name+" line 1") {
		t.Errorf("the key the line names: %v, want a refusal naming the line", err)
	}
	if _, err := l.ReserveCall(keyed("gem", keyB, 0.01)); err != nil {
		t.Errorf("another key was refused: %v", err)
	}
}

// gatewayBlocks is gem and spare, two Vertex accounts at a gateway's address,
// and other at Google's own, each held to one US dollar a week.
func gatewayBlocks() string {
	s := strings.Replace(block(`,"weekly_limit_usd":1`), "https://aiplatform.googleapis.com/v1/projects/proj-abcdef/locations/global", "https://gw.example.org/v1", 1)
	return strings.Replace(s, `"other":`, `"spare":{"api":"vertex","base_url":"https://gw.example.org/v1","key":"spare","models":["m-1"],"weekly_limit_usd":1},"other":`, 1)
}

// A key's file is kept for a Vertex block at one of Google's own addresses and
// for no other: a metered block of another kind that names a key is kept by its
// name, and nothing made from its key is written.
func TestAKeyedCallOfAnotherKindIsKeptByItsNameAlone(t *testing.T) {
	l := fixture(t, perToken(`,"weekly_limit_usd":0.5`), wed)
	r, err := l.ReserveCall(keyed("router", keyA, 0.2))
	if err != nil {
		t.Fatal(err)
	}
	if err := r.MarkReleased(); err != nil {
		t.Fatal(err)
	}
	if err := r.Settle(0.2, true); err != nil {
		t.Fatal(err)
	}
	if _, err := l.ReserveCall(keyed("router", keyA, 0.2)); err != nil {
		t.Fatal(err)
	}
	if _, err := l.ReserveCall(keyed("router", keyA, 0.2)); err == nil {
		t.Error("a call past the block's limit was let through")
	}
	des, err := os.ReadDir(spendDir(l))
	if err != nil {
		t.Fatal(err)
	}
	for _, de := range des {
		if de.Name() != lockName && de.Name() != "router.jsonl" {
			t.Errorf("the ledger's folder holds %s", de.Name())
		}
	}
	for _, e := range lines(t, l, "router.jsonl") {
		if e.Key != "" || !e.Gated || e.Block != "router" {
			t.Errorf("entry %+v; want one that names its block, is marked and holds no digest", e)
		}
	}
}

// Once the random value was made again, a key's ledger that cannot be read could
// be any key's, whenever it was last written.
func TestAnUnreadableLedgerRefusesEveryKeyOnceTheRandomValueWasMadeAgain(t *testing.T) {
	l := fixture(t, "", wed)
	r, err := l.ReserveCall(keyed("other", keyA, 0.6))
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Settle(0.6, true); err != nil {
		t.Fatal(err)
	}
	name := firstKeyFile(t, l)
	if err := os.Remove(filepath.Join(spendDir(l), randomName)); err != nil {
		t.Fatal(err)
	}
	// The first call that names a key makes the value again.
	if _, err := l.ReserveCall(keyed("gem", keyB, 0.1)); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(spendDir(l), name)
	if err := os.WriteFile(p, []byte("not json\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	later := time.Now().Add(time.Hour)
	if err := os.Chtimes(p, later, later); err != nil {
		t.Fatal(err)
	}
	for _, c := range []Call{keyed("other", keyA, 0.1), keyed("gem", keyB, 0.1)} {
		if _, err := l.ReserveCall(c); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: %v, want a refusal naming the ledger", c.Block, err)
		}
	}
}

// A block at a gateway's address has its entries in the file under its own name,
// marked as having passed the gate, and nothing made from its key is written.
func TestABlockAtAGatewaysAddressIsKeptByItsNameAlone(t *testing.T) {
	l := fixture(t, gatewayBlocks(), wed)
	r, err := l.ReserveCall(keyed("gem", keyA, 0.4))
	if err != nil {
		t.Fatal(err)
	}
	if err := r.MarkReleased(); err != nil {
		t.Fatal(err)
	}
	nothing := func(when string) {
		t.Helper()
		des, err := os.ReadDir(spendDir(l))
		if err != nil {
			t.Fatal(err)
		}
		for _, de := range des {
			if de.Name() != lockName && de.Name() != "gem.jsonl" {
				t.Errorf("%s: the ledger's folder holds %s", when, de.Name())
			}
		}
		raw, err := os.ReadFile(filepath.Join(spendDir(l), "gem.jsonl"))
		if err != nil {
			t.Fatal(err)
		}
		for _, never := range []string{"key", keyA, digestOf(keyA)} {
			if strings.Contains(string(raw), never) {
				t.Errorf("%s: the ledger holds %q:\n%s", when, never, raw)
			}
		}
		for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
			if !strings.Contains(line, `"block":"gem"`) || !strings.Contains(line, `"gated":true`) {
				t.Errorf("%s: an entry does not name its block and say that it passed the gate: %s", when, line)
			}
		}
	}
	nothing("open")
	if err := r.Settle(0.3, true); err != nil {
		t.Fatal(err)
	}
	if _, err := l.ReserveCall(keyed("gem", keyA, 0.5)); err != nil {
		t.Fatal(err)
	}
	if _, err := l.ReserveCall(keyed("gem", keyA, 0.3)); err == nil {
		t.Error("a call past the block's limit was let through")
	} else if strings.Contains(err.Error(), keyA) || strings.Contains(err.Error(), digestOf(keyA)) {
		t.Errorf("the refusal holds the key or its digest: %v", err)
	}
	nothing("settled, open and refused")
	// What it spent stays with its name when its key is replaced.
	if _, err := l.ReserveCall(keyed("gem", keyB, 0.3)); err == nil {
		t.Error("the block's spend was lost with its key")
	}
	nothing("its key replaced")
	// And with its name alone: no other block counts it on the key it was spent
	// with, which is what a renamed block is to these entries.
	if _, err := l.ReserveCall(keyed("spare", keyA, 0.9)); err != nil {
		t.Errorf("another block counted what a gateway's block spent: %v", err)
	}
}

// A call at a gateway's address counts what its key spent at Google's own, and is
// refused where that ledger cannot be read, whether or not the random value its
// name is made with is still there.
func TestACallAtAGatewaysAddressCountsWhatItsKeySpentElsewhere(t *testing.T) {
	l := fixture(t, gatewayBlocks(), wed)
	r, err := l.ReserveCall(keyed("other", keyA, 0.6))
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Settle(0.6, true); err != nil {
		t.Fatal(err)
	}
	if _, err := l.ReserveCall(keyed("gem", keyA, 0.5)); err == nil {
		t.Error("what the key spent under another block was not counted")
	}
	if _, err := l.ReserveCall(keyed("spare", keyB, 0.5)); err != nil {
		t.Errorf("another key was held to it: %v", err)
	}
	name := firstKeyFile(t, l)
	if err := os.WriteFile(filepath.Join(spendDir(l), name), []byte("not json\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := l.ReserveCall(keyed("gem", keyA, 0.1)); err == nil || !strings.Contains(err.Error(), name) {
		t.Errorf("a torn ledger of its key: %v, want a refusal naming it", err)
	}
	random := filepath.Join(spendDir(l), randomName)
	if err := os.WriteFile(random, []byte("not hex\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := l.ReserveCall(keyed("gem", keyA, 0.1)); err == nil || !strings.Contains(err.Error(), randomName+" does not hold a whole random value") {
		t.Errorf("a random value that cannot be read: %v, want a refusal naming it", err)
	}
	if err := os.Remove(random); err != nil {
		t.Fatal(err)
	}
	if _, err := l.ReserveCall(keyed("gem", keyA, 0.1)); err == nil || !strings.Contains(err.Error(), name) {
		t.Errorf("a ledger that could be its key's: %v, want a refusal naming it", err)
	}
	if _, err := os.Lstat(random); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a call that keeps no key's ledger made the random value again: %v", err)
	}
}

func TestAnAbandonedReservationAtAGatewaysAddressIsChargedAsAKeysIs(t *testing.T) {
	gone, me := isOwner(4001), isOwner(4002)
	l := fixture(t, gatewayBlocks(), wed)
	before := as(l, gone)
	if _, err := before.ReserveCall(keyed("gem", keyA, 0.1)); err != nil {
		t.Fatal(err)
	}
	r, err := before.ReserveCall(keyed("gem", keyA, 0.2))
	if err != nil {
		t.Fatal(err)
	}
	if err := r.MarkReleased(); err != nil {
		t.Fatal(err)
	}
	// One made by block alone, in the same file, keeps its own rule.
	if _, err := before.Reserve("gem", 0.4); err != nil {
		t.Fatal(err)
	}
	later := as(at(l, wed.Add(time.Hour)), me)
	if err := later.Record("other", 0.000001); err != nil {
		t.Fatal(err)
	}
	if got, err := later.Spent("gem"); err != nil || got != 600_000 {
		t.Fatalf("Spent = %d, %v; want 600000: nothing for the key never handed over, and the other two whole", got, err)
	}
}
