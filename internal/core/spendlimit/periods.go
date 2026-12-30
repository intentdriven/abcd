package spendlimit

import (
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/layered"
)

// periods.go holds what is spent against the caps: the UTC day, the UTC week
// from Monday and the UTC month, each its own cap.

// Period is one of the three spans a cap holds.
type Period string

const (
	Day   Period = "day"
	Week  Period = "week"
	Month Period = "month"
)

// start is the start of the period of kind p that t is in, 00:00 UTC.
func (p Period) start(t time.Time) time.Time {
	t = t.UTC()
	y, m, d := t.Date()
	switch p {
	case Week:
		d -= (int(t.Weekday()) + 6) % 7
	case Month:
		d = 1
	}
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// next is the start of the period after the one that starts at from.
func (p Period) next(from time.Time) time.Time {
	switch p {
	case Week:
		return from.AddDate(0, 0, 7)
	case Month:
		return from.AddDate(0, 1, 0)
	}
	return from.AddDate(0, 0, 1)
}

// words are how a message says p: spent this week, a weekly limit, the flag that
// changes it, and when it turns.
func (p Period) words() (this, adjective, flag, turns string) {
	switch p {
	case Day:
		return "today", "daily", "--daily-limit", "the day turns (00:00 UTC)"
	case Month:
		return "this month", "monthly", "--monthly-limit", "the month turns (the 1st, 00:00 UTC)"
	}
	return "this week", "weekly", "--weekly-limit", "the week turns (Monday 00:00 UTC)"
}

// limitFigure is one cap in force on an account.
type limitFigure struct {
	Period Period
	Micro  int64
	// Setting is where the person changes it.
	Setting string
}

// microUp is usd in micro-dollars, a part of one counted as a whole one: what is
// charged or set aside is never less than the amount. It works on the decimal
// the figure was written as, so 0.07 is 70000 and not a float's hair above it.
func microUp(usd float64) int64 {
	q, rest := microParts(usd)
	if rest {
		q++
	}
	return q
}

// microDown is usd in micro-dollars with a part of one left out: a cap is never
// more than the figure the person gave.
func microDown(usd float64) int64 {
	q, _ := microParts(usd)
	return q
}

func microParts(usd float64) (whole int64, rest bool) {
	r, ok := new(big.Rat).SetString(strconv.FormatFloat(usd, 'f', -1, 64))
	if !ok {
		return math.MaxInt64, false
	}
	r.Mul(r, big.NewRat(microPerUSD, 1))
	q, m := new(big.Int).QuoRem(r.Num(), r.Denom(), new(big.Int))
	if !q.IsInt64() {
		return math.MaxInt64, false
	}
	return q.Int64(), m.Sign() != 0
}

// usdText is an amount to the micro-dollar, with at least the cents: rounding it
// for show could print a cap and a spend that differ as the same figure.
func usdText(m int64) string {
	s := fmt.Sprintf("%d.%06d", m/microPerUSD, m%microPerUSD)
	dot := strings.IndexByte(s, '.')
	for len(s) > dot+3 && s[len(s)-1] == '0' {
		s = s[:len(s)-1]
	}
	return "$" + s
}

// USD is an amount of micro-dollars as a message writes it.
func USD(micro int64) string { return usdText(micro) }

// satAdd adds two non-negative amounts, stopping at the largest figure rather
// than wrapping to a negative one.
func satAdd(a, b int64) int64 {
	if a > math.MaxInt64-b {
		return math.MaxInt64
	}
	return a + b
}

// sumPeriod is what entries hold of the period from from up to to: what was
// charged, and what calls still open set aside.
func sumPeriod(entries []entry, from, to time.Time) (settled, held int64) {
	for _, e := range entries {
		switch {
		case !e.in(from, to):
		case e.Open:
			held = satAdd(held, e.MicroUSD)
		default:
			settled = satAdd(settled, e.MicroUSD)
		}
	}
	return settled, held
}

// judge refuses a call on block that needs ceiling and can last longest, where it
// does not fit every cap in every period from now to the last it can reach. A
// ceiling of 0 asks only whether a cap is reached.
//
// What was charged is judged first, whatever is open: it does not pass when the
// open calls end. A cap is reached where the charge alone reaches it, and the call
// does not fit where the charge and its ceiling pass it. Only where neither holds
// is a call kept out by what the open ones set aside.
func judge(block string, caps []limitFigure, entries []entry, now time.Time, longest time.Duration, ceiling int64) error {
	var held error
	for _, c := range caps {
		for from := c.Period.start(now); !from.After(now.Add(longest)); from = c.Period.next(from) {
			settled, open := sumPeriod(entries, from, c.Period.next(from))
			all := satAdd(settled, open)
			at := capAt{Block: block, Period: c.Period, From: from, Later: from.After(now), Setting: c.Setting, ChargedMicro: settled, HeldMicro: open, LimitMicro: c.Micro}
			switch {
			case settled >= c.Micro:
				return &LimitReached{at}
			case satAdd(settled, ceiling) > c.Micro:
				return &DoesNotFit{capAt: at, CeilingMicro: ceiling}
			case held != nil:
			case ceiling > 0 && satAdd(all, ceiling) > c.Micro:
				held = &HeldByOpen{capAt: at, CeilingMicro: ceiling, refused: &DoesNotFit{capAt: at, CeilingMicro: ceiling}}
			case all >= c.Micro:
				held = &HeldByOpen{capAt: at}
			}
		}
	}
	return held
}

// capAt is a cap in one period, as a refusal names it.
type capAt struct {
	Block  string
	Period Period
	// From is when the period starts.
	From time.Time
	// Later is set for a period the call would only reach by lasting into it.
	Later bool
	// Setting is where the person changes the cap.
	Setting string
	// ChargedMicro is what the period was charged, and HeldMicro what calls still
	// open set aside of it.
	ChargedMicro, HeldMicro, LimitMicro int64
}

// leftMicro is what neither the charge nor the open calls take of the cap.
func (c capAt) leftMicro() int64 {
	return max(c.LimitMicro-satAdd(c.ChargedMicro, c.HeldMicro), 0)
}

func (c capAt) origin() string { return "set in " + layered.Config.MachineOrigin() }

// when is the period in words: this week, or the later one that starts on a day.
func (c capAt) when() string {
	this, _, _, _ := c.Period.words()
	if c.Later {
		return fmt.Sprintf("in the %s from %s, which this call can last into,", c.Period, c.From.Format(time.DateOnly))
	}
	return this
}

func (c capAt) change() string {
	_, _, flag, _ := c.Period.words()
	return fmt.Sprintf("change the limit with `abcd ahoy connect %s %s <usd>`, or by setting %s", c.Block, flag, c.Setting)
}

// LimitReached is the refusal of a start once a period's cap is spent.
type LimitReached struct{ capAt }

func (e *LimitReached) Error() string {
	_, _, _, turns := e.Period.words()
	return fmt.Sprintf("provider %s has spent %s %s of its %s limit (%s), so nothing more is started on it until %s; %s",
		e.Block, usdText(e.ChargedMicro), e.when(), usdText(e.LimitMicro), e.origin(), turns, e.change())
}

// DoesNotFit is the refusal of a call whose ceiling does not fit in what is left
// of a cap. It is not the cap being reached: a smaller ceiling, or the period's
// turn, may fit.
type DoesNotFit struct {
	capAt
	CeilingMicro int64
}

func (e *DoesNotFit) Error() string {
	_, adjective, _, turns := e.Period.words()
	return fmt.Sprintf("provider %s: a ceiling of %s does not fit in what is left %s of the %s limit (%s left of %s: %s charged, %s set aside for open calls; %s), so it is not started; "+
		"wait until %s, start it with a smaller ceiling, or %s",
		e.Block, usdText(e.CeilingMicro), e.when(), adjective, usdText(e.leftMicro()), usdText(e.LimitMicro), usdText(e.ChargedMicro), usdText(e.HeldMicro), e.origin(), turns, e.change())
}

// Waits is the refusal as a caller says it that chooses no ceiling: what is
// left, and when there is room again.
func (e *DoesNotFit) Waits() string {
	_, adjective, _, turns := e.Period.words()
	return fmt.Sprintf("provider %s: the smallest request costs %s, which does not fit in what is left %s of the %s limit (%s left of %s; %s); wait until %s, or %s",
		e.Block, usdText(e.CeilingMicro), e.when(), adjective, usdText(e.leftMicro()), usdText(e.LimitMicro), e.origin(), turns, e.change())
}

// LimitTooLow is the refusal of a call whose ceiling is above a figure itself: it
// does not wait for a period to turn, since no period holds it.
type LimitTooLow struct {
	Block                    string
	Period                   Period
	LimitMicro, CeilingMicro int64
	// Setting is where the person changes the figure.
	Setting string
}

func (e *LimitTooLow) Error() string {
	_, adjective, flag, _ := e.Period.words()
	return fmt.Sprintf("provider %s: its %s limit of %s (set in %s) is smaller than the %s this call sets aside, so no %s lets it through; "+
		"raise it with `abcd ahoy connect %s %s <usd>`, or by setting %s",
		e.Block, adjective, usdText(e.LimitMicro), layered.Config.MachineOrigin(), usdText(e.CeilingMicro), e.Period, e.Block, flag, e.Setting)
}

// HeldByOpen is the refusal of a call that would fit but for others still open,
// which is no cap reached: it fits once they end. For a call with a ceiling it
// wraps the *DoesNotFit the cap gives while they are open.
type HeldByOpen struct {
	capAt
	CeilingMicro int64
	refused      error
}

func (e *HeldByOpen) Unwrap() error { return e.refused }

func (e *HeldByOpen) Error() string {
	_, adjective, _, _ := e.Period.words()
	needs := ""
	if e.CeilingMicro > 0 {
		needs = " and this one needs " + usdText(e.CeilingMicro)
	}
	return fmt.Sprintf("provider %s: calls that are still open hold %s %s of the %s limit (%s left of %s: %s charged; %s)%s, so it is not started yet; "+
		"it fits once they end, so try again then, or %s",
		e.Block, usdText(e.HeldMicro), e.when(), adjective, usdText(e.leftMicro()), usdText(e.LimitMicro), usdText(e.ChargedMicro), e.origin(), needs, e.change())
}
