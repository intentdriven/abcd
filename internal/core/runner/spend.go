package runner

// spend.go follows what a launch costs while it runs (spc-2612160118357936 step
// 5), so whoever holds several launches to one spending cap can end them as it
// is reached. opencode reports each step's cost in the step_finish event that
// ends the step, for the run's own session alone: run mode prints no event of a
// sub-agent's (opencode 1.18.31, run.ts), so a cell's run is started without
// the task tool (opencode_grant.go), and a stream that shows its call all the
// same says the spending is not known. claude reports none until its closing
// result event, whose total_cost_usd is the whole run's, and takes
// --max-budget-usd, which stops a print-mode run once its own estimate of its
// spending reaches that amount (code.claude.com/docs/en/cli-reference and
// .../agent-sdk/cost-tracking, read 2026-12-16: the per-step output count is a
// placeholder, so no cost can be worked out from its stream; an error result
// carries the total too; and spend can pass the limit, by the response that
// crosses it).

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"regexp"
	"slices"
	"strconv"
	"sync"

	"github.com/intentdriven/abcd/internal/core/oracle"
)

// CostReport is how a runner's harness says what a run of it costs.
type CostReport string

const (
	// CostByStep: as each step of the run ends.
	CostByStep CostReport = "by_step"
	// CostAtEnd: once, as the run ends, and it holds itself to a limit it is
	// handed at its start.
	CostAtEnd CostReport = "at_end"
)

// CostReportOf is how the runner named reports its cost, "" for one that does
// neither: nothing can hold a launch on it to a spending cap.
func CostReportOf(runner string) CostReport {
	switch runner {
	case OpenCode:
		return CostByStep
	case Claude:
		return CostAtEnd
	}
	return ""
}

// SpendReport is one thing a running harness said of its cost.
type SpendReport struct {
	// Cost is the step's in USD, or, for a harness that reports at its end, the
	// whole run's.
	Cost float64
	// Unpriced says the cost is zero though the work used tokens, or does not
	// say how many it used: the harness knows no price for the model, and the
	// work was not free.
	Unpriced bool
	// Unread says a step ended and what it cost cannot be read.
	Unread bool
	// Delegated says the run gave work to a sub-agent, whose cost nothing
	// reports.
	Delegated bool
}

// SpendMeter follows one launch's spending.
type SpendMeter struct {
	// Budget is the most the launch may spend, in USD, handed to a harness that
	// reports its cost at its end (CostAtEnd) as its own limit; 0 hands none.
	Budget float64
	// BudgetIs says in abcd's words what Budget is, for the reason a launch that
	// stopped at it is shown with; "" says nothing of it.
	BudgetIs string
	// Own says Budget is the launch's own limit, less than what was left of the
	// run's cap: a launch whose harness stops at it was tried and did not
	// finish, as one that met its time limit (ErrOwnLimit).
	Own bool
	// Started is called once the harness is about to be started on its role, so
	// a launch that failed before it is known to have spent nothing.
	Started func()
	// Report is called as each report is read, on the goroutine that reads the
	// harness's output, so it must return at once.
	Report func(SpendReport)
}

func (m *SpendMeter) started() {
	if m != nil && m.Started != nil {
		m.Started()
	}
}

// ErrSpendCap is a launch ended over what it spends and not over its work:
// abcd ended it (SpendStop), or its harness stopped at the limit it was handed.
var ErrSpendCap = errors.New("ended by its spending cap")

// ErrOwnLimit is a launch whose harness stopped at its own spending limit: it
// is its model's failure, and says nothing of the run's cap.
var ErrOwnLimit = errors.New("stopped at its own spending limit")

// SpendStop is the cause a launch's context is cancelled with to end it over
// what it spends; Why finishes the sentence that says so, in abcd's words.
type SpendStop struct{ Why string }

func (s *SpendStop) Error() string { return s.Why }
func (s *SpendStop) Unwrap() error { return ErrSpendCap }

// spendStopped is why ctx was ended over what its launch spends, nil where it was
// not.
func spendStopped(ctx context.Context) *SpendStop {
	var over *SpendStop
	if errors.As(context.Cause(ctx), &over) {
		return over
	}
	return nil
}

