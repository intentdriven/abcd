package dashboard

// status.go — the status row's first tiles (spc-2610040741034208 step 11):
// Checkout, Model, Context, Usage, Spend, and Next release or Next release
// cut, each from the record its verb owns (D25), each naming its registry
// entries (internal/core/figures) so the page can explain it and draw a
// derived value apart. A record without a gap step's field reads as not
// recorded yet, never as zero. Each later tile is added by the step that
// lands what it leads to (D34).

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/figures"
	"github.com/intentdriven/abcd/internal/core/launch"
	"github.com/intentdriven/abcd/internal/core/rules"
)

// The views a tile is drawn in.
var (
	viewsBoth = []string{RoleProductThinker, RoleFacilitator}
	viewsTF   = []string{RoleFacilitator}
)

// The thresholds the tiles turn amber at (the status row's design).
const (
	contextAmberPct = 80
	usageAmberPct   = 90
)

// maxFindingRows bounds the findings an opened Next release tile lists; the
// rest are counted in one row.
const maxFindingRows = 20

// statusInputs is what the snapshot read for the status row, already cut to
// this project (D35).
type statusInputs struct {
	// now is the snapshot's clock: a usage window whose reset time it has
	// passed has started again.
	now      time.Time
	checkout checkoutState
	// session is this project's newest session's last payload; nil when
	// none is recorded.
	session *rules.FillRecord
	spend   spendState
	// preview is the newest dry run's report in this project's checkouts;
	// nil when none is kept.
	preview *launch.PreviewSummary
}

// checkoutState is the checkout as git reports it.
type checkoutState struct {
	read    bool
	repo    string
	branch  string
	changes int
}

// spendState is this project's launches added up: what keys spent and what
// the rest would have cost, each recorded only when a launch carried a cost.
type spendState struct {
	read          bool
	launches      int
	keySpend      float64
	keySpendKnown bool
	keys          int
	estimate      float64
	estimateKnown bool
}

// statusTiles is the status row for in.
func statusTiles(in statusInputs) []Tile {
	return []Tile{
		checkoutTile(in.checkout),
		modelTile(in.session),
		contextTile(in.session),
		usageTile(in.session, in.now),
		spendTile(in.spend),
		releaseTile(in.preview),
	}
}

func notRecordedWords(label string) Words {
	return Words{Label: label, Value: figures.NotRecorded}
}

func checkoutTile(c checkoutState) Tile {
	t := Tile{Key: "checkout", Kind: TileSays, Views: viewsTF, WaitsOn: RoleNone, State: StateQuiet,
		How: HowToRead{TF: []string{
			"Says which repository and branch this checkout is on, and how many files hold changes not yet committed.",
			"It never turns amber.",
			"From git's own state of this checkout (gitutil.StatusContext), read when the board was built.",
		}}}
	if !c.read {
		t.State = StateNotRecorded
		t.Words.TF = notRecordedWords("Checkout")
		t.Figures = []Figure{figure(figures.CheckoutState, "")}
		return t
	}
	branch := c.branch
	if branch == "" {
		branch = "a detached HEAD"
	}
	line := "no uncommitted changes"
	if c.changes > 0 {
		line = plural(c.changes, "file", "files") + " with uncommitted changes"
	}
	t.Words.TF = Words{Label: "Checkout", Value: c.repo + " on " + branch, Line: line}
	t.Figures = []Figure{figure(figures.CheckoutState, c.repo+" on "+branch+", "+line)}
	return t
}

func modelTile(s *rules.FillRecord) Tile {
	t := Tile{Key: "model", Kind: TileSays, Views: viewsTF, WaitsOn: RoleNone, State: StateQuiet,
		How: HowToRead{TF: []string{
			"Says the model and its effort in this project's newest session.",
			"It never turns amber.",
			"From the status line's last record for each session (statusline.ReadLastPayloads), cut to the sessions whose checkout has this project's root commit.",
		}}}
	if s == nil || s.Model == "" {
		t.State = StateNotRecorded
		t.Words.TF = notRecordedWords("Model")
		t.Figures = []Figure{figure(figures.SessionModel, "")}
		if s != nil {
			t.At = s.At
		}
		return t
	}
	value := s.Model
	if s.Effort != "" {
		value += ", " + s.Effort
	}
	t.Words.TF = Words{Label: "Model", Value: value, Line: "this project's newest session"}
	t.Figures = []Figure{figure(figures.SessionModel, value)}
	t.At = s.At
	return t
}

