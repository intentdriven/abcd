package reviews

import (
	"slices"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/core/lint"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// DocsGates are the release gates whose reviewers read the docs: the
// docs-currency review and the brief-surface cross-check. Both are LLM work
// the host runs, and CI holds no model keys, so they run ahead of the cut on
// the person's own session rather than in a CI job (iss-2612130843507901,
// dcn-2612130920522867).
var DocsGates = []string{lint.DocsCurrencyGate, lint.BriefCrosscheckGate}

// DocsPaths are the trees whose change makes the docs review owed: the brief,
// the command pages and the public docs.
var DocsPaths = []string{".abcd/development/brief", "commands", "docs"}

// DocsReview says whether the docs reviews are owed on a branch, gate by
// gate: each docs gate is judged against its own receipt, since the carry
// moves one gate's receipt and leaves the other's where it was.
type DocsReview struct {
	// Armed is true when the tree the branch commits holds a receipt for at
	// least one of DocsGates under a commit the branch reaches: a repository
	// whose release reads no such receipts is never told a review is owed.
	Armed bool `json:"armed"`
	// Ref is the branch judged, as a person names it.
	Ref string `json:"ref"`
	// Owed is true when any gate's review is owed.
	Owed bool `json:"owed"`
	// Gates is each docs gate with a receipt the branch reaches, in
	// DocsGates' order.
	Gates []GateReview `json:"gates,omitempty"`
}

// GateReview is one docs gate's standing on the branch.
type GateReview struct {
	Gate string `json:"gate"`
	// Reviewed is the commit the gate's last review read: the receipt for the
	// gate nearest the branch's tip. Empty when the gate has no receipt the
	// branch reaches while another gate's arms the check: it is then owed in
	// full.
	Reviewed string `json:"reviewed"`
	// Owed is true when the brief, the command pages or the public docs differ
	// between Reviewed and the branch's tip: what the review read is no
	// longer what the branch holds. The tree difference decides it, so the
	// merge that lands the reviewed commit owes nothing.
	Owed bool `json:"owed"`
	// Merges is, for display, how many commits on the branch's first-parent
	// line since Reviewed touched those paths. It can be 0 on an owed gate: a
	// late docs fix that landed with the reviewed branch's own merge.
	Merges int `json:"merges"`
}

// OwedPin is one commit owed reviews were last read at, with the gates owed
// against it and the command that starts them.
type OwedPin struct {
	Reviewed string   `json:"reviewed"`
	Gates    []string `json:"gates"`
	Merges   int      `json:"merges"`
	// Command names, for each gate, what its reviewer reads again since
	// Reviewed, and carries a receipt whose reads did not change; empty when
	// the gates have no receipt to carry from.
	Command string `json:"command"`
}

// OwedPins groups the owed gates by the commit their reviews read, in
// DocsGates' order.
func (d DocsReview) OwedPins() []OwedPin {
	var out []OwedPin
	for _, g := range d.Gates {
		if !g.Owed {
			continue
		}
		if i := slices.IndexFunc(out, func(p OwedPin) bool { return p.Reviewed == g.Reviewed }); i >= 0 {
			out[i].Gates = append(out[i].Gates, g.Gate)
			continue
		}
		p := OwedPin{Reviewed: g.Reviewed, Gates: []string{g.Gate}, Merges: g.Merges}
		if g.Reviewed != "" {
			p.Command = carryCommand(g.Reviewed)
		}
		out = append(out, p)
	}
	return out
}

// carryCommand is the command that starts the docs reviews owed since pin.
func carryCommand(pin string) string { return "abcd launch receipts --carry " + pin }

// DocsReviewOwed says whether the docs reviews are owed on ref: the default
// branch when ref is "" (gitutil.DefaultRef, or HEAD where none resolves).
// The receipts are read from the tree ref commits, never the working tree,
// so a file nobody committed stands for no review. Each docs gate is judged
// against the receipt for it nearest ref's tip, and is owed once the brief,
// the command pages or the public docs differ between that commit and ref.
// It writes nothing.
func DocsReviewOwed(root, ref string) (DocsReview, error) {
	d := DocsReview{Ref: ref}
	if ref == "" {
		d.Ref, ref = "HEAD", "HEAD"
		if def := gitutil.DefaultRef(root); def != "" {
			d.Ref, ref = gitutil.ShortRef(def), def
		}
	}
	// The ref is git's own name for a commit it resolved or the caller's
	// fixed one, and every pin is a full object name git printed.
	listed, err := gitutil.Run(root, "ls-tree", "-r", "-z", "--full-tree", ref, "--", Dir)
	if err != nil {
		return DocsReview{}, err
	}
	pins := map[string][]string{} // gate -> the pins holding a committed receipt for it
	for _, entry := range strings.Split(listed, "\x00") {
		meta, path, ok := strings.Cut(entry, "\t")
		if !ok || len(strings.Fields(meta)) < 2 || strings.Fields(meta)[1] != "blob" {
			continue
		}
		rest, ok := strings.CutPrefix(path, Dir+"/")
		pin, file, two := strings.Cut(rest, "/")
		if !ok || !two || !receiptRe.MatchString(pin) {
			continue
		}
		if gate, ok := strings.CutSuffix(file, ".json"); ok && slices.Contains(DocsGates, gate) {
			pins[gate] = append(pins[gate], pin)
		}
	}
	if len(pins) == 0 {
		return d, nil
	}
	// One walk of the branch, a commit before every commit it descends from,
	// finds each gate's receipt nearest the tip: the first of its pins the
	// walk meets. A pin the branch does not reach is never met.
	walk, err := gitutil.Run(root, "rev-list", "--topo-order", ref, "--")
	if err != nil {
		return DocsReview{}, err
	}
	nearest := map[string]string{}
	for _, c := range strings.Fields(walk) {
		for gate, ps := range pins {
			if nearest[gate] == "" && slices.Contains(ps, c) {
				nearest[gate] = c
			}
		}
		if len(nearest) == len(pins) {
			break
		}
	}
	if len(nearest) == 0 {
		return d, nil
	}
	d.Armed = true
	for _, gate := range DocsGates {
		pin := nearest[gate]
		if pin == "" {
			// Another gate's receipt arms the check, and this one has none the
			// branch reaches: its review is owed in full, against no commit, so
			// deleting one gate's receipts cannot drop it from the report.
			d.Owed = true
			d.Gates = append(d.Gates, GateReview{Gate: gate, Owed: true})
			continue
		}
		g := GateReview{Gate: gate, Reviewed: pin}
		changed, err := gitutil.Run(root, append([]string{"diff", "--name-only", "--no-ext-diff", "--no-renames", pin, ref, "--"}, DocsPaths...)...)
		if err != nil {
			return DocsReview{}, err
		}
		if g.Owed = changed != ""; g.Owed {
			out, err := gitutil.Run(root, append([]string{"rev-list", "--count", "--first-parent", pin + ".." + ref, "--"}, DocsPaths...)...)
			if err != nil {
				return DocsReview{}, err
			}
			if g.Merges, err = strconv.Atoi(out); err != nil {
				return DocsReview{}, err
			}
		}
		d.Owed = d.Owed || g.Owed
		d.Gates = append(d.Gates, g)
	}
	return d, nil
}
