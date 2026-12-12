package statusline

// Package statusline composes abcd's row for a host harness's status line.
//
// It is one render, in core, consumed by two front doors — the status verb the
// harness invokes and the bare `/abcd` board — so that no front door invents
// its own words (spc-70). Like the rest of internal/core it writes to no
// stream, reads no argv and knows no transport: renderRow takes values and
// returns a value.
//
// The render is PURE. Payload, repository, counts and badge state in, a row
// out: no network, no writes, no clock, and no read of anything but its
// arguments. The one file this package touches at all is the user-level
// setting, behind Load, which is a separate call a front door makes once.
//
// TRUNCATION SAFETY COMES FROM ORDER. The badge (the chip) is first and every
// later element is optional, so cutting the row at any point leaves the chip —
// the property ac-10 states and TestEveryPrefixOfTheRowBeginsWithTheBadge
// checks directly, over every prefix.
//
// THE ROW IS READ FROM THE TABLE (table.go): its order, its separator, and for
// each element in the view being drawn whether it shows, its words and the
// detail stages it carries. The bundled table draws the row the product
// thinker approved on 2026-11-28 (spc-2611281205023617, decision 38); a table
// that restores today's order, separator and keys draws today's row, so the
// row is the engine's and the table's, not a fixture's.

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/intentdriven/abcd/internal/textwidth"
)

// Separator sits between two parts of the bundled row: one space, never
// ` · ` (decision 38). The table carries it, and a Row joins with its own
// table's.
const Separator = " "

// ElementKey names one element of the row. The keys are also the names the
// per-element switches carry in the user-level setting and the entries carry
// in the table, so a switch and the thing it switches cannot drift apart.
type ElementKey string

const (
	KeyPresence ElementKey = "presence"
	// KeySession is the session's name (itd-2610111707085098); the bundled
	// table hides it (decision 40).
	KeySession ElementKey = "session"
	KeyReviews ElementKey = "reviews"
	KeyWaiting ElementKey = "waiting"
	// KeyPrompts counts the host's approval prompts the hooks recorded as
	// waiting or refused while nobody was at the terminal
	// (iss-2611300053442453); absent at zero.
	KeyPrompts   ElementKey = "prompts"
	KeyBuilds    ElementKey = "builds"
	KeyDecisions ElementKey = "decisions"
	// KeyCheckout is the approved row's `repo:branch`, which honours the
	// person's `repo` and `branch` switches as halves (dcn-2611281659321827).
	KeyCheckout ElementKey = "checkout"
	KeyRepo     ElementKey = "repo"
	KeyBranch   ElementKey = "branch"
	// KeyMerging names the repository's facilitator.mode, human and auto
	// alike, and whose setting it is, or says it was not read
	// (itd-2611252117557299). The bundled table hides it (decision 40).
	KeyMerging ElementKey = "merging"
	KeyPR      ElementKey = "pr"
	KeyPRs     ElementKey = "prs"
	KeyModel   ElementKey = "model"
	KeyAgents  ElementKey = "agents"
	KeyContext ElementKey = "context"
	// KeyUsage is the approved row's usage part, which honours the person's
	// `five_hour` and `seven_day` switches as its two windows.
	KeyUsage    ElementKey = "usage"
	KeyFiveHour ElementKey = "five_hour"
	KeySevenDay ElementKey = "seven_day"
	KeyIntents  ElementKey = "intents"
	KeyIssues   ElementKey = "issues"
	KeySpend    ElementKey = "spend"
)

// allKeys is every element key this binary knows. The bundled table's order
// names each exactly once.
var allKeys = []ElementKey{
	KeyPresence, KeySession, KeyReviews, KeyWaiting, KeyPrompts, KeyBuilds,
	KeyDecisions, KeyCheckout, KeyRepo, KeyBranch, KeyMerging, KeyPR, KeyPRs, KeyModel,
	KeyAgents, KeyContext, KeyUsage, KeyFiveHour, KeySevenDay, KeyIntents,
	KeyIssues, KeySpend,
}

// bundledOrder returns the bundled table's element order as a copy the caller may
// mutate: the approved row's parts, with each hidden element of decision 40
// beside the part that replaces it.
func bundledOrder() []ElementKey { return append([]ElementKey(nil), bundled.Order...) }

// Element is one rendered slot of the row: what it is, how it looks with
// colour, and how it reads without.
//
// Two forms rather than one because two consumers need different things from
// the same words. The status verb prints Rendered into a surface that
// interprets escapes; the `/abcd` board — the fallback where a host has no
// status surface — prints Plain. Neither invents the text.
type Element struct {
	Key      ElementKey `json:"key"`
	Rendered string     `json:"rendered"`
	Plain    string     `json:"plain"`
}