// atWork reports whether the output of a launch on harness that was ended over
// its spending shows its model at work. Such a launch is cut off in the middle
// of a step, which neither harness has reported a spend of or said a word from:
// opencode then shows the step as started, and claude its thinking, or a message
// that is no error. Other failures are read by what their model did alone
// (Failure.Worked), since a step also starts where its provider then fails it.
func atWork(harness string, out []byte) bool {
	for _, line := range bytes.Split(out, []byte("\n")) {
		var ev struct {
			Type    string          `json:"type"`
			Subtype string          `json:"subtype"`
			Error   json.RawMessage `json:"error"`
		}
		if json.Unmarshal(bytes.TrimSpace(line), &ev) != nil {
			continue
		}
		switch {
		case harness == OpenCode && slices.Contains([]string{"step_start", "step_finish", "text", "reasoning", "tool_use"}, ev.Type),
			harness == Claude && ev.Type == "assistant" && len(ev.Error) == 0,
			harness == Claude && ev.Type == "system" && ev.Subtype == "thinking_tokens":
			return true
		}
	}
	return false
}

// spendMaxLine is the longest line of a harness's output the tap reads whole; a
// longer one is read by its start, which names its event.
const spendMaxLine = activityMaxLine

// spendTap reads a launch's output as it is written, line by line, and hands
// what each line says of its cost to the launch's meter. Nothing is reported
// once it is closed.
type spendTap struct {
	report func(SpendReport)
	// read is what one line says of the run's cost; ok is false for nothing.
	read func(line []byte, whole bool) (r SpendReport, ok bool)

	mu     sync.Mutex
	line   []byte
	cut    bool
	closed bool
}

// newSpendTap is a tap for m reading by read; nil where m asks for no report.
func newSpendTap(m *SpendMeter, read func([]byte, bool) (SpendReport, bool)) *spendTap {
	if m == nil || m.Report == nil {
		return nil
	}
	return &spendTap{report: m.Report, read: read}
}

// Write takes the next bytes of the output. It never fails.
func (t *spendTap) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	n := len(p)
	for !t.closed && len(p) > 0 {
		i := bytes.IndexByte(p, '\n')
		piece := p
		if i >= 0 {
			piece = p[:i]
		}
		if room := spendMaxLine - len(t.line); len(piece) > room {
			piece, t.cut = piece[:room], true
		}
		t.line = append(t.line, piece...)
		if i < 0 {
			break
		}
		t.endLine()
		p = p[i+1:]
	}
	return n, nil
}

func (t *spendTap) endLine() {
	if line := bytes.TrimSpace(t.line); len(line) > 0 {
		if r, ok := t.read(line, !t.cut); ok {
			t.report(r)
		}
	}
	t.line, t.cut = t.line[:0], false
}

// Close reads a last line the harness did not end, and ends the tap.
func (t *spendTap) Close() {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if !t.closed {
		t.endLine()
		t.closed = true
	}
}

// tapped is stdout's tap with also beside it, either of which may be nil.
func tapped(stdout io.Writer, also *spendTap) io.Writer {
	switch {
	case also == nil:
		return stdout
	case stdout == nil:
		return also
	}
	return io.MultiWriter(stdout, also)
}

// openCodeStepRe is the start of a step_finish event, which a line too long or
// too broken to read whole is still known by.
var openCodeStepRe = regexp.MustCompile(`^\{\s*"type"\s*:\s*"step_finish"`)

// openCodeToolUseRe is the start of a tool_use event and openCodeTaskToolRe
// the task tool's name in one, by which a line too long or too broken to read
// whole is still known. Such a line of another tool whose input holds a member
// "tool" naming the task tool matches too, and is taken for a task call, which
// ends the copy rather than let its spending go unseen.
var (
	openCodeToolUseRe  = regexp.MustCompile(`^\{\s*"type"\s*:\s*"tool_use"`)
	openCodeTaskToolRe = regexp.MustCompile(`"tool"\s*:\s*"` + taskTool + `"`)
)

// openCodeTaskCall reports whether line of opencode's output is a call of its
// task tool, which run mode prints once the sub-agent has ended.
func openCodeTaskCall(line []byte, whole bool) bool {
	var ev struct {
		Type string `json:"type"`
		Part struct {
			Tool string `json:"tool"`
		} `json:"part"`
	}
	if !whole || json.Unmarshal(line, &ev) != nil {
		return openCodeToolUseRe.Match(line) && openCodeTaskToolRe.Match(line)
	}
	return ev.Type == "tool_use" && ev.Part.Tool == taskTool
}

