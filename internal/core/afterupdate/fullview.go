package afterupdate

// fullview.go draws the full summary for a person (iss-2612021706041724): per
// release, what needs them first, then the few headline changes, then the
// rest under the area each falls in, one line per change with its record id,
// the changelog's markdown drawn as terminal styling; and one change whole,
// only when it is asked for by the record it cites.
//
// Every changelog line is untrusted text: it is masked (termsafe.SanitizeLine)
// before it is read as markdown, so the only escapes a line carries are the
// sixteen-colour SGR sequences composed here, as the question frame
// (surface/cli/ask) and the status board compose theirs. Code spans are paired
// through the tree's one pairer (mdrecord.CodeSpanRanges, termsafe.PairCodeSpan)
// and read by CommonMark's content rules (termsafe.CodeSpanText); widths are
// measured and fitted with textwidth. The plain form is the coloured form with
// the styling taken off, so the structure never depends on colour.

import (
	"errors"
	"fmt"
	"strings"

	"github.com/intentdriven/abcd/internal/core/mdrecord"
	"github.com/intentdriven/abcd/internal/core/releasedigest"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/intentdriven/abcd/internal/textwidth"
)

// ChangeCommand is the command that shows one change whole, named under the
// full summary.
const ChangeCommand = "abcd update news --change <record-id>"

// maxHeadlines bounds the headline changes a release's summary names.
const maxHeadlines = 5

// proseColumns is the widest the whole text of a change is wrapped, at any
// width, as the question frame wraps its prose.
const proseColumns = 80

var (
	// ErrNotRecordID is Change's refusal of a word that is not a record id.
	ErrNotRecordID = errors.New("a change is named by a record id it cites, itd-N or iss-N (the value given is not repeated here)")
	// ErrNoSuchChange is Change's refusal of a record no change in the range cites.
	ErrNoSuchChange = errors.New("no change in the releases since the last update cites that record")
)

// Style is how the summary is drawn: Colour composes the sixteen basic SGR
// colours, Width fits each change's line to that many columns (0 leaves it
// whole), and ASCII cuts a line with "..." where the locale is not UTF-8.
type Style struct {
	Colour bool
	Width  int
	ASCII  bool
}

// CitedChange is one change citing the record a ChangeDetail names, with the
// release that made it.
type CitedChange struct {
	Release string              `json:"release"`
	Entry   releasedigest.Entry `json:"entry"`
}

// ChangeDetail is one record's changes in the range, shown whole.
type ChangeDetail struct {
	ID      string        `json:"id"`
	Changes []CitedChange `json:"changes"`
	Lines   []string      `json:"lines"`
}

// Change finds the changes citing the record id in the releases Full lists by
// default, reading only, and returns them whole.
func Change(cwd, id string) (ChangeDetail, error) {
	if !releasedigest.IsRecordID(id) {
		return ChangeDetail{}, ErrNotRecordID
	}
	_, sum, err := fullRange(cwd, "")
	if err != nil {
		return ChangeDetail{}, err
	}
	c := ChangeDetail{ID: id, Changes: []CitedChange{}}
	for _, r := range sum.Releases {
		for _, e := range r.Entries {
			for _, rec := range e.Records {
				if rec.ID == id {
					c.Changes = append(c.Changes, CitedChange{Release: r.Tag, Entry: e})
					break
				}
			}
		}
	}
	if len(c.Changes) == 0 {
		return ChangeDetail{}, fmt.Errorf("%w (%s)", ErrNoSuchChange, id)
	}
	c.Lines = RenderChange(c, Style{})
	return c, nil
}

// The SGR codes the drawing composes: the sixteen basic colours and two
// attributes only, whatever higher rung the terminal offers.
const (
	sgrBold   = "1"
	sgrDim    = "2"
	sgrRed    = "31"
	sgrYellow = "33"
	sgrCyan   = "36"
	sgrReset  = "\x1b[0m"
)

// drawer carries one drawing's style.
type drawer struct{ st Style }

// paint wraps s in the SGR codes, or leaves it plain without colour.
func (d drawer) paint(s string, codes ...string) string {
	var cs []string
	for _, c := range codes {
		if c != "" {
			cs = append(cs, c)
		}
	}
	if !d.st.Colour || s == "" || len(cs) == 0 {
		return s
	}
	return "\x1b[" + strings.Join(cs, ";") + "m" + s + sgrReset
}