// Row is the composed line: elements in order, ready to join. It is
// deliberately not a string — a front door that received a string would have
// to parse it back apart to reuse a part of it, and the board does exactly
// that.
type Row struct {
	Elements []Element `json:"elements"`
	// sep is the table's separator; "" joins with Separator.
	sep string
}

// Empty reports whether the row carries nothing at all, which is what an
// unmanaged repository and a switched-off setting both produce.
func (r Row) Empty() bool { return len(r.Elements) == 0 }

// Element returns the element with the given key.
func (r Row) Element(k ElementKey) (Element, bool) {
	for _, el := range r.Elements {
		if el.Key == k {
			return el, true
		}
	}
	return Element{}, false
}

// String is the row with colour, for a surface that interprets escapes.
func (r Row) String() string { return r.join(func(e Element) string { return e.Rendered }) }

// Plain is the row without colour, for the board and for anything that must
// read the row back.
func (r Row) Plain() string { return r.join(func(e Element) string { return e.Plain }) }

func (r Row) join(pick func(Element) string) string {
	parts := make([]string, 0, len(r.Elements))
	for _, el := range r.Elements {
		parts = append(parts, pick(el))
	}
	sep := r.sep
	if sep == "" {
		sep = Separator
	}
	return strings.Join(parts, sep)
}

// Repo is the repository half of the render's input: the two facts that come
// from the checkout rather than from the harness or the record.
type Repo struct {
	Name   string `json:"name"`
	Branch string `json:"branch"`
}

// Counts is the record half: open issues, and intents not yet shipped.
//
// Zero is a fact about the record, not an absence, so a zero count renders. A
// caller that has no record to count switches the two elements off rather than
// passing a zero it does not mean.
type Counts struct {
	Intents int `json:"intents"`
	Issues  int `json:"issues"`
}

// Input is everything renderRow reads.
type Input struct {
	State   State   `json:"state"`
	Repo    Repo    `json:"repo"`
	Payload Payload `json:"payload"`
	Counts  Counts  `json:"counts"`
	// Merging is the repository's facilitator.mode as the composition knows
	// it; MergingUnasked renders no merging element.
	Merging Merging `json:"merging"`
	// Prompts are the approval prompts recorded for the checkout; zero
	// renders no prompts element.
	Prompts PromptCounts `json:"prompts"`
	// Table is the resolved table the row is drawn from; nil draws the
	// bundled table.
	Table *Table `json:"-"`
	// View is the table's column being drawn; "" draws the view the chip
	// gives (viewFor), which is what Compose sets.
	View View `json:"-"`
	// StateSince is when the mode store's word was written, which dates its
	// block (decision 26); zero where it is not known.
	StateSince time.Time `json:"-"`
	// Now is the time the block's age is counted to; the render reads no
	// clock of its own. Zero renders `waiting` with no age.
	Now time.Time `json:"-"`
	// Blocks are the blocks the sources behind the block seam report beyond
	// the mode store's own.
	Blocks []Block `json:"-"`
	// Reviews are the reviews people owe, from the review rung's source.
	Reviews []Review `json:"-"`
	// Building is true while any build runs, from the builds rung's source.
	Building bool `json:"-"`
}

// deEmphasis is the colour every bracket, the checkout and the pull request
// render in, the same in both themes (decision 38).
const deEmphasis = "#737880"

// dim paints text in the de-emphasised colour, ending on the default
// foreground (39) and nothing else, as the badge ends on its own two.
func dim(text string) string {
	c, err := parseColor(deEmphasis)
	if err != nil {
		return text
	}
	return "\x1b[" + c.sgr(38) + "m" + text + "\x1b[39m"
}

// renderRow composes the row.
//
// An element renders when the table shows it in the view, the person's
// setting does not switch it off, AND it has something to say. The last half
// is itd-200's absent-field rule: a payload field the harness did not supply
// DROPS its element — no placeholder, no empty slot, and no separator left
// where the element was, because the separator is placed between the elements
// that survived rather than between the slots that might have existed.
func renderRow(in Input, set Settings) Row {
	if set.Disabled {
		return Row{}
	}
	t := in.Table
	if t == nil {
		t = bundled
	}
	chip := chooseChip(in)
	v := in.View
	if v == "" {
		v = viewFor(chip, in.Merging.State)
	}
	// `waiting` renders where the chip's block waits on a person and the
	// view shows the part; the chip's word is red exactly while it does.
	waiting := chip.Waiting && isShown(t, set, KeyWaiting, v)
	row := Row{Elements: make([]Element, 0, len(t.Order)), sep: t.Separator}
	for _, k := range t.Order {
		if k == KeyPresence {
			// The chip leads, and nothing abcd owns precedes it (ac-1). It is
			// placed from inside the ordered walk rather than prepended
			// afterwards, so its position is the SAME fact as every other
			// element's: move it in the order and it moves in the row.
			row.Elements = append(row.Elements, renderChip(chip, set.Presence, waiting))
			continue
		}
		if !isShown(t, set, k, v) {
			continue
		}
		if k == KeyWaiting {
			if waiting {
				row.Elements = append(row.Elements, waitingElement(t.Word(k, v, "label"), chip, in.Now, set.Theme))
			}
			continue
		}
		if el, ok := renderElement(k, in, set, t, t.Cell(k, v)); ok {
			row.Elements = append(row.Elements, el)
		}
	}
	return row
}

