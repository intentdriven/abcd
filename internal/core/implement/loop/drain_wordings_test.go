package loop

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/autonomy"
	"github.com/intentdriven/abcd/internal/gittest"
)

// TestHandBackKeepsCandidateWordings (spc-2610040741034208 step 8): a yes
// whose judge proposed wordings keeps them for its hand-back beside the
// drain's state, masked and in the order given, and they read back; a
// hand-back whose judge proposed none has none; neither the drain's state,
// which the installed release reads strictly, nor the spot-check store's
// record carries them; wordings past the cap in count or length, empty, or on
// a no refuse the answer with nothing written; a kept file holding a wording
// the drain never writes is refused; and the file keeps its newest
// hand-backs alone.
func TestHandBackKeepsCandidateWordings(t *testing.T) {
	if MaxCandidateWordings > autonomy.MaxWordingChoices {
		t.Fatalf("a hand-back offers up to %d wordings, but the answers log records a choice up to %d", MaxCandidateWordings, autonomy.MaxWordingChoices)
	}
	// awaiting is a fresh drain awaiting a judgement, so each refused answer
	// is judged on its own.
	awaiting := func() (*gittest.Repo, *DrainJudging) {
		t.Helper()
		repo := drainRepo(t)
		first, err := drainedOnce(t, repo, DrainOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if first.Judging == nil {
			t.Fatalf("the drain awaits a judgement: %+v", first)
		}
		return repo, first.Judging
	}
	yes := func(j *DrainJudging, wordings ...any) map[string]any {
		a := judgementAnswer(j, JudgementYes, HandBackUserVisible, "the page gains a flag users read")
		a["wordings"] = wordings
		return a
	}
	long := strings.Repeat("w", MaxCandidateWordingBytes+1)
	for name, answer := range map[string]func(j *DrainJudging) map[string]any{
		"too many wordings":  func(j *DrainJudging) map[string]any { return yes(j, "one", "two", "three", "four") },
		"a wording too long": func(j *DrainJudging) map[string]any { return yes(j, "one", long) },
		"an empty wording":   func(j *DrainJudging) map[string]any { return yes(j, "one", "  ") },
		"wordings on a no": func(j *DrainJudging) map[string]any {
			a := judgementAnswer(j, JudgementNo, "", "internal")
			a["wordings"] = []string{"one"}
			return a
		},
	} {
		repo, j := awaiting()
		statePath := filepath.Join(repo.Root(), filepath.FromSlash(DrainStateRel))
		before, err := os.ReadFile(statePath)
		if err != nil {
			t.Fatal(err)
		}
		path := writeAnswer(t, repo, j, answer(j))
		if _, err := Drain(repo.Root(), Options{}, DrainOptions{Judgement: path}); err == nil || !strings.Contains(err.Error(), "wordings") {
			t.Errorf("%s: the answer is not refused naming the wordings: %v", name, err)
		}
		if after, _ := os.ReadFile(statePath); string(after) != string(before) {
			t.Errorf("%s: a refused answer wrote the drain's state", name)
		}
		if _, err := os.Lstat(filepath.Join(repo.Root(), filepath.FromSlash(DrainWordingsRel))); !os.IsNotExist(err) {
			t.Errorf("%s: a refused answer kept wordings: %v", name, err)
		}
	}
	repo, j := awaiting()
	statePath := filepath.Join(repo.Root(), filepath.FromSlash(DrainStateRel))
	offered := []any{"Show the flag as --until", "Name it the end time‮", "Call it the deadline"}
	res, err := Drain(repo.Root(), Options{}, DrainOptions{Judgement: writeAnswer(t, repo, j, yes(j, offered...))})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Show the flag as --until", "Name it the end time?", "Call it the deadline"}
	st, _, err := readDrain(repo.Root())
	if err != nil {
		t.Fatal(err)
	}
	r := routeOf(t, res.Routed, secondIssue)
	stored := st.lastHandBack(secondIssue)
	if stored == nil {
		t.Fatalf("the drain's state holds the hand-back: %+v", st.HandBacks)
	}
	got, err := handBackWordingsOf(repo.Root(), st, *stored)
	if err != nil || strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("the hand-back keeps the judge's wordings, masked, in order: %q %v", got, err)
	}
	if got, _ := handBackWordingsOf(repo.Root(), st, r); strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("the move's own route finds the same wordings: %q", got)
	}
	h, err := json.Marshal(spotcheckHandBack(st, *stored, "holder"))
	if err != nil {
		t.Fatal(err)
	}
	// The next issue's yes proposes none: its hand-back carries none.
	next := judge(t, repo, Options{}, res, JudgementYes, HandBackTrustRule, "may the page name a token?")
	st, _, err = readDrain(repo.Root())
	if err != nil {
		t.Fatal(err)
	}
	if got, err := handBackWordingsOf(repo.Root(), st, routeOf(t, next.Routed, eligibleIssue)); err != nil || got != nil {
		t.Fatalf("a hand-back whose judge proposed no wording carries none: %q %v", got, err)
	}
	// The drain's state, which the installed release reads strictly, keeps
	// its schema version and names no wording; nor does the spot-check
	// store's record.
	state, err := os.ReadFile(statePath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(state), fmt.Sprintf(`"schema_version": %d,`, drainSchemaVersionUnreviewed)) {
		t.Errorf("the drain's state left its schema version:\n%.200s", state)
	}
	for _, w := range want {
		if strings.Contains(string(state), w) || strings.Contains(string(h), w) {
			t.Errorf("the drain's state or the spot-check store's record carries the wording %q", w)
		}
	}
	// A kept wording the drain never writes refuses the file: a control
	// rune, one past the length cap, one too many, or an empty one.
	wpath := filepath.Join(repo.Root(), filepath.FromSlash(DrainWordingsRel))
	kept, err := os.ReadFile(wpath)
	if err != nil {
		t.Fatal(err)
	}
	for name, edit := range map[string]func(string) string{
		"a control rune": func(s string) string {
			return strings.Replace(s, "Call it the deadline", "Call it\\u009b the deadline", 1)
		},
		"a long wording": func(s string) string { return strings.Replace(s, "Call it the deadline", long, 1) },
		"an empty one":   func(s string) string { return strings.Replace(s, "Call it the deadline", "", 1) },
		"a fourth one": func(s string) string {
			return strings.Replace(s, `"Call it the deadline"`, `"Call it the deadline", "four"`, 1)
		},
		"an unknown key": func(s string) string { return strings.Replace(s, `"drain":`, `"note": "x", "drain":`, 1) },
	} {
		if err := os.WriteFile(wpath, []byte(edit(string(kept))), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := handBackWordingsOf(repo.Root(), st, *stored); err == nil {
			t.Errorf("%s: the kept wordings are read", name)
		}
	}
	// A chosen wording is read back only by its number and the digest of
	// the text chosen: a number never offered, a digest of other text, a
	// wording changed after the choice, or a hand-back that kept none is
	// refused.
	if err := os.WriteFile(wpath, kept, 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := chosenWording(repo.Root(), st, *stored, 2, wordingDigest(want[1])); err != nil || got != want[1] {
		t.Errorf("the chosen wording reads back: %q %v", got, err)
	}
	for name, c := range map[string]struct {
		n      int
		digest string
	}{
		"a number never offered":   {MaxCandidateWordings + 1, wordingDigest(want[1])},
		"number zero":              {0, wordingDigest(want[0])},
		"another wording's digest": {2, wordingDigest(want[0])},
	} {
		if got, err := chosenWording(repo.Root(), st, *stored, c.n, c.digest); err == nil {
			t.Errorf("%s: the choice reads back as %q", name, got)
		}
	}
	if got, err := chosenWording(repo.Root(), st, DrainRoute{Issue: eligibleIssue, At: stored.At}, 1, wordingDigest(want[0])); err == nil {
		t.Errorf("a hand-back that kept no wordings reads back a choice: %q", got)
	}
	if err := os.WriteFile(wpath, []byte(strings.Replace(string(kept), want[1], "Name it the finish time", 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := chosenWording(repo.Root(), st, *stored, 2, wordingDigest(want[1])); err == nil {
		t.Errorf("a wording changed after the choice reads back as %q", got)
	}
	// A file the drain cannot read back is started afresh, and the move
	// says so.
	if err := os.WriteFile(wpath, []byte("not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	ta := stored.At.Add(-time.Second)
	if note := keepWordings(repo.Root(), st, DrainRoute{Issue: eligibleIssue, At: &ta}, []string{"w"}); !strings.Contains(note, "started afresh") {
		t.Errorf("an unreadable file was replaced silently: %q", note)
	}
	// The file keeps the newest maxWordedHandBacks hand-backs, and the most
	// it can hold, every wording at both caps and all quotes, reads back.
	if err := os.WriteFile(wpath, kept, 0o600); err != nil {
		t.Fatal(err)
	}
	worst := strings.Repeat(`"`, MaxCandidateWordingBytes)
	at := *stored.At
	for i := range maxWordedHandBacks {
		ti := at.Add(time.Duration(i+1) * time.Second)
		if note := keepWordings(repo.Root(), st, DrainRoute{Issue: eligibleIssue, At: &ti}, []string{worst, worst, worst}); note != "" {
			t.Fatal(note)
		}
	}
	f, err := readWordings(repo.Root())
	if err != nil || len(f.HandBacks) != maxWordedHandBacks || f.HandBacks[0].Issue != eligibleIssue {
		t.Errorf("the file keeps the newest %d hand-backs, the oldest dropped, and reads back: %d, %v", maxWordedHandBacks, len(f.HandBacks), err)
	}
	// A file past the read cap is refused, not read, though it parses.
	full, err := os.ReadFile(wpath)
	if err != nil {
		t.Fatal(err)
	}
	for _, pad := range []int{maxDrainWordingsBytes - len(full), maxDrainWordingsBytes - len(full) + 1} {
		if err := os.WriteFile(wpath, append(bytes.Clone(full), bytes.Repeat([]byte(" "), pad)...), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := readWordings(repo.Root()); (err == nil) != (len(full)+pad <= maxDrainWordingsBytes) {
			t.Errorf("a file of %d bytes, the read cap %d: %v", len(full)+pad, maxDrainWordingsBytes, err)
		}
	}
}

// TestHandBackKeepsTheJudgementARefusedMoveTook: a move refused after it
// took and wrote a judgement still returns that judgement, so the front door
// logs the answer it took (the answers log, spc-2610040741034208 step 8).
func TestHandBackKeepsTheJudgementARefusedMoveTook(t *testing.T) {
	repo := drainRepo(t)
	c := &clock{t: time.Date(2026, 12, 5, 9, 0, 0, 0, time.UTC)}
	o := Options{Now: c.now}
	first, err := drainedOnce(t, repo, DrainOptions{})
	if err != nil {
		t.Fatal(err)
	}
	j := first.Judging
	if j == nil {
		t.Fatalf("the drain awaits a judgement: %+v", first)
	}
	path := writeAnswer(t, repo, j, judgementAnswer(j, JudgementYes, HandBackTrustRule, "may the page name a token?"))
	// The shared run gave up on an outage, and a move that keeps waiting is
	// refused at the outage, after the judgement is taken.
	giveUp(t, joinShared(t, repo.Root(), c.now), "host-a", func(d time.Duration) { c.t = c.t.Add(d) })
	res, err := Drain(repo.Root(), o, DrainOptions{Judgement: path, KeepWaiting: true})
	if err == nil || !strings.Contains(err.Error(), "taken and recorded before the refusal") {
		t.Fatalf("the move is refused after taking the judgement: %v", err)
	}
	if res.Judged == nil || res.Judged.Issue != j.Issue || res.Judged.Answer != JudgementYes {
		t.Fatalf("the refused move does not return the judgement it took: %+v", res.Judged)
	}
	st, _, err := readDrain(repo.Root())
	if err != nil || st.Judging != nil || len(st.Judgements) == 0 || st.Judgements[len(st.Judgements)-1].Issue != j.Issue {
		t.Fatalf("the judgement is not the one the drain's state recorded: %v %+v", err, st.Judgements)
	}
}
