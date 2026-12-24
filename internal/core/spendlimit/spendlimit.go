// Package spendlimit holds the weekly spending limit of a metered provider
// block (iss-2612181504252516, part one): what the person allows a block to
// spend in a week, the priced spend each block has kept this week, and the
// refusal once the week's spend has reached the limit.
//
// The limit is the person's own, read from the machine's
// ~/.abcd.noindex/config.json beside the block (oracle.api.<block>.weekly_limit_usd)
// and never from a repository. With none set, a Vertex account has the shipped
// default of one US dollar a week (the person's ruling, dcn-2612181503259527);
// every other metered route has no default and is refused until a limit is set
// (adr-2611011231015519). The ledger is one owner-only file per block under
// ~/.abcd.noindex/spend/, an entry per priced spend with the time it was
// recorded.
//
// The week is UTC, Monday 00:00 to the next Monday 00:00 (WeekStart), so the
// boundary is the same on every machine and every time zone.
//
// Money is a plain integer of micro-dollars here, not the experiment's
// matrix.Money (a float amount and a unit): that type is owned by the
// experiment code, which this package does not import, and a sum of many small
// float steps drifts where integers do not. The figures come from what the
// runner prices (runner.SpendReport.Cost, in US dollars), which a caller
// hands to Record.
//
// A launch reserves before it starts and settles when it ends
// (adr-2611011231015519, dcn-2612181440273922). Reserve holds the run's per-run
// ceiling against what is left of the week, under the ledger's lock, and
// refuses a launch whose ceiling does not fit with a *DoesNotFit, distinct from
// the limit being reached (*LimitReached) or never set (*NoLimit). Settle
// replaces the ceiling with the priced cost, or, when the cost could not be
// read, charges the whole ceiling. An open reservation counts at its whole
// ceiling, in Spent and Check alike, in the week it was made in: a run that
// crashed keeps its ceiling charged that week (nothing settles it for it), and
// the week's turn is what frees it. A settle made after the turn charges the
// launch's own week. Callers reserve and then settle: a Check followed by a
// Record is not safe against two launches at once, since both can pass the
// Check before either records. Record is only for a run that reserved nothing.
//
// The ledger's size follows time, not the number of steps: settled spend is
// folded into one line per UTC hour, so a block holds at most one line per hour
// of the five weeks kept, and one line per reservation still open.
//
// Nothing here is wired into a route yet: the runner's launches and the
// one-shot provider reviewer will call Reserve before they start and Settle as
// they end, once they are wired (dcn-2612181722450753); Check is the same
// judgment without holding anything.
package spendlimit

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"os"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// DefaultWeeklyUSD is the limit a Vertex block has when the person set none.
const DefaultWeeklyUSD = 1.0

const (
	microPerUSD = 1_000_000
	// keep is how far back an entry is kept: this week and the four before.
	// A week is all a check reads; the rest bounds the file.
	keep         = 5 * 7 * 24 * time.Hour
	ledgerDir    = "spend"
	lockName     = ".lock"
	lockTimeout  = 5 * time.Second
	maxLedgerLen = 1 << 20
	// maxRecordUSD is the most one Record may add: the limit's own ceiling.
	maxRecordUSD = 100000.0
)

// blockRe is a block's name as the configuration spells it, which is also
// what keeps it a single safe file name.
var blockRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)

// Ledger is the weekly spending of the blocks configured under Roots.
type Ledger struct {
	Roots layered.Roots
	// Now is the clock; nil is time.Now.
	Now func() time.Time
}

// New is the ledger of the machine roots name.
func New(roots layered.Roots) *Ledger { return &Ledger{Roots: roots} }

func (l *Ledger) now() time.Time {
	if l.Now != nil {
		return l.Now().UTC()
	}
	return time.Now().UTC()
}

// WeekStart is the start of the week t is in: Monday 00:00 UTC.
func WeekStart(t time.Time) time.Time {
	t = t.UTC()
	back := (int(t.Weekday()) + 6) % 7
	return time.Date(t.Year(), t.Month(), t.Day()-back, 0, 0, 0, 0, time.UTC)
}

