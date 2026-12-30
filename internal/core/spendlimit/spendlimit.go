// Package spendlimit holds the spending limits of a metered provider block
// (iss-2612181504252516, part one; itd-2612232132490271): what the person allows
// a block to spend, the spend each account has kept, and the refusal of a call
// that does not fit.
//
// The limits are the person's own, read from the machine's
// ~/.abcd.noindex/config.json and never from a repository. There is no shipped
// default: a metered account with no weekly limit set is refused (*NoLimit).
//
// The ledger is a folder of owner-only files under ~/.abcd.noindex/spend/, one
// for each key of a Vertex block at one of Google's own addresses (book.go), so
// two such blocks that hold one key share what it spends and a renamed one keeps
// it. Every other block's calls, and a call made by block alone, naming no key,
// are kept in a file under the block's name, and stay with that name
// (dcn-2612241345353899). An entry counts where its key or its block is the
// caller's.
//
// Each cap holds one period: the UTC day, the UTC week from Monday 00:00, or the
// UTC month (periods.go), so the boundaries are the same on every machine and in
// every time zone.
//
// Money is a plain integer of micro-dollars here, not the experiment's
// matrix.Money (a float amount and a unit): that type is owned by the
// experiment code, which this package does not import, and a sum of many small
// float steps drifts where integers do not. An amount rounds up to a whole
// micro-dollar and a cap rounds down.
//
// A call reserves before it starts and settles when it ends
// (adr-2611011231015519, dcn-2612181440273922). ReserveCall holds the most the
// call may cost against every cap, under the ledger's lock, and refuses one that
// does not fit with a *DoesNotFit, distinct from a cap being reached
// (*LimitReached), from one that only calls still open keep out (*HeldByOpen)
// and from no limit being set (*NoLimit). Settle replaces the ceiling with the
// priced cost, or, when the cost could not be read, charges the whole ceiling.
// An open reservation counts whole in every period until it is settled, and its
// charge then counts in full in each period it was open in. One whose process is
// gone is settled by the next command that takes the lock (owner.go): whole, or
// at nothing where its key was never handed over. Callers reserve and then
// settle: a Check followed by a Record is not safe against two calls at once,
// since both can pass the Check before either records. Record is only for a run
// that reserved nothing.
//
// What a call on a Gemini model costs is worked out from a dated table of the
// provider's own prices built into abcd (rates.go). A clock earlier than the day
// it was read refuses every reservation.
//
// The ledger's size follows time, not the number of calls: settled spend is
// folded by the hours it was opened and settled in.
//
// One caller reserves here: a build's connected review
// (internal/core/implement/loop), sent to a Vertex account with a key. A figure
// holds those calls alone: no other call on the same key is held to it or
// counted in it. The ledger is the account's own home's, so two accounts on one
// computer, or two computers, holding one key each spend up to the figure.
package spendlimit

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"os"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/sessionname"
	"github.com/intentdriven/abcd/internal/fsutil"
)

const (
	microPerUSD = 1_000_000
	// maxRecordUSD is the most one Record may add: the limit's own ceiling.
	maxRecordUSD = 100000.0
	// maxLongest is the longest a call may say it can last.
	maxLongest = 31 * 24 * time.Hour
)

// Ledger is the spending of the accounts configured under Roots.
type Ledger struct {
	Roots layered.Roots
	// Now is the clock; nil is time.Now.
	Now func() time.Time
	// Warn is told what another account's ledger could not say, where that
	// does not refuse the call; nil drops it.
	Warn func(string)

	// self, table and rates stand in for this process, the process table and the
	// rate table built into abcd in a test.
	self  *owner
	table func() (sessionname.Table, error)
	rates *RateTable
}

func (l *Ledger) now() time.Time {
	if l.Now != nil {
		return l.Now().UTC()
	}
	return time.Now().UTC()
}

func (l *Ledger) warn(s string) {
	if l.Warn != nil {
		l.Warn(s)
	}
}