func (d drawer) ellipsis() string {
	if d.st.ASCII {
		return "..."
	}
	return "…"
}

// span is a run of one changelog line read as markdown: text, strong
// emphasis, or a code span's text.
type span struct {
	text       string
	bold, code bool
}

// inline masks a changelog line and reads its markdown: code spans and **
// strong emphasis, the two constructs abcd's changelog writes. Anything else
// is text.
func inline(line string) []span {
	s := termsafe.SanitizeLine(line)
	var out []span
	bold := false
	add := func(text string, code bool) {
		if text != "" {
			out = append(out, span{text: text, bold: bold, code: code})
		}
	}
	// text reads the stretch between code spans for ** pairs; a ** with no
	// partner later in the line is text. The stretch and the rest of the line
	// are searched apart, so no opener copies the line.
	text := func(t string, rest string) {
		for {
			i := strings.Index(t, "**")
			if i < 0 {
				add(t, false)
				return
			}
			if !bold && !strings.Contains(t[i+2:], "**") && !strings.Contains(rest, "**") {
				add(t, false)
				return
			}
			add(t[:i], false)
			bold = !bold
			t = t[i+2:]
		}
	}
	at := 0
	for _, r := range mdrecord.CodeSpanRanges(s) {
		sp, ok := termsafe.PairCodeSpan(s, r[0])
		if !ok || sp.Start < at {
			continue
		}
		text(s[at:sp.Start], s[sp.Start:])
		add(termsafe.CodeSpanText(sp.Raw(s)), true)
		at = sp.End
	}
	text(s[at:], "")
	return out
}

// columns is the width spans take as drawn.
func columns(spans []span) int {
	n := 0
	for _, s := range spans {
		n += textwidth.Columns(s.text)
	}
	return n
}

// headline is a change's one-line form: its bold lead where it opens with
// one, else its first sentence. It is drawn without the lead's emphasis.
func headline(spans []span) []span {
	var out []span
	if len(spans) > 0 && spans[0].bold {
		for _, s := range spans {
			if !s.bold {
				break
			}
			s.bold = false
			out = append(out, s)
		}
		return trimSpans(out)
	}
	for _, s := range spans {
		if !s.code {
			if i := strings.Index(s.text, ". "); i >= 0 {
				s.text = s.text[:i+1]
				return trimSpans(append(out, s))
			}
		}
		out = append(out, s)
	}
	return trimSpans(out)
}

// trimSpans drops the space at either end of a run of spans.
func trimSpans(spans []span) []span {
	if len(spans) == 0 {
		return spans
	}
	spans[0].text = strings.TrimLeft(spans[0].text, " ")
	last := len(spans) - 1
	spans[last].text = strings.TrimRight(spans[last].text, " ")
	return spans
}

// fit cuts spans to limit columns, ending them with the ellipsis, where they
// are wider; a limit below one leaves them whole.
func (d drawer) fit(spans []span, limit int) []span {
	if limit < 1 || columns(spans) <= limit {
		return spans
	}
	room := limit - textwidth.Columns(d.ellipsis())
	var out []span
	used := 0
	for _, s := range spans {
		if used+textwidth.Columns(s.text) <= room {
			out = append(out, s)
			used += textwidth.Columns(s.text)
			continue
		}
		if cut := textwidth.Fit(s.text, room-used, ""); cut != "" {
			s.text = cut
			out = append(out, s)
		}
		break
	}
	out = trimSpans(out)
	return append(out, span{text: d.ellipsis()})
}

// draw paints spans, each in its own emphasis over the line's codes.
func (d drawer) draw(spans []span, base ...string) string {
	var b strings.Builder
	for _, s := range spans {
		codes := append([]string{}, base...)
		if s.bold {
			codes = append(codes, sgrBold)
		}
		if s.code {
			codes = append(codes, sgrCyan)
		}
		b.WriteString(d.paint(s.text, codes...))
	}
	return b.String()
}

// ids names the records a change cites: the first, and a count of the rest.
func ids(e releasedigest.Entry) string {
	recs := make([]string, len(e.Records))
	for i, r := range e.Records {
		recs[i] = r.ID
	}
	return recordIDs(recs)
}

// recordIDs names records: the first, and a count of the rest.
func recordIDs(recs []string) string {
	if len(recs) == 0 {
		return ""
	}
	s := termsafe.SanitizeLine(recs[0])
	if n := len(recs) - 1; n > 0 {
		s += fmt.Sprintf(" and %d more", n)
	}
	return "(" + s + ")"
}