func contextTile(s *rules.FillRecord) Tile {
	t := Tile{Key: "context", Kind: TileSays, Views: viewsTF, WaitsOn: RoleNone, State: StateQuiet,
		How: HowToRead{TF: []string{
			"Says how much of the newest session's context window is in use.",
			fmt.Sprintf("Amber at %d %%.", contextAmberPct),
			"From the status line's last record for this project's newest session (statusline.ReadLastPayloads).",
		}}}
	if s == nil || s.UsedPercentage == nil {
		t.State = StateNotRecorded
		t.Words.TF = notRecordedWords("Context")
		t.Figures = []Figure{figure(figures.SessionContext, "")}
		return t
	}
	pct := *s.UsedPercentage
	value := percent(pct)
	if pct >= contextAmberPct {
		t.State = StateAmber
	}
	t.Words.TF = Words{Label: "Context", Value: value, Line: "of the newest session's window"}
	t.Figures = []Figure{figure(figures.SessionContext, value)}
	t.At = s.At
	return t
}

func usageTile(s *rules.FillRecord, now time.Time) Tile {
	t := Tile{Key: "usage", Kind: TileSays, Views: viewsBoth, WaitsOn: RoleNone, State: StateQuiet,
		How: HowToRead{
			PT: []string{
				"Says how much of the account's five-hour and seven-day allowance is used, and when each starts again.",
				fmt.Sprintf("Amber at %d %% of either.", usageAmberPct),
				"It counts the work of every project on this account, not only this one, as the last session reported it.",
			},
			TF: []string{
				"Says the account's five-hour and seven-day windows, and when each starts again.",
				fmt.Sprintf("Amber at %d %% of either.", usageAmberPct),
				"From the status line's last record for this project's newest session (statusline.ReadLastPayloads); the windows count every project's sessions, so they are the account's.",
			},
		}}
	var five, seven *rules.UsageWindow
	if s != nil {
		five, seven = s.FiveHour, s.SevenDay
		t.At = s.At
	}
	// A window whose reset time has passed has started again: the share the
	// last session recorded belongs to the window before, so it is neither
	// shown nor counted toward amber.
	fiveAgain, sevenAgain := windowStarted(five, now), windowStarted(seven, now)
	fiveV, sevenV := windowValue(five), windowValue(seven)
	if fiveAgain {
		fiveV = ""
	}
	if sevenAgain {
		sevenV = ""
	}
	t.Figures = []Figure{figure(figures.AccountUsageFive, fiveV), figure(figures.AccountUsageSeven, sevenV)}
	if fiveV == "" && sevenV == "" && !fiveAgain && !sevenAgain {
		t.State = StateNotRecorded
		t.Words.PT = notRecordedWords("Usage")
		t.Words.TF = notRecordedWords("Usage")
		return t
	}
	for _, w := range []struct {
		w     *rules.UsageWindow
		again bool
	}{{five, fiveAgain}, {seven, sevenAgain}} {
		if !w.again && w.w != nil && w.w.UsedPercentage != nil && *w.w.UsedPercentage >= usageAmberPct {
			t.State = StateAmber
		}
	}
	shown := func(v string, again bool) string {
		if again {
			return "started again"
		}
		return orNotRecorded(v)
	}
	value := orNotRecorded(fiveV) + " of five hours"
	if fiveAgain {
		value = "five hours started again"
	}
	tfValue := "5 h " + shown(fiveV, fiveAgain) + ", 7 d " + shown(sevenV, sevenAgain)
	line := "the account's, across every project"
	tfLine := "the account's"
	if r := windowReset(five); r != "" && fiveAgain {
		line += "; five hours started again at " + r
		tfLine += "; 5 h reset " + r
	} else if r != "" {
		line += "; five hours starts again at " + r
		tfLine += "; 5 h resets " + r
	}
	t.Words.PT = Words{Label: "Usage", Value: value, Line: line}
	t.Words.TF = Words{Label: "Usage", Value: tfValue, Line: tfLine}
	return t
}