// micro is usd in micro-dollars, rounded to the nearest.
func micro(usd float64) int64 { return int64(math.Round(usd * microPerUSD)) }

// LimitReached is the refusal of a start once a block's week is spent.
type LimitReached struct {
	Block                  string
	SpentMicro, LimitMicro int64
	// FromDefault is set when the person set no limit and the shipped
	// default applies.
	FromDefault bool
}

// SettingKey is where the person changes the block's limit.
func SettingKey(block string) string {
	return "oracle.api." + block + "." + oracle.WeeklyLimitKey
}

func usdText(m int64) string { return fmt.Sprintf("$%.2f", float64(m)/microPerUSD) }

func (e *LimitReached) Error() string {
	origin := "set in " + layered.Config.MachineOrigin()
	if e.FromDefault {
		origin = "the shipped default, since none is set in " + layered.Config.MachineOrigin()
	}
	return fmt.Sprintf("provider %s has spent %s this week of its %s limit (%s), so nothing more is started on it until the week turns (Monday 00:00 UTC); "+
		"change the limit with `abcd ahoy connect %s --weekly-limit <usd>`, or by setting %s",
		e.Block, usdText(e.SpentMicro), usdText(e.LimitMicro), origin, e.Block, SettingKey(e.Block))
}

func checkBlock(block string) error {
	if !blockRe.MatchString(block) {
		return fmt.Errorf("spend limit: %q is not a provider block's name", layered.BoundKey(block))
	}
	return nil
}

// NoLimit is the refusal of a start on a metered block that has no weekly
// limit and no default: only a Vertex account has one (dcn-2612181503259527),
// and every other route billed per token is refused until the person sets a
// budget (adr-2611011231015519).
type NoLimit struct{ Block string }

func (e *NoLimit) Error() string {
	return fmt.Sprintf("provider %s has no weekly spending limit, and only a Vertex account has a shipped default, so nothing is started on it until one is set; "+
		"set it with `abcd ahoy connect %s --weekly-limit <usd>`, or by setting %s in %s",
		e.Block, e.Block, SettingKey(e.Block), layered.Config.MachineOrigin())
}

// Limit is block's weekly limit in micro-dollars: the machine configuration's
// (set true), or, for a Vertex block alone, the default (set false). Any other
// block with none has no limit and no default: 0, false. A configuration that
// cannot be read is an error, so a start never passes on a limit it could not
// read.
func (l *Ledger) Limit(block string) (limit int64, set bool, err error) {
	limit, set, _, err = l.limit(block)
	return limit, set, err
}

// limit is Limit with whether the block is one that spends money at all: a
// configured block with no key that is not a Vertex block spends nothing.
func (l *Ledger) limit(block string) (limit int64, set, metered bool, err error) {
	if err := checkBlock(block); err != nil {
		return 0, false, false, err
	}
	cfg, err := oracle.LoadAPI(l.Roots)
	if err != nil {
		return 0, false, false, fmt.Errorf("spend limit: %w", err)
	}
	p, ok := cfg.Provider(block)
	switch {
	case ok && p.WeeklyLimitUSD != nil:
		return micro(*p.WeeklyLimitUSD), true, true, nil
	case ok && p.Kind() == oracle.KindVertex:
		return micro(DefaultWeeklyUSD), false, true, nil
	case ok && p.Key == "":
		return 0, false, false, nil
	}
	return 0, false, true, nil
}

// entry is one line of the ledger. A settled entry is an hour's priced spend;
// an open one (Open, with the ID its Reservation holds) is a launch's ceiling,
// counted at the whole ceiling until the run settles it.
type entry struct {
	At       time.Time `json:"at"`
	MicroUSD int64     `json:"micro_usd"`
	Open     bool      `json:"open,omitempty"`
	ID       string    `json:"id,omitempty"`
}

func (l *Ledger) file(block string) string { return block + ".jsonl" }