// OpenCodeDelegated reports whether an opencode launch's transcript shows a
// call of the task tool, so its sub-agent spent what no event reports.
func OpenCodeDelegated(transcript []byte) bool {
	for _, line := range bytes.Split(transcript, []byte("\n")) {
		if openCodeTaskCall(bytes.TrimSpace(line), true) {
			return true
		}
	}
	return false
}

// OpenCodeStepOpen reports whether an opencode launch's transcript ends inside
// a step: its last step_start has no step_finish, so what that step cost was
// never reported.
func OpenCodeStepOpen(transcript []byte) bool {
	open := false
	for _, line := range bytes.Split(transcript, []byte("\n")) {
		line = bytes.TrimSpace(line)
		if openCodeStepRe.Match(line) {
			open = false
			continue
		}
		var ev struct {
			Type string `json:"type"`
		}
		if json.Unmarshal(line, &ev) == nil && ev.Type == "step_start" {
			open = true
		}
	}
	return open
}

// openCodeSpend is what one line of opencode's output says of the run's cost: a
// finished step's, unreadable where the event does not read or names no
// readable cost, or that a sub-agent spent what is not reported. A line that is
// no event at all says nothing here: its run is unparsable, which is its own
// failure (parseOpenCode).
func openCodeSpend(line []byte, whole bool) (SpendReport, bool) {
	unread := SpendReport{Unread: true}
	if openCodeTaskCall(line, whole) {
		return SpendReport{Delegated: true, Unread: true}, true
	}
	var ev struct {
		Type string `json:"type"`
	}
	if !whole || json.Unmarshal(line, &ev) != nil {
		return unread, openCodeStepRe.Match(line)
	}
	if ev.Type != "step_finish" {
		return SpendReport{}, false
	}
	var st openCodeStep
	if json.Unmarshal(line, &st) != nil || st.Part.Cost == nil || !oracle.ReadableCost(*st.Part.Cost) {
		return unread, true
	}
	r := SpendReport{Cost: *st.Part.Cost}
	if r.Cost == 0 {
		t := st.Part.Tokens
		r.Unpriced = t == nil || anyAbove(0, t.Input, t.Output, t.Reasoning, t.Cache.Read, t.Cache.Write) ||
			t.Input == nil && t.Output == nil
	}
	return r, true
}

// claudeSpend is what one line of claude's output says of the run's cost: its
// result event's total. One that carries none, or a zero on a result that is an
// error, which a crashed session's may be whatever it spent, says nothing.
func claudeSpend(line []byte, whole bool) (SpendReport, bool) {
	var ev claudeEvent
	var m claudeMeter
	if !whole || json.Unmarshal(line, &ev) != nil || ev.Type != "result" || json.Unmarshal(line, &m) != nil ||
		m.TotalCostUSD == nil || !oracle.ReadableCost(*m.TotalCostUSD) {
		return SpendReport{}, false
	}
	r := SpendReport{Cost: *m.TotalCostUSD}
	if r.Cost == 0 {
		if ev.IsError {
			return SpendReport{}, false
		}
		u := m.Usage
		r.Unpriced = anyAbove(0, u.InputTokens, u.OutputTokens, u.CacheReadInputTokens, u.CacheCreationInputTokens) ||
			u.InputTokens == nil && u.OutputTokens == nil
	}
	return r, true
}

func anyAbove(n int, counts ...*int) bool {
	for _, c := range counts {
		if c != nil && *c > n {
			return true
		}
	}
	return false
}

// budgetFlag is claude's own limit on what the run may spend, none where req
// names none.
func budgetFlag(a []string, req Request) []string {
	if req.Spend == nil || req.Spend.Budget <= 0 {
		return a
	}
	return append(a, "--max-budget-usd="+strconv.FormatFloat(req.Spend.Budget, 'f', -1, 64))
}

// claudeBudgetSpent reports whether the run stopped at the limit it was handed:
// its result event says so.
func claudeBudgetSpent(out []byte) bool {
	for _, line := range bytes.Split(out, []byte("\n")) {
		var ev claudeEvent
		if json.Unmarshal(bytes.TrimSpace(line), &ev) == nil && ev.Type == "result" && ev.Subtype == "error_max_budget_usd" {
			return true
		}
	}
	return false
}