// Holds reports whether a call on block is held to a figure: every block that
// can cost money, and one with no key that the person gave a figure. A figure
// that cannot be read, and a held block with no weekly figure, are refused as
// ReserveCall refuses them.
func (l *Ledger) Holds(block string) (bool, error) {
	_, p, err := l.capsToHold(block)
	return p != nil, err
}

// UseTable makes l price from t in place of the table built into this abcd; nil
// keeps the built-in one.
func (l *Ledger) UseTable(t *RateTable) { l.rates = t }

// TooLow is a *LimitTooLow for the first of block's figures that is smaller than
// ceiling itself, which no turn of its period lets a call of that ceiling
// through, and nil where every figure holds one such call. A figure that cannot
// be read is an error.
func (l *Ledger) TooLow(block string, ceilingMicro int64) error {
	caps, _, err := l.caps(block)
	if err != nil {
		return err
	}
	for _, c := range caps {
		if ceilingMicro > c.Micro {
			return &LimitTooLow{Block: block, Period: c.Period, LimitMicro: c.Micro, CeilingMicro: ceilingMicro, Setting: c.Setting}
		}
	}
	return nil
}

// SettingKey is where the person changes the block's weekly limit.
func SettingKey(block string) string {
	return oracle.LimitSetting(block, oracle.WeeklyLimitKey)
}

func checkBlock(block string) error {
	if !blockRe.MatchString(block) {
		return fmt.Errorf("spend limit: %q is not a provider block's name", layered.BoundKey(block))
	}
	return nil
}

// NoLimit is what Check and a reservation answer on a metered block, of whatever
// kind, that has no weekly limit. Nothing calls either for a route.
type NoLimit struct {
	Block string
	// Unknown is set for a name no block is configured under, and Keyless for a
	// block that holds no key and has another figure: no command sets a limit on
	// either.
	Unknown, Keyless bool
}

func (e *NoLimit) Error() string {
	switch {
	case e.Unknown:
		return fmt.Sprintf("provider %s is not configured, so nothing is started on it", e.Block)
	case e.Keyless:
		return fmt.Sprintf("provider %s holds no key and has a spending figure but no weekly limit, so nothing is started on it; set %s in %s by hand, or take its other figures out there",
			e.Block, SettingKey(e.Block), layered.Config.MachineOrigin())
	}
	return fmt.Sprintf("provider %s has no weekly spending limit, so nothing is started on it until one is set; "+
		"set it with `abcd ahoy connect %s --weekly-limit <usd>`, or by setting %s in %s",
		e.Block, e.Block, SettingKey(e.Block), layered.Config.MachineOrigin())
}

// Limit is block's weekly limit in micro-dollars as the machine configuration has
// it, and whether one is set. A configuration that cannot be read is an error, so
// a start never passes on a limit it could not read.
func (l *Ledger) Limit(block string) (limit int64, set bool, err error) {
	caps, _, err := l.caps(block)
	if err != nil {
		return 0, false, err
	}
	for _, c := range caps {
		if c.Period == Week {
			return c.Micro, true, nil
		}
	}
	return 0, false, nil
}

// caps are the limits in force on block, with its provider, nil where none is
// configured under that name. A period with no figure set has no cap. A figure
// that stands and cannot be used is an error that names it, since what it would
// hold cannot be judged.
func (l *Ledger) caps(block string) (caps []limitFigure, provider *oracle.Provider, err error) {
	if err := checkBlock(block); err != nil {
		return nil, nil, err
	}
	cfg, err := oracle.LoadAPI(l.Roots)
	if err != nil {
		return nil, nil, fmt.Errorf("spend limit: %w", err)
	}
	p, ok := cfg.Provider(block)
	if !ok {
		return nil, nil, nil
	}
	for _, f := range []struct {
		period Period
		key    string
	}{{Day, oracle.DailyLimitKey}, {Week, oracle.WeeklyLimitKey}, {Month, oracle.MonthlyLimitKey}} {
		usd, err := p.LimitUSD(f.key)
		if err != nil {
			_, adjective, flag, _ := f.period.words()
			err = fmt.Errorf("provider %s: its %s limit cannot be judged, so nothing is started on it: %w", block, adjective, err)
			// An entry no command clears says itself what to take out.
			var u *oracle.UnusableLimit
			if !errors.As(err, &u) || !u.ByHand {
				err = fmt.Errorf("%w; set it again with `abcd ahoy connect %s %s <usd>`", err, block, flag)
			}
			return nil, nil, err
		}
		if usd != nil {
			caps = append(caps, limitFigure{Period: f.period, Micro: microDown(*usd), Setting: oracle.LimitSetting(block, f.key)})
		}
	}
	return caps, &p, nil
}