// read is the entries of block's ledger within root, none when it is absent.
func (l *Ledger) read(root *os.Root, block string) ([]entry, error) {
	name := abcdhome.Display(ledgerDir, l.file(block))
	if fi, err := root.Stat(l.file(block)); err == nil {
		// A second name for the file (a hard link) would let the ledger be
		// emptied without touching its own path.
		if st, ok := fi.Sys().(*syscall.Stat_t); ok && st.Nlink > 1 {
			return nil, fmt.Errorf("spend limit: %s has another hard link, so it could be changed through that name; it holds the week's spend and must stay as it is, so ask the person to look at it", name)
		}
	}
	raw, err := fsutil.ReadGuardedInRoot(root, l.file(block), maxLedgerLen)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("spend limit: %s could not be read (%v); it holds the week's spend and must stay as it is, so ask the person to look at it", name, err)
	}
	var out []entry
	sc := bufio.NewScanner(bytes.NewReader(raw))
	n := 0
	for sc.Scan() {
		n++
		if strings.TrimSpace(sc.Text()) == "" {
			continue
		}
		var e entry
		if err := json.Unmarshal(sc.Bytes(), &e); err != nil || e.MicroUSD < 0 || e.At.IsZero() {
			return nil, notAnEntry(name, n)
		}
		out = append(out, e)
	}
	if sc.Err() != nil {
		// A line past the scanner's bound would end the scan early and
		// undercount the week.
		return nil, notAnEntry(name, n+1)
	}
	return out, nil
}

// notAnEntry is the refusal of a ledger line that is not an entry. The file
// holds the week's spend, so the remedy is the person's: a deleted ledger
// would let every start pass.
func notAnEntry(name string, line int) error {
	return fmt.Errorf("spend limit: %s line %d is not an entry; it holds the week's spend and must stay as it is, so ask the person to fix that line", name, line)
}

func (l *Ledger) open(create bool) (*os.Root, error) {
	if l.Roots.Home == "" {
		return nil, errors.New("spend limit: this account's home is not usable, so there is nowhere to keep the ledger")
	}
	if create {
		return fsutil.EnsureHomeScope(l.Roots.Home, abcdhome.Rel(ledgerDir), abcdhome.DirMode)
	}
	return fsutil.OpenHomeScope(l.Roots.Home, abcdhome.Rel(ledgerDir))
}

// Spent is block's priced spend in micro-dollars this week.
func (l *Ledger) Spent(block string) (int64, error) {
	if err := checkBlock(block); err != nil {
		return 0, err
	}
	root, err := l.open(false)
	if errors.Is(err, os.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("spend limit: %w", err)
	}
	defer root.Close()
	entries, err := l.read(root, block)
	if err != nil {
		return 0, err
	}
	return sumWeek(entries, WeekStart(l.now())), nil
}

// satAdd adds two non-negative amounts, stopping at the largest figure rather
// than wrapping to a negative one.
func satAdd(a, b int64) int64 {
	if a > math.MaxInt64-b {
		return math.MaxInt64
	}
	return a + b
}

// sumWeek is the spend of the week starting at from: the entries in
// [from, from+7d). An entry dated after the week is not this week's spend.
func sumWeek(entries []entry, from time.Time) int64 {
	var sum int64
	to := from.AddDate(0, 0, 7)
	for _, e := range entries {
		if !e.At.Before(from) && e.At.Before(to) {
			sum = satAdd(sum, e.MicroUSD)
		}
	}
	return sum
}

// Record adds usd, a priced spend in US dollars, to block's week. Nothing is
// recorded for zero; a negative or non-finite figure is refused. Entries older
// than five weeks are dropped as it writes.
func (l *Ledger) Record(block string, usd float64) error {
	if err := checkBlock(block); err != nil {
		return err
	}
	if math.IsNaN(usd) || math.IsInf(usd, 0) || usd < 0 || usd > maxRecordUSD {
		return fmt.Errorf("spend limit: %v is not an amount spent in one step (at most %v US dollars)", usd, maxRecordUSD)
	}
	m := micro(usd)
	if m == 0 {
		return nil
	}
	return l.mutate(block, func(entries []entry, now time.Time) ([]entry, error) {
		return append(entries, entry{At: now, MicroUSD: m}), nil
	})
}

