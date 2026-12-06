package cli

// intent_summary.go draws bare `abcd intent` and bare `abcd spec` as
// summaries (Design labs, CLI output). Both read the board's Now / Next /
// Later block (statusblock, the readiness gate and the build's state file):
// an intent is ready to build, building, or parked as a draft or as planned
// and not ready; a spec is grouped by its intent's place. The next move is
// the build of the pick order's head. --json is unchanged.

import (
	"github.com/intentdriven/abcd/internal/core/intent"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/core/spec"
	"github.com/intentdriven/abcd/internal/core/statusblock"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
)

// intentPlaces is where each intent the block names stands: building (in a
// lane), ready (the head and Next), planned and not ready, or a draft; with
// the head, the intent the build starts next, when there is one.
type intentPlaces struct {
	building, ready, notReady, drafts map[string]bool
	head                              string
}

// placesOf reads the block's rows into places; a nil block places nothing.
func placesOf(b *statusblock.Block) intentPlaces {
	p := intentPlaces{building: map[string]bool{}, ready: map[string]bool{}, notReady: map[string]bool{}, drafts: map[string]bool{}}
	if b == nil {
		return p
	}
	for _, r := range b.Now {
		switch {
		case r.Kind == statusblock.KindIssue:
			// A lane a drain or a build opened for an issue builds no intent.
		case r.Lane != nil:
			p.building[r.ID] = true
		case r.NextUp:
			p.ready[r.ID] = true
			p.head = r.ID
		}
	}
	for _, r := range b.Next {
		p.ready[r.ID] = true
	}
	for _, r := range b.Later {
		if r.Bucket == intent.BucketPlanned {
			p.notReady[r.ID] = true
		} else {
			p.drafts[r.ID] = true
		}
	}
	return p
}

// buildRun is the Run line's command for places: the head's build, or none
// when there is no head or its id is not of the intent id's form.
func (p intentPlaces) buildRun() string {
	if !recordid.ValidIntentID(p.head) {
		return ""
	}
	return "abcd build " + p.head
}

// intentSummary is bare `abcd intent`: ready to build and parked, each with
// its share of the intents not yet shipped, parked broken into drafts and
// planned intents not ready; building when a lane holds one; shipped with the
// reviews owed under it. With no block (outside a managed checkout, or a
// record the block could not read) readiness is unread: every planned intent
// is counted as parked, and a warning says so.
func intentSummary(v intent.StatusView, b *statusblock.Block) summary.Model {
	p := placesOf(b)
	m := summary.Model{Title: summary.Title{Name: "abcd intent"}}
	drafts, notReady := len(p.drafts), len(p.notReady)
	planLabel := "Planned, not yet ready"
	if b == nil {
		m.Warnings = []summary.Warning{{Text: "Readiness not read"}}
		drafts, notReady = v.Buckets[intent.BucketDrafts], v.Buckets[intent.BucketPlanned]
		planLabel = "Planned, readiness unread"
	}
	building, ready := len(p.building), len(p.ready)
	parked := drafts + notReady
	live := building + ready + parked
	if building > 0 {
		m.Headlines = append(m.Headlines, summary.Headline{Mark: summary.MarkActive, Label: "Building", Count: building, Sub: "abcd implement status"})
	}
	m.Headlines = append(m.Headlines,
		summary.Headline{Mark: summary.MarkPositive, Label: "Ready to build", Count: ready, Share: summary.Share(ready, live)},
		summary.Headline{Mark: summary.MarkNegative, Label: "Parked", Count: parked, Share: summary.Share(parked, live), Groups: []summary.Group{
			{Label: "Drafts, not yet planned", Count: drafts, Sub: "abcd intent plan <id>"},
			{Label: planLabel, Count: notReady, Sub: "abcd intent ready <id>"},
		}},
		summary.Headline{Mark: summary.MarkPositive, Label: "Shipped", Count: v.Buckets[intent.BucketShipped], Groups: []summary.Group{
			{Label: "Review owed", Count: v.ReviewsOwed, Sub: "abcd intent audit <id>"},
		}},
	)
	m.Run.Command = p.buildRun()
	return m
}

// specSummary is bare `abcd spec`: the open specs over a tree by where each
// one's intent stands, with the command that moves each, then the closed
// specs counted.
func specSummary(specs []spec.Spec, b *statusblock.Block) summary.Model {
	p := placesOf(b)
	var open, closed, ready, notReady, building, other int
	for _, sp := range specs {
		if sp.Status == spec.StatusClosed {
			closed++
			continue
		}
		open++
		switch {
		case p.building[sp.Intent]:
			building++
		case p.ready[sp.Intent]:
			ready++
		case p.notReady[sp.Intent]:
			notReady++
		default:
			other++
		}
	}
	m := summary.Model{
		Title: summary.Title{Name: "abcd spec"},
		Facts: []summary.Fact{
			{Count: open, Noun: nounFor(open, "open spec", "open specs"), Groups: []summary.Group{
				{Label: "Intent building", Count: building, Sub: "abcd implement status"},
				{Label: "Intent ready to build", Count: ready, Sub: "abcd build <itd-id>"},
				{Label: "Intent planned, not ready", Count: notReady, Sub: "abcd intent ready <itd-id>"},
				{Label: "Intent not planned", Count: other, Sub: "abcd <spc-id>"},
			}},
			{Count: closed, Noun: "closed"},
		},
	}
	if b == nil && open > 0 {
		m.Warnings = []summary.Warning{{Text: "Readiness not read"}}
	}
	m.Run.Command = p.buildRun()
	return m
}