// capsToHold is caps with a block that has no weekly limit refused, and with no
// provider for one that spends nothing: a configured block with no key that is
// not a Vertex block, unless the person gave it a figure.
func (l *Ledger) capsToHold(block string) ([]limitFigure, *oracle.Provider, error) {
	caps, p, err := l.caps(block)
	if err != nil {
		return nil, nil, err
	}
	if p != nil && !p.Metered() && len(caps) == 0 {
		return nil, nil, nil
	}
	for _, c := range caps {
		if c.Period == Week {
			return caps, p, nil
		}
	}
	return nil, nil, &NoLimit{Block: block, Unknown: p == nil, Keyless: p != nil && !p.Metered()}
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

// book is every ledger, read under the lock at one moment.
type book struct {
	root  *os.Root
	now   time.Time
	files []*ledgerFile
}

// file is the ledger name, an empty one where there is none.
func (b *book) file(name string) *ledgerFile {
	for _, f := range b.files {
		if f.name == name {
			return f
		}
	}
	f := readFile(b.root, name)
	b.files = append(b.files, f)
	return f
}

// locked runs do on the ledgers under the lock. The clock is read once, there,
// so two commands never take the lock in one order and the time in another.
// Reservations whose process is gone are settled first and kept whatever do
// answers; one that cannot be written now is judged as settled all the same and
// left for the next command, unless do writes that ledger itself.
func (l *Ledger) locked(do func(b *book) error) error {
	root, err := l.open(true)
	if err != nil {
		return fmt.Errorf("spend limit: %w", err)
	}
	defer root.Close()
	// The first read of this process's identity starts a process, so it is
	// made before the lock is taken.
	l.me()
	return fsutil.WithFileLockIn(root, lockName, lockTimeout, func() error {
		b := &book{root: root, now: l.now()}
		if b.files, err = readAll(root); err != nil {
			return err
		}
		l.settleAbandoned(b.files, b.now)
		for _, f := range b.files {
			if f.changed && f.torn == 0 {
				_ = f.write(root, b.now)
			}
		}
		return do(b)
	})
}

// peek is every entry that counts for block now, read without the lock and
// writing nothing: each ledger is replaced whole, so none is read half written.
func (l *Ledger) peek(block string) ([]entry, time.Time, error) {
	if err := checkBlock(block); err != nil {
		return nil, time.Time{}, err
	}
	root, err := l.open(false)
	if errors.Is(err, os.ErrNotExist) {
		return nil, l.now(), nil
	}
	if err != nil {
		return nil, time.Time{}, fmt.Errorf("spend limit: %w", err)
	}
	defer root.Close()
	files, err := readAll(root)
	if err != nil {
		return nil, time.Time{}, err
	}
	now := l.now()
	l.settleAbandoned(files, now)
	entries, err := counted(files, account{block: block}, now, l.warn)
	return entries, now, err
}

// Spent is block's spend in micro-dollars this week, calls still open at their
// ceilings.
func (l *Ledger) Spent(block string) (int64, error) {
	entries, now, err := l.peek(block)
	if err != nil {
		return 0, err
	}
	from := Week.start(now)
	settled, held := sumPeriod(entries, from, Week.next(from))
	return satAdd(settled, held), nil
}

// Record adds usd, a priced spend in US dollars, to block's own ledger. Nothing is
// recorded for zero; a negative or non-finite figure is refused. The money is
// spent, so no cap and no clock refuses it.
func (l *Ledger) Record(block string, usd float64) error {
	if err := checkBlock(block); err != nil {
		return err
	}
	if math.IsNaN(usd) || math.IsInf(usd, 0) || usd < 0 || usd > maxRecordUSD {
		return fmt.Errorf("spend limit: %v is not an amount spent in one step (at most %v US dollars)", usd, maxRecordUSD)
	}
	m := microUp(usd)
	if m == 0 {
		return nil
	}
	return l.locked(func(b *book) error {
		f := b.file(blockFile(block))
		f.entries = append(f.entries, entry{At: b.now, Settled: b.now, MicroUSD: m, Block: block, Charge: chargePriced})
		return f.write(b.root, b.now)
	})
}

// Call is what a reservation is asked for.
type Call struct {
	Block string
	// Key is the key the call is made with, whose ledger it is held to; unset,
	// the call is made by block alone. It is held in memory only, and printed by
	// no verb.
	Key machineload.Secret
	// CeilingMicro is the most the call may cost, in micro-dollars.
	CeilingMicro int64
	// Longest is the longest the call can last. It is held to the caps of every
	// period it can reach.
	Longest time.Duration
}

// Reservation is a call's ceiling held against the caps.
type Reservation struct {
	l            *Ledger
	file         string
	Block        string
	ID           string
	CeilingMicro int64
}

// Reserve is ReserveCall for a run on block that names no key and may cost at
// most ceilingUSD. A block that spends nothing holds nothing back.
func (l *Ledger) Reserve(block string, ceilingUSD float64) (*Reservation, error) {
	if err := checkBlock(block); err != nil {
		return nil, err
	}
	if math.IsNaN(ceilingUSD) || math.IsInf(ceilingUSD, 0) || ceilingUSD <= 0 || ceilingUSD > maxRecordUSD {
		return nil, fmt.Errorf("spend limit: %v is not a ceiling for one run (above 0 and at most %v US dollars)", ceilingUSD, maxRecordUSD)
	}
	return l.ReserveCall(Call{Block: block, CeilingMicro: microUp(ceilingUSD)})
}

// ReserveCall holds c's ceiling against every cap in force, under the ledger's
// lock, and returns the reservation the call settles when it ends. It refuses
// with what Check refuses (*NoLimit, *LimitReached, a clock set wrong, an
// unreadable limit or ledger), with a *DoesNotFit when what is spent, every open reservation and this
// ceiling together exceed a cap, and with a *HeldByOpen when only the open ones
// keep it out; a ceiling equal to what is left fits. Nothing is held on a
// refusal.
func (l *Ledger) ReserveCall(c Call) (*Reservation, error) {
	if c.CeilingMicro <= 0 || c.CeilingMicro > maxRecordUSD*microPerUSD {
		return nil, fmt.Errorf("spend limit: %d micro-dollars is not a ceiling for one call", c.CeilingMicro)
	}
	if c.Longest < 0 || c.Longest > maxLongest {
		return nil, fmt.Errorf("spend limit: %v is not how long one call can last (at most %v)", c.Longest, maxLongest)
	}
	caps, p, err := l.capsToHold(c.Block)
	if err != nil {
		return nil, err
	}
	r := &Reservation{l: l, Block: c.Block, CeilingMicro: c.CeilingMicro}
	if p == nil {
		return r, nil
	}
	var id [8]byte
	if _, err := rand.Read(id[:]); err != nil {
		return nil, fmt.Errorf("spend limit: %w", err)
	}
	err = l.locked(func(b *book) error {
		if err := l.checkClock(b.now); err != nil {
			return err
		}
		a, err := accountOf(b, c.Block, c.Key, p.AtGoogle())
		if err != nil {
			return err
		}
		entries, err := counted(b.files, a, b.now, l.warn)
		if err != nil {
			return err
		}
		if err := judge(c.Block, caps, entries, b.now, c.Longest, c.CeilingMicro); err != nil {
			return err
		}
		me := l.me()
		e := entry{At: b.now, MicroUSD: c.CeilingMicro, Open: true, ID: hex.EncodeToString(id[:]),
			Block: c.Block, LongestMS: c.Longest.Milliseconds(), Owner: &me}
		if a.byKey {
			e.Key = a.digest
		} else {
			e.Gated = a.digest != ""
		}
		f := b.file(a.file())
		f.entries = append(f.entries, e)
		r.file = f.name
		return f.write(b.root, b.now)
	})
	if err != nil {
		return nil, err
	}
	r.ID = hex.EncodeToString(id[:])
	return r, nil
}

// change replaces the reservation's open entry with what do makes of it, none
// where do answers false.
func (r *Reservation) change(do func(e entry, now time.Time) (entry, bool)) error {
	return r.l.locked(func(b *book) error {
		f := b.file(r.file)
		for i, e := range f.entries {
			if !e.Open || e.ID != r.ID {
				continue
			}
			if e, ok := do(e, b.now); ok {
				f.entries[i] = e
			} else {
				f.entries = append(f.entries[:i], f.entries[i+1:]...)
			}
			return f.write(b.root, b.now)
		}
		if f.torn > 0 || f.err != nil {
			return f.refusal()
		}
		return fmt.Errorf("spend limit: the reservation %s on %s is not open in the ledger (settled already, or by a command that found its process gone); its charge stands as the ledger has it", r.ID, r.Block)
	})
}

// MarkReleased records that the reservation's key is about to be handed to a
// request. It is called first, and nothing is sent where it fails: a reservation
// not marked is charged nothing if its process ends.
func (r *Reservation) MarkReleased() error {
	if r.ID == "" {
		return nil
	}
	return r.change(func(e entry, _ time.Time) (entry, bool) {
		e.Released = true
		return e, true
	})
}

// Settle ends the reservation: the call's priced cost, usd, replaces the ceiling
// when known, and the whole ceiling stands when the cost could not be read
// (known false), so a call that cannot be priced is charged the most it could
// have cost. A cost above the ceiling is charged as it is, and one of nothing
// leaves no entry. A reservation is settled once; one the ledger no longer holds
// open is refused. The charge counts in full in every period from the one the
// call was opened in to the one it is settled in.
func (r *Reservation) Settle(usd float64, known bool) error {
	if r.ID == "" {
		return nil // the block spends nothing, so nothing was held
	}
	var cost int64
	if known {
		if math.IsNaN(usd) || math.IsInf(usd, 0) || usd < 0 || usd > maxRecordUSD {
			return fmt.Errorf("spend limit: %v is not a cost for one run (at most %v US dollars)", usd, maxRecordUSD)
		}
		cost = microUp(usd)
	}
	return r.change(func(e entry, now time.Time) (entry, bool) {
		if !known {
			return e.settled(now, e.MicroUSD, chargeWhole), true
		}
		return e.settled(now, cost, chargePriced), cost > 0
	})
}

// Check refuses a start on block once a cap is reached, with a *LimitReached
// naming the block and the setting. A metered block with no weekly limit set is
// refused with a *NoLimit, and so is a name no block is configured under; a block
// that spends nothing (one with no key and no figure that is not a Vertex block)
// passes. It names no key, so it counts by block alone. A limit or a ledger of
// block's that it cannot read refuses too.
func (l *Ledger) Check(block string) error {
	caps, p, err := l.capsToHold(block)
	if err != nil || p == nil {
		return err
	}
	if err := l.checkClock(l.now()); err != nil {
		return err
	}
	entries, now, err := l.peek(block)
	if err != nil {
		return err
	}
	return judge(block, caps, entries, now, 0, 0)
}

// Short is, for each of block's figures with less left now than a call of
// ceilingMicro needs, what ReserveCall would refuse that call with, and none
// where every figure holds one. It writes nothing. A limit, a clock or a ledger
// it cannot judge by is the error.
func (l *Ledger) Short(block string, ceilingMicro int64) (short []error, err error) {
	caps, p, err := l.capsToHold(block)
	if err != nil || p == nil {
		return nil, err
	}
	if err := l.checkClock(l.now()); err != nil {
		return nil, err
	}
	entries, now, err := l.peek(block)
	if err != nil {
		return nil, err
	}
	// Each figure is judged by itself, so one that clears sooner never hides
	// one that clears later.
	for _, c := range caps {
		if err := judge(block, []limitFigure{c}, entries, now, 0, ceilingMicro); err != nil {
			short = append(short, err)
		}
	}
	return short, nil
}