// mutate reads block's ledger under its lock, lets change return the new
// entries, and writes them folded: one line per UTC hour for the settled
// spend (the hours align with the week's start, so folding loses none of a
// week's spend, and the file's size follows time, not the number of steps), and
// each open reservation as a line of its own until it is settled. Entries older
// than five weeks are dropped.
func (l *Ledger) mutate(block string, change func(entries []entry, now time.Time) ([]entry, error)) error {
	root, err := l.open(true)
	if err != nil {
		return fmt.Errorf("spend limit: %w", err)
	}
	defer root.Close()
	now := l.now()
	return fsutil.WithFileLockIn(root, lockName, lockTimeout, func() error {
		entries, err := l.read(root, block)
		if err != nil {
			return err
		}
		if entries, err = change(entries, now); err != nil {
			return err
		}
		byHour := map[time.Time]int64{}
		var open []entry
		for _, e := range entries {
			if e.At.Before(now.Add(-keep)) {
				continue
			}
			if e.Open {
				open = append(open, e)
				continue
			}
			h := e.At.UTC().Truncate(time.Hour)
			byHour[h] = satAdd(byHour[h], e.MicroUSD)
		}
		var folded []entry
		for _, h := range slices.SortedFunc(maps.Keys(byHour), func(a, b time.Time) int { return a.Compare(b) }) {
			folded = append(folded, entry{At: h, MicroUSD: byHour[h]})
		}
		var out bytes.Buffer
		for _, e := range append(folded, open...) {
			line, err := json.Marshal(e)
			if err != nil {
				return err
			}
			out.Write(append(line, '\n'))
		}
		if err := fsutil.WriteFileAtomicInRoot(root, l.file(block), out.Bytes(), abcdhome.FileMode); err != nil {
			return fmt.Errorf("spend limit: %s could not be written: %v", abcdhome.Display(ledgerDir, l.file(block)), err)
		}
		return nil
	})
}

// DoesNotFit is the refusal of a launch whose per-run ceiling does not fit in
// what is left of the week's limit once the week's spend and every open
// reservation are counted. It is not the limit being reached: a smaller
// ceiling, or the week's turn, may fit.
type DoesNotFit struct {
	Block                                string
	CeilingMicro, SpentMicro, LimitMicro int64
	FromDefault                          bool
}

func (e *DoesNotFit) Error() string {
	origin := "set in " + layered.Config.MachineOrigin()
	if e.FromDefault {
		origin = "the shipped default, since none is set in " + layered.Config.MachineOrigin()
	}
	left := e.LimitMicro - e.SpentMicro
	return fmt.Sprintf("provider %s: this launch's ceiling of %s does not fit in what is left of the week's limit (%s left of %s, %s spent or reserved; %s), so it is not started; "+
		"wait for the week to turn (Monday 00:00 UTC), start it with a smaller ceiling, or change the limit with `abcd ahoy connect %s --weekly-limit <usd>` or by setting %s",
		e.Block, usdText(e.CeilingMicro), usdText(left), usdText(e.LimitMicro), usdText(e.SpentMicro), origin, e.Block, SettingKey(e.Block))
}

// Reservation is a launch's per-run ceiling held against the week.
type Reservation struct {
	l            *Ledger
	Block        string
	ID           string
	CeilingMicro int64
}

