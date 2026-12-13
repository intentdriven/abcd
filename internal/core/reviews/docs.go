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

// DocsReview says whether the docs reviews are owed on a branch.
type DocsReview struct {
	// Armed is true when the reviews tree holds a receipt directory with a
	// receipt for every one of DocsGates that the branch reaches: a repository
	// whose release reads no such receipts is never told a review is owed.
	Armed bool `json:"armed"`
	// Ref is the branch the merges are counted on, as a person names it.
	Ref string `json:"ref"`
	// Reviewed is the commit the last docs reviews read: the receipt directory
	// holding every docs gate nearest the branch's tip.
	Reviewed string `json:"reviewed,omitempty"`
	// Merges is how many commits on the branch's first-parent line since
	// Reviewed changed DocsPaths: on a branch that takes changes by merge, the
	// merges that touched the docs.
	Merges int `json:"merges"`
	// Owed is true when Merges is above zero.
	Owed bool `json:"owed"`
	// Command starts the review when it is owed: it names, for each gate,
	// what its reviewer reads again since Reviewed, and carries a receipt
	// whose reads did not change.
	Command string `json:"command,omitempty"`
}

// DocsReviewOwed reads the reviews tree in root's working tree and says
// whether the docs reviews are owed on ref: the default branch when ref is ""
// (gitutil.DefaultRef, or HEAD where none resolves). It is owed once a commit
// on ref's first-parent line since the last pair of docs receipts changed the
// brief, the command pages or the public docs. It writes nothing.
func DocsReviewOwed(root, ref string) (DocsReview, error) {
	folders, err := readEntries(root)
	if err != nil {
		return DocsReview{}, err
	}
	d := DocsReview{Ref: ref}
	if ref == "" {
		d.Ref, ref = "HEAD", "HEAD"
		if def := gitutil.DefaultRef(root); def != "" {
			d.Ref, ref = gitutil.ShortRef(def), def
		}
	}
	pins := map[string]bool{}
	for _, f := range folders {
		if f.Kind == KindReceipt && holdsDocsGates(f) {
			pins[f.ReviewOfCommit] = true
		}
	}
	if len(pins) == 0 {
		return d, nil
	}
	// One walk of the branch, a commit before every commit it descends from,
	// finds the review nearest its tip: the first pin the walk meets. A pin
	// the branch does not reach is never met. The ref is git's own name for a
	// commit it resolved or the caller's fixed one.
	walk, err := gitutil.Run(root, "rev-list", "--topo-order", ref, "--")
	if err != nil {
		return DocsReview{}, err
	}
	for _, c := range strings.Fields(walk) {
		if pins[c] {
			d.Reviewed = c
			break
		}
	}
	if d.Reviewed == "" {
		return d, nil
	}
	d.Armed = true
	out, err := gitutil.Run(root, append([]string{"rev-list", "--count", "--first-parent", d.Reviewed + ".." + ref, "--"}, DocsPaths...)...)
	if err != nil {
		return DocsReview{}, err
	}
	if d.Merges, err = strconv.Atoi(out); err != nil {
		return DocsReview{}, err
	}
	if d.Owed = d.Merges > 0; d.Owed {
		d.Command = "abcd launch receipts --carry " + d.Reviewed
	}
	return d, nil
}

// holdsDocsGates reports whether a receipt directory, whose Scope lists the
// gates it holds receipts for, holds one for every one of DocsGates.
func holdsDocsGates(f Entry) bool {
	gates := strings.Split(f.Scope, ", ")
	for _, g := range DocsGates {
		if !slices.Contains(gates, g) {
			return false
		}
	}
	return true
}
