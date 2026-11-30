package ahoy

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/question"
)

// TestLineageQuestionMeaningsSayWhatRegisterRepoDoes pins the re-founding
// lineage question's answers to what registerRepo does with them
// (iss-2610241550119108): a no or a later still registers the root, as a new
// project with no link to the predecessor, and no later install asks again,
// because the question is put only while the root is unregistered. The
// generic meanings ("writes nothing, so the next install asks again") are
// false for this question.
func TestLineageQuestionMeaningsSayWhatRegisterRepoDoes(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	if _, err := bootstrapHistory(); err != nil {
		t.Fatal(err)
	}

	// A predecessor under another root commit, holding the same name.
	seed := &applyCtx{
		cwd:      filepath.Join(home, "old"),
		det:      DetectionResult{RepoIdentity: RepoIdentity{Name: "myrepo", RootSHA: "sha-old"}},
		prompter: RefusingPrompter{},
	}
	seed.registerRepo("sha-old")

	// The first install over that store, answered no.
	first := &recordingPrompter{confirm: false}
	nu := &applyCtx{
		cwd:      filepath.Join(home, "new"),
		det:      DetectionResult{RepoIdentity: RepoIdentity{Name: "myrepo", RootSHA: "sha-new"}},
		prompter: first,
	}
	nu.registerRepo("sha-new")
	if len(first.asked) != 1 {
		t.Fatalf("the first install asked %q, want the lineage question once", first.asked)
	}

	// The question built from the text registerRepo put.
	q := SetupConfirmQuestion(1, first.asked[0])
	if q.ID != "history.lineage" {
		t.Fatalf("id %q for %q, want history.lineage", q.ID, first.asked[0])
	}
	if fs := question.Check(question.Ask{Questions: []question.Question{q}}); len(fs) > 0 {
		t.Fatalf("structural findings: %v", fs)
	}
	if len(q.Options) != 2 || q.Options[0].Value != "yes" || q.Options[1].Value != "no" {
		t.Fatalf("options %+v, want yes and no", q.Options)
	}
	if m := q.Options[0].Meaning; !strings.Contains(m, "supersedes") {
		t.Errorf("yes meaning %q does not say this repository supersedes the named one", m)
	}
	for _, o := range []question.Option{q.Options[1], q.Later} {
		if strings.Contains(o.Meaning, "asks again") {
			t.Errorf("%s meaning %q says the next install asks again; registerRepo never asks again", o.Value, o.Meaning)
		}
		if strings.Contains(o.Meaning, "writes nothing") || strings.Contains(o.Meaning, "Writes nothing") {
			t.Errorf("%s meaning %q says nothing is written; registerRepo registers the root", o.Value, o.Meaning)
		}
		if !strings.Contains(o.Meaning, "no link") {
			t.Errorf("%s meaning %q does not say the root is registered with no link", o.Value, o.Meaning)
		}
	}

	// The claim against registerRepo: the no registered the root, unlinked.
	idx, err := loadHistoryIndex()
	if err != nil || idx == nil {
		t.Fatalf("load index: %v", err)
	}
	e := indexEntry(idx, "sha-new")
	if e == nil {
		t.Fatal("a no left the root unregistered; the meanings would then be wrong the other way")
	}
	if e.Supersedes != "" {
		t.Fatalf("a no linked the root to %q", e.Supersedes)
	}
	if old := indexEntry(idx, "sha-old"); old == nil || old.SupersededBy != "" {
		t.Fatalf("a no touched the predecessor: %+v", old)
	}

	// A second install of the same root puts no lineage question.
	second := &recordingPrompter{confirm: true}
	again := &applyCtx{
		cwd:      filepath.Join(home, "new"),
		det:      DetectionResult{RepoIdentity: RepoIdentity{Name: "myrepo", RootSHA: "sha-new"}},
		prompter: second,
	}
	again.registerRepo("sha-new")
	if len(second.asked) != 0 {
		t.Fatalf("the second install asked %q; a declined lineage question is not asked again", second.asked)
	}
}