func spendTile(s spendState) Tile {
	t := Tile{Key: "spend", Kind: TileSays, Views: viewsBoth, WaitsOn: RoleNone, State: StateQuiet,
		How: HowToRead{
			PT: []string{
				"Says the money the project's own keys spent on its agents, and apart from it what the other agents' work would have cost, which is no money spent.",
				"It does not turn amber yet: a key's share is not set.",
				"From the record of every agent started on this computer for this project; a cost is the tool's own estimate, and the invoice is the final figure.",
			},
			TF: []string{
				"Says what keys spent on this project's launches, and apart from it the estimate for the rest, which is no money spent.",
				"Orange once a key is past its share, when shares exist; until then it only says.",
				"From the launch ledger (runner.ReadLedger), cut to the launches whose checkout is this project's.",
			},
		}}
	spendV, estimateV := "", ""
	if s.keySpendKnown {
		spendV = money(s.keySpend)
	}
	if s.estimateKnown {
		estimateV = money(s.estimate)
	}
	t.Figures = []Figure{figure(figures.LaunchesKeySpend, spendV), figure(figures.LaunchesEstimate, estimateV)}
	if spendV == "" && estimateV == "" {
		t.State = StateNotRecorded
		t.Words.PT = notRecordedWords("Spend")
		t.Words.TF = notRecordedWords("Spend")
		return t
	}
	ptLine, tfLine := "", ""
	if estimateV != "" {
		ptLine = "the rest would have cost about " + estimateV + ", not spent"
		tfLine = "estimate " + estimateV + ", no money spent"
	}
	tfValue := orNotRecorded(spendV)
	if spendV != "" {
		tfValue += " on " + plural(s.keys, "key", "keys")
	}
	t.Words.PT = Words{Label: "Spend", Value: orNotRecorded(spendV), Line: ptLine}
	t.Words.TF = Words{Label: "Spend", Value: tfValue, Line: tfLine}
	return t
}

func releaseTile(p *launch.PreviewSummary) Tile {
	t := Tile{Key: "release", Kind: TileOpens, Views: viewsBoth, WaitsOn: RoleNone, State: StateQuiet,
		How: HowToRead{
			PT: []string{
				"Says what the last check of the next release found, and whether open findings hold it back.",
				"Amber while findings hold it back or the last check was refused.",
				"From the report the last check of a release left on this computer; it is as old as that check.",
			},
			TF: []string{
				"Says what the last `abcd launch --dry-run` found: the next tag, the tag it is measured from, its verdict, and the findings the guard names.",
				"Amber while the guard names an unfixed finding or the verdict is refused.",
				"From the newest preview's pre-flight report in this project's checkouts (launch.ReadLatestPreview).",
			},
		}}
	if p == nil {
		t.State = StateNotRecorded
		t.Words.PT = notRecordedWords("Next release")
		t.Words.TF = notRecordedWords("Next release cut")
		t.Detail = []DetailRow{{Key: "none", Words: RoleWords{
			PT: Words{Label: "Next release", Value: figures.NotRecorded, Line: "no check of the next release has been run here yet"},
			TF: Words{Label: "Dry run", Value: figures.NotRecorded, Line: "no preview's pre-flight report is kept in this project's checkouts"},
		}}}
		t.Figures = []Figure{figure(figures.ReleaseNext, ""), figure(figures.ReleaseBlockingFor, "")}
		return t
	}
	t.At = p.At.UTC().Format(time.RFC3339)
	next, base := "", ""
	var unfixed, waived, deleted []launch.CutFinding
	cutRead := p.Cut != nil && p.Cut.Error == ""
	if p.Cut != nil {
		next, base = p.Cut.NextTag, p.Cut.BaseTag
		for _, f := range p.Cut.Findings {
			switch f.Status {
			case launch.CutFindingUnfixed:
				unfixed = append(unfixed, f)
			case launch.CutFindingWaived:
				waived = append(waived, f)
			case launch.CutFindingDeleted:
				deleted = append(deleted, f)
			}
		}
	}
	if next == "" {
		next = p.Version
	}
	blocking := ""
	if cutRead {
		blocking = strconv.Itoa(len(unfixed))
	}
	t.Figures = []Figure{figure(figures.ReleaseNext, next), figure(figures.ReleaseBlockingFor, blocking)}
	refused := p.Verdict == launch.VerdictRefused
	if len(unfixed) > 0 || refused {
		t.State = StateAmber
	}

	ptValue := next
	if ptValue == "" {
		ptValue = "no new release"
	}
	var ptLine, tfLine string
	switch {
	case len(unfixed) > 0:
		ptLine = "held back by " + plural(len(unfixed), "open finding", "open findings")
		tfLine = "the guard holds the cut: " + severityCounts(unfixed)
	case refused:
		ptLine = "the last check was refused"
		tfLine = "verdict refused: " + plural(p.Refusals, "refusal", "refusals")
	case !cutRead:
		ptLine = "the last check could not read the release"
		tfLine = "the cut was not read by the last dry run"
	default:
		ptLine = "nothing holds it back"
		tfLine = "the guard is clear"
	}
	tfValue := orNotRecorded(next)
	if base != "" {
		tfValue += " from " + base
	}
	t.Words.PT = Words{Label: "Next release", Value: ptValue, Line: ptLine}
	t.Words.TF = Words{Label: "Next release cut", Value: tfValue, Line: tfLine}

	verdictPT, verdictTF := "clear", "clear"
	switch {
	case p.Verdict == launch.VerdictRefused:
		verdictPT, verdictTF = "refused", "refused, "+plural(p.Refusals, "refusal", "refusals")
	case p.Verdict == "":
		verdictPT, verdictTF = figures.NotRecorded, figures.NotRecorded
	}
	t.Detail = []DetailRow{
		{Key: "next", Figure: figures.ReleaseNext, Words: RoleWords{
			PT: Words{Label: "Next release", Value: ptValue},
			TF: Words{Label: "Next tag", Value: orNotRecorded(next)},
		}},
		{Key: "base", Words: RoleWords{
			PT: Words{Label: "Measured from", Value: orNotRecorded(base)},
			TF: Words{Label: "Base tag", Value: orNotRecorded(base)},
		}},
		{Key: "verdict", Words: RoleWords{
			PT: Words{Label: "Last check", Value: verdictPT},
			TF: Words{Label: "Verdict", Value: verdictTF, Line: plural(p.Warnings, "warning", "warnings")},
		}},
	}
	if !cutRead {
		return t
	}
	t.Detail = append(t.Detail, DetailRow{Key: "guard", Figure: figures.ReleaseBlockingFor, Words: RoleWords{
		PT: Words{Label: "Holding it back", Value: plural(len(unfixed), "finding", "findings")},
		TF: Words{Label: "Guard", Value: plural(len(unfixed), "unfixed", "unfixed"),
			Line: plural(len(waived), "waived", "waived") + ", " + plural(len(deleted), "deleted", "deleted")},
	}})
	listed := 0
	for _, group := range []struct {
		fs     []launch.CutFinding
		ptWord string
	}{{unfixed, "not fixed"}, {waived, "waived for this release"}, {deleted, "deleted, not answered"}} {
		for _, f := range group.fs {
			if listed == maxFindingRows {
				break
			}
			listed++
			sev := f.Severity
			if sev == "" {
				sev = "no severity"
			}
			t.Detail = append(t.Detail, DetailRow{Key: "finding-" + f.ID, Words: RoleWords{
				PT: Words{Label: "A finding", Value: sev, Line: group.ptWord},
				TF: Words{Label: f.ID, Value: sev, Line: f.Status},
			}})
		}
	}
	if total := len(unfixed) + len(waived) + len(deleted); total > listed {
		more := total - listed
		t.Detail = append(t.Detail, DetailRow{Key: "more", Words: RoleWords{
			PT: Words{Label: "More", Value: plural(more, "more finding", "more findings")},
			TF: Words{Label: "More", Value: plural(more, "more finding", "more findings")},
		}})
	}
	return t
}

