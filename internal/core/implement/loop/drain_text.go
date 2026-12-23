package loop

import (
	"reflect"
	"slices"

	"github.com/intentdriven/abcd/internal/termsafe"
)

// textWritten reports whether every text field a drain state stores is text
// the drain writes: no control, bidi or zero-width rune, the runes
// termsafe.Sanitize masks (iss-2610121505153157). The fields reach `drain
// --json` as they are stored, so a hand edit, or a drain.json a hostile
// checkout ships, is refused when it is read rather than echoed.
//
// Sanitize-equality admits everything the drain writes: a hand-back's or a
// judgement's reason, home and question are the receipt's and the answer's
// text after Sanitize (which already turns a tab into a space and masks a
// newline), and every other field is an id, a path, an enum or a sentence the
// drain composes from them, so no stored value abcd writes carries a newline
// or a tab.
func (st DrainState) textWritten() bool {
	texts := []string{st.Rule, st.Stopped}
	for _, l := range st.Lanes {
		texts = append(texts, l.Issue, l.RunID, l.Outcome)
		texts = append(texts, l.Bundle...)
	}
	// A forming bundle's lead and members, and each hold the drain took on
	// them, are as the judging issue's (spc-2611201455051897 step 4).
	if f := st.Forming; f != nil {
		texts = append(texts, f.Lead)
		texts = append(texts, holdTexts(f.Hold)...)
		for _, m := range f.Members {
			texts = append(texts, m.Issue)
			texts = append(texts, holdTexts(m.Hold)...)
		}
	}
	for _, r := range st.HandBacks {
		texts = append(texts, r.Issue, r.From, r.Kind, r.Route, r.Draft, r.Question, r.Rule, r.Home, r.Reason, r.Wrote, r.LeftOpen, r.Blob)
	}
	if j := st.Judging; j != nil {
		texts = append(texts, j.Issue, j.RemedySHA256, j.Request, j.Answer)
	}
	for _, l := range st.Lapsed {
		texts = append(texts, l.Issue)
	}
	for _, j := range st.Judgements {
		texts = append(texts, j.Issue, j.RemedySHA256, j.Answer, j.Kind, j.Reason, j.Note)
		// A judge route's every string, both sides and its pins included,
		// is held to the mask the run state's routes are read through.
		if r := j.Route; r != nil && !reflect.DeepEqual(maskRoute(*r), *r) {
			return false
		}
	}
	for _, f := range st.JudgeFallbacks {
		texts = append(texts, f.Role, f.Asked, string(f.Reason), f.Detail, f.Ran)
		if f.Spent != nil && f.Spent.Cost != nil {
			texts = append(texts, f.Spent.Cost.Unit)
		}
	}
	for _, p := range st.PendingHandBacks {
		texts = append(texts, p.Why)
	}
	for _, s := range st.Skips {
		texts = append(texts, s.Target, s.Reason)
	}
	return !slices.ContainsFunc(texts, func(s string) bool { return termsafe.Sanitize(s) != s })
}

// holdTexts is every text field of a hold the drain took, none for nil.
func holdTexts(h *DrainHold) []string {
	if h == nil {
		return nil
	}
	return []string{h.Commit, h.ForkUnchecked, h.ForkAllowed}
}
