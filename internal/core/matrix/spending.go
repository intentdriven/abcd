package matrix

// spending.go holds a run's metered copies and runner judges to its spending cap
// while they work (spc-2612160118357936 step 5). Each has a spender in the run's
// budget from before it starts until what it spent is settled:
//
//   - It holds part of the cap. One on a harness that reports each step's cost
//     (runner.CostByStep) holds its cell's declared cost per copy, and what it
//     has reported once that is more. One on a harness that reports its cost
//     only at its end (runner.CostAtEnd) is handed five times its declared
//     price, never more than what is left of the cap, as that harness's own
//     limit, and holds it whole until it ends; where no price is declared it is
//     handed all that is left (dcn-2612231237584852).
//   - A copy that what is left does not cover waits while another in flight may
//     give some back, and is not made where none can.
//   - Every metered copy in flight is ended once what was spent reaches the cap.
//     Those that report by step are ended sooner where what is left is held by
//     one that reports at its end, so none spends what another was handed.
//   - A cost not known is never nothing. Tokens at a cost of zero count at the
//     cell's declared cost, once a copy, and leave the run's spending unknown
//     where none is declared, which only a run planned by hand can do, so no
//     metered copy is started after it; a step that cannot be read ends its
//     copy; a copy cut off counts at its declared cost at least, since the step
//     it was in is reported by no one; and one whose harness reports at its end,
//     and did not, counts at all it held.
//
// What each held, and then what it spent, is written to the run's records, so
// the next launch counts the same, one after a launch killed outright included.
//
// Two things spend past the cap, and neither can be held: the step, or the
// response, that crosses it is paid for before anyone hears of it.
//
// A sub-agent of an opencode copy would be a third, since run mode prints
// nothing of its session: a cell's run is started without the task tool
// (runner's opencode_grant.go), and a stream that shows its call all the same
// ends its copy, as a step that cannot be read does.
//
// A cost a runner reports in OpenRouter's credits is set against the cap at face
// value, an over-count where a credit is worth less than a dollar and never an
// under-count.

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"slices"
	"strings"
	"sync"

	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/core/lab"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/runner"
)

// spendingSchema is a spending record's shape version.
const spendingSchema = 1

// spending is one metered copy's or judge's record: what it held of the cap as
// it began, and, in a second record beside the first, what it spent.
type spending struct {
	SchemaVersion int    `json:"schema_version"`
	Run           string `json:"run"`
	// What is the copy or the judge's answer it is for (copySpend, judgeSpend).
	What string `json:"what"`
	Cell string `json:"cell"`
	// Held is what it held of the cap as it began, in USD.
	Held float64 `json:"held_usd"`
	// Spent is what it is counted at, nil as it begins.
	Spent *float64 `json:"spent_usd,omitempty"`
	// Unknown says it ran, reported nothing, and its cell declares no cost.
	Unknown bool `json:"unknown,omitempty"`
	// Unsaid says it ended without saying what it cost, so it is counted at all
	// it held.
	Unsaid bool `json:"unsaid,omitempty"`
}

// countedAtHeld is how many of kept are counted at what they held, having ended,
// or been cut off, before they said what they cost, and what that comes to.
func countedAtHeld(kept []spending) (calls int, usd float64) {
	for _, s := range kept {
		switch {
		case s.Spent == nil && s.Held > 0:
			calls, usd = calls+1, usd+s.Held
		case s.Spent != nil && s.Unsaid:
			calls, usd = calls+1, usd+*s.Spent
		}
	}
	return calls, usd
}

// copySpend and judgeSpend name whose spending a record is.
func copySpend(key TrialKey) string { return "copy " + key.String() }

func judgeSpend(role Role, cell, task, label string) string {
	return strings.TrimRight(fmt.Sprintf("%s %s's answer on %s %s", role, cell, task, label), " ")
}

