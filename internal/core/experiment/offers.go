package experiment

// offers.go is what the steps may offer (spc-2612160118357936 step 8): the
// models this machine can run, asked of the lab's own checks, and the work that
// is ready at the commit the experiment freezes, each with what a row shows
// and, where it cannot be chosen, why.

import (
	"context"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/core/capture"
	"github.com/intentdriven/abcd/internal/core/drainrule"
	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/core/intent"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/matrix"
	"github.com/intentdriven/abcd/internal/core/spec"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// subscriptionVendor is whose models the claude harness runs on the person's
// own login, where the machine configures no block for that vendor.
const subscriptionVendor = "anthropic/"

// onSubscription is why a subscription's model is not offered.
const onSubscription = "it runs on your subscription, which an experiment cannot use yet; a provider block with a key of its own offers it"

// Models is every model the steps list: the subscription's, which the
// machine's class map names, then those its provider blocks list.
func (h Host) Models(ctx context.Context) ([]matrix.ModelOffer, []string, error) {
	blocks, notes, err := matrix.ModelOffers(ctx, h.RepoRoot, h.Cores)
	if err != nil {
		return nil, notes, err
	}
	if slices.ContainsFunc(blocks, func(m matrix.ModelOffer) bool { return strings.HasPrefix(m.Model, subscriptionVendor) }) {
		return blocks, notes, nil
	}
	roots, _ := layered.RootsFor(h.RepoRoot)
	named, err := loop.ClassRoutes(roots)
	if err != nil {
		return blocks, append(notes, "no subscription model is listed: "+err.Error()), nil
	}
	var out []matrix.ModelOffer
	for _, route := range named {
		if name, ok := strings.CutPrefix(route, subscriptionVendor); ok && !slices.ContainsFunc(out, func(m matrix.ModelOffer) bool { return m.Model == route }) {
			no := matrix.Seat{Reason: onSubscription}
			out = append(out, matrix.ModelOffer{Model: route, Name: name, Route: "subscription", Reviewer: no, Builder: no})
		}
	}
	return append(out, blocks...), notes, nil
}

// usualReviewer is the model the Reviewer step starts on.
const usualReviewer = "claude-opus-5-5"

// UsualReviewer is the model of models the Reviewer step starts on, "" where it
// is not among those that can review. A dated or tagged name of it is it too.
func UsualReviewer(models []matrix.ModelOffer) string {
	for _, m := range models {
		rest, ok := strings.CutPrefix(m.Name, usualReviewer)
		if ok && (rest == "" || strings.ContainsAny(rest[:1], "-@[")) && m.Reviewer.Runner != "" {
			return m.Model
		}
	}
	return ""
}

// noReviewer refuses to leave the reviews out where a model can review here: a
// reviewer that can run is never skipped (dcn-2612160115345506).
func (h Host) noReviewer(ctx context.Context) error {
	all, _, err := h.Models(ctx)
	if err != nil {
		return err
	}
	for _, m := range all {
		if m.Reviewer.Runner != "" {
			return fmt.Errorf("%s can review here, so the experiment is not run without reviews; choose a reviewer", quoted(m.Model))
		}
	}
	return nil
}

// ChosenModel is a row's answer for a role, its price with it, which the
// declaration carries. A model that cannot be used there has none.
func ChosenModel(m matrix.ModelOffer, role matrix.Role) (ModelAnswer, error) {
	seat := m.Builder
	if role == matrix.RoleReviewer {
		seat = m.Reviewer
	}
	if seat.Runner == "" {
		return ModelAnswer{}, fmt.Errorf("%s cannot be the %s: %s", quoted(m.Model), role, seat.Reason)
	}
	return ModelAnswer{Runner: seat.Runner, Model: m.Model, CostPerCopy: m.CostPerCopy}, nil
}

// WorkRow is one ready item: an issue the drain rule would take, or a planned
// intent the build would start.
type WorkRow struct {
	Item
	Title string
	// Size is "" where the record names no package.
	Size Size
	// Reason is why the lab cannot take the item, "" where it can.
	Reason string
}

// maxTitle bounds a row's title, in characters.
const maxTitle = 120

// clipTitle is a record's title as a row holds it.
func clipTitle(t string) string {
	if utf8.RuneCountInString(t) > maxTitle {
		return string([]rune(t)[:maxTitle-1]) + "…"
	}
	return t
}

// Work is every item ready at commit, the checked-out one where it is empty:
// the issues in the order a drain takes them, then the intents. The records
// are read out of the commit and never from the working tree; the drain's rule
// and the release tags are the checkout's, as they are for a drain. The notes
// say why a family is missing.
func (h Host) Work(ctx context.Context, commit string) ([]WorkRow, []string, error) {
	if commit == "" {
		commit = "HEAD"
	}
	at, err := gitutil.ResolveCommit(h.RepoRoot, commit)
	if err != nil {
		return nil, nil, err
	}
	r, err := recordsAt(h.RepoRoot, at)
	if err != nil {
		return nil, nil, err
	}
	defer r.clear()
	issues, notes, err := h.readyIssues(ctx, r)
	if err != nil {
		return nil, notes, err
	}
	intents, err := readyIntents(r)
	if err != nil {
		return nil, notes, err
	}
	return append(issues, intents...), notes, nil
}

// readyIssues is every issue the repository's drain rule takes. A repository
// that records no rule has none, which the note says.
func (h Host) readyIssues(ctx context.Context, r records) ([]WorkRow, []string, error) {
	plan, err := capture.PlanDrainContext(ctx, capture.DrainPlanRequest{RepoRoot: h.RepoRoot, Ledger: r.ledger(), Files: r.files})
	if errors.Is(err, drainrule.ErrUnrecorded) {
		return nil, []string{"no issue is listed: " + err.Error()}, nil
	}
	if err != nil {
		return nil, nil, err
	}
	var out []WorkRow
	for _, v := range plan.Dispositions {
		if v.Outcome != capture.DrainEligible {
			continue
		}
		w := WorkRow{Item: Item{Kind: KindIssue, ID: v.ID}, Title: clipTitle(v.Title)}
		if iss, ok := plan.OpenIssue(v.ID); ok {
			if p, ok := capture.FoundAtPathIn(h.RepoRoot, iss.FoundAt); ok {
				w.Size = sizeOf([]string{p}, 1)
			}
		}
		if err := matrix.TakesWork(v.ID); err != nil {
			w.Reason = err.Error()
		}
		out = append(out, w)
	}
	return out, nil, nil
}

// readyIntents is every planned intent that is ready and that the build's own
// checks of the record would start: no open question, no hold, no unshipped
// blocker and a step left to build.
func readyIntents(r records) ([]WorkRow, error) {
	corpus, err := intent.Load(r.root)
	if err != nil {
		return nil, err
	}
	store, err := spec.Load(r.root)
	if err != nil {
		return nil, err
	}
	var out []WorkRow
	for _, it := range corpus.Intents {
		if it.Bucket != intent.BucketPlanned {
			continue
		}
		ready, err := intent.ReadyIn(r.root, store, it)
		if err != nil {
			return nil, err
		}
		if !ready.Ready {
			continue
		}
		start, err := intent.StartChecksIn(r.root, corpus, store, ready)
		if err != nil {
			return nil, err
		}
		if !start.OK() {
			continue
		}
		l, err := intent.Listing(r.root, it)
		if err != nil {
			return nil, err
		}
		var packages []string
		for _, s := range start.Steps {
			packages = append(packages, s.PackageEntries()...)
		}
		if sp, ok := store.Lookup(ready.SpecID); ok && len(packages) == 0 {
			text, err := r.read(sp.Path)
			if err != nil {
				return nil, err
			}
			packages = spec.ReadFootprint(text).Packages
		}
		w := WorkRow{Item: Item{Kind: KindIntent, ID: it.ID}, Title: clipTitle(l.Title), Size: sizeOf(packages, len(start.Steps))}
		if err := matrix.TakesWork(it.ID); err != nil {
			w.Reason = err.Error()
		}
		out = append(out, w)
	}
	return out, nil
}

// sizeOf is how large work over the packages named, in steps steps, is: one
// package in one step is small, up to two packages medium and more large. No
// package is no size.
func sizeOf(entries []string, steps int) Size {
	var packages []string
	for _, e := range entries {
		if p := packageOf(e); p != "" && !slices.Contains(packages, p) {
			packages = append(packages, p)
		}
	}
	switch n := len(packages); {
	case n == 0:
		return ""
	case n == 1 && steps == 1:
		return sizeSmall
	case n <= 2:
		return sizeMedium
	default:
		return sizeLarge
	}
}

// packageOf is the package an entry of a packages line, or a found_at's path,
// names: its note dropped, and a file as the folder it sits in.
func packageOf(entry string) string {
	p, _, _ := strings.Cut(entry, "(")
	p = strings.TrimSuffix(strings.Trim(strings.TrimSpace(p), "`"), "/...")
	if p == "" {
		return ""
	}
	p = path.Clean(p)
	if dot := strings.LastIndex(path.Base(p), "."); dot > 0 {
		return path.Dir(p)
	}
	return p
}
