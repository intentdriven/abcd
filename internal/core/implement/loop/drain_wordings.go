package loop

// drain_wordings.go is a hand-back's candidate wordings (spc-2610040741034208
// step 8): with a yes, the drain's judge may propose up to
// MaxCandidateWordings wordings for what the hand-back needs a person to
// word, and the drain keeps them on that hand-back in its state
// (DrainRoute.Wordings) for the dashboard to offer, so the person can answer
// by choosing one. A judge's text is model output: each wording is held to
// MaxCandidateWordingBytes and kept as one line, its control, bidi and
// zero-width runes masked. They stay in the drain's state alone; the
// spot-check store's hand-back record, which is meant to reach origin, never
// carries them (spotcheckHandBack).

import (
	"fmt"
	"strings"

	"github.com/intentdriven/abcd/internal/termsafe"
)

// MaxCandidateWordings is the most wordings a judge may propose for one
// hand-back.
const MaxCandidateWordings = 3

// MaxCandidateWordingBytes caps one wording, in bytes.
const MaxCandidateWordingBytes = 200

// wordingsGap names what is wrong with the wordings an answer proposes, ""
// when nothing is. Wordings come only with a yes, at most
// MaxCandidateWordings, each present and within MaxCandidateWordingBytes. The
// values are the judge's, so a refused one is described, never quoted.
func wordingsGap(answer string, wordings []string) string {
	if len(wordings) == 0 {
		return ""
	}
	if answer != JudgementYes {
		return "no wordings with no: only a yes hands anything back to word"
	}
	if len(wordings) > MaxCandidateWordings {
		return fmt.Sprintf("wordings, at most %d (it proposes %d)", MaxCandidateWordings, len(wordings))
	}
	for _, w := range wordings {
		if strings.TrimSpace(w) == "" || len(w) > MaxCandidateWordingBytes {
			return fmt.Sprintf("wordings, each present and within %d bytes", MaxCandidateWordingBytes)
		}
	}
	return ""
}

// keptWordings are the wordings as the drain keeps them: each one line, its
// whitespace runs collapsed, every control, bidi or zero-width rune and line
// separator masked. nil for none.
func keptWordings(wordings []string) []string {
	if len(wordings) == 0 {
		return nil
	}
	out := make([]string, 0, len(wordings))
	for _, w := range wordings {
		out = append(out, strings.Join(strings.Fields(termsafe.SanitizeLine(w)), " "))
	}
	return out
}

// wordingsWritten reports whether every hand-back's wordings are as the drain
// writes them: within the caps, present, and already as keptWordings leaves
// them.
func (st DrainState) wordingsWritten() bool {
	for _, r := range st.HandBacks {
		if len(r.Wordings) > MaxCandidateWordings {
			return false
		}
		for _, w := range r.Wordings {
			if w == "" || len(w) > MaxCandidateWordingBytes || keptWordings([]string{w})[0] != w {
				return false
			}
		}
	}
	return true
}

// worded reports whether any hand-back carries wordings, which a drain state
// before version 6 never wrote.
func (st DrainState) worded() bool {
	for _, r := range st.HandBacks {
		if r.Wordings != nil {
			return true
		}
	}
	return false
}