// readSpending is run's spending records, each copy's or judge's last word.
func readSpending(proc stateReader, run string) ([]spending, error) {
	dir := run + "/spending"
	names, err := proc.ListState(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	last := map[string]spending{}
	var ids []string
	for _, n := range names {
		id, stage, _ := strings.Cut(n, ".")
		if stage != "held.json" && stage != "spent.json" {
			return nil, fmt.Errorf("the run's spending records hold %q, which is none", clip(n))
		}
		raw, err := proc.ReadState(dir + "/" + n)
		if err != nil {
			return nil, err
		}
		var s spending
		if err := jsonstrict.Decode(raw, &s); err != nil || s.SchemaVersion != spendingSchema || s.Run != run ||
			!oracle.ReadableCost(s.Held) || (stage == "spent.json") != (s.Spent != nil) || s.Spent != nil && !oracle.ReadableCost(*s.Spent) {
			return nil, fmt.Errorf("the spending record %s does not read as the run's own", n)
		}
		if _, seen := last[id]; !seen {
			ids = append(ids, id)
		}
		if _, seen := last[id]; !seen || s.Spent != nil {
			last[id] = s
		}
	}
	out := make([]spending, 0, len(ids))
	for _, id := range ids {
		out = append(out, last[id])
	}
	return out, nil
}

// spendBudget holds a run's metered copies to its spending cap.
type spendBudget struct {
	mu      sync.Mutex
	cap     *Money
	perCopy map[string]*Money
	// spent is what every copy that has ended is counted at.
	spent float64
	// unknown names the first metered copy whose spend can be reckoned from
	// neither its record nor its cell's declared cost per copy; while one
	// stands, no metered copy is launched.
	unknown string
	// flying is the spenders in flight.
	flying map[*spender]bool
	// settled is closed, and made anew, as each spender settles.
	settled chan struct{}
	// reached says a copy was ended, or not made, because of the cap.
	reached bool
	// keep writes one spending record, named by its id and its stage; nil keeps
	// none.
	keep func(id, stage string, s spending) error
}

// newSpendBudget is run rec's budget, counted from its records, so it holds
// across launches as within one: what each spending record says was spent, or
// was held where its launch was killed before it said; and, for what an abcd
// that kept no such record left, each trial's spend and each metered copy a
// launch began that holds no trial yet (one launching, one made and awaiting its
// score, one interrupted), at the cost its kept trial reports, else its cell's
// declared cost per copy, else unknown.
func newSpendBudget(rec RunRecord, d Declaration, trials []TrialRecord, handed []HandOff, calls []judgeCall, kept []spending) *spendBudget {
	b := &spendBudget{cap: rec.SpendCap, perCopy: map[string]*Money{}, flying: map[*spender]bool{}, settled: make(chan struct{})}
	// A judge cell's declared cost is its cost per answer (plan.go, costOf).
	for _, c := range d.cells() {
		b.perCopy[c.ID] = c.CostPerCopy
	}
	recorded := map[string]bool{}
	for _, s := range kept {
		recorded[s.What] = true
		switch {
		case s.Spent != nil:
			b.spent += *s.Spent
		default:
			b.spent += s.Held
			s.Unknown = s.Held == 0
		}
		if s.Unknown && b.unknown == "" {
			b.unknown = s.What
		}
	}
	// add counts an older record's spend.
	add := func(what, cell string, c *oracle.Cost) {
		switch {
		case recorded[what]:
		case c != nil:
			b.spent += c.Amount
		case b.perCopy[cell] != nil:
			b.spent += b.perCopy[cell].Amount
		case b.unknown == "":
			b.unknown = what
		}
	}
	tried := map[TrialKey]bool{}
	for _, t := range trials {
		tried[t.Key] = true
		if t.Source.Metered() && t.began() {
			add(copySpend(t.Key), t.Key.Cell, t.Cost)
		}
	}
	for _, h := range handed {
		if tried[h.Key] || !h.Source.Metered() {
			continue
		}
		switch h.State {
		case HandOffLaunching, HandOffLaunched, HandOffInterrupted:
		default:
			continue
		}
		var c *oracle.Cost
		if h.Trial != nil {
			c = h.Trial.Cost
		}
		add(copySpend(h.Key), h.Key.Cell, c)
	}
	// Every runner judge answer recorded spent, answered or failed.
	for _, c := range calls {
		if c.Source.Metered() {
			add(judgeSpend(c.Role, c.Cell, c.Task, c.Label), c.Cell, c.Cost)
		}
	}
	return b
}

// spender is one metered copy or judge at work. A nil one is a copy that
// spends nothing, and each of its methods does nothing.
type spender struct {
	b    *spendBudget
	id   string
	what string
	cell string
	// price is its cell's declared cost per copy, nil for none.
	price *float64
	// held is what it holds of the cap whatever it has reported.
	held float64
	// atEnd says its harness reports its cost only at its end, own that what it
	// is handed is its own limit, its price's, and less than what was left of
	// the cap, and unsaid that it ended without saying what it cost.
	atEnd, own, unsaid bool
	// told says the try at work has reported its cost.
	told bool
	// live is what it has reported, seen that it reported a cost at all, and
	// charged that its price was counted for work reported at a cost of zero.
	live          float64
	seen, charged bool
	// before is live as its try began, which a harness that reports at its end
	// knows nothing of.
	before float64
	// unknown says it did work at a cost of zero that nothing prices.
	unknown bool
	// began says its harness was started, and cut that it was ended before it
	// was done, so part of what it spent is reported by no one.
	began, cut bool
	// over is why it was ended, "" while it was not; no try starts after it.
	over string
	end  context.CancelCauseFunc
}

// holds is what s takes of the cap.
func (s *spender) holds() float64 { return max(s.held, s.live) }

// committed is what is spent and held, by every spender or by those in flight
// whose harness reports at its end alone, the others counted at what they have
// reported.
func (b *spendBudget) committed(whole bool) float64 {
	sum := b.spent
	for s := range b.flying {
		if whole || s.atEnd {
			sum += s.holds()
		} else {
			sum += s.live
		}
	}
	return sum
}

// reported is what every copy has been counted at or has reported so far.
func (b *spendBudget) reported() float64 {
	sum := b.spent
	for s := range b.flying {
		sum += s.live
	}
	return sum
}

// begin gives a copy on pin, named by what, its part of the cap before it is
// launched, waiting while what is left does not cover it and a copy in flight
// may give some back. It refuses one the cap cannot cover.
func (b *spendBudget) begin(ctx context.Context, what string, pin CellPin) (*spender, error) {
	if !pin.Source.Metered() {
		return nil, nil
	}
	for {
		s, wait, err := b.take(what, pin)
		if wait == nil {
			return s, err
		}
		select {
		case <-wait:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

// take is one try of begin: the spender, or what to wait for, or why not.
func (b *spendBudget) take(what string, pin CellPin) (*spender, <-chan struct{}, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.cap == nil {
		return nil, nil, fmt.Errorf("cell %s spends, and the run names no spending cap, so its copy is not launched", pin.Cell)
	}
	if b.unknown != "" {
		return nil, nil, fmt.Errorf("the spend of %s is neither recorded nor declared, so the spending cap's remainder cannot be reckoned and no metered copy is launched; "+
			"declare the cell's cost_per_copy in a new run", b.unknown)
	}
	s := &spender{b: b, what: what, cell: pin.Cell, atEnd: runner.CostReportOf(pin.Runner) == runner.CostAtEnd}
	if c := b.perCopy[pin.Cell]; c != nil {
		s.price, s.held = &c.Amount, c.Amount
	}
	left := b.cap.Amount - b.committed(true)
	if s.atEnd {
		// A limit is handed over in hundredths of a cent, never more than what
		// is left.
		left = math.Floor(left*10_000) / 10_000
	}
	if left <= 0 || s.held > left {
		if len(b.flying) > 0 && b.reported() < b.cap.Amount && b.reported()+s.held <= b.cap.Amount {
			return nil, b.settled, nil
		}
		b.reached = true
		return nil, nil, fmt.Errorf(capTooLittle+"%.2f %s, with %.2f spent and %.2f held for the copies in flight, which does not cover a copy of cell %s (%.2f declared), so it waits",
			max(0, left), b.cap.Unit, b.spent, b.committed(true)-b.spent, pin.Cell, s.held)
	}
	if s.atEnd {
		s.held, s.own = handedOf(s.price, left)
	}
	var id [8]byte
	if _, err := rand.Read(id[:]); err != nil {
		return nil, nil, err
	}
	s.id = hex.EncodeToString(id[:])
	if err := b.write(s, "held", nil, false); err != nil {
		return nil, nil, fmt.Errorf("%w: %w", errSpendingUnkept, err)
	}
	b.flying[s] = true
	return s, nil, nil
}

// handedPerPrice is how many times its cell's declared price a launch whose
// harness reports its cost only at its end is handed, room for a price that was
// a guess (dcn-2612231237584852).
const handedPerPrice = 5

// TryLimit is the limit of its own such a launch is handed where its cell
// declares price: the amount it stops at while the cap leaves that much.
func TryLimit(price float64) float64 {
	// A limit is handed over in hundredths of a cent, and one of nothing is none.
	return max(math.Round(handedPerPrice*price*10_000)/10_000, 0.0001)
}

// handedOf is what such a launch holds of left, what is left of the cap:
// handedPerPrice times price and never more than left, all of left where no
// price is declared. own says the limit is its price's.
func handedOf(price *float64, left float64) (held float64, own bool) {
	if price == nil {
		return left, false
	}
	limit := TryLimit(*price)
	if limit >= left {
		return left, false
	}
	return limit, true
}

// errSpendingUnkept is a spending record that could not be written: the run's
// error, since the next launch would count what it held as never spent.
var errSpendingUnkept = errors.New("what the copy may spend could not be written to the run's records")

func (b *spendBudget) write(s *spender, stage string, spent *float64, unknown bool) error {
	if b.keep == nil {
		return nil
	}
	return b.keep(s.id, stage, spending{SchemaVersion: spendingSchema, What: s.what, Cell: s.cell, Held: s.held, Spent: spent, Unknown: unknown, Unsaid: s.unsaid})
}

// meter is the context one try of s's launch runs under, ended with it, and what
// follows its spending there. The context has ended already where s was ended
// between its tries, or before its first, or its earlier tries left nothing of
// what a harness that reports at its end may be handed.
func (s *spender) meter(ctx context.Context) (context.Context, *runner.SpendMeter, func()) {
	if s == nil {
		return ctx, nil, func() {}
	}
	ctx, end := context.WithCancelCause(ctx)
	s.b.mu.Lock()
	defer s.b.mu.Unlock()
	s.end, s.before, s.told = end, s.live, false
	m := &runner.SpendMeter{Started: func() {
		s.b.mu.Lock()
		defer s.b.mu.Unlock()
		s.began = s.began || s.over == ""
	}, Report: s.report}
	if s.atEnd {
		m.Budget, m.BudgetIs, m.Own = s.held-s.live, "the rest of the run's spending cap", s.own
		if s.own {
			m.BudgetIs = "its own limit, five times its declared price"
		}
	}
	switch {
	case s.over != "":
		s.stop(s.over)
	case s.atEnd && m.Budget <= 0 && s.own:
		s.stop(ownHanded)
	case s.atEnd && m.Budget <= 0:
		s.b.reached = true
		s.stop(capHanded)
	}
	return ctx, m, func() { end(nil) }
}

// stop ends s's launch for why, the try at work and any after it.
func (s *spender) stop(why string) {
	s.cut, s.over = true, why
	if s.end != nil {
		s.end(&runner.SpendStop{Why: why})
	}
}

// ownHanded is why a launch is not tried again once its earlier tries spent its
// own limit, which is no word on the run's cap.
const ownHanded = "its earlier tries spent all it was handed, its own limit of five times its declared price"

// capReached is why a copy is ended once the cap is, and the three beside it why
// the cap keeps one from starting, or ends it, before that.
const (
	capReached   = "the run's spending cap was reached while it ran"
	capTooLittle = "the spending cap's remainder is "
	capHanded    = "its earlier tries spent all it was handed of the run's spending cap"
	capHeld      = "what was left of the run's spending cap is held for a copy beside it whose harness reports its cost only at its end"
)

// byTheCap reports whether reason, a copy's or a reading's, is the run's own
// spending cap, whatever was written round it.
func byTheCap(reason string) bool {
	return slices.ContainsFunc([]string{capReached, capTooLittle, capHanded, capHeld}, func(why string) bool { return strings.Contains(reason, why) })
}

// report counts what s's harness said of its cost, and ends whatever the cap no
// longer covers.
func (s *spender) report(r runner.SpendReport) {
	b := s.b
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.flying[s] {
		return
	}
	switch {
	case r.Delegated:
		s.stop("it gave work to a sub-agent, whose spending nothing reports, so its spending cannot be held to the run's cap")
		return
	case r.Unread:
		s.stop("what one of its steps cost could not be read, so its spending cannot be held to the run's cap")
		return
	case r.Unpriced && s.price == nil:
		s.unknown = true
		if b.unknown == "" {
			b.unknown = s.what
		}
	case r.Unpriced:
		s.seen = true
		if !s.charged {
			s.charged = true
			s.live += *s.price
		}
	case s.atEnd:
		s.seen, s.told, s.live = true, true, s.before+r.Cost
	default:
		s.seen = true
		s.live += r.Cost
	}
	if b.reported() >= b.cap.Amount {
		b.reached = true
		for f := range b.flying {
			f.stop(capReached)
		}
		return
	}
	if b.committed(false) < b.cap.Amount {
		return
	}
	for f := range b.flying {
		if !f.atEnd {
			b.reached = true
			f.stop(capHeld)
		}
	}
}

// started reports whether s's harness was started.
func (s *spender) started() bool {
	if s == nil {
		return false
	}
	s.b.mu.Lock()
	defer s.b.mu.Unlock()
	return s.began
}

// unheard reports whether a try that failed as f may have spent more than it
// was heard to: one that was killed, or whose output does not read whole or
// passed its bound.
func unheard(f *runner.Failure) bool {
	return f != nil && (errors.Is(f, runner.ErrKilled) || f.Reason == runner.ReasonUnparsable || f.Cut)
}

// endedInStep reports whether a try that failed as f, nil for one that did not,
// ended inside a step, by its transcript. A try lost to a provider that is down
// before its model did anything opened a step that cost nothing.
func endedInStep(f *runner.Failure, transcript []byte) bool {
	if f != nil && f.ProviderDown() && !f.Began() {
		return false
	}
	return runner.OpenCodeStepOpen(transcript)
}

// unended is told a try of s's launch ended inside a step, whose cost no one
// reported.
func (s *spender) unended() {
	if s == nil {
		return
	}
	s.b.mu.Lock()
	defer s.b.mu.Unlock()
	s.cut = true
}

// tried is told how one try of s's launch failed, nil for one that did not: one
// that may have spent more than it was heard to (unheard) is counted so.
func (s *spender) tried(f *runner.Failure) {
	if s == nil || !unheard(f) {
		return
	}
	s.b.mu.Lock()
	defer s.b.mu.Unlock()
	s.cut = true
	// One that ended without saying what it cost is counted at what it held;
	// one ended while its provider was down, before its model did anything,
	// cost nothing that went unsaid.
	s.unsaid = s.unsaid || s.atEnd && !s.told && (!f.ProviderDown() || f.Began())
}

// settle ends s: what it spent is counted, and written down, and what it held
// beyond that is given back. cost is what its outcome reports, nil for none,
// and ran says its harness ran.
func (s *spender) settle(cost *oracle.Cost, ran bool) error {
	if s == nil {
		return nil
	}
	b := s.b
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.flying, s)
	defer func() { close(b.settled); b.settled = make(chan struct{}) }()
	spent, seen, unknown := s.live, s.seen, s.unknown
	if cost != nil && !s.charged {
		spent, seen = max(spent, cost.Amount), true
	}
	price := 0.0
	if s.price != nil {
		price = *s.price
	}
	switch {
	// A try that ended unsaid counts whether or not its model is seen to have
	// begun.
	case s.atEnd && (s.unsaid || ran && !seen):
		spent, s.unsaid = max(spent, s.held), true
	case !ran && !seen:
	case !seen:
		spent, unknown = price, s.price == nil
	case s.cut:
		spent = max(spent, price)
	}
	b.spent += spent
	if unknown && b.unknown == "" {
		b.unknown = s.what
	}
	if err := b.write(s, "spent", &spent, unknown); err != nil {
		return fmt.Errorf("what %s spent could not be written to the run's records, and the next launch counts it at the %.2f it held: %w", s.what, s.held, err)
	}
	return nil
}

// capped reports whether the cap ended a copy or kept one from being made.
func (b *spendBudget) capped() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.reached
}

// spendings is run's spending records (readSpending).
func (l *copyLauncher) spendings(run string) ([]spending, error) {
	proc, err := lab.OpenProcedure(l.repoRoot, l.labID)
	if err != nil {
		return nil, err
	}
	defer proc.Close()
	return readSpending(proc, run)
}

// keepSpending writes run's spending records to its lab's state.
func (l *copyLauncher) keepSpending(run string) func(id, stage string, s spending) error {
	return func(id, stage string, s spending) error {
		s.Run = run
		data, err := encodeCheck(s)
		if err != nil {
			return err
		}
		proc, err := lab.OpenProcedure(l.repoRoot, l.labID)
		if err != nil {
			return err
		}
		defer proc.Close()
		return proc.WriteState(run+"/spending/"+id+"."+stage+".json", data)
	}
}