// severityCounts is the findings counted by severity, the gravest first.
func severityCounts(fs []launch.CutFinding) string {
	order := []string{"critical", "major", "minor", "nitpick", ""}
	counts := map[string]int{}
	for _, f := range fs {
		counts[f.Severity]++
	}
	var parts []string
	for _, sev := range order {
		if n := counts[sev]; n > 0 {
			name := sev
			if name == "" {
				name = "with no severity"
			}
			parts = append(parts, strconv.Itoa(n)+" "+name)
			delete(counts, sev)
		}
	}
	for sev, n := range counts {
		parts = append(parts, strconv.Itoa(n)+" "+sev)
	}
	return strings.Join(parts, ", ")
}

func windowValue(w *rules.UsageWindow) string {
	if w == nil || w.UsedPercentage == nil {
		return ""
	}
	return percent(*w.UsedPercentage)
}

// windowStarted reports whether w's window has started again by now: its
// reset time is recorded and now is not before it. A zero now judges
// nothing.
func windowStarted(w *rules.UsageWindow, now time.Time) bool {
	if w == nil || w.ResetsAt == "" || now.IsZero() {
		return false
	}
	at, err := time.Parse(time.RFC3339, w.ResetsAt)
	return err == nil && !at.After(now)
}

func windowReset(w *rules.UsageWindow) string {
	if w == nil || w.ResetsAt == "" {
		return ""
	}
	at, err := time.Parse(time.RFC3339, w.ResetsAt)
	if err != nil {
		return ""
	}
	return at.UTC().Format("2 Jan 15:04 UTC")
}

func percent(p float64) string {
	return strconv.FormatFloat(p, 'f', 0, 64) + " %"
}

func money(usd float64) string {
	return fmt.Sprintf("$%.2f", usd)
}

func orNotRecorded(s string) string {
	if s == "" {
		return figures.NotRecorded
	}
	return s
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + many
}
