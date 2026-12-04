package cli

// peers_summary.go draws `abcd peers` as a summary (internal/surface/cli/
// summary): how many peers were read and skipped, how many reservations are
// held (`abcd status` lists them, so this verb does not repeat them), and the
// records that differ here, one row per way they differ, each record counted
// once however many peers carry it. `--show <kind>` lists one kind's records,
// `--list` each peer's rows, and --json the whole report.

import (
	"fmt"
	"io"
	"strings"

	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/peers"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/intentdriven/abcd/internal/textwidth"
)

// The words peers --show takes, one per way a record differs.
const (
	peersShowOpen    = "open"
	peersShowClosed  = "closed"
	peersShowDrafted = "drafted"
	peersShowFlag    = "show"
	peersListFlag    = "list"
)

// peersKind is one way a record differs, keyed by the word --show takes.
type peersKind struct {
	key, label string
	kind       peers.Kind
}

// peersKinds is every way a record differs, in the order a tie is broken in.
var peersKinds = []peersKind{
	{key: peersShowOpen, label: "Open there, not here", kind: peers.KindOpenThere},
	{key: peersShowClosed, label: "Closed there, open here", kind: peers.KindTerminalThere},
	{key: peersShowDrafted, label: "Drafted there, not here", kind: peers.KindDraftThere},
}

// peersShowKeys is every word --show takes.
func peersShowKeys() []string {
	out := make([]string, len(peersKinds))
	for i, k := range peersKinds {
		out[i] = k.key
	}
	return out
}

// peersRecord is one differing record as --show lists it: its id and title.
type peersRecord struct{ id, title string }

// peersRecordsOf is every record of kind that differs here, each once, in the
// order the peers first carry it.
func peersRecordsOf(out peersOutput, kind peers.Kind) []peersRecord {
	seen := map[string]bool{}
	var recs []peersRecord
	for _, p := range out.Peers {
		if p.NotRead != "" {
			continue
		}
		for _, r := range p.Rows {
			if r.Kind != kind || seen[r.ID] {
				continue
			}
			seen[r.ID] = true
			recs = append(recs, peersRecord{id: r.ID, title: r.Title})
		}
	}
	return recs
}

// peersSummary is the listing's plain render as a summary model: a warning
// for each thing not read, the peers read and those skipped by reason, the
// reservations held (listed by `abcd status`), and the records that differ,
// one row per way, largest first, with the command that lists each.
func peersSummary(out peersOutput) summary.Model {
	m := summary.Model{Title: summary.Title{Name: "abcd peers"}, Warnings: peersWarnings(out)}
	m.Facts = []summary.Fact{{Count: out.Live, Noun: nounFor(out.Live, "peer", "peers")}}
	skipped := map[string]int{}
	for _, s := range out.Skipped {
		skipped[s.Reason]++
	}
	for _, reason := range []string{peers.SkipMerged, peers.SkipGone, peers.SkipEmbargo} {
		if n := skipped[reason]; n > 0 {
			m.Facts = append(m.Facts, summary.Fact{Count: n, Noun: reason + ", skipped"})
		}
	}
	if n := peersRearmed(out); n > 0 {
		m.Facts = append(m.Facts, summary.Fact{Count: n, Noun: nounFor(n, "merge re-armed", "merges re-armed")})
	}
	if out.View.Origin {
		held := 0
		for _, r := range out.Reservations {
			if r.State == claim.StateLive {
				held++
			}
		}
		m.Facts = append(m.Facts, summary.Fact{Count: held, Noun: nounFor(held, "reservation held", "reservations held"), Sub: "abcd status"})
	}
	var groups []summary.Group
	for _, k := range peersKinds {
		if n := len(peersRecordsOf(out, k.kind)); n > 0 {
			groups = append(groups, summary.Group{Label: k.label, Count: n, Sub: "abcd peers --show " + k.key})
		}
	}
	// Largest first; a stable sort keeps the kinds' order for a tie.
	for i := 1; i < len(groups); i++ {
		for j := i; j > 0 && groups[j].Count > groups[j-1].Count; j-- {
			groups[j], groups[j-1] = groups[j-1], groups[j]
		}
	}
	m.Headlines = []summary.Headline{{Label: "Records differ", Count: out.IDs, Groups: groups}}
	if len(groups) > 0 {
		m.Run = summary.Run{Command: groups[0].Sub}
		for _, g := range groups {
			if g.Sub == "abcd peers --show "+peersShowOpen {
				m.Run.Command = g.Sub
			}
		}
	}
	return m
}