// minSummaryColumns is the narrowest a change's summary is drawn beside its
// record id; a window with less room drops the id.
const minSummaryColumns = 10

// changeLine is one change on one line: the mark, its one-line form fitted to
// the window, and its record id. A window too narrow for the id beside a
// readable summary drops the id, and the summary is cut to what is left.
func (d drawer) changeLine(mark string, markCodes []string, e releasedigest.Entry) string {
	return d.markedLine(mark, markCodes, headline(inline(e.Line)), ids(e))
}

// actLine is a change the check found something to do for, on one line: the
// mark, the action it names with the places it found (masked and fitted as a
// change's summary is), and the records it cites.
func (d drawer) actLine(mark string, markCodes []string, it ActItem) string {
	return d.markedLine(mark, markCodes, trimSpans(inline(it.Action)), recordIDs(it.Records))
}

// markedLine is one line under a heading: the mark, spans fitted to the
// window, and tail, the record ids, dropped where the window is too narrow.
func (d drawer) markedLine(mark string, markCodes []string, spans []span, tail string) string {
	const indent = "    "
	room := 0
	if d.st.Width > 0 {
		lead := len(indent) + len(mark) + 1
		if room = d.st.Width - lead - 1 - textwidth.Columns(tail); room < minSummaryColumns {
			tail, room = "", max(d.st.Width-lead, 1)
		}
	}
	line := indent + d.paint(mark, markCodes...) + " " + d.draw(d.fit(spans, room))
	if tail != "" {
		line += " " + d.paint(tail, sgrDim)
	}
	return line
}

// isHeadline reports whether a change opens with a bold lead, the changelog's
// mark of a headline change.
func isHeadline(e releasedigest.Entry) bool {
	spans := inline(e.Line)
	return len(spans) > 0 && spans[0].bold
}

// isNew reports whether a change adds something: any record it cites is
// additive. A change citing only fixes is a fix.
func isNew(e releasedigest.Entry) bool {
	for _, r := range e.Records {
		if r.Impact == releasedigest.ImpactAdditive {
			return true
		}
	}
	return false
}

// RenderFull draws the full summary in the style st: per release, its line,
// what needs the person here, what they check themselves, the headline
// changes, then the rest by area (what is new, what is fixed), one line per
// change with its record id; then the way to read one change whole, the
// releases not described, and what waits here. Full's Lines are this drawing
// in the plain style.
//
// What needs the person, and what is theirs to check, come from f.Act, the
// checked items the short lines (newsLines) count, never from a record's
// impact alone, so the counts here and there agree: an item that needs the
// person is drawn as its action and the places it names, an unchecked one as
// its change, and a change the check found nothing to do for is drawn with
// the rest. actItems gives every breaking entry an item, one per entry key
// within a release, so a second entry under the same key is the same item,
// drawn once (the records it names lead to both through ChangeCommand). An
// entry no item covers (a summary built without its check) is drawn with the
// rest, as newsLines counts it nowhere.
func RenderFull(f FullSummary, st Style) []string {
	d := drawer{st: st}
	sum := f.Summary
	out := []string{}
	if len(sum.Releases) == 0 && sum.Gap == nil {
		out = append(out, "abcd "+termsafe.SanitizeLine(sum.To)+": no release to describe after "+termsafe.SanitizeLine(sum.From)+".")
	}
	for _, r := range sum.Releases {
		head := "abcd " + termsafe.SanitizeLine(r.Tag)
		if r.BaseTag != "" {
			head += " (after " + termsafe.SanitizeLine(r.BaseTag) + ")"
		}
		out = append(out, d.paint(head+": "+plural(len(r.Entries), "change", "changes"), sgrBold))
		checked := map[string]ActItem{}
		for _, it := range f.Act {
			if it.Release == r.Tag {
				checked[strings.Join(it.Records, ",")] = it
			}
		}
		drawn := map[string]bool{}
		var needs, check, heads, added, fixed []string
		for _, e := range r.Entries {
			if e.NeedsAction() {
				key := entryKey(e)
				if it, ok := checked[key]; ok && (it.State == ActNeedsYou || it.State == ActUnchecked) {
					switch {
					case drawn[key]:
					case it.State == ActNeedsYou:
						needs = append(needs, d.actLine("!", []string{sgrBold, sgrRed}, it))
					default:
						check = append(check, d.changeLine("?", []string{sgrBold, sgrYellow}, e))
					}
					drawn[key] = true
					continue
				}
			}
			switch {
			case len(heads) < maxHeadlines && isHeadline(e):
				heads = append(heads, d.changeLine("*", []string{sgrYellow}, e))
			case isNew(e):
				added = append(added, d.changeLine("-", nil, e))
			default:
				fixed = append(fixed, d.changeLine("-", nil, e))
			}
		}
		out = d.group(out, fmt.Sprintf("Needs you (%d)", len(needs)), []string{sgrBold, sgrRed}, needs)
		out = d.group(out, fmt.Sprintf("To check yourself (%d)", len(check)), []string{sgrBold, sgrYellow}, check)
		out = d.group(out, "Headlines", []string{sgrBold, sgrYellow}, heads)
		out = d.group(out, fmt.Sprintf("New (%d)", len(added)), []string{sgrBold, sgrCyan}, added)
		out = d.group(out, fmt.Sprintf("Fixed (%d)", len(fixed)), []string{sgrBold, sgrCyan}, fixed)
	}
	if len(sum.Releases) > 0 {
		out = append(out, d.paint("The whole text of one change: "+ChangeCommand, sgrDim))
	}
	if sum.Gap != nil {
		out = append(out, gapLine(*sum.Gap))
	}
	w := f.Waiting
	if len(w.Questions)+len(w.Defaults) > 0 {
		out = append(out, d.paint("Waiting in this repository:", sgrBold))
		for _, q := range w.Questions {
			out = append(out, "  - setup question: "+termsafe.SanitizeLine(q.Title))
		}
		for _, df := range w.Defaults {
			out = append(out, "  - changed default: "+termsafe.SanitizeLine(df.Title))
		}
	}
	return out
}