// Reserve holds ceilingUSD, the most a launch on block may cost, against what
// is left of the week's limit, under the ledger's lock, and returns the
// reservation the run settles when it ends. It refuses with what Check refuses
// (*NoLimit, *LimitReached, an unreadable limit or ledger), and with a
// *DoesNotFit when the week's spend, every open reservation and this ceiling
// together exceed the limit; a ceiling equal to what is left fits. Nothing is
// held on a refusal.
func (l *Ledger) Reserve(block string, ceilingUSD float64) (*Reservation, error) {
	if err := checkBlock(block); err != nil {
		return nil, err
	}
	if math.IsNaN(ceilingUSD) || math.IsInf(ceilingUSD, 0) || ceilingUSD <= 0 || ceilingUSD > maxRecordUSD {
		return nil, fmt.Errorf("spend limit: %v is not a ceiling for one run (above 0 and at most %v US dollars)", ceilingUSD, maxRecordUSD)
	}
	limit, set, metered, err := l.limit(block)
	if err != nil {
		return nil, err
	}
	ceiling := micro(ceilingUSD)
	if ceiling == 0 {
		ceiling = 1
	}
	r := &Reservation{l: l, Block: block, CeilingMicro: ceiling}
	if !metered {
		// A block that spends nothing holds nothing back.
		return r, nil
	}
	if !set && limit == 0 {
		return nil, &NoLimit{Block: block}
	}
	var id [8]byte
	if _, err := rand.Read(id[:]); err != nil {
		return nil, fmt.Errorf("spend limit: %w", err)
	}
	r.ID = hex.EncodeToString(id[:])
	err = l.mutate(block, func(entries []entry, now time.Time) ([]entry, error) {
		spent := sumWeek(entries, WeekStart(now))
		if spent >= limit {
			return nil, &LimitReached{Block: block, SpentMicro: spent, LimitMicro: limit, FromDefault: !set}
		}
		if satAdd(spent, ceiling) > limit {
			return nil, &DoesNotFit{Block: block, CeilingMicro: ceiling, SpentMicro: spent, LimitMicro: limit, FromDefault: !set}
		}
		return append(entries, entry{At: now, MicroUSD: ceiling, Open: true, ID: r.ID}), nil
	})
	if err != nil {
		return nil, err
	}
	return r, nil
}

// Settle ends the reservation: the run's priced cost, usd, replaces the ceiling
// when known, and the whole ceiling stands when the cost could not be read
// (known false), so a run that cannot be priced is charged the most it could
// have cost. A cost above the ceiling is charged as it is. A reservation is
// settled once; one the ledger no longer holds open is refused. The charge
// belongs to the week the launch started in.
func (r *Reservation) Settle(usd float64, known bool) error {
	if r.ID == "" {
		return nil // the block spends nothing, so nothing was held
	}
	var cost int64
	if known {
		if math.IsNaN(usd) || math.IsInf(usd, 0) || usd < 0 || usd > maxRecordUSD {
			return fmt.Errorf("spend limit: %v is not a cost for one run (at most %v US dollars)", usd, maxRecordUSD)
		}
		cost = micro(usd)
	}
	return r.l.mutate(r.Block, func(entries []entry, _ time.Time) ([]entry, error) {
		for i, e := range entries {
			if e.Open && e.ID == r.ID {
				if known {
					entries[i].MicroUSD = cost
				}
				entries[i].Open, entries[i].ID = false, ""
				return entries, nil
			}
		}
		return nil, fmt.Errorf("spend limit: the reservation %s on %s is not open in the ledger (settled already, or older than the five weeks kept); its charge stands as the ledger has it", r.ID, r.Block)
	})
}

// Check refuses a start on block once this week's priced spend has reached its
// limit, with a *LimitReached naming the block and the setting. A metered block
// with no limit set and no default (anything but a Vertex account) is refused
// with a *NoLimit; a block that spends nothing (configured with no key) passes.
// Anything it cannot read refuses too: a start never passes on a limit it
// could not judge.
func (l *Ledger) Check(block string) error {
	limit, set, metered, err := l.limit(block)
	if err != nil {
		return err
	}
	if !metered {
		return nil
	}
	if !set && limit == 0 {
		return &NoLimit{Block: block}
	}
	spent, err := l.Spent(block)
	if err != nil {
		return err
	}
	if spent >= limit {
		return &LimitReached{Block: block, SpentMicro: spent, LimitMicro: limit, FromDefault: !set}
	}
	return nil
}