// peersRearmed is how many withdrawn merges of this person's the listing
// re-armed, or found armed, after its fetch.
func peersRearmed(out peersOutput) int {
	n := 0
	for _, st := range out.Settled {
		for _, wd := range st.Settled {
			if wd.State == claim.WithdrawnRearmed || wd.State == claim.WithdrawnFoundArmed {
				n++
			}
		}
	}
	return n
}

// peersWarnings are the listing's doubts in their short form: the
// reservations' fetch failed, a peer that could not be read, a re-arm that
// failed.
func peersWarnings(out peersOutput) []summary.Warning {
	var w []summary.Warning
	if out.FetchError != "" {
		w = append(w, summary.Warning{Text: "Reservations fetch failed", Sub: "abcd peers"})
	}
	for _, p := range out.Peers {
		if p.NotRead != "" {
			w = append(w, summary.Warning{Text: "Some peers not read", Sub: "abcd peers --list"})
			break
		}
	}
	for _, st := range out.Settled {
		if st.Failed != "" || len(st.Failures) > 0 {
			w = append(w, summary.Warning{Text: "Some re-arms failed", Sub: "abcd peers --list"})
			break
		}
	}
	return w
}

// renderPeersShow is `--show <kind>`: the title block with the kind as its
// mode, then each record of that kind once, its id and its title cut at a
// word to the summary's width.
func renderPeersShow(w io.Writer, out peersOutput, key string) {
	f := summaryFrame(w, false)
	for _, l := range summary.Render(summary.Model{Title: summary.Title{Name: "abcd peers", Mode: key}}, f) {
		fmt.Fprintln(w, l)
	}
	var kind peers.Kind
	for _, k := range peersKinds {
		if k.key == key {
			kind = k.kind
		}
	}
	recs := peersRecordsOf(out, kind)
	if len(recs) == 0 {
		fmt.Fprintln(w, "  none")
		return
	}
	for _, r := range recs {
		fmt.Fprintln(w, idRow(termsafe.SanitizeLine(r.id), termsafe.SanitizeLine(r.title), f))
	}
}

// idRow is one row of a list of records: its id, which is acted on, whole,
// then its text after a gap, cut at a word with an ellipsis so the row is at
// most the summary's width (52 columns, a narrower window narrowing it).
func idRow(id, text string, f summary.Frame) string {
	width := 52
	if f.Width > 0 {
		width = min(width, f.Width)
	}
	ellipsis := "…"
	if f.ASCII {
		ellipsis = "..."
	}
	line := "  " + id
	room := width - textwidth.Columns(line) - 2
	if text == "" || room <= textwidth.Columns(ellipsis) {
		return textwidth.Fit(line, width, ellipsis)
	}
	return line + "  " + cutAtWord(text, room, ellipsis)
}

// cutAtWord is s fitted to limit columns, cut at the last word boundary that
// leaves room for the ellipsis, or mid-word when no boundary does.
func cutAtWord(s string, limit int, ellipsis string) string {
	if textwidth.Columns(s) <= limit {
		return s
	}
	cut := textwidth.Fit(s, limit, "")
	cut = textwidth.Fit(cut, limit-textwidth.Columns(ellipsis), "")
	if i := strings.LastIndex(cut, " "); i > 0 {
		cut = cut[:i]
	}
	return strings.TrimRight(cut, " ,;:—-") + ellipsis
}

// renderPeersList is `--list`: each peer with something to say and its
// rows, then the withdrawn merges the listing settled after its fetch. The
// reservations are `abcd status --list`'s.
func renderPeersList(w io.Writer, out peersOutput) {
	renderWorktreePeers(w, out)
	for _, st := range out.Settled {
		for _, wd := range st.Settled {
			if wd.State == claim.WithdrawnRearmed || wd.State == claim.WithdrawnFoundArmed {
				fmt.Fprintln(w, "  "+claim.SettledLine(st.Subject, wd))
			}
		}
		for _, f := range st.Failures {
			fmt.Fprintln(w, "  "+f.Line())
		}
		if st.Failed != "" {
			fmt.Fprintln(w, "  "+st.Failed)
		}
		for _, line := range st.Notes() {
			fmt.Fprintln(w, "  "+line)
		}
	}
}