// renderElement is one non-badge element, or false when it has nothing to say
// and must drop. An element whose source has not shipped (the reviews, the
// waiting age, the builds, the decisions count, the pull requests, the agents
// and the spend) has nothing to say yet.
func renderElement(k ElementKey, in Input, set Settings, t *Table, c Cell) (Element, bool) {
	plain, rendered := "", ""
	switch k {
	case KeyCheckout:
		plain = checkoutText(in.Repo, set, t.Thresholds.LabelCut)
		rendered = dim(plain)
	case KeyModel:
		plain, rendered = modelText(in.Payload, c)
	case KeyUsage:
		plain = usageText(c.Words["label"], in.Payload, set)
	default:
		plain = elementText(k, in, c)
	}
	if plain == "" {
		return Element{}, false
	}
	if rendered == "" {
		rendered = plain
	}
	return Element{Key: k, Rendered: rendered, Plain: plain}, true
}

// sourceText is how every string a part takes from a source reaches it: the
// runes termsafe.IsHidden reports removed first, then termsafe.Sanitize, then
// trimmed (dcn-2611281727255637). Sanitize maps a hidden rune to '?', so
// stripping first removes a zero-width or bidirectional rune from a branch
// name instead of showing a '?' in it; an escape and a C1 control are masked
// as Sanitize masks them. A cut runs after this, never before.
func sourceText(s string) string {
	stripped := strings.Map(func(r rune) rune {
		if termsafe.IsHidden(r) {
			return -1
		}
		return r
	}, s)
	return strings.TrimSpace(termsafe.Sanitize(stripped))
}

// checkoutText is the checkout part's text in the main checkout:
// `repo:branch`, either half left out where the person's own `repo` or
// `branch` switch is off (or its source said nothing), and "" with neither.
// A label wider than cut columns is cut in the middle, after sanitising.
func checkoutText(r Repo, set Settings, cut int) string {
	name, branch := "", ""
	if set.Enabled(KeyRepo) {
		name = sourceText(r.Name)
	}
	if set.Enabled(KeyBranch) {
		branch = sourceText(r.Branch)
	}
	label := name
	switch {
	case name != "" && branch != "":
		label = name + ":" + branch
	case branch != "":
		label = branch
	}
	return middleCut(label, cut)
}

// middleCut cuts s to at most n display columns by taking runes out of its
// middle and putting `…` in their place; s within n is returned whole.
func middleCut(s string, n int) string {
	if n <= 0 || textwidth.Columns(s) <= n {
		return s
	}
	r := []rune(s)
	headBudget := n / 2
	tailBudget := n - 1 - headBudget
	head, cols := 0, 0
	for head < len(r) {
		w := textwidth.Columns(string(r[head]))
		if cols+w > headBudget {
			break
		}
		cols += w
		head++
	}
	tail, cols := len(r), 0
	for tail > head {
		w := textwidth.Columns(string(r[tail-1]))
		if cols+w > tailBudget {
			break
		}
		cols += w
		tail--
	}
	return string(r[:head]) + "…" + string(r[tail:])
}

// modelText is the model part: the name, ` fast` where the payload says so
// and the cell carries the fast stage, and the effort in a de-emphasised
// bracket where the cell carries the effort stage (`Opus 5.5 fast[high]`).
func modelText(p Payload, c Cell) (plain, rendered string) {
	name := strings.TrimSpace(p.Model)
	if name == "" {
		return "", ""
	}
	plain, rendered = name, name
	if p.Fast && c.HasStage("fast") && c.Words["fast"] != "" {
		plain += " " + c.Words["fast"]
		rendered += " " + c.Words["fast"]
	}
	if p.Effort != "" && c.HasStage("effort") {
		plain += "[" + p.Effort + "]"
		rendered += dim("[" + p.Effort + "]")
	}
	return plain, rendered
}

