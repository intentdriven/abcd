package interview

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/question"
)

// TestProductChipTasksSayWhatToDoWithInternals (iss-2611252121330106): a
// question under a Product chip is held to the product thinker's knowledge
// floor, so both AI-written interviews' tasks, and the planning interviewer's
// page, say what a Product chip does with material in internals: restate it in
// plain words, dropping nothing an answer turns on; introduce a word that
// cannot be avoided; and put text that is mechanism alone to the facilitator
// under a Tech chip.
func TestProductChipTasksSayWhatToDoWithInternals(t *testing.T) {
	for name, task := range map[string]string{"planning": PlanningTask, "retrospective": RetrospectiveTask} {
		if !strings.Contains(task, ProductChipInternals) {
			t.Errorf("the %s task does not carry the Product chip's rule %q", name, ProductChipInternals)
		}
	}
	for _, want := range []string{"restate it in plain words", "dropping nothing an answer turns on", "introduce it in one sentence", "under a Tech chip"} {
		if !strings.Contains(ProductChipInternals, want) {
			t.Errorf("the Product chip's rule does not say %q: %s", want, ProductChipInternals)
		}
	}
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "agents", "planning-interviewer.md"))
	if err != nil {
		t.Fatal(err)
	}
	if page := strings.Join(strings.Fields(string(raw)), " "); !strings.Contains(page, ProductChipInternals) {
		t.Errorf("agents/planning-interviewer.md does not carry the Product chip's rule %q", ProductChipInternals)
	}
	if m := sampleQuestion(1).Material[0].Text; !strings.Contains(m, "in the person's words") {
		t.Errorf("the brief's sample question does not quote the material in the person's words: %q", m)
	}
}

// TestPlanningTaskRestatesAnswers (iss-2611291032489366): no record carries
// what a person said as a quotation, so the planning task each brief hands the
// runner, and the planning interviewer's page, have each answer written into
// the intent in the writer's own plain words, naming whose it was.
func TestPlanningTaskRestatesAnswers(t *testing.T) {
	if !strings.Contains(PlanningTask, RestateAnswers) {
		t.Errorf("the planning task does not carry the restating rule %q", RestateAnswers)
	}
	for _, want := range []string{"own plain words", "naming whose it was", "never quoted"} {
		if !strings.Contains(RestateAnswers, want) {
			t.Errorf("the restating rule does not say %q: %s", want, RestateAnswers)
		}
	}
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "agents", "planning-interviewer.md"))
	if err != nil {
		t.Fatal(err)
	}
	if page := strings.Join(strings.Fields(string(raw)), " "); !strings.Contains(page, RestateAnswers) {
		t.Errorf("agents/planning-interviewer.md does not carry the restating rule %q", RestateAnswers)
	}
}

// TestRetrospectiveTaskRestatesAnswers (iss-2611291032489366): a retrospective
// is a record, so the retrospective task each brief hands the runner, the
// reflection composer's page and the reflect page have each answer written in
// the writer's own plain words, naming whose it was, and none keeps the
// person's words as given.
func TestRetrospectiveTaskRestatesAnswers(t *testing.T) {
	if !strings.Contains(RetrospectiveTask, RestateAnswers) {
		t.Errorf("the retrospective task does not carry the restating rule %q", RestateAnswers)
	}
	if strings.Contains(RetrospectiveTask, "The words are the person's") {
		t.Errorf("the retrospective task still keeps the person's words as given: %s", RetrospectiveTask)
	}
	for _, page := range []string{"agents/reflection-composer.md", "commands/reflect.md"} {
		raw, err := os.ReadFile(filepath.Join("..", "..", "..", filepath.FromSlash(page)))
		if err != nil {
			t.Fatal(err)
		}
		flat := strings.Join(strings.Fields(string(raw)), " ")
		if !strings.Contains(flat, RestateAnswers) {
			t.Errorf("%s does not carry the restating rule %q", page, RestateAnswers)
		}
		for _, retired := range []string{"The words are the person's", "in their words."} {
			if strings.Contains(flat, retired) {
				t.Errorf("%s still keeps the person's words as given: %q", page, retired)
			}
		}
	}
}

// TestBriefListsTheWordsBelowTheFloor: a runner in a plain Terminal reads no
// plugin page, so the brief carries the words below the product thinker's
// floor itself, each with its other forms and its plain words.
func TestBriefListsTheWordsBelowTheFloor(t *testing.T) {
	brief := newWrittenRun(t, "").w.brief(1, 0, nil, nil, carried{})
	if !strings.Contains(brief, "## The words below the product thinker's floor") {
		t.Fatalf("the brief carries no list of the words below the floor:\n%s", brief)
	}
	for _, w := range question.BelowFloor() {
		line := "- " + w.Word
		if len(w.Also)+len(w.Not) > 0 {
			line += " (also " + strings.Join(w.Also, ", ")
			for _, n := range w.Not {
				line += "; " + n + ": say \"" + w.NotPlain + "\""
			}
			line += ")"
		}
		if len(w.Short) > 0 {
			line += " (short " + strings.Join(w.Short, ", ") + ")"
		}
		line += ": say \"" + w.Plain + "\""
		if !strings.Contains(brief, "\n"+line+"\n") {
			t.Errorf("the brief does not list %q as the whole entry %q", w.Word, line)
		}
	}
	for _, entry := range []string{"\n- merge (also merged, merging; unmerged: say \"not yet added to the project\"): ", "\n- repository (also repo): "} {
		if !strings.Contains(brief, entry) {
			t.Errorf("the brief lacks the entry %q", entry)
		}
	}
}