// group draws one heading and its changes' lines, or nothing for no change.
func (d drawer) group(out []string, title string, titleCodes []string, lines []string) []string {
	if len(lines) == 0 {
		return out
	}
	out = append(out, "  "+d.paint(title, titleCodes...))
	return append(out, lines...)
}

// RenderChange draws each change of c whole in the style st: the release and
// the records it cites with their impact, then its whole text with its
// markdown drawn as styling, wrapped to the window at up to 80 columns (one
// line where st has no width).
func RenderChange(c ChangeDetail, st Style) []string {
	d := drawer{st: st}
	var out []string
	for _, ch := range c.Changes {
		recs := make([]string, len(ch.Entry.Records))
		for i, r := range ch.Entry.Records {
			recs[i] = termsafe.SanitizeLine(r.ID) + " (" + termsafe.SanitizeLine(string(r.Impact)) + ")"
		}
		out = append(out, d.paint("abcd "+termsafe.SanitizeLine(ch.Release)+": "+strings.Join(recs, ", "), sgrBold))
		measure := 0
		if st.Width > 0 {
			measure = max(min(st.Width, proseColumns)-2, 20)
		}
		for _, l := range d.wrap(trimSpans(inline(ch.Entry.Line)), measure) {
			out = append(out, "  "+l)
		}
	}
	return out
}

// wrap breaks spans into lines of at most measure columns at the spaces of
// their text, never inside a code span, and draws each line; a measure below
// one draws them as one line.
func (d drawer) wrap(spans []span, measure int) []string {
	type word []span
	var words []word
	var cur word
	flush := func() {
		if len(cur) > 0 {
			words = append(words, cur)
			cur = nil
		}
	}
	for _, s := range spans {
		if s.code {
			cur = append(cur, s)
			continue
		}
		for i, part := range strings.Split(s.text, " ") {
			if i > 0 {
				flush()
			}
			if part != "" {
				cur = append(cur, span{text: part, bold: s.bold})
			}
		}
	}
	flush()
	var lines []string
	var line []string
	used := 0
	for _, w := range words {
		n := columns(w)
		if measure > 0 && len(line) > 0 && used+1+n > measure {
			lines = append(lines, strings.Join(line, " "))
			line, used = nil, 0
		}
		if len(line) > 0 {
			used++
		}
		line = append(line, d.draw(w))
		used += n
	}
	if len(line) > 0 {
		lines = append(lines, strings.Join(line, " "))
	}
	return lines
}
