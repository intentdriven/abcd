// Package spendlimit holds the weekly spending limit of a metered provider
// block (iss-2612181504252516, part one): what the person allows a block to
// spend in a week, the priced spend each block has kept this week, and the
// refusal once the week's spend has reached the limit.
//
// The limit is the person's own, read from the machine's
// ~/.abcd.noindex/config.json beside the block (oracle.api.<block>.weekly_limit_usd)
// and never from a repository; with none set the shipped default of one US
// dollar a week applies. The ledger is one owner-only file per block under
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
// Nothing here is wired into a route yet: the runner's launches and the
// one-shot provider reviewer call Check before they start and Record as a
// priced step ends.
package spendlimit

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// DefaultWeeklyUSD is the limit a block has when the person set none.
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

// Limit is block's weekly limit in micro-dollars: the machine configuration's,
// or the default, with set false. A configuration that cannot be read is an
// error, so a start never passes on a limit it could not read.
func (l *Ledger) Limit(block string) (limit int64, set bool, err error) {
	if err := checkBlock(block); err != nil {
		return 0, false, err
	}
	cfg, err := oracle.LoadAPI(l.Roots)
	if err != nil {
		return 0, false, fmt.Errorf("spend limit: %w", err)
	}
	if p, ok := cfg.Provider(block); ok && p.WeeklyLimitUSD != nil {
		return micro(*p.WeeklyLimitUSD), true, nil
	}
	return micro(DefaultWeeklyUSD), false, nil
}

type entry struct {
	At       time.Time `json:"at"`
	MicroUSD int64     `json:"micro_usd"`
}

func (l *Ledger) file(block string) string { return block + ".jsonl" }

// read is the entries of block's ledger within root, none when it is absent.
func (l *Ledger) read(root *os.Root, block string) ([]entry, error) {
	raw, err := fsutil.ReadGuardedInRoot(root, l.file(block), maxLedgerLen)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("spend limit: %s could not be read: %v", abcdhome.Display(ledgerDir, l.file(block)), err)
	}
	var out []entry
	sc := bufio.NewScanner(bytes.NewReader(raw))
	for n := 1; sc.Scan(); n++ {
		if strings.TrimSpace(sc.Text()) == "" {
			continue
		}
		var e entry
		if err := json.Unmarshal(sc.Bytes(), &e); err != nil || e.MicroUSD < 0 || e.At.IsZero() {
			return nil, fmt.Errorf("spend limit: %s line %d is not an entry; remove the file to start the week afresh, or fix the line",
				abcdhome.Display(ledgerDir, l.file(block)), n)
		}
		out = append(out, e)
	}
	return out, nil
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
	return sumSince(entries, WeekStart(l.now())), nil
}

func sumSince(entries []entry, from time.Time) int64 {
	var sum int64
	for _, e := range entries {
		if !e.At.Before(from) {
			sum += e.MicroUSD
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
	if math.IsNaN(usd) || math.IsInf(usd, 0) || usd < 0 {
		return fmt.Errorf("spend limit: %v is not an amount spent", usd)
	}
	m := micro(usd)
	if m == 0 {
		return nil
	}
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
		var out bytes.Buffer
		for _, e := range append(entries, entry{At: now, MicroUSD: m}) {
			if e.At.Before(now.Add(-keep)) {
				continue
			}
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

// Check refuses a start on block once this week's priced spend has reached its
// limit, with a *LimitReached naming the block and the setting. Anything it
// cannot read refuses too: a start never passes on a limit it could not judge.
func (l *Ledger) Check(block string) error {
	limit, set, err := l.Limit(block)
	if err != nil {
		return err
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
