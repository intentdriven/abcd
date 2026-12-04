package loop

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/autonomy"
)

// TestHandBackKeepsCandidateWordings (spc-2610040741034208 step 8): a yes
// whose judge proposed wordings keeps them on its hand-back in the drain's
// state, masked and in the order given, and they read back; a hand-back whose
// judge proposed none carries none; the spot-check store's hand-back record
// carries none of them; and wordings past the cap in count or length, or on a
// no, refuse the answer with nothing written, as a stored wording carrying a
// control rune, or one a state of an earlier version names, refuses the
// state.
func TestHandBackKeepsCandidateWordings(t *testing.T) {
	if MaxCandidateWordings > autonomy.MaxWordingChoices {
		t.Fatalf("a hand-back offers up to %d wordings, but the answers log records a choice up to %d", MaxCandidateWordings, autonomy.MaxWordingChoices)
	}
	repo := drainRepo(t)
	first, err := drainedOnce(t, repo, DrainOptions{})
	if err != nil {
		t.Fatal(err)
	}
	j := first.Judging
	if j == nil {
		t.Fatalf("the drain awaits a judgement: %+v", first)
	}
	statePath := filepath.Join(repo.Root(), filepath.FromSlash(DrainStateRel))
	before, err := os.ReadFile(statePath)
	if err != nil {
		t.Fatal(err)
	}
	yes := func(wordings ...any) map[string]any {
		a := judgementAnswer(j, JudgementYes, HandBackUserVisible, "the page gains a flag users read")
		a["wordings"] = wordings
		return a
	}
	long := strings.Repeat("w", MaxCandidateWordingBytes+1)
	for name, a := range map[string]map[string]any{
		"too many wordings":  yes("one", "two", "three", "four"),
		"a wording too long": yes("one", long),
		"an empty wording":   yes("one", "  "),
		"wordings on a no": func() map[string]any {
			a := judgementAnswer(j, JudgementNo, "", "internal")
			a["wordings"] = []string{"one"}
			return a
		}(),
	} {
		path := writeAnswer(t, repo, j, a)
		if _, err := Drain(repo.Root(), Options{}, DrainOptions{Judgement: path}); err == nil || !strings.Contains(err.Error(), "wordings") {
			t.Errorf("%s: the answer is not refused naming the wordings: %v", name, err)
		}
	}
	if after, _ := os.ReadFile(statePath); string(after) != string(before) {
		t.Fatalf("a refused answer wrote the drain's state")
	}
	offered := []any{"Show the flag as --until", "Name it the end time‮", "Call it the deadline"}
	res, err := Drain(repo.Root(), Options{}, DrainOptions{Judgement: writeAnswer(t, repo, j, yes(offered...))})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Show the flag as --until", "Name it the end time?", "Call it the deadline"}
	r := routeOf(t, res.Routed, secondIssue)
	if strings.Join(r.Wordings, "|") != strings.Join(want, "|") {
		t.Fatalf("the hand-back keeps the judge's wordings, masked, in order: %q", r.Wordings)
	}
	st, _, err := readDrain(repo.Root())
	if err != nil {
		t.Fatal(err)
	}
	stored := st.lastHandBack(secondIssue)
	if stored == nil || strings.Join(stored.Wordings, "|") != strings.Join(want, "|") {
		t.Fatalf("the drain's state keeps the wordings on the hand-back: %+v", stored)
	}
	h, err := json.Marshal(spotcheckHandBack(st, *stored, "holder"))
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range want {
		if strings.Contains(string(h), w) {
			t.Errorf("the spot-check store's hand-back record carries the wording %q: %s", w, h)
		}
	}
	// The next issue's yes proposes none: its hand-back carries none.
	next := judge(t, repo, Options{}, res, JudgementYes, HandBackTrustRule, "may the page name a token?")
	if r := routeOf(t, next.Routed, eligibleIssue); r.Wordings != nil {
		t.Fatalf("a hand-back whose judge proposed no wording carries none: %q", r.Wordings)
	}
	raw, err := os.ReadFile(statePath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(raw), `"wordings"`) != 1 {
		t.Errorf("the state names wordings on the one hand-back whose judge proposed them:\n%s", raw)
	}
	// A stored wording with a control rune, or one a version-5 state names,
	// refuses the state.
	for name, edit := range map[string]func(string) string{
		"a control rune": func(s string) string {
			return strings.Replace(s, "Call it the deadline", "Call it\\u009b the deadline", 1)
		},
		"version 5": func(s string) string { return strings.Replace(s, `"schema_version": 6`, `"schema_version": 5`, 1) },
	} {
		if err := os.WriteFile(statePath, []byte(edit(string(raw))), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, _, err := readDrain(repo.Root()); err == nil {
			t.Errorf("%s: the state is read", name)
		}
	}
}