// usageText is the usage part in this step's percentage form, `use 24%/41%`,
// the five-hour window first; a window the payload did not supply, or whose
// switch the person turned off, is left out, and "" with neither.
func usageText(label string, p Payload, set Settings) string {
	var parts []string
	if set.Enabled(KeyFiveHour) {
		if s := pct(p.FiveHourPct); s != "" {
			parts = append(parts, s)
		}
	}
	if set.Enabled(KeySevenDay) {
		if s := pct(p.SevenDayPct); s != "" {
			parts = append(parts, s)
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return label + " " + strings.Join(parts, "/")
}

// MergingLabel opens the merging element, and MergingUnread is the whole of it
// where the mode was not read: never a mode beside it, and only why where the
// computer's file could not be read.
const (
	MergingLabel  = "facilitator:"
	MergingUnread = MergingLabel + " not read"
)

// whoseWords are the shortest words for whose setting decides the mode.
var whoseWords = map[MergingWhose]string{
	WhoseProject:        "project",
	WhoseComputer:       "computer",
	WhoseUnset:          "not set",
	WhoseComputerUnread: "computer's file not read",
	WhoseNotYourHome:    "not your home",
}

// mergingText is the merging element: `facilitator: auto (project)`, with
// `, read 14:02` where the reading may be older than the default branch, or
// `facilitator: not read`, with `(computer's file not read)` where a refused
// home is why.
func mergingText(m Merging) string {
	switch m.State {
	case MergingUnasked:
		return ""
	case MergingHuman, MergingAuto:
	default:
		if m.Whose == WhoseComputerUnread {
			return MergingUnread + " (" + whoseWords[m.Whose] + ")"
		}
		return MergingUnread
	}
	in := whoseWords[m.Whose]
	if m.Read != "" {
		in += ", read " + m.Read
	}
	if in == "" {
		return MergingLabel + " " + string(m.State)
	}
	return termsafe.Sanitize(MergingLabel + " " + string(m.State) + " (" + strings.TrimPrefix(in, ", ") + ")")
}

// elementText is the plain text of an element whose two forms are the same,
// or "" when the element has nothing to say and must drop.
func elementText(k ElementKey, in Input, c Cell) string {
	switch k {
	case KeySession:
		return in.Payload.SessionName
	case KeyRepo:
		return sourceText(in.Repo.Name)
	case KeyBranch:
		return sourceText(in.Repo.Branch)
	case KeyMerging:
		return mergingText(in.Merging)
	case KeyContext:
		return percent(c.Words["label"], in.Payload.ContextPct)
	case KeyFiveHour:
		return percent(c.Words["label"], in.Payload.FiveHourPct)
	case KeySevenDay:
		return percent(c.Words["label"], in.Payload.SevenDayPct)
	case KeyIntents:
		return c.Words["label"] + " " + strconv.Itoa(in.Counts.Intents)
	case KeyIssues:
		return c.Words["label"] + " " + strconv.Itoa(in.Counts.Issues)
	case KeyPrompts:
		return promptsText(in.Prompts)
	}
	return ""
}

// percent renders a usage figure as a whole percent behind its label, or ""
// when the harness did not supply it.
func percent(label string, v *float64) string {
	s := pct(v)
	if s == "" {
		return ""
	}
	return label + " " + s
}

// pct renders a usage figure as a whole percent, or "" when the harness did
// not supply it or supplied one abcd does not understand.
//
// It rounds rather than truncating, because a 99.6% context window reported as
// 99% is the one reading that matters being wrong in the reassuring direction.
// It does not clamp a plausible figure: a rate-limit window can read above 100
// once the limit is exceeded, and the row says what the payload says.
//
// It DOES drop an implausible one. A percentage above maxPercent is a
// payload abcd does not understand, and rendering it verbatim would let one
// field decide the width of the whole row — 1e300 formats to three hundred
// digits, which pushes every later element off the line. A NEGATIVE
// percentage is a payload abcd does not understand either: no usage window
// can be less than empty, so "-7%" is not a reading, and negative zero —
// which a float carries and would render as "-0%" — is dropped with it by
// testing the sign bit rather than the value. Dropping either is the same
// answer an absent field gets, and for the same reason: the row says nothing
// rather than something wrong.
func pct(v *float64) string {
	if v == nil || math.IsNaN(*v) || math.Signbit(*v) || *v > maxPercent {
		return ""
	}
	return strconv.FormatFloat(math.Round(*v), 'f', -1, 64) + "%"
}

// maxPercent bounds a rendered percentage. It is far above any figure the
// three windows can legitimately report and far below the width at which one
// element could crowd out the rest of the row.
const maxPercent = 100000
